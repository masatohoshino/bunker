package main

import (
	"database/sql"
	"errors"
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"
	"unicode/utf8"
)

// Reads through the cache (store spec §7): a read command pushes the writes
// whose backoff has passed, syncs, and reads the cache. When GitHub cannot be
// reached it reads the cache as of its last sync and says so; when GitHub
// answers with an error, or the cache has never synced and GitHub cannot be
// reached, the command reads GitHub as before, so its messages and exit codes
// are today's.

var (
	noSync   bool
	fullOpt  bool
	issueOpt string
	github   string
	cacheOn  bool // this read is served by the cache
	offline  bool // GitHub could not be reached: the cache is read as of its last sync
)

// useCache prepares a read. onlyIfSynced says the command reads GitHub
// directly unless the cache has synced before (digest --active-since).
//
// The repository's name and visibility are checked live (checkPrivate) when
// the read reaches GitHub: when it syncs, when the cache has never synced or
// cannot be opened. Otherwise the read makes no call, and judges the name and
// visibility the last live check stored (keepRepo); the token's user is the
// login stored under the same token's key (tokenUser).
func useCache(onlyIfSynced bool) {
	if local != nil {
		cacheOn = true
		return
	}
	checked := false
	if _, err := os.Stat(cachePath(repo)); err != nil {
		// A first read: checked before the cache file is made, as before.
		checkPrivate("read")
		checked = true
	}
	cache = openCache(repo)
	if cache == nil {
		if !checked {
			checkPrivate("read")
		}
		return
	}
	// COORD_NO_PUSH, which the MCP server's find sets, reads without sending
	// writes queued offline: they stay queued, and read as pending.
	if os.Getenv("COORD_NO_PUSH") == "" {
		cache.pushAll(false, false)
	}
	// Freshness is read once: the read syncs exactly when it checked live.
	fresh := cache.fresh()
	// A cache that has synced before syncs beside the live check. The check
	// is judged first: its warnings come before anything the read prints,
	// and its refusals stop the command before the sync's answer is used.
	never := cache.synced == ""
	var synced chan error
	if !noSync && !fresh && !checked && !never {
		synced = make(chan error, 1)
		go func() { synced <- cache.syncNow() }()
	}
	if never || !noSync && !fresh {
		if !checked {
			checkPrivate("read")
		}
		cache.keepRepo()
	} else if !checked {
		cache.storedCheck()
	}
	if noSync {
		cacheOn = !never
		return
	}
	if onlyIfSynced && never {
		return
	}
	var err error
	switch {
	case synced != nil:
		err = <-synced
	case !fresh:
		err = cache.syncNow()
	}
	switch {
	case err == nil:
		cacheOn = true
	case errors.Is(err, errOffline) && cache.synced != "":
		warn("GitHub cannot be reached; reading the cache as of " + asOf(cache.synced))
		cacheOn, offline = true, true
	case errors.Is(err, errOffline), isHTTPErr(err):
	default:
		warn("the cache cannot be read (" + err.Error() + "); reading GitHub directly")
	}
}

// keepRepo stores in meta what this run read live: the repository's
// full_name and private from checkPrivate.
func (s *store) keepRepo() {
	if seenRepo != nil {
		metaSet(s.db, "full_name", seenRepo[0])
		metaSet(s.db, "private", seenRepo[1])
	}
}

// repoFacts are the repository's name as GitHub gives it and its
// visibility: this run's live check, else what the last one stored. A local
// record is private.
func repoFacts() (full, private string) {
	switch {
	case local != nil:
		return repo, "true"
	case seenRepo != nil:
		return seenRepo[0], seenRepo[1]
	}
	return metaGet(cache.db, "full_name"), metaGet(cache.db, "private")
}

// recordJSON is the head of items --json: the record read, as repoFacts
// says, and the token's user (null when it cannot be read, and on a local
// record, whose notes have no GitHub author).
func recordJSON() obj {
	full, private := repoFacts()
	var p interface{}
	if private != "" {
		p = private == "true"
	}
	tokenUser(true)
	return obj{{"repo", repo}, {"full_name", nz(full)}, {"private", p}, {"login", nz(me)}}
}

