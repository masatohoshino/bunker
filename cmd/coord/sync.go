package main

import (
	"bytes"
	"database/sql"
	"errors"
	"os"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Sync with GitHub (store spec §7): four streams over REST, each first page
// sent with If-None-Match, every page applied in its own transaction, the
// mark set at the end of a stream and the ETag stored after its last page.

// resp is one gh api -i answer.
type resp struct {
	status int // 0 when no HTTP answer came (offline)
	etag   string
	next   string // the Link rel="next" path
	body   []byte
	errTxt string
}

var (
	statusLineRx = regexp.MustCompile(`^HTTP/[0-9.]+ ([0-9]{3})`)
	linkNextRx   = regexp.MustCompile(`<([^>]+)>;\s*rel="next"`)
	ghStatusRx   = regexp.MustCompile(`HTTP ([0-9]{3})`)
)

// ghI runs gh api -i for a GET, with If-None-Match when etag is set.
func ghI(path, etag string) resp {
	a := []string{"api", "-i"}
	if etag != "" {
		a = append(a, "-H", "If-None-Match: "+etag)
	}
	a = append(a, path)
	var e bytes.Buffer
	out, ok := ghCall(nil, &e, a...)
	r := resp{errTxt: e.String()}
	head, body := out, []byte(nil)
	if i := bytes.Index(out, []byte("\r\n\r\n")); i >= 0 {
		head, body = out[:i], out[i+4:]
	} else if i := bytes.Index(out, []byte("\n\n")); i >= 0 {
		head, body = out[:i], out[i+2:]
	}
	lines := strings.Split(strings.ReplaceAll(string(head), "\r", ""), "\n")
	if m := statusLineRx.FindStringSubmatch(lines[0]); m != nil {
		r.status, _ = strconv.Atoi(m[1])
		for _, l := range lines[1:] {
			k, v, found := strings.Cut(l, ":")
			if !found {
				continue
			}
			v = strings.TrimSpace(v)
			switch strings.ToLower(k) {
			case "etag":
				r.etag = v
			case "link":
				if m := linkNextRx.FindStringSubmatch(v); m != nil {
					r.next = strings.TrimPrefix(m[1], "https://api.github.com/")
				}
			}
		}
		r.body = body
	} else if ok {
		r.status, r.body = 200, out
	} else if m := ghStatusRx.FindStringSubmatch(r.errTxt); m != nil {
		r.status, _ = strconv.Atoi(m[1])
	}
	if !ok && r.status >= 200 && r.status < 300 {
		r.status = 0
	}
	return r
}

// offlineText says whether gh's error text is a transport failure or a rate
// limit, the failures a write is queued for.
func offlineText(s string) bool {
	l := strings.ToLower(s)
	if strings.Contains(l, "rate limit") || strings.Contains(l, "http 429") {
		return true
	}
	if ghStatusRx.MatchString(s) {
		return false
	}
	for _, p := range []string{"dial tcp", "no such host", "connection refused", "connection reset", "i/o timeout",
		"timeout", "tls handshake", "network is unreachable", "error connecting to", "eof", "could not resolve"} {
		if strings.Contains(l, p) {
			return true
		}
	}
	return false
}

var errOffline = errors.New("GitHub cannot be reached")

// httpErr is a stream read GitHub answered with an error.
type httpErr struct {
	path   string
	status int
}

func (e *httpErr) Error() string {
	return "GitHub answered HTTP " + strconv.Itoa(e.status) + " to " + e.path
}

func streamErr(path string, r resp) error {
	if r.status == 0 || offlineText(r.errTxt) {
		return errOffline
	}
	return &httpErr{path, r.status}
}

// decodePage reads a page's JSON array, or stops as jq would on bad JSON.
func decodePage(path string, b []byte) []interface{} {
	v, ok := decode(b)
	if !ok {
		jqFail(path)
	}
	switch a := v.(type) {
	case []interface{}:
		return a
	case nil:
		return nil
	}
	jqFail(path)
	return nil
}

func syncReuse() time.Duration {
	if s := os.Getenv("BUNKER_SYNC_REUSE"); s != "" {
		if n, err := strconv.Atoi(s); err == nil && n >= 0 {
			return time.Duration(n) * time.Second
		}
	}
	return 10 * time.Second
}

// fresh says whether a sync within the reuse window can stand for one now.
func (s *store) fresh() bool {
	if s.writtenSince() {
		return false
	}
	var m string
	s.db.QueryRow(`select coalesce(mark, '') from sync_mark where remote = ? and stream = 'synced'`, s.remote).Scan(&m)
	t, err := time.Parse(time.RFC3339Nano, m)
	return err == nil && time.Since(t) < syncReuse() && time.Since(t) >= 0
}

// answered: GitHub answers, so no queued write waits for its backoff.
func (s *store) answered() {
	s.db.Exec(`update outbox set next_at = null`)
}

// sync runs the four streams. It returns errOffline when GitHub cannot be
// reached, an *httpErr when it answers a stream with an error, nil when done.
func (s *store) sync() error {
	if s.fresh() {
		return nil
	}
	return s.syncNow()
}

func (s *store) syncNow() error {
	start := time.Now()
	type first struct {
		r    resp
		path string
	}
	im, _ := s.getMark("issues")
	cm, _ := s.getMark("comments")
	_, ie := s.getMark("issues")
	_, ce := s.getMark("comments")
	_, te := s.getMark("page")
	ip := "repos/" + repo + "/issues?state=all&per_page=100"
	if im != "" {
		ip = "repos/" + repo + "/issues?state=all&since=" + sinceBefore(im) + "&sort=updated&direction=asc&per_page=100"
	}
	cp := "repos/" + repo + "/issues/comments?per_page=100"
	if cm != "" {
		cp = "repos/" + repo + "/issues/comments?since=" + cm + "&sort=updated&direction=asc&per_page=100"
	}
	tp := "repos/" + repo + "/git/trees/HEAD?recursive=1"
	firsts := make([]first, 3)
	// The sub-issue lists of the Missions the cache knows to be open are
	// asked for with the three streams: each GET is a gh process, so the
	// sync takes about as long as its slowest wave of them.
	sem := make(chan struct{}, syncWidth)
	known := s.openMissions()
	pre := s.askLinks(known, sem)
	var wg sync.WaitGroup
	for i, pe := range [][2]string{{ip, ie}, {cp, ce}, {tp, te}} {
		wg.Add(1)
		go func(i int, p, e string) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()
			firsts[i] = first{ghI(p, e), p}
		}(i, pe[0], pe[1])
	}
	wg.Wait()
	for i, f := range firsts {
		if f.r.status == 200 || f.r.status == 304 {
			s.answered()
			continue
		}
		if i == 2 && (f.r.status == 404 || f.r.status == 409) {
			continue // no commit yet: no page
		}
		return streamErr(f.path, f.r)
	}
	if err := s.stream("issues", firsts[0].r, firsts[0].path, im, s.applyIssues); err != nil {
		return err
	}
	if err := s.stream("comments", firsts[1].r, firsts[1].path, cm, s.applyComments); err != nil {
		return err
	}
	if err := s.links(known, pre); err != nil {
		return err
	}
	if err := s.contextStream(firsts[2].r, firsts[2].path); err != nil {
		return err
	}
	now := time.Now().UTC().Format(time.RFC3339Nano)
	if err := setMark(s.db, s.remote, "synced", now, strconv.FormatInt(time.Since(start).Milliseconds(), 10)); err != nil {
		return err
	}
	s.synced = now
	return nil
}

