package main

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

// The derived layer (store spec §6): item, note and link rows folded from an
// item's events. A fold reads every event of one item in seq order; GitHub
// keeps comments in comment-id order, so notes are ordered by comment id, and
// a note not yet on GitHub (in the outbox) comes after them.

// ev is one event row.
type ev struct {
	seq     int64
	id      string
	item    string
	kind    string
	actor   string
	origin  string
	at      string
	data    map[string]interface{}
	ref     string // remote_ref of this cache's remote, "" for none
	pending bool   // in the outbox
}

// fNote is a note as the fold holds it; created and updated are GitHub's
// strings, as it sent them, so the comments read back byte for byte.
type fNote struct {
	event, kind, actor, at  string
	id                      int64
	seq                     int64
	text                    string
	created, updated        interface{} // string or nil
	login, app              interface{} // string or nil
	pending, edited, hasTxt bool
}

// fItem is one item folded.
type fItem struct {
	key, nodeID, kind  string
	number             int64
	title, body, bodyE string
	parent             int64
	labels             []string
	open               bool
	closeReason        string
	openedAt, closedAt string
	updatedAt          string // the latest event's at
	ghUpdated          string // GitHub's updated_at as last imported
	pendingState       string
	pending            bool
	seen               bool // has an item.open
	notes              []*fNote
	byEvent            map[string]*fNote
}

func decodeData(s string) map[string]interface{} {
	d := json.NewDecoder(strings.NewReader(s))
	d.UseNumber()
	var m map[string]interface{}
	if d.Decode(&m) != nil || m == nil {
		m = map[string]interface{}{}
	}
	return m
}

func encodeData(m map[string]interface{}) string {
	var b bytes.Buffer
	e := json.NewEncoder(&b)
	e.SetEscapeHTML(false)
	e.Encode(m)
	return strings.TrimSuffix(b.String(), "\n")
}

func dStr(m map[string]interface{}, k string) string {
	s, _ := m[k].(string)
	return s
}

func dNum(m map[string]interface{}, k string) int64 {
	f, ok := num(m[k])
	if !ok {
		if s, isStr := m[k].(string); isStr {
			n, _ := strconv.ParseInt(s, 10, 64)
			return n
		}
	}
	return int64(f)
}

func dStrs(m map[string]interface{}, k string) []string {
	a, _ := m[k].([]interface{})
	out := []string{}
	for _, v := range a {
		if s, ok := v.(string); ok {
			out = append(out, s)
		}
	}
	return out
}

// loadEvents reads one item's events, with their refs and outbox flags.
func loadEvents(q querier, remote, item string) ([]*ev, error) {
	rows, err := q.Query(`select e.seq, e.id, e.item, e.kind, e.actor, e.origin, e.at, e.data,
		coalesce(r.ref, ''), o.event is not null
		from event e left join remote_ref r on r.event = e.id and r.remote = ?
		left join outbox o on o.event = e.id
		where e.item = ? order by e.seq`, remote, item)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*ev
	for rows.Next() {
		e := &ev{}
		var data string
		if err := rows.Scan(&e.seq, &e.id, &e.item, &e.kind, &e.actor, &e.origin, &e.at, &data, &e.ref, &e.pending); err != nil {
			return nil, err
		}
		e.data = decodeData(data)
		out = append(out, e)
	}
	return out, rows.Err()
}

// fold applies events in order.
func fold(key string, evs []*ev) *fItem {
	it := &fItem{key: key, open: true, byEvent: map[string]*fNote{}, labels: []string{}}
	// An Issue a write queued offline before the cache saw it is keyed by
	// its number.
	if n, err := strconv.ParseInt(strings.TrimPrefix(key, "gh:number:"), 10, 64); err == nil && strings.HasPrefix(key, "gh:number:") {
		it.number = n
	}
	for _, e := range evs {
		it.apply(e)
	}
	sort.SliceStable(it.notes, func(i, j int) bool {
		a, b := it.notes[i], it.notes[j]
		if (a.id == 0) != (b.id == 0) {
			return b.id == 0
		}
		if a.id != b.id {
			return a.id < b.id
		}
		return a.seq < b.seq
	})
	return it
}