// keepLogin stores the token's login with the key of the token it belongs to
// (tokenKey), which loginFor requires. A login read without a key is not
// stored: nothing would say which token it is the user of.
func (s *store) keepLogin() {
	if meRead && me != "" && meKey != "" && s.loginFor(meKey) != me {
		metaSet(s.db, "login", me)
		metaSet(s.db, "login_token", meKey)
	}
}

// loginFor is the login stored under key, "" when another token's (or none)
// is stored.
func (s *store) loginFor(key string) string {
	if key == "" || metaGet(s.db, "login_token") != key {
		return ""
	}
	return metaGet(s.db, "login")
}

// storedCheck is checkPrivate("read") on the stored values, for a read that
// does not reach GitHub. A cache that has not stored them (one from 0.12.0
// until its next sync) warns about nothing. The token's user comes from
// tokenUser, which takes the stored login only under the same token's key.
func (s *store) storedCheck() {
	judgeRepo("read", metaGet(s.db, "full_name"), metaGet(s.db, "private"))
}

func isHTTPErr(err error) bool {
	var h *httpErr
	return errors.As(err, &h)
}

// fresh is redefined here: a write since the last sync makes the next read sync.
func (s *store) writtenSince() bool {
	w, _ := s.getMark("written")
	sy, _ := s.getMark("synced")
	return w != "" && w > atMS(sy)
}

// cachedItem is an Issue's item row, nil when the cache has none (or it is a
// pull request).
type cItem struct {
	key, title, state string
	number            int64
	open, pr          bool
}

func (s *store) itemByNumber(n int64) *cItem {
	var it cItem
	var st sql.NullString
	var open int
	var kind string
	if s.db.QueryRow(`select id, title, state, open, kind from item where number = ?`, n).Scan(&it.key, &it.title, &st, &open, &kind) != nil {
		return nil
	}
	it.number, it.state, it.open, it.pr = n, st.String, open == 1, kind == "pr"
	return &it
}

// issueComments are an Issue's comments as GitHub lists them, from the cache:
// notes on GitHub only, in comment-id order.
func (s *store) issueComments(key string, n int64) []interface{} {
	evs, err := loadEvents(s.db, s.remote, key)
	if err != nil {
		return nil
	}
	f := fold(key, evs)
	out := []interface{}{}
	for _, nt := range f.notes {
		if nt.pending || nt.id == 0 || !nt.hasTxt {
			continue
		}
		out = append(out, nt.commentJSON(repo, n))
	}
	return out
}

// pendingOf are the queued events on an item, oldest first.
func (s *store) pendingOf(key string) [][2]string {
	rows, err := s.db.Query(`select e.id, `+queuedKind+` from event e join outbox o on o.event = e.id where e.item = ? order by e.seq`, key)
	if err != nil {
		return nil
	}
	defer rows.Close()
	var out [][2]string
	for rows.Next() {
		var a, b string
		rows.Scan(&a, &b)
		out = append(out, [2]string{a, b})
	}
	return out
}

// readComments is the comment list of a read command: the cache's, or
// GitHub's when the cache does not serve this Issue.
func readComments(issue string) ([]interface{}, string) {
	if cacheOn {
		n, _ := strconv.ParseInt(issue, 10, 64)
		if it := cache.itemByNumber(n); it != nil && !it.pr {
			return cache.issueComments(it.key, n), it.key
		}
	}
	return comments(issue), ""
}

// pendingLines are status's lines for the writes queued on an item.
func pendingLines(key string) string {
	if cache == nil || key == "" {
		return ""
	}
	var b strings.Builder
	for _, p := range cache.pendingOf(key) {
		b.WriteString("# pending (queued offline): " + p[0] + " " + p[1] + "\n")
	}
	return b.String()
}

// cachedShow prints a comment from the cache; false when the cache does not
// hold it.
func cachedShow(id string) bool {
	if cache == nil {
		return false
	}
	var evID, item string
	if isULID(id) {
		evID = id
	} else {
		n, _ := strconv.ParseInt(id, 10, 64)
		if !cacheOn {
			return false
		}
		evID = eventByRef(cache.db, cache.remote, n)
	}
	if evID == "" || cache.db.QueryRow(`select item from event where id = ?`, evID).Scan(&item) != nil {
		return false
	}
	evs, _ := loadEvents(cache.db, cache.remote, item)
	f := fold(item, evs)
	nt := f.byEvent[evID]
	if nt == nil || !nt.hasTxt {
		return false
	}
	if nt.pending {
		errf("coord: pending (queued offline): %s is not on GitHub yet\n", evID)
		fmt.Println(nt.text)
		return true
	}
	tokenUser(false)
	showMarks(nt.commentJSON(repo, f.number))
	fmt.Println(nt.text)
	return true
}