// stream applies a paged stream from its first answer, following Link next.
func (s *store) stream(name string, r resp, path, mark string, apply func([]interface{}) (string, error)) error {
	if r.status == 304 {
		return nil
	}
	max := mark
	etag := r.etag
	for {
		page := decodePage(path, r.body)
		m, err := apply(page)
		if err != nil {
			return err
		}
		if m > max {
			max = m
		}
		if r.next == "" {
			break
		}
		path = r.next
		if r = ghI(path, ""); r.status != 200 {
			return streamErr(path, r)
		}
	}
	// The ETag is the first page's; it stands only while the next request is
	// the same one, so it is kept only when the mark did not move.
	if max != mark {
		etag = ""
	}
	return setMark(s.db, s.remote, name, max, etag)
}

// markOf is a row's position in a stream.
func markOf(v interface{}) string {
	if s, ok := jGet(v, "updated_at").(string); ok && s != "" {
		return s
	}
	s, _ := jGet(v, "created_at").(string)
	return s
}

func (s *store) applyIssues(page []interface{}) (string, error) {
	max := ""
	err := s.tx(func(tx *sql.Tx) error {
		im := newImporter(s, tx)
		for _, v := range page {
			m, _ := v.(map[string]interface{})
			if m == nil {
				jqFail("an Issue in " + repo)
			}
			if _, err := im.issue(m); err != nil {
				return err
			}
			if x := markOf(m); x > max {
				max = x
			}
		}
		return im.finish()
	})
	return max, err
}