func (it *fItem) apply(e *ev) {
	d := e.data
	if e.pending {
		it.pending = true
	}
	if e.at > it.updatedAt {
		it.updatedAt = e.at
	}
	if strings.HasPrefix(e.kind, "item.") || e.kind == "body.revise" {
		if s := dStr(d, "updated_at"); s != "" {
			it.ghUpdated = s
		}
	}
	switch e.kind {
	case "item.open":
		it.seen = true
		if n := dNum(d, "number"); n > 0 {
			it.number = n
		}
		it.nodeID = dStr(d, "node_id")
		it.kind = dStr(d, "kind")
		it.title, it.body, it.bodyE = dStr(d, "title"), dStr(d, "body"), e.id
		it.parent = dNum(d, "parent")
		if _, ok := d["labels"]; ok {
			it.labels = dStrs(d, "labels")
		}
		it.open = dStr(d, "state") != "closed"
		it.closeReason = dStr(d, "state_reason")
		it.openedAt = e.at
		it.closedAt = atMS(dStr(d, "closed_at"))
	case "item.edit":
		if v, ok := d["title"].(string); ok {
			it.title = v
		}
		if v, ok := d["number"]; ok {
			if n, _ := num(v); n > 0 {
				it.number = int64(n)
			}
		}
		if v, ok := d["parent"]; ok {
			n, _ := num(v)
			it.parent = int64(n)
		}
		if _, ok := d["labels"]; ok {
			it.labels = dStrs(d, "labels")
		}
		for _, l := range dStrs(d, "labels_remove") {
			it.labels = without(it.labels, l)
		}
		for _, l := range dStrs(d, "labels_add") {
			it.labels = append(without(it.labels, l), l)
		}
	case "body.revise":
		if v, ok := d["body"].(string); ok {
			it.body, it.bodyE = v, e.id
		}
	case "item.close":
		it.open = false
		it.closeReason = dStr(d, "reason")
		it.closedAt = e.at
		if s := dStr(d, "closed_at"); s != "" {
			it.closedAt = atMS(s)
		}
	case "item.reopen":
		it.open, it.closeReason, it.closedAt = true, "", ""
	case "note.add", "state.set":
		if e.kind == "state.set" && e.pending {
			it.pendingState = dStr(d, "state")
		}
		t, ok := d["text"].(string)
		n := &fNote{event: e.id, kind: e.kind, actor: e.actor, at: e.at, seq: e.seq, text: t, hasTxt: ok,
			created: d["created_at"], updated: d["updated_at"], login: d["login"], app: d["app"], pending: e.pending}
		n.id = dNum(d, "id")
		if n.id == 0 && e.ref != "" {
			n.id, _ = strconv.ParseInt(e.ref, 10, 64)
		}
		if _, has := d["updated_at"]; !has {
			n.updated = nil
		}
		it.notes = append(it.notes, n)
		it.byEvent[e.id] = n
	case "note.edit":
		n := it.byEvent[dStr(d, "note")]
		if n == nil {
			return
		}
		if t, ok := d["text"].(string); ok {
			n.text, n.hasTxt = t, true
		}
		if _, ok := d["updated_at"]; ok {
			n.updated = d["updated_at"]
		}
		if _, ok := d["login"]; ok {
			n.login = d["login"]
		}
		if _, ok := d["app"]; ok {
			n.app = d["app"]
		}
		n.edited = true
	}
	if localOrigin(e.origin) {
		it.localLabels(e)
	}
}

func without(a []string, s string) []string {
	out := []string{}
	for _, x := range a {
		if x != s {
			out = append(out, x)
		}
	}
	return out
}

// stateOf is the derived state of an item: a state label, 🙋 over ✋ over ⏳,
// none when closed; a state set offline counts until it is pushed.
func (it *fItem) stateOf() string {
	if !it.open {
		return ""
	}
	if it.pendingState != "" {
		if it.pendingState == "clear" {
			return ""
		}
		return it.pendingState
	}
	for _, w := range stateWords {
		for _, l := range it.labels {
			if lword(l) == w {
				return strings.ReplaceAll(w, " ", "-")
			}
		}
	}
	return ""
}

func (it *fItem) derivedKind() string {
	if it.kind == "pr" {
		return "pr"
	}
	for _, l := range it.labels {
		if lword(l) == "mission" {
			return "mission"
		}
	}
	if it.parent > 0 {
		return "task"
	}
	return "other"
}

// commentJSON is a note as GitHub lists the comment, with the fields coord's
// parser reads.
func (n *fNote) commentJSON(repo string, issue int64) map[string]interface{} {
	m := map[string]interface{}{
		"id":         json.Number(strconv.FormatInt(n.id, 10)),
		"issue_url":  "https://api.github.com/repos/" + repo + "/issues/" + strconv.FormatInt(issue, 10),
		"created_at": n.created,
		"body":       n.text,
	}
	if n.updated != nil {
		m["updated_at"] = n.updated
	}
	if l, ok := n.login.(string); ok {
		m["user"] = map[string]interface{}{"login": l}
	} else {
		m["user"] = nil
	}
	if a, ok := n.app.(string); ok && a != "" {
		m["performed_via_github_app"] = map[string]interface{}{"slug": a}
	}
	return m
}