// cachedIssues is the Issues listing digest reads, from the cache.
func (s *store) cachedIssues() []interface{} {
	rows, err := s.db.Query(`select number, title, open, kind from item where number is not null order by number desc`)
	if err != nil {
		return nil
	}
	defer rows.Close()
	out := []interface{}{}
	for rows.Next() {
		var n int64
		var t, kind string
		var open int
		rows.Scan(&n, &t, &open, &kind)
		st := "closed"
		if open == 1 {
			st = "open"
		}
		m := map[string]interface{}{"number": n, "title": t, "state": st}
		if kind == "pr" {
			m["pull_request"] = map[string]interface{}{}
		}
		out = append(out, m)
	}
	return out
}

// cachedComments is every comment of every Issue, in comment-id order; with
// since, only the Issues with a comment created or updated since then.
func (s *store) cachedComments(since string) []interface{} {
	rows, err := s.db.Query(`select id, number from item where number is not null and kind != 'pr'`)
	if err != nil {
		return nil
	}
	type kn struct {
		k string
		n int64
	}
	var items []kn
	for rows.Next() {
		var x kn
		rows.Scan(&x.k, &x.n)
		items = append(items, x)
	}
	rows.Close()
	all := []interface{}{}
	for _, x := range items {
		cs := s.issueComments(x.k, x.n)
		if since != "" {
			hit := false
			for _, c := range cs {
				t, _ := jGet(c, "updated_at").(string)
				if t == "" {
					t, _ = jGet(c, "created_at").(string)
				}
				if t >= since {
					hit = true
					break
				}
			}
			if !hit {
				continue
			}
		}
		all = append(all, cs...)
	}
	sort.SliceStable(all, func(i, j int) bool {
		a, _ := num(jGet(all[i], "id"))
		b, _ := num(jGet(all[j], "id"))
		return a < b
	})
	return all
}

// cmdSync: sync [--full] [--issue N].
func cmdSync() {
	cache = openCache(repo)
	if cache == nil {
		die("no cache can be opened for " + repo)
	}
	cache.keepRepo()
	var err error
	switch {
	case issueOpt != "":
		needIssue(issueOpt)
		err = cache.syncIssue(issueOpt)
	case fullOpt:
		err = cache.syncFull()
	default:
		err = cache.syncNow()
	}
	if err != nil {
		if errors.Is(err, errOffline) {
			if cache.synced == "" {
				die("GitHub cannot be reached, and the cache has never synced")
			}
			die("GitHub cannot be reached; the cache is as of " + asOf(cache.synced))
		}
		die("sync failed: " + err.Error())
	}
	items, notes, pending := cache.counts()
	fmt.Printf("synced %s into %s: %s, %s, %s queued\n", repo, cache.label(), plural(items, "item", "items"), plural(notes, "note", "notes"), strconv.Itoa(pending))
}

// asOf prints a sync time for a reader, as minute does: local, with its
// offset and its age, in the warnings and in coord doctor alike.
func asOf(s string) string { return minute(s) }

// cmdInit: init --github OWNER/NAME creates the cache of that repository and
// syncs it.
func cmdInit() {
	if github == "" {
		die("init takes --local, a record on this computer, or --github OWNER/NAME, the cache of a record on GitHub")
	}
	repo = github
	resolveRepo()
	checkPrivate("read")
	cmdSync()
}

// itemLine is one line of turn and items: #N  <state>  <title>, - for an
// open item with no state.
func itemLine(n sql.NullInt64, key, state, title string, pending int) string {
	id := "pending:" + key
	if len(key) > 10 {
		id = "pending:" + key[:10]
	}
	if n.Valid {
		id = "#" + strconv.FormatInt(n.Int64, 10)
	}
	if state == "" {
		state = "-"
	}
	if pending == 1 {
		state += " (pending)"
	}
	return id + "  " + state + "  " + title
}