func (s *store) applyComments(page []interface{}) (string, error) {
	// A comment on an Issue the cache has not seen (opened after the issues
	// page was read) reads that Issue first.
	var extra []map[string]interface{}
	seen := map[int64]bool{}
	for _, v := range page {
		n := commentIssue(v)
		if n == 0 || seen[n] {
			continue
		}
		seen[n] = true
		if itemKeyOfNumber(s.db, n) == "" {
			out, ok := ghQuiet("repos/" + repo + "/issues/" + strconv.FormatInt(n, 10))
			if v, good := decode(out); ok && good {
				if m, isObj := v.(map[string]interface{}); isObj {
					extra = append(extra, m)
				}
			}
		}
	}
	max := ""
	err := s.tx(func(tx *sql.Tx) error {
		im := newImporter(s, tx)
		for _, m := range extra {
			if _, err := im.issue(m); err != nil {
				return err
			}
		}
		for _, v := range page {
			m, _ := v.(map[string]interface{})
			if m == nil {
				jqFail("a comment in " + repo)
			}
			if err := im.comment(m); err != nil {
				return err
			}
			if x := markOf(m); x > max {
				max = x
			}
		}
		return im.finish()
	})
	return max, err
}

func commentIssue(v interface{}) int64 {
	u, _ := jGet(v, "issue_url").(string)
	if m := issueURLRx.FindStringSubmatch(u); m != nil {
		n, _ := strconv.ParseInt(m[1], 10, 64)
		return n
	}
	return 0
}

// issuesOverlap is how far before its mark the Issues stream asks again.
// GitHub does not always move an Issue's updated_at for a label added just
// after another change to it (coord state's note, then its label, 2 to 3 s
// apart), so a sync that read the Issue between the two and moved its mark
// past it on another Issue would never list it again. Asking from the mark
// less this margin lists it at the next sync, as long as the label came
// within the margin; the request stays the same while the mark does not
// move, so its ETag still answers 304.
const issuesOverlap = 10 * time.Minute

func sinceBefore(mark string) string {
	t, err := time.Parse(time.RFC3339Nano, mark)
	if err != nil {
		return mark
	}
	return t.Add(-issuesOverlap).UTC().Format("2006-01-02T15:04:05Z")
}

// syncWidth is how many GETs a sync has in flight at once: one wave for
// the three streams and the sub-issue lists of a record with a few dozen
// open Missions, well under GitHub's limit of 100 concurrent requests.
const syncWidth = 32

func (s *store) openMissions() []int64 {
	rows, err := s.db.Query(`select number from item where kind = 'mission' and open = 1 and number is not null order by number`)
	if err != nil {
		return nil
	}
	defer rows.Close()
	var ms []int64
	for rows.Next() {
		var n int64
		rows.Scan(&n)
		ms = append(ms, n)
	}
	return ms
}

// linkGot is one Mission's sub-issue list as read.
type linkGot struct {
	m     int64
	r     resp
	path  string
	kids  []interface{}
	pages bool
}

// linkAsk is the first pages of some Missions' sub-issue lists, asked for
// in the background: wg is done when every one has its answer in res.
type linkAsk struct {
	wg  sync.WaitGroup
	res []linkGot
}

// askLinks starts the first page of each Mission's sub-issue list, at most
// cap(sem) GETs at once with whatever else holds sem.
func (s *store) askLinks(ms []int64, sem chan struct{}) *linkAsk {
	a := &linkAsk{res: make([]linkGot, len(ms))}
	for i, m := range ms {
		a.wg.Add(1)
		go func(i int, m int64) {
			defer a.wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()
			ns := strconv.FormatInt(m, 10)
			_, e := s.getMark("links:" + ns)
			p := "repos/" + repo + "/issues/" + ns + "/sub_issues?per_page=100"
			a.res[i] = linkGot{m: m, r: ghI(p, e), path: p}
		}(i, m)
	}
	return a
}

