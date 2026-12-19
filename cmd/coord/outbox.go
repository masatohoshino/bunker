package main

import (
	"bytes"
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// The outbox (store spec §5.4). A write command keeps today's calls and
// checks; the cache records it as one event in the outbox, registered at its
// first change to GitHub, or when GitHub cannot be reached before then. When
// the command ends with exit 0 the event is acknowledged; when GitHub cannot
// be reached it stays queued and the command exits 5; any other end removes
// it, and the next sync reads whatever GitHub holds.
//
// A queued event keeps the command that makes it (its arguments, working
// directory, environment and file contents), and a push runs that command
// again in a child coord with COORD_REPLAY naming the event: every check and
// refusal of the command runs again at push time, against GitHub as it is
// then.

// writeKinds maps a write command to the event it records.
var writeKinds = map[string]string{
	"note": "note.add", "request": "note.add", "result": "note.add", "store": "note.add",
	"state": "state.set", "body-set": "body.revise", "section-set": "body.revise", "result-set": "body.revise",
	"close": "item.close", "issue-new": "item.open", "title-set": "item.edit",
}

// The write in progress, when there is a cache to record it.
var (
	outOn     bool   // this command is a write with a cache
	outEv     *ev    // its event, once registered
	outSent   bool   // a change was sent to GitHub
	outRef    string // the comment id GitHub gave it
	outItem   string // the item key it writes to ("" until known)
	replayID  = os.Getenv("COORD_REPLAY")
	outQueued bool

	inCheck      bool   // the visibility check runs
	lastOffline  bool   // the last gh call got no answer from GitHub
	deferOffline string // the visibility check got none: queue at the next call
	behindN      int    // earlier writes still queued: queue at the next call
)

// procID names this process as the holder of the outbox rows it sends.
var procID = newULID()

// holdFor is how long a process holds an outbox row while it sends it: a
// write in flight, or a queued one a push replays. No other process
// replays a held row, so it is sent once; a process that dies holding one
// leaves it to the first push after that.
const holdFor = 10 * time.Minute

func holdUntil() string {
	return time.Now().Add(holdFor).UTC().Format("2006-01-02T15:04:05.000Z")
}

// free is the SQL condition of an outbox row o no process holds.
const free = `(o.held_until is null or o.held_until < ?)`

// replayEnv is the environment a queued command keeps.
// The host's session id goes with it, so --lead self is the session that
// queued the write, not the one that sends it.
var replayEnv = []string{"COORD_ACTOR", "COORD_REPO", "COORD_ALLOW_PUBLIC", "CLAUDE_CODE_SESSION_ID", "CODEX_THREAD_ID"}

// mutating says whether gh args change GitHub.
func mutating(args []string) bool {
	for i, a := range args {
		if a == "--method" && i+1 < len(args) {
			switch args[i+1] {
			case "POST", "PATCH", "PUT", "DELETE":
				return true
			}
		}
	}
	return false
}

func argPath(args []string) string {
	for i := 1; i < len(args); i++ {
		a := args[i]
		if strings.HasPrefix(a, "repos/") {
			return a
		}
		if a == "--method" || a == "--input" || a == "-H" {
			i++
		}
	}
	return ""
}

// beforeGH runs before each gh call of a write command.
func beforeGH(args []string, stdin []byte) {
	if !outOn {
		return
	}
	// The command's own refusals have run by its first call after the
	// visibility check, so a write is queued only from there.
	if !inCheck && behindN > 0 {
		register()
		queueBehind(behindN)
	}
	if !inCheck && deferOffline != "" {
		queueOffline(deferOffline)
	}
	// coord done records each step's write; a call it makes before them
	// (a claim taken over) is none.
	if !mutating(args) || cmdName == "done" {
		return
	}
	// A file kept before the text changes no text: a replay stores it again
	// or finds it by its hash.
	if inFiles {
		register()
		return
	}
	outSent = true
	register()
	if outEv == nil {
		return
	}
	// The exact text the command sends refines what was read from its arguments.
	var m map[string]interface{}
	if json.Unmarshal(stdin, &m) != nil {
		return
	}
	p := argPath(args)
	d := outEv.data
	changed := false
	switch {
	case strings.HasSuffix(p, "/comments") && outEv.kind != "item.open":
		if t, ok := m["body"].(string); ok && d["sent"] != true {
			d["text"], d["sent"] = t, true
			if h := heading(t); h != nil {
				d["key"] = *h
			}
			changed = true
		}
	case strings.HasPrefix(p, "repos/"+repo+"/issues/") && outEv.kind == "body.revise":
		if t, ok := m["body"].(string); ok {
			d["body"], d["sent"] = t, true
			changed = true
		}
	case p == "repos/"+repo+"/issues" && outEv.kind == "item.open":
		for _, k := range []string{"title", "body", "labels"} {
			if v, ok := m[k]; ok {
				d[k] = v
			}
		}
		d["sent"] = true
		changed = true
	}
	if changed {
		cache.refine(outEv)
	}
}

// afterGH runs after each gh call of a write command: a call GitHub did not
// answer queues the write.
func afterGH(args []string, errText string, ok bool) {
	lastOffline = !ok && offlineText(errText)
	if !lastOffline || !outOn {
		return
	}
	if inCheck {
		deferOffline = strings.TrimSpace(errText)
		return
	}
	if mutating(args) && !inFiles {
		outSent = true
	}
	queueOffline(strings.TrimSpace(errText))
}

// heldWait bounds the wait for a write another coord is sending, and is how
// recently that coord must have claimed it for a write to wait at all: one
// claimed longer ago is slow, or its holder died (it stays held for
// holdFor), and a write behind it queues at once.
const heldWait = 8 * time.Second

// pauseFor is one pause of that wait.
const pauseFor = 500 * time.Millisecond

// pause waits pauseFor, through the sleep on PATH when there is one (the
// tests count the waits there), as settle does.
func pause() {
	if p, err := exec.LookPath("sleep"); err == nil {
		if exec.Command(p, "0.5").Run() == nil {
			return
		}
	}
	time.Sleep(pauseFor)
}

// openWrite prepares a write command: the cache, and the outbox in front of
// it. A queued write goes first (§5.4.7): when one is still queued, this one
// queues behind it at once. A write another process claimed within heldWait
// (two writes started at once) usually lands within seconds, so this one
// waits for it, for heldWait at most, and then follows it to GitHub; one
// still held after that (its holder died with it, or GitHub is slow) leaves
// this one queued behind it.
func openWrite() {
	if local != nil {
		return
	}
	cache = openCache(repo)
	if cache == nil {
		return
	}
	outOn = true
	if replayID != "" {
		e := cache.eventByID(replayID)
		if e == nil {
			errf("coord: queued write %s is no longer in the outbox; nothing to do\n", replayID)
			outOn = false // nothing was written
			exit(0)
		}
		outEv, outItem = e, e.item
		return
	}
	if id := cache.sameQueued(); id != "" {
		fmt.Printf("already queued offline: %s; not queued again\n", id)
		cache.printPending(id)
		outOn = false // nothing was written
		exit(0)
	}
	cache.pushAll(true, false)
	for i := 0; i < int(heldWait/pauseFor) && cache.queued() > 0 && cache.stale() == 0; i++ {
		pause()
		cache.pushAll(true, false)
	}
	behindN = cache.queued()
}

// replayArgs is this command as a queued event keeps it.
func replayArgs() map[string]interface{} {
	// coord done read it before its steps changed what it reads.
	if doneReplay != nil {
		return doneReplay
	}
	cwd, _ := os.Getwd()
	env := map[string]interface{}{}
	for _, k := range replayEnv {
		if v, ok := os.LookupEnv(k); ok && (k != "COORD_ALLOW_PUBLIC" || !inline) {
			env[k] = v
		}
	}
	files := map[string]interface{}{}
	add := func(p string) {
		if p == "" {
			return
		}
		if b, err := os.ReadFile(p); err == nil {
			files[p] = base64.StdEncoding.EncodeToString(b)
		}
	}
	// --body's text is in argv; its scratch file differs on every run.
	if !bodySet {
		add(bodyFile)
	}
	add(noteFile)
	if cmdName == "store" {
		add(nativePath(arg(1)))
	}
	argv := []interface{}{}
	for _, a := range os.Args[1:] {
		argv = append(argv, a)
	}
	// The files --file named keep their bytes under the path as given, which
	// the text links; the replay reads them from here, not from the path.
	r := map[string]interface{}{"argv": argv, "cwd": cwd, "env": env, "files": files}
	if len(named) > 0 {
		r["named"] = keptBytes()
	}
	return r
}

// register records this command's event in the outbox, once.
func register() {
	if outEv != nil || cache == nil {
		return
	}
	// coord done records the step it is at.
	if cmdName == "done" {
		doneSetup()
	}
	kind := writeKinds[cmdName]
	if kind == "" {
		return
	}
	d := map[string]interface{}{"replay": replayArgs()}
	if doneReplay != nil {
		d["command"] = "done"
	}
	var body string
	if bodyFile != "" {
		if b, err := os.ReadFile(bodyFile); err == nil {
			body = validUTF8(utf8Text(b))
		}
	}
	switch kind {
	case "note.add":
		d["text"] = body
		if key != "" {
			d["key"] = key
		}
	case "state.set":
		d["state"], d["key"] = arg(1), key
		if body != "" {
			d["text"] = body
		} else {
			d["text"] = "## " + key + "\n"
		}
	case "body.revise":
		if cmdName == "body-set" {
			d["body"] = body
		} else {
			d["section"], d["section_text"] = section, body
		}
	case "item.edit":
		d["title"] = sedTrim(title)
	case "item.close":
		r := reason
		if r == "" {
			r = "completed"
		}
		d["reason"] = strings.ReplaceAll(r, "-", "_")
	case "item.open":
		d["title"], d["body"], d["kind"] = sedTrim(title), body, "issue"
		ls := []string{}
		for _, l := range strings.Split(labelsOpt, "\n") {
			if l != "" {
				ls = append(ls, l)
			}
		}
		d["labels"] = ls
		if parent != "" {
			n, _ := strconv.ParseInt(parent, 10, 64)
			d["parent"] = n
		}
	}
	e := &ev{id: newULID(), kind: kind, actor: actor, origin: "coord:" + cache.instance, at: nowMS(), data: d}
	if e.actor == "" {
		e.actor = os.Getenv("COORD_ACTOR")
	}
	if kind == "item.open" {
		e.item = e.id
	} else {
		e.item = cache.itemFor(arg(0))
	}
	err := cache.tx(func(tx *sql.Tx) error {
		if err := insertEvent(tx, e); err != nil {
			return err
		}
		if _, err := tx.Exec(`insert into outbox(event, holder, held_until) values(?, ?, ?)`, e.id, procID, holdUntil()); err != nil {
			return err
		}
		return newFoldCache(tx, cache.remote).write(e.item)
	})
	if err != nil {
		warn("cannot record this write in the cache (" + err.Error() + "); it goes to GitHub without an outbox")
		outOn = false
		return
	}
	e.pending = true
	outEv, outItem = e, e.item
}

// itemFor is the item key of an Issue number: the cache's item, or a
// placeholder the importer gives to the Issue when it arrives.
func (s *store) itemFor(n string) string {
	i, _ := strconv.ParseInt(n, 10, 64)
	if k := itemKeyOfNumber(s.db, i); k != "" {
		return k
	}
	return "gh:number:" + n
}

func (s *store) eventByID(id string) *ev {
	var item string
	if s.db.QueryRow(`select e.item from event e join outbox o on o.event = e.id where e.id = ?`, id).Scan(&item) != nil {
		return nil
	}
	evs, _ := loadEvents(s.db, s.remote, item)
	for _, e := range evs {
		if e.id == id {
			return e
		}
	}
	return nil
}

// refine writes e's data and refolds its item in one transaction, as every
// change to an event is folded (foldChangedSQL).
func (s *store) refine(e *ev) {
	s.tx(func(tx *sql.Tx) error {
		if _, err := tx.Exec(`update event set data = ? where id = ?`, encodeData(e.data), e.id); err != nil {
			return err
		}
		if err := newFoldCache(tx, s.remote).write(e.item); err != nil {
			return err
		}
		return fixKeys(tx)
	})
}

// sameQueued is the queued event of this very command (the same arguments,
// directory and file contents), "" for none: a rerun after exit 5 is a no-op.
// A write another process is sending is not queued.
func (s *store) sameQueued() string {
	mine := replayArgs()
	rows, err := s.db.Query(`select e.id, e.data from event e join outbox o on o.event = e.id where `+free+` order by e.seq`, nowMS())
	if err != nil {
		return ""
	}
	defer rows.Close()
	for rows.Next() {
		var id, data string
		rows.Scan(&id, &data)
		r := decodeData(data)["replay"]
		if compact(jGet(r, "argv")) == compact(mine["argv"]) && compact(jGet(r, "cwd")) == compact(mine["cwd"]) &&
			compact(jGet(r, "files")) == compact(mine["files"]) && compact(jGet(r, "named")) == compact(mine["named"]) {
			return id
		}
	}
	return ""
}

// backoff is the wait after the n-th failed push: 2 s, 4 s, … up to 10 minutes.
func backoff(n int) time.Duration {
	d := 2 * time.Second
	for i := 1; i < n && d < 10*time.Minute; i++ {
		d *= 2
	}
	if d > 10*time.Minute {
		d = 10 * time.Minute
	}
	return d
}

func (s *store) failed(id, msg string) {
	var tries int
	s.db.QueryRow(`select tries from outbox where event = ?`, id).Scan(&tries)
	tries++
	next := time.Now().Add(backoff(tries)).UTC().Format(time.RFC3339)
	s.db.Exec(`update outbox set tries = ?, last_error = ?, next_at = ?, holder = null, held_until = null where event = ?`, tries, msg, next, id)
}

// queueOffline keeps the write in the outbox and ends the command with exit 5.
func queueOffline(msg string) {
	if cache == nil || outQueued {
		return
	}
	// A done a push runs again stays queued as it was, where it was; the
	// row of the step GitHub did not take goes.
	if doneQueued != nil {
		if outEv != nil {
			cache.drop(outEv.id, false)
		}
		outEv, outSent = doneQueued, false
	}
	register()
	if outEv == nil {
		return
	}
	outQueued = true
	if outSent {
		d := outEv.data
		d["sent"] = true
		cache.db.Exec(`update event set data = ? where id = ?`, encodeData(d), outEv.id)
	}
	cache.failed(outEv.id, firstLine(msg))
	if replayID != "" {
		exit(5)
	}
	errf("coord: GitHub cannot be reached (%s)\n", firstLine(msg))
	errf("coord: queued offline: %s; do not run this again\n", outEv.id)
	cache.printPending(outEv.id)
	exit(5)
}

func queueBehind(n int) {
	if outEv == nil {
		return
	}
	outQueued = true
	cache.failed(outEv.id, "queued behind an earlier write")
	if n == 1 {
		errf("coord: 1 earlier write still waits in the outbox, so this one waits behind it\n")
	} else {
		errf("coord: %d earlier writes still wait in the outbox, so this one waits behind them\n", n)
	}
	errf("coord: queued offline: %s; do not run this again\n", outEv.id)
	cache.printPending(outEv.id)
	exit(5)
}

func firstLine(s string) string {
	s = strings.TrimSpace(s)
	if i := strings.IndexByte(s, '\n'); i >= 0 {
		s = s[:i]
	}
	return s
}

// pendingOn is the item a queued event writes to (#N, or pending:ID for a
// new one), its kind and the item's title; ok false when there is no event.
func (s *store) pendingOn(id string) (where, kind, title string, ok bool) {
	var item string
	if s.db.QueryRow(`select item, `+queuedKind+` from event where id = ?`, id).Scan(&item, &kind) != nil {
		return "", "", "", false
	}
	var num sql.NullInt64
	s.db.QueryRow(`select number, title from item where id = ?`, item).Scan(&num, &title)
	where = "pending:" + id[:10]
	if num.Valid {
		where = "#" + strconv.FormatInt(num.Int64, 10)
	} else if strings.HasPrefix(item, "gh:number:") {
		where = "#" + strings.TrimPrefix(item, "gh:number:")
	}
	return where, kind, title, true
}

// queuedKind is the SQL for what a queued event writes: its kind, or done
// for a coord done, which writes several.
const queuedKind = `case when json_extract(data, '$.command') = 'done' then 'done' else kind end`

// printPending shows the item a queued event writes to, on stderr.
func (s *store) printPending(id string) {
	if where, kind, title, ok := s.pendingOn(id); ok {
		errf("%s\n", strings.TrimRight("coord: pending  "+where+"  "+kind+"  "+title, " "))
	}
}

// queuedWrite names a queued event for a word about it: its id, and what it
// writes where.
func (s *store) queuedWrite(id string) string {
	where, kind, title, ok := s.pendingOn(id)
	if !ok {
		return id
	}
	if title != "" && strings.HasPrefix(where, "pending:") {
		where += " \"" + title + "\""
	}
	return id + " (" + kind + " on " + where + ")"
}

// Hooks the write commands call with what GitHub returned.

// outboxComment: the comment this write posted, as GitHub returned it.
func outboxComment(c interface{}) {
	if outEv == nil || outRef != "" {
		return
	}
	m, _ := c.(map[string]interface{})
	if m == nil {
		return
	}
	outRef = jRawOr(m["id"], "")
	d := outEv.data
	d["text"] = jRawOr(m["body"], "")
	d["id"] = m["id"]
	d["created_at"] = m["created_at"]
	if v, ok := m["updated_at"]; ok {
		d["updated_at"] = v
	}
	if l, ok := jGet(m, "user", "login").(string); ok {
		d["login"] = l
	} else {
		d["login"] = nil
	}
	d["app"] = appOf(m)
}

// outboxIssue: the Issue this write opened, as GitHub returned it.
func outboxIssue(m map[string]interface{}) {
	if outEv == nil || outEv.kind != "item.open" || m == nil {
		return
	}
	d := outEv.data
	d["number"], d["node_id"] = m["number"], m["node_id"]
	d["created_at"], d["updated_at"] = m["created_at"], m["updated_at"]
	d["state"] = m["state"]
	outRef = jRawOr(m["number"], "")
}

// sentText is the text a queued comment was sent with, when an earlier push
// may have posted it (§5.4.6), else "".
func sentText() string {
	if replayID == "" || outEv == nil || outEv.data["sent"] != true {
		return ""
	}
	s, _ := outEv.data["text"].(string)
	return s
}

// finishWrite settles the event when the command ends: acknowledged on exit
// 0, kept on exit 5, removed otherwise.
func finishWrite(code int) {
	if cache == nil || !outOn {
		return
	}
	// Whatever happened, the next read syncs: a write changes GitHub.
	setMark(cache.db, cache.remote, "written", nowMS(), "")
	if outEv == nil || code == 5 {
		return
	}
	if code == 0 {
		cache.ack(outEv, outRef)
		return
	}
	cache.drop(outEv.id, true)
}

func (s *store) ack(e *ev, ref string) {
	err := s.tx(func(tx *sql.Tx) error {
		delete(e.data, "replay")
		delete(e.data, "sent")
		if _, err := tx.Exec(`update event set data = ? where id = ?`, encodeData(e.data), e.id); err != nil {
			return err
		}
		if _, err := tx.Exec(`delete from outbox where event = ?`, e.id); err != nil {
			return err
		}
		if ref != "" && e.kind != "item.open" {
			if _, err := tx.Exec(`insert or replace into remote_ref(event, remote, ref) values(?, ?, ?)`, e.id, s.remote, ref); err != nil {
				return err
			}
		}
		if e.kind == "item.open" && ref != "" {
			n, _ := strconv.ParseInt(ref, 10, 64)
			node := dStr(e.data, "node_id")
			if node == "" {
				node = "n" + ref
			}
			// An item the importer saw first under its own key gives way.
			if _, err := tx.Exec(`delete from item_ref where remote = ? and node_id = ?`, s.remote, node); err != nil {
				return err
			}
			if _, err := tx.Exec(`insert or replace into item_ref(item, remote, number, node_id) values(?, ?, ?, ?)`, e.item, s.remote, n, node); err != nil {
				return err
			}
			// Writes queued on the pending item now name its number.
			if _, err := tx.Exec(`update event set item = ? where item = ?`, e.item, "gh:issue:"+node); err != nil {
				return err
			}
		}
		if err := newFoldCache(tx, s.remote).write(e.item); err != nil {
			return err
		}
		return fixKeys(tx)
	})
	if err != nil {
		warn("cannot record the write in the cache (" + err.Error() + "); the next sync reads it from GitHub")
	}
}

// drop removes a refused event; a refused item.open takes its whole pending
// chain with it (§5.4.5).
func (s *store) drop(id string, say bool) {
	var item, kind string
	if s.db.QueryRow(`select item, kind from event where id = ?`, id).Scan(&item, &kind) != nil {
		return
	}
	ids := []string{id}
	if kind == "item.open" {
		rows, err := s.db.Query(`select e.id from event e join outbox o on o.event = e.id where e.item = ? and e.id != ?`, item, id)
		if err == nil {
			for rows.Next() {
				var x string
				rows.Scan(&x)
				ids = append(ids, x)
			}
			rows.Close()
		}
		if len(ids) > 1 && say {
			errf("coord: the refused new Issue takes %s queued on it out of the outbox: %s\n",
				plural(len(ids)-1, "write", "writes"), strings.Join(ids[1:], " "))
		}
	}
	s.tx(func(tx *sql.Tx) error {
		for _, x := range ids {
			for _, q := range []string{`delete from outbox where event = ?`, `delete from remote_ref where event = ?`, `delete from event where id = ?`} {
				if _, err := tx.Exec(q, x); err != nil {
					return err
				}
			}
		}
		return newFoldCache(tx, s.remote).write(item)
	})
}

// pushAll replays queued events in seq order. It stops at a row another
// process holds (it is sending it), since a write behind it must not reach
// GitHub first; due limits it to the rows whose backoff has passed; it
// stops at the first that stays queued. It returns how many remain unheld
// when GitHub could not take one, and the code of the last refusal (0 for
// none).
func (s *store) pushAll(all, verbose bool) (int, int) {
	refused := 0
	for {
		var id string
		var next sql.NullString
		var isFree bool
		if s.db.QueryRow(`select o.event, o.next_at, `+free+` from outbox o join event e on e.id = o.event order by e.seq limit 1`, nowMS()).Scan(&id, &next, &isFree) != nil {
			return 0, refused
		}
		if !isFree {
			return 0, refused
		}
		if !all && next.Valid && next.String != "" {
			if t, err := time.Parse(time.RFC3339, next.String); err == nil && time.Now().Before(t) {
				return s.waiting(), refused
			}
		}
		// Claim the row, so that no other process replays it meanwhile.
		r, err := s.db.Exec(`update outbox as o set holder = ?, held_until = ? where event = ? and `+free, procID, holdUntil(), id, nowMS())
		if err != nil {
			return s.waiting(), refused
		}
		if c, _ := r.RowsAffected(); c != 1 {
			continue
		}
		// A refused write leaves no event to name, so it is named first.
		what := s.queuedWrite(id)
		code := s.replay(id, what, verbose)
		s.db.Exec(`update outbox set holder = null, held_until = null where event = ? and holder = ?`, id, procID)
		switch code {
		case 0:
			if verbose {
				fmt.Printf("pushed %s\n", id)
			}
		case 5:
			return s.waiting(), refused
		default:
			refused = code
			if verbose {
				fmt.Printf("refused %s (exit %d); removed from the outbox, not written\n", what, code)
			}
		}
		// A child that did not settle its row must not loop.
		var still int
		s.db.QueryRow(`select count(*) from outbox where event = ?`, id).Scan(&still)
		if still > 0 && code != 5 {
			s.drop(id, true)
		}
	}
}

func (s *store) queued() int {
	var n int
	s.db.QueryRow(`select count(*) from outbox`).Scan(&n)
	return n
}

// waiting is how many queued writes no process is sending.
func (s *store) waiting() int {
	var n int
	s.db.QueryRow(`select count(*) from outbox o where `+free, nowMS()).Scan(&n)
	return n
}

// stale is how many queued writes no process claimed within heldWait: the
// free ones, and the ones held since before then.
func (s *store) stale() int {
	var n int
	cut := time.Now().Add(holdFor - heldWait).UTC().Format("2006-01-02T15:04:05.000Z")
	s.db.QueryRow(`select count(*) from outbox o where `+free+` or o.held_until <= ?`, nowMS(), cut).Scan(&n)
	return n
}

// replay runs a queued command again in a child coord; what names it in
// the word about a refusal.
func (s *store) replay(id, what string, verbose bool) int {
	e := s.eventByID(id)
	if e == nil {
		return 0
	}
	r := asMap(e.data["replay"])
	dir, err := os.MkdirTemp("", "coord-replay-")
	if err != nil {
		return 5
	}
	defer os.RemoveAll(dir)
	paths := map[string]string{}
	i := 0
	for p, v := range asMap(r["files"]) {
		b, _ := base64.StdEncoding.DecodeString(jRawOr(v, ""))
		i++
		sub := filepath.Join(dir, strconv.Itoa(i))
		os.MkdirAll(sub, 0o700)
		np := filepath.Join(sub, filepath.Base(p))
		os.WriteFile(np, b, 0o600)
		paths[p] = np
	}
	var argv []string
	av, _ := r["argv"].([]interface{})
	for _, a := range av {
		x := jRawOr(a, "")
		// The bytes are kept under the path as coord read it (nativePath).
		if np, ok := paths[x]; ok {
			x = np
		} else if np, ok := paths[nativePath(x)]; ok {
			x = np
		}
		argv = append(argv, x)
	}
	exe, err := os.Executable()
	if err != nil {
		return 5
	}
	c := exec.Command(exe, argv...)
	if cwd := jRawOr(r["cwd"], ""); cwd != "" && isDir(cwd) {
		c.Dir = cwd
	}
	env := []string{}
	for _, kv := range os.Environ() {
		k := kv
		if i := strings.IndexByte(kv, '='); i >= 0 {
			k = kv[:i]
		}
		// A queued write was allowed when it was queued: inline-only mode,
		// which a read that sends it may run in, is not its.
		keep := k != "COORD_REPLAY" && k != "COORD_INLINE_ONLY"
		for _, x := range replayEnv {
			if k == x {
				keep = false
			}
		}
		if keep {
			env = append(env, kv)
		}
	}
	for k, v := range asMap(r["env"]) {
		env = append(env, k+"="+jRawOr(v, ""))
	}
	env = append(env, "COORD_REPLAY="+id)
	c.Env = env
	var out, errb bytes.Buffer
	c.Stdout, c.Stderr = &out, &errb
	if verbose {
		c.Stdout, c.Stderr = os.Stdout, os.Stderr
	}
	err = c.Run()
	code := 0
	if x, ok := err.(*exec.ExitError); ok {
		code = x.ExitCode()
	} else if err != nil {
		code = 5
	}
	if !verbose && code != 0 && code != 5 {
		errf("coord: the queued write %s was refused (exit %d) and is out of the outbox, not written:\n", what, code)
		os.Stderr.Write(errb.Bytes())
	}
	if !verbose && code == 0 {
		// A note the write printed is a fact for whoever queued it.
		for _, l := range strings.Split(errb.String(), "\n") {
			if strings.HasPrefix(l, "coord: note:") {
				errf("%s\n", l)
			}
		}
	}
	return code
}

// cmdPush pushes every queued write now.
func cmdPush() {
	cache = openCache(repo)
	if cache == nil {
		die("no cache of " + repo + ", so no outbox to push")
	}
	n, refused := cache.pushAll(true, true)
	switch {
	case n > 0:
		errf("coord: %s still queued: GitHub cannot be reached\n", plural(n, "write", "writes"))
		exit(5)
	case refused != 0:
		exit(refused)
	}
	if h := cache.queued(); h > 0 {
		w := cache.waiting()
		if w == 0 {
			fmt.Printf("%s being sent by another coord\n", plural(h, "write", "writes"))
		} else {
			fmt.Printf("%s being sent by another coord, and %s queued behind\n", plural(h-w, "write", "writes"), plural(w, "write", "writes"))
		}
		return
	}
	fmt.Println("outbox empty")
}