// turnItem is one open item on the human's turn: its itemLine, its key,
// and the note that set its state ("" for a label set by hand).
type turnItem struct{ line, key, ev string }

// turnItems is the items on the human's turn, decisions first, oldest first.
func turnItems() []turnItem {
	rows, err := cache.db.Query(`select number, id, coalesce(state, ''), title, pending, coalesce(state_event, '') from item
		where open = 1 and kind != 'pr' and state in ('needs-decision', 'needs-action')
		order by case state when 'needs-decision' then 0 else 1 end, updated_at, number`)
	if err != nil {
		die(err.Error())
	}
	defer rows.Close()
	var out []turnItem
	for rows.Next() {
		var num sql.NullInt64
		var key, st, t, ev string
		var p int
		rows.Scan(&num, &key, &st, &t, &p, &ev)
		out = append(out, turnItem{itemLine(num, key, st, t, p), key, ev})
	}
	return out
}

// cmdTurn lists the open items on the human's turn (🙋 needs decision, ✋ needs
// action), oldest first; with --with-notes, turnNotes.
func cmdTurn() {
	useCache(false)
	if !cacheOn {
		die("no cache of " + repo + " to read (GitHub cannot be reached, or answered with an error)")
	}
	items := turnItems()
	if len(items) == 0 {
		fmt.Println("nothing is on the human's turn")
	}
	if withNotes {
		fmt.Print(turnNotes(items))
		return
	}
	for _, it := range items {
		fmt.Println(it.line)
		if it.ev != "" {
			fmt.Println("    show note " + showID(it.ev, noteRef(it.ev)))
		}
	}
}

// turnNoteBytes and turnNoteLines bound what turn --with-notes prints: the
// notes take only what the list leaves of them. Codex keeps 10 KiB and 256
// lines of a command's output and drops the middle past either (Claude Code
// cuts at 30,000 characters), so no note is lost unseen.
const turnNoteBytes, turnNoteLines = 10000, 250