// links reads the sub-issue list of every open Mission, each conditional:
// neither side's updated_at moves when a link changes. The lists of the
// Missions known before the issues stream were asked for with it (pre); a
// Mission that stream opened is asked for now.
func (s *store) links(known []int64, pre *linkAsk) error {
	pre.wg.Wait()
	was := map[int64]linkGot{}
	for i, m := range known {
		was[m] = pre.res[i]
	}
	var res []linkGot
	var miss []int64
	for _, m := range s.openMissions() {
		if g, ok := was[m]; ok {
			res = append(res, g)
		} else {
			miss = append(miss, m)
		}
	}
	more := s.askLinks(miss, make(chan struct{}, syncWidth))
	more.wg.Wait()
	res = append(res, more.res...)
	sort.Slice(res, func(i, j int) bool { return res[i].m < res[j].m })
	for i := range res {
		g := &res[i]
		switch {
		case g.r.status == 304:
			s.answered()
			continue
		case g.r.status == 200:
			s.answered()
		case g.r.status == 404:
			continue
		default:
			return streamErr(g.path, g.r)
		}
		g.kids = decodePage(g.path, g.r.body)
		for r := g.r; r.next != ""; {
			p := r.next
			if r = ghI(p, ""); r.status != 200 {
				return streamErr(p, r)
			}
			g.kids = append(g.kids, decodePage(p, r.body)...)
			g.pages = true
		}
	}
	return s.tx(func(tx *sql.Tx) error {
		im := newImporter(s, tx)
		for _, g := range res {
			if g.r.status != 200 {
				continue
			}
			if err := im.children(g.m, g.kids); err != nil {
				return err
			}
			etag := g.r.etag
			if g.pages {
				etag = ""
			}
			if err := setMark(tx, s.remote, "links:"+strconv.FormatInt(g.m, 10), "", etag); err != nil {
				return err
			}
		}
		return im.finish()
	})
}

// contextStream reads the page and its entries when the tree changed: each
// such file whose blob the cache does not hold, by its sha, so a sync never
// reads the rest of the repository (media/ among it). Its mark is "page": a
// cache whose tree mark was taken while it read another layout reads the
// tree again.
func (s *store) contextStream(r resp, path string) error {
	if r.status != 200 {
		return nil
	}
	v, ok := decode(r.body)
	if !ok {
		jqFail(path)
	}
	want := map[string]string{}
	tree, _ := jGet(v, "tree").([]interface{})
	for _, t := range tree {
		p, _ := jGet(t, "path").(string)
		if recordFile(p) && jGet(t, "type") == "blob" {
			want[p], _ = jGet(t, "sha").(string)
		}
	}
	same, err := s.contextSame(want)
	if err != nil {
		return err
	}
	texts := map[string]string{}
	if !same {
		if texts, err = s.contextBlobs(want); err != nil {
			return err
		}
	}
	return s.tx(func(tx *sql.Tx) error {
		if !same {
			if err := putContext(tx, want, texts); err != nil {
				return err
			}
		}
		return setMark(tx, s.remote, "page", "", r.etag)
	})
}

// contextBlobs gives the text of each of want's paths: from the cache when
// it holds that blob sha, else one GET of the blob, in waves of syncWidth.
func (s *store) contextBlobs(want map[string]string) (map[string]string, error) {
	bySha := map[string]string{}
	rows, err := s.db.Query(`select sha, text from context_entry`)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		var sh, t string
		rows.Scan(&sh, &t)
		bySha[sh] = t
	}
	rows.Close()
	var need []string
	for _, sh := range want {
		if _, ok := bySha[sh]; !ok {
			bySha[sh] = ""
			need = append(need, sh)
		}
	}
	var mu sync.Mutex
	var wg sync.WaitGroup
	failed := false
	sem := make(chan struct{}, syncWidth)
	for _, sh := range need {
		wg.Add(1)
		go func(sh string) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()
			out, ok := ghQuiet("-H", "Accept: application/vnd.github.raw+json", "repos/"+repo+"/git/blobs/"+sh)
			if len(out) > 4<<20 {
				out = out[:4<<20]
			}
			mu.Lock()
			defer mu.Unlock()
			bySha[sh], failed = validUTF8(out), failed || !ok
		}(sh)
	}
	wg.Wait()
	if failed {
		return nil, errOffline
	}
	texts := map[string]string{}
	for p, sh := range want {
		texts[p] = bySha[sh]
	}
	return texts, nil
}