var (
	hdrLineRx  = regexp.MustCompile(`^([A-Za-z][A-Za-z-]*):\s*(.*?)\s*$`)
	issueRefRx = regexp.MustCompile(`(?:^|[^A-Za-z0-9_/#&])#([0-9]+)\b`)
	dueRx      = regexp.MustCompile(`[0-9]{4}-[0-9]{2}-[0-9]{2}`)
)

// headersOf is the header block after the marker line, as an object.
func headersOf(text string) map[string]interface{} {
	h := map[string]interface{}{}
	L := linesOf(text)
	for i, l := range L {
		if i == 0 && strings.HasPrefix(trimWS(l), "<!--") {
			continue
		}
		if trimWS(l) == "" {
			break
		}
		m := hdrLineRx.FindStringSubmatch(l)
		if m == nil {
			break
		}
		if _, dup := h[m[1]]; !dup {
			h[m[1]] = m[2]
		}
	}
	return h
}

// stateHeader is a note's State: value, "" for none.
func stateHeader(text string) string {
	if v := hfield(headerLines(text), "State"); v != nil {
		return *v
	}
	return ""
}

// lastDate is the last YYYY-MM-DD in s.
func lastDate(s string) string {
	ds := dueRx.FindAllString(s, -1)
	if len(ds) == 0 {
		return ""
	}
	return ds[len(ds)-1]
}

// foldCache writes derived rows inside one transaction.
type foldCache struct {
	q      querier
	remote string
}

func newFoldCache(q querier, remote string) *foldCache { return &foldCache{q, remote} }

// write refolds one item and replaces its derived rows.
func (fc *foldCache) write(key string) error {
	evs, err := loadEvents(fc.q, fc.remote, key)
	if err != nil {
		return err
	}
	q := fc.q
	for _, t := range []string{`delete from note where item = ?`, `delete from link where src = ?`, `delete from item where id = ?`} {
		if _, err := q.Exec(t, key); err != nil {
			return err
		}
	}
	if len(evs) == 0 {
		return nil
	}
	it := fold(key, evs)
	if !it.seen && it.number == 0 && !it.pending {
		return nil
	}
	var number interface{}
	if it.number > 0 {
		number = it.number
		// A number moves with a transfer; the item that held it before is stale.
		if _, err := q.Exec(`delete from item where number = ? and id != ?`, it.number, key); err != nil {
			return err
		}
	}
	state := it.stateOf()
	var stateE, due interface{}
	var nonState []string
	for _, l := range it.labels {
		if !isStateWord(lword(l)) {
			nonState = append(nonState, l)
		}
	}
	if nonState == nil {
		nonState = []string{}
	}
	lj, _ := json.Marshal(nonState)
	for i := len(it.notes) - 1; i >= 0 && state != ""; i-- {
		if n := it.notes[i]; stateHeader(n.text) == state {
			stateE = n.event
			if h := heading(n.text); h != nil {
				if d := lastDate(*h); d != "" {
					due = d
				}
			}
			break
		}
	}
	var parent, closedAt, closeReason, st interface{}
	if it.parent > 0 {
		parent = fc.keyOf(it.parent)
	}
	if !it.open {
		closedAt, closeReason = nz(it.closedAt), nz(it.closeReason)
	}
	if state != "" {
		st = state
	}
	opened := it.openedAt
	if opened == "" && len(evs) > 0 {
		opened = evs[0].at
	}
	pend := 0
	if it.pending {
		pend = 1
	}
	open := 0
	if it.open {
		open = 1
	}
	if _, err := q.Exec(`insert or replace into item(id, number, kind, title, body, body_event, parent, labels,
		state, state_event, due, open, close_reason, opened_at, updated_at, closed_at, pending, search)
		values(?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		key, number, it.derivedKind(), it.title, it.body, it.bodyE, parent, string(lj),
		st, stateE, due, open, closeReason, opened, it.updatedAt, closedAt, pend,
		normSearch(it.title+"\n"+it.body)); err != nil {
		return err
	}
	if it.kind == "pr" {
		return nil
	}
	links := map[string]bool{}
	if parent != nil {
		links[parent.(string)+"\x00parent"] = true
	}
	mention := func(text string) {
		for _, m := range issueRefRx.FindAllStringSubmatch(text, -1) {
			if n, err := strconv.ParseInt(m[1], 10, 64); err == nil && n != it.number {
				links[fc.keyOf(n)+"\x00mention"] = true
			}
		}
	}
	mention(it.body)
	for _, n := range it.notes {
		if !n.hasTxt {
			continue
		}
		mention(n.text)
		var c *Comment
		if n.id > 0 {
			c, _ = parse(n.commentJSON("", 0))
		} else {
			c, _ = parse(map[string]interface{}{"body": n.text})
		}
		var mk, run, head, edited interface{}
		if c != nil {
			mk = c.Kind
			if c.Run != nil {
				run = *c.Run
			}
		}
		if h := heading(n.text); h != nil {
			head = *h
		}
		if c != nil && c.Edited {
			edited = n.updated
		}
		actor := n.actor
		if a := hfield(headerLines(n.text), "Actor"); a != nil && *a != "" {
			actor = *a
		}
		hj, _ := json.Marshal(headersOf(n.text))
		if _, err := q.Exec(`insert or replace into note(event, item, at, actor, marker_kind, run, heading, headers,
			login, app, text, edited_at, search) values(?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			n.event, key, n.at, actor, mk, run, head, string(hj), n.login, n.app, n.text, edited,
			normSearch(n.text)); err != nil {
			return err
		}
	}
	for l := range links {
		p := strings.SplitN(l, "\x00", 2)
		if _, err := q.Exec(`insert or ignore into link(src, dst, kind) values(?, ?, ?)`, key, p[0], p[1]); err != nil {
			return err
		}
	}
	return nil
}