// turnNotes is turn's list with each item's state note under its show
// line, as show prints it: its source marks on that line, and its text
// (stateNoteText) indented eight spaces, deeper than any line of coord's own, so no line
// of the record can pass for one. The notes share what the list leaves of
// the bounds (fairShares), so a long note cannot crowd out another; a cut
// note ends at a line, or inside one too long for its part, and is
// followed by the command that reads it whole. An item whose label was set
// by hand has no such note: its latest comment is named instead.
func turnNotes(items []turnItem) string {
	type entry struct {
		head []string // coord's lines: the item, and its show line
		id   string
		text []string // the note's text, indented; nil when none is shown
	}
	var es []entry
	askedUser := false
	for _, it := range items {
		e := entry{head: []string{it.line}}
		var f *fItem
		if evs, err := loadEvents(cache.db, cache.remote, it.key); err == nil {
			f = fold(it.key, evs)
		}
		if it.ev == "" {
			l := "    no note that set this state is in the record"
			if f != nil && len(f.notes) > 0 {
				last := f.notes[len(f.notes)-1]
				l += "; its latest comment: show note " + showID(last.event, noteRef(last.event))
			} else {
				l += ", and it has no comment"
			}
			es = append(es, entry{head: append(e.head, l)})
			continue
		}
		e.id = showID(it.ev, noteRef(it.ev))
		l := "    show note " + e.id
		var nt *fNote
		if f != nil {
			nt = f.byEvent[it.ev]
		}
		switch {
		case nt == nil || !nt.hasTxt:
			l += " (not in the cache: coord show " + e.id + " reads it)"
		case nt.pending:
			l += " (queued offline: not on GitHub yet)"
		default:
			// The token's user, once, as show asks it: a missing one warns.
			if !askedUser {
				tokenUser(false)
				askedUser = true
			}
			if c, ok := parse(nt.commentJSON(repo, f.number)); ok {
				if m := marks(c, me); len(m) > 0 {
					l += " [source marks, check on GitHub: " + strings.Join(m, ",") + "]"
				}
			}
		}
		e.head = append(e.head, l)
		if nt != nil && nt.hasTxt {
			L := stateNoteText(safeLines(nt.text))
			if len(L) == 0 {
				e.head = append(e.head, "    (no text past its header: coord show "+e.id+" reads it)")
				es = append(es, e)
				continue
			}
			e.text = []string{}
			for _, t := range L {
				if t != "" {
					t = "        " + t
				}
				e.text = append(e.text, t)
			}
		}
		es = append(es, e)
	}
	// What the list itself takes, and the cut line each note may need.
	cutLine := func(id string) string { return "    … cut: coord show " + id + " reads it whole" }
	left, leftLines := turnNoteBytes, turnNoteLines
	var needBytes, needLines []int
	for _, e := range es {
		for _, h := range e.head {
			left -= len(h) + 1
			leftLines--
		}
		if e.text != nil {
			left -= len(cutLine(e.id)) + 1
			leftLines--
			n := 0
			for _, t := range e.text {
				n += len(t) + 1
			}
			needBytes, needLines = append(needBytes, n), append(needLines, len(e.text))
		}
	}
	var b strings.Builder
	// When the list leaves no line, or no character past the indent, for
	// each note, it is printed alone.
	if n := len(needBytes); n > 0 && (leftLines < n || left < n*10) {
		for _, e := range es {
			for _, h := range e.head {
				b.WriteString(h + "\n")
			}
		}
		b.WriteString("    (no room for the notes within " + strconv.Itoa(turnNoteBytes) + " bytes and " +
			strconv.Itoa(turnNoteLines) + " lines: coord show <id> reads each)\n")
		return b.String()
	}
	shareBytes, shareLines := fairShares(needBytes, left), fairShares(needLines, leftLines)
	i := 0
	for _, e := range es {
		for _, h := range e.head {
			b.WriteString(h + "\n")
		}
		if e.text == nil {
			continue
		}
		share, lines := shareBytes[i], shareLines[i]
		i++
		used, n := 0, 0
		cut := false
		for _, t := range e.text {
			if n == lines {
				cut = true
				break
			}
			if used+len(t)+1 > share {
				// A line too long for what is left is cut at a character.
				if room := share - used - 1; room > 8 {
					k := room
					for k > 0 && !utf8.RuneStart(t[k]) {
						k--
					}
					b.WriteString(t[:k] + "\n")
				}
				cut = true
				break
			}
			b.WriteString(t + "\n")
			used, n = used+len(t)+1, n+1
		}
		if cut {
			b.WriteString(cutLine(e.id) + "\n")
		}
	}
	return b.String()
}

// stateNoteText is what turn --with-notes shows of a state note's lines:
// all but a one-line marker that opens them and the State: header line,
// which the item's line already shows, with the blank lines that leave.
// The other header lines stay (who wrote it, who decided, what comes
// next), and a marker or comment that is not closed on its line shows as
// text, so nothing the note holds is hidden.
func stateNoteText(L []string) []string {
	if len(L) > 0 && strings.HasPrefix(trimWS(L[0]), "<!--") && strings.HasSuffix(trimWS(L[0]), "-->") {
		L = L[1:]
	}
	trim := func(L []string) []string {
		for len(L) > 0 && trimWS(L[0]) == "" {
			L = L[1:]
		}
		for len(L) > 0 && trimWS(L[len(L)-1]) == "" {
			L = L[:len(L)-1]
		}
		return L
	}
	L = trim(L)
	var out []string
	i := 0
	for ; i < len(L); i++ {
		m := hdrLineRx.FindStringSubmatch(L[i])
		if m == nil || !previewHeaders[strings.ToLower(m[1])] {
			break
		}
		if strings.ToLower(m[1]) != "state" {
			out = append(out, L[i])
		}
	}
	if len(out) == 0 {
		return trim(L[i:])
	}
	return trim(append(out, L[i:]...))
}

// safeLines is a note's text as lines turn --with-notes prints: split at
// every line break a terminal or a reader may take as one (LF, VT, FF,
// NEL, LS, PS; CR dropped), and any other control character but a tab
// shown as U+FFFD, so that no piece of the text can start a line of its
// own or move the cursor back over the indent.
func safeLines(text string) []string {
	var b strings.Builder
	for _, r := range stripTrailing(text) {
		switch {
		case r == '\r':
		case r == '\n', r == '\v', r == '\f', r == '\u0085', r == '\u2028', r == '\u2029':
			b.WriteByte('\n')
		case r < 0x20 && r != '\t':
			b.WriteRune('\uFFFD')
		default:
			b.WriteRune(r)
		}
	}
	return linesOf(stripTrailing(b.String()))
}