// contextSame says whether context_entry holds exactly want's paths, each
// at its blob sha.
func (s *store) contextSame(want map[string]string) (bool, error) {
	have := map[string]string{}
	rows, err := s.db.Query(`select path, sha from context_entry`)
	if err != nil {
		return false, err
	}
	for rows.Next() {
		var p, sh string
		rows.Scan(&p, &sh)
		have[p] = sh
	}
	rows.Close()
	same := len(want) == len(have)
	for p, sh := range want {
		if have[p] != sh {
			same = false
		}
	}
	return same, nil
}

// putContext replaces context_entry with want's entries and their texts.
func putContext(tx *sql.Tx, want, texts map[string]string) error {
	if _, err := tx.Exec(`delete from context_entry`); err != nil {
		return err
	}
	for p, sh := range want {
		t := texts[p]
		title, typ, status, search := contextFields(t)
		if _, err := tx.Exec(`insert into context_entry(path, sha, title, type, status, text, search) values(?, ?, ?, ?, ?, ?, ?)`,
			p, sh, title, typ, status, t, search); err != nil {
			return err
		}
	}
	return nil
}

// importer turns GitHub's answers into events (§5.3): an event only where
// GitHub differs from what the cache folded, so a page read twice writes
// nothing.
type importer struct {
	s       *store
	tx      querier
	folds   map[string]*fItem
	touched map[string]bool
	order   []string
	numbers map[int64]string // the key of each Issue read in this batch, which finish writes to item
}

func newImporter(s *store, tx querier) *importer {
	return &importer{s: s, tx: tx, folds: map[string]*fItem{}, touched: map[string]bool{}, numbers: map[int64]string{}}
}

func (im *importer) foldOf(key string) (*fItem, error) {
	if f := im.folds[key]; f != nil {
		return f, nil
	}
	evs, err := loadEvents(im.tx, im.s.remote, key)
	if err != nil {
		return nil, err
	}
	f := fold(key, evs)
	im.folds[key] = f
	return f, nil
}

func (im *importer) emit(f *fItem, e *ev) error {
	e.item, e.origin = f.key, "github"
	if e.actor == "" {
		e.actor = "github"
	}
	if err := insertEvent(im.tx, e); err != nil {
		return err
	}
	f.apply(e)
	if !im.touched[f.key] {
		im.touched[f.key] = true
		im.order = append(im.order, f.key)
	}
	return nil
}

func (im *importer) touch(key string) {
	if !im.touched[key] {
		im.touched[key] = true
		im.order = append(im.order, key)
	}
}

func (im *importer) finish() error {
	fc := newFoldCache(im.tx, im.s.remote)
	for _, k := range im.order {
		if err := fc.write(k); err != nil {
			return err
		}
	}
	return fixKeys(im.tx)
}

// issueKey is the item key of an Issue: this cache's own item when it
// opened it, else gh:issue:<node_id>.
func (im *importer) issueKey(m map[string]interface{}) string {
	node := dStr(m, "node_id")
	n := dNum(m, "number")
	if node != "" {
		var k string
		if im.tx.QueryRow(`select item from item_ref where remote = ? and node_id = ?`, im.s.remote, node).Scan(&k) == nil {
			return k
		}
		// A write queued offline on an Issue the cache had not seen keyed
		// it by number; the Issue keeps that key from now on.
		if k := "gh:number:" + strconv.FormatInt(n, 10); itemKeyOfNumber(im.tx, n) == k {
			im.tx.Exec(`insert or replace into item_ref(item, remote, number, node_id) values(?, ?, ?, ?)`, k, im.s.remote, n, node)
			return k
		}
		return "gh:issue:" + node
	}
	if k := itemKeyOfNumber(im.tx, n); k != "" {
		return k
	}
	return "gh:number:" + strconv.FormatInt(n, 10)
}

func labelList(m map[string]interface{}) []string {
	out := []string{}
	ls, _ := m["labels"].([]interface{})
	for _, l := range ls {
		out = append(out, labelName(l))
	}
	return out
}

func parentOf(m map[string]interface{}) (int64, bool) {
	v, has := m["parent_issue_url"]
	if !has {
		return 0, false
	}
	u, _ := v.(string)
	if mm := issueURLRx.FindStringSubmatch(u); mm != nil {
		n, _ := strconv.ParseInt(mm[1], 10, 64)
		return n, true
	}
	return 0, true
}