func nz(s string) interface{} {
	if s == "" {
		return nil
	}
	return s
}

// keyOf is the item key of an Issue number, or "#N" while the cache has no
// such item; fixKeys resolves those once it has.
func (fc *foldCache) keyOf(n int64) string {
	var k string
	if fc.q.QueryRow(`select id from item where number = ?`, n).Scan(&k) == nil {
		return k
	}
	return "#" + strconv.FormatInt(n, 10)
}

// fixKeys resolves "#N" parents and links whose item has since arrived.
func fixKeys(q querier) error {
	if _, err := q.Exec(`update item set parent = (select p.id from item p where '#' || p.number = item.parent)
		where parent like '#%' and exists(select 1 from item p where '#' || p.number = item.parent)`); err != nil {
		return err
	}
	_, err := q.Exec(`update or ignore link set dst = (select p.id from item p where '#' || p.number = link.dst)
		where dst like '#%' and exists(select 1 from item p where '#' || p.number = link.dst)`)
	return err
}

// itemKeyOfNumber is the key of the item with Issue number n, "" for none.
func itemKeyOfNumber(q querier, n int64) string {
	var k string
	q.QueryRow(`select id from item where number = ?`, n).Scan(&k)
	return k
}

// insertEvent appends an event, giving a colliding id a #2, #3 suffix (a
// foreign change GitHub reports without a new updated_at).
func insertEvent(q querier, e *ev) error {
	data := encodeData(e.data)
	base := e.id
	for i := 2; ; i++ {
		var n int
		q.QueryRow(`select count(*) from event where id = ?`, e.id).Scan(&n)
		if n == 0 {
			break
		}
		e.id = base + "#" + strconv.Itoa(i)
	}
	if e.at == "" {
		e.at = nowMS()
	}
	r, err := q.Exec(`insert into event(id, item, kind, actor, origin, at, data) values(?, ?, ?, ?, ?, ?, ?)`,
		e.id, e.item, e.kind, e.actor, e.origin, e.at, data)
	if err != nil {
		return err
	}
	e.seq, _ = r.LastInsertId()
	return nil
}

// eventByRef is the event a GitHub comment id is in this cache: this cache's
// own write through remote_ref, else the imported gh:comment:<id>.
func eventByRef(q querier, remote string, id int64) string {
	ref := strconv.FormatInt(id, 10)
	var e string
	if q.QueryRow(`select event from remote_ref where remote = ? and ref = ?`, remote, ref).Scan(&e) == nil {
		return e
	}
	e = "gh:comment:" + ref
	var n int
	q.QueryRow(`select count(*) from event where id = ?`, e).Scan(&n)
	if n > 0 {
		return e
	}
	// A local record's notes carry their ids in their data (local.go).
	if remote == localRemote {
		if q.QueryRow(`select id from event where kind in ('note.add', 'state.set') and json_extract(data, '$.id') = ?`, id).Scan(&e) == nil {
			return e
		}
	}
	return ""
}

var _ = sql.ErrNoRows