// fairShares divides total among needs: each takes what it needs, at most
// an equal part of what the smaller needs left, so what a short one does
// not use goes to the longer ones.
func fairShares(need []int, total int) []int {
	order := make([]int, len(need))
	for i := range order {
		order[i] = i
	}
	sort.SliceStable(order, func(a, b int) bool { return need[order[a]] < need[order[b]] })
	out := make([]int, len(need))
	left := max(total, 0)
	for k, i := range order {
		out[i] = min(need[i], left/(len(order)-k))
		left -= out[i]
	}
	return out
}

func printItems(rows *sql.Rows, none string) {
	defer rows.Close()
	n := 0
	for rows.Next() {
		var num sql.NullInt64
		var key, st, t string
		var p int
		rows.Scan(&num, &key, &st, &t, &p)
		fmt.Println(itemLine(num, key, st, t, p))
		n++
	}
	if n == 0 {
		fmt.Println(none)
	}
}

// cmdItems lists items: items [--state open|closed|all] [--kind K]
// [--turn human|agent|waiting] [--label L] [--parent N] [--limit N].
func cmdItems() {
	useCache(false)
	if !cacheOn {
		die("no cache of " + repo + " to read (GitHub cannot be reached, or answered with an error)")
	}
	// A closed item reads closed, as find prints it, not - (open on an
	// agent's turn).
	q := `select number, id, case when open = 0 then 'closed' else coalesce(state, '') end, title, pending from item where kind != 'pr'`
	var a []interface{}
	switch stateOpt {
	case "", "open":
		q += ` and open = 1`
	case "closed":
		q += ` and open = 0`
	case "all":
	default:
		die("--state is open, closed or all, got '" + stateOpt + "'")
	}
	switch kindOpt {
	case "":
	case "mission", "task", "other":
		q += ` and kind = ?`
		a = append(a, kindOpt)
	default:
		die("--kind is mission, task or other, got '" + kindOpt + "'")
	}
	switch turnOpt {
	case "":
	case "human":
		q += ` and state in ('needs-decision', 'needs-action')`
	case "waiting":
		q += ` and state = 'waiting'`
	case "agent":
		q += ` and state is null and open = 1`
	default:
		die("--turn is human, agent or waiting, got '" + turnOpt + "'")
	}
	for _, l := range strings.Split(labelsOpt, "\n") {
		if l == "" {
			continue
		}
		q += ` and exists(select 1 from json_each(item.labels) j where j.value = ? or lower(trim(j.value, ' ')) like '%' || lower(?))`
		a = append(a, l, l)
	}
	if parent != "" {
		needIssue(parent)
		q += ` and parent = (select id from item p where p.number = ?)`
		a = append(a, parent)
	}
	q += ` order by updated_at desc, number desc`
	if limit != "" {
		if !limitRx.MatchString(limit) {
			die("--limit expects a positive number, got '" + limit + "'")
		}
		q += ` limit ` + limit
	}
	rows, err := cache.db.Query(q, a...)
	if err != nil {
		die(err.Error())
	}
	if !jsonOut {
		printItems(rows, "no items")
		return
	}
	// As GitHub lists them: an item queued offline has no number yet.
	var keys []string
	for rows.Next() {
		var n sql.NullInt64
		var k, st, t string
		var p int
		rows.Scan(&n, &k, &st, &t, &p)
		if n.Valid {
			keys = append(keys, k)
		}
	}
	rows.Close()
	fmt.Print(itemsJSON(keys))
}

// itemsJSON is what items --json prints for the items keys names.
func itemsJSON(keys []string) string {
	items := cache.issuesJSON(keys)
	return pretty(append(recordJSON(), kv{"items", items}))
}

func cmdVersion() {
	fmt.Printf("coord %s (schema %d, derived %d)\n", version, schemaVersion, derivedVersion)
}

// The options of the cache's commands.
var (
	stateOpt string
	kindOpt  string
	turnOpt  string
)