func (im *importer) issue(m map[string]interface{}) (string, error) {
	key := im.issueKey(m)
	f, err := im.foldOf(key)
	if err != nil {
		return "", err
	}
	n := dNum(m, "number")
	if n > 0 {
		im.numbers[n] = key
	}
	upd := dStr(m, "updated_at")
	at := atMS(upd)
	node := dStr(m, "node_id")
	if node == "" {
		node = "n" + strconv.FormatInt(n, 10)
	}
	login, _ := jGet(m, "user", "login").(string)
	kind := "issue"
	if _, pr := m["pull_request"]; pr {
		kind = "pr"
	}
	labels := labelList(m)
	parent, hasParent := parentOf(m)
	state := dStr(m, "state")
	if !f.seen {
		// A pull request keeps only its number and whether it is open.
		d := map[string]interface{}{"number": n, "node_id": dStr(m, "node_id"), "kind": kind, "state": state}
		d["state_reason"], d["closed_at"] = m["state_reason"], m["closed_at"]
		if kind != "pr" {
			d["title"], d["body"] = dStr(m, "title"), dStr(m, "body")
			d["labels"] = labels
			d["created_at"], d["updated_at"] = m["created_at"], m["updated_at"]
			if hasParent && parent > 0 {
				d["parent"] = parent
			}
		}
		oat := atMS(dStr(m, "created_at"))
		if oat == "" {
			oat = at
		}
		actor := ""
		if login != "" {
			actor = "github:" + login
		}
		return key, im.emit(f, &ev{id: "gh:issue:" + node + ":open", kind: "item.open", at: oat, actor: actor, data: d})
	}
	base := "gh:issue:" + node + "@" + upd + ":"
	edit := func(field, kind string, d map[string]interface{}) error {
		if upd != "" {
			d["updated_at"] = upd
		}
		return im.emit(f, &ev{id: base + field, kind: kind, at: at, data: d})
	}
	openClose := func() error {
		switch {
		case state == "closed" && f.open:
			return edit("state", "item.close", map[string]interface{}{"reason": m["state_reason"], "closed_at": m["closed_at"]})
		case state == "open" && !f.open:
			return edit("state", "item.reopen", map[string]interface{}{})
		}
		return nil
	}
	if kind == "pr" {
		return key, openClose()
	}
	if n > 0 && n != f.number {
		if err := edit("number", "item.edit", map[string]interface{}{"number": n}); err != nil {
			return "", err
		}
	}
	if t, ok := m["title"].(string); ok && t != f.title {
		if err := edit("title", "item.edit", map[string]interface{}{"title": t}); err != nil {
			return "", err
		}
	}
	if _, ok := m["labels"]; ok {
		var add, rem []string
		for _, l := range labels {
			if !contains(f.labels, l) {
				add = append(add, l)
			}
		}
		for _, l := range f.labels {
			if !contains(labels, l) {
				rem = append(rem, l)
			}
		}
		if len(add)+len(rem) > 0 {
			d := map[string]interface{}{}
			if add != nil {
				d["labels_add"] = add
			}
			if rem != nil {
				d["labels_remove"] = rem
			}
			if err := edit("labels", "item.edit", d); err != nil {
				return "", err
			}
		}
	}
	if hasParent && parent != f.parent {
		var p interface{}
		if parent > 0 {
			p = parent
		}
		if err := edit("parent", "item.edit", map[string]interface{}{"parent": p}); err != nil {
			return "", err
		}
	}
	if _, ok := m["body"]; ok {
		if b := dStr(m, "body"); b != f.body {
			if err := edit("body", "body.revise", map[string]interface{}{"body": b, "base": f.bodyE}); err != nil {
				return "", err
			}
		}
	}
	if err := openClose(); err != nil {
		return "", err
	}
	if upd != "" && upd != f.ghUpdated {
		f.ghUpdated = upd
	}
	return key, nil
}

func contains(a []string, s string) bool {
	for _, x := range a {
		if x == s {
			return true
		}
	}
	return false
}

// appOf is a comment's App as coord's parser names it.
func appOf(m map[string]interface{}) interface{} {
	a := m["performed_via_github_app"]
	if !truthy(a) {
		return nil
	}
	switch {
	case truthy(jGet(a, "slug")):
		return jRaw(jGet(a, "slug"))
	case truthy(jGet(a, "name")):
		return jRaw(jGet(a, "name"))
	}
	return "app"
}

func (im *importer) comment(m map[string]interface{}) error {
	n := commentIssue(m)
	id := dNum(m, "id")
	if n == 0 || id == 0 {
		return nil
	}
	key := im.numbers[n]
	if key == "" {
		key = itemKeyOfNumber(im.tx, n)
	}
	if key == "" {
		return nil
	}
	f, err := im.foldOf(key)
	if err != nil {
		return err
	}
	if f.kind == "pr" {
		return nil
	}
	text := dStr(m, "body")
	login := jGet(m, "user", "login")
	if _, ok := login.(string); !ok {
		login = nil
	}
	app := appOf(m)
	upd, hasUpd := m["updated_at"]
	evID := eventByRef(im.tx, im.s.remote, id)
	ids := strconv.FormatInt(id, 10)
	if evID == "" {
		d := map[string]interface{}{"text": text, "id": id, "login": login, "app": app, "created_at": m["created_at"]}
		if hasUpd {
			d["updated_at"] = upd
		}
		if h := heading(text); h != nil {
			d["key"] = *h
		}
		actor := ""
		if a := hfield(headerLines(text), "Actor"); a != nil && *a != "" {
			actor = *a
		} else if app != nil {
			actor = "app:" + app.(string)
		} else if l, ok := login.(string); ok {
			actor = "github:" + l
		}
		return im.emit(f, &ev{id: "gh:comment:" + ids, kind: "note.add", at: atMS(dStr(m, "created_at")), actor: actor, data: d})
	}
	nt := f.byEvent[evID]
	if nt == nil {
		return nil
	}
	if nt.id == 0 {
		nt.id = id
	}
	same := nt.hasTxt && nt.text == text && compact(nt.login) == compact(login) && compact(nt.app) == compact(app) &&
		(!hasUpd || compact(nt.updated) == compact(upd))
	if same {
		return nil
	}
	d := map[string]interface{}{"note": evID, "text": text, "login": login, "app": app}
	if hasUpd {
		d["updated_at"] = upd
	}
	us, _ := upd.(string)
	at := atMS(us)
	return im.emit(f, &ev{id: "gh:comment:" + ids + "@" + us, kind: "note.edit", at: at, data: d})
}

// children sets the parent of each Issue a Mission lists, and clears it on
// the ones it no longer lists.
func (im *importer) children(m int64, kids []interface{}) error {
	listed := map[int64]bool{}
	for _, k := range kids {
		n := dNum(asMap(k), "number")
		if n == 0 {
			continue
		}
		listed[n] = true
		key := itemKeyOfNumber(im.tx, n)
		if key == "" {
			continue
		}
		f, err := im.foldOf(key)
		if err != nil {
			return err
		}
		if f.parent != m {
			if err := im.emit(f, &ev{id: "gh:link:" + strconv.FormatInt(m, 10) + ">" + strconv.FormatInt(n, 10) + "@" + nowMS(),
				kind: "item.edit", data: map[string]interface{}{"parent": m}}); err != nil {
				return err
			}
		}
	}
	rows, err := im.tx.Query(`select id, number from item where parent = (select id from item where number = ?) and number is not null`, m)
	if err != nil {
		return err
	}
	type kn struct {
		k string
		n int64
	}
	var gone []kn
	for rows.Next() {
		var x kn
		rows.Scan(&x.k, &x.n)
		if !listed[x.n] {
			gone = append(gone, x)
		}
	}
	rows.Close()
	for _, x := range gone {
		f, err := im.foldOf(x.k)
		if err != nil {
			return err
		}
		if f.parent == m {
			if err := im.emit(f, &ev{id: "gh:link:" + strconv.FormatInt(m, 10) + "-" + strconv.FormatInt(x.n, 10) + "@" + nowMS(),
				kind: "item.edit", data: map[string]interface{}{"parent": nil}}); err != nil {
				return err
			}
		}
	}
	return nil
}

func asMap(v interface{}) map[string]interface{} {
	m, _ := v.(map[string]interface{})
	return m
}

// syncFull reads every stream from the start into a scratch cache beside this
// one, and only once that sync is complete replaces what this cache read from
// GitHub with it, in one transaction, keeping the writes that wait in the
// outbox. Until then (and when the sync fails) the cache stays as it was,
// readable, with its synced mark.
func (s *store) syncFull() error {
	if s.path == "" {
		return s.syncFullInPlace()
	}
	rp := s.path + ".full-" + procID
	removeDB(rp)
	defer removeDB(rp)
	rs, err := tryOpen(rp, s.remote)
	if err != nil {
		return err
	}
	if err := rs.syncNow(); err != nil {
		rs.db.Close()
		return err
	}
	rs.db.Close()
	if _, err := s.db.Exec(`attach database ? as rb`, rp); err != nil {
		return err
	}
	defer s.db.Exec(`detach database rb`)
	err = s.tx(func(tx *sql.Tx) error {
		for _, q := range []string{
			`delete from event where id not in (select event from outbox)`,
			`delete from remote_ref where event not in (select id from event)`,
			`delete from item_ref where item not in (select item from event)`,
			`delete from commit_detail`,
			// In the scratch cache's order, after the queued writes, as a
			// sync into the emptied cache would have added them.
			`insert into event(id, item, kind, actor, origin, at, data)
			  select id, item, kind, actor, origin, at, data from rb.event
			  where id not in (select id from main.event) order by seq`,
			`insert or ignore into remote_ref select * from rb.remote_ref`,
			`insert or ignore into item_ref select * from rb.item_ref`,
		} {
			if _, err := tx.Exec(q); err != nil {
				return err
			}
		}
		if err := rebuildDerived(tx, s.remote); err != nil {
			return err
		}
		for _, q := range []string{
			`delete from sync_mark`,
			`insert into sync_mark select * from rb.sync_mark`,
			`delete from context_entry`,
			`insert into context_entry select * from rb.context_entry`,
		} {
			if _, err := tx.Exec(q); err != nil {
				return err
			}
		}
		return tx.QueryRow(`select mark from sync_mark where remote = ? and stream = 'synced'`, s.remote).Scan(&s.synced)
	})
	if err == nil {
		s.answered()
	}
	return err
}

// removeDB removes a SQLite file and its WAL and shared-memory files.
func removeDB(p string) {
	for _, x := range []string{"", "-wal", "-shm", "-journal"} {
		os.Remove(p + x)
	}
}

// syncFullInPlace is syncFull for an in-memory cache, which no other
// process reads: it clears and reads again.
func (s *store) syncFullInPlace() error {
	err := s.tx(func(tx *sql.Tx) error {
		for _, q := range []string{
			`delete from event where id not in (select event from outbox)`,
			`delete from remote_ref where event not in (select id from event)`,
			`delete from item_ref where item not in (select item from event)`,
			`delete from sync_mark`,
			`delete from item`, `delete from note`, `delete from link`, `delete from context_entry`, `delete from commit_detail`,
		} {
			if _, err := tx.Exec(q); err != nil {
				return err
			}
		}
		return rebuildDerived(tx, s.remote)
	})
	if err != nil {
		return err
	}
	return s.syncNow()
}

// syncIssue reads one Issue and all its comments again, and corrects that
// item, deletions and its parent included.
func (s *store) syncIssue(n string) error {
	r := ghI("repos/"+repo+"/issues/"+n, "")
	if r.status != 200 {
		return streamErr("repos/"+repo+"/issues/"+n, r)
	}
	s.answered()
	iv, ok := decode(r.body)
	m, _ := iv.(map[string]interface{})
	if !ok || m == nil {
		jqFail("Issue #" + n)
	}
	var all []interface{}
	p := "repos/" + repo + "/issues/" + n + "/comments?per_page=100"
	for p != "" {
		cr := ghI(p, "")
		if cr.status != 200 {
			return streamErr(p, cr)
		}
		all = append(all, decodePage(p, cr.body)...)
		p = cr.next
	}
	return s.tx(func(tx *sql.Tx) error {
		im := newImporter(s, tx)
		key, err := im.issue(m)
		if err != nil {
			return err
		}
		listed := map[string]bool{}
		for _, c := range all {
			cm := asMap(c)
			if err := im.comment(cm); err != nil {
				return err
			}
			listed[strconv.FormatInt(dNum(cm, "id"), 10)] = true
		}
		// Comments deleted on GitHub leave the cache with their edits.
		evs, err := loadEvents(tx, s.remote, key)
		if err != nil {
			return err
		}
		for _, e := range evs {
			if e.kind != "note.add" && e.kind != "state.set" || e.pending {
				continue
			}
			ref := e.ref
			if ref == "" {
				ref = strconv.FormatInt(dNum(e.data, "id"), 10)
			}
			if ref == "0" || listed[ref] {
				continue
			}
			for _, q := range []string{
				`delete from event where kind = 'note.edit' and json_extract(data, '$.note') = ?`,
				`delete from remote_ref where event = ?`,
				`delete from event where id = ?`,
			} {
				if _, err := tx.Exec(q, e.id); err != nil {
					return err
				}
			}
		}
		delete(im.folds, key)
		im.touch(key)
		return im.finish()
	})
}
