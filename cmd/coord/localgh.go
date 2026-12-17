package main

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

// In a local record, the gh api calls coord's commands make are answered from
// the record: a read folds the item, a write is one event written in one
// BEGIN IMMEDIATE transaction (store spec §4). The commands keep their checks,
// read-backs, refusals and exit codes because they run unchanged.

// The state labels this command has not yet changed on an Issue, by number.
// A state.set, or a note that records a decision, changes the state at once
// (§6.1), while coord state and note --decided-by go on to move the labels
// one by one and read them back, as on GitHub; until they touch a state label
// the Issue reads with the ones it had, so their output is the same.
var shownStates = map[int64][]string{}

// The body event each Issue had when this command read it: a body edit on top
// of another one is refused (§4, exit 3).
var bodySeen = map[int64]string{}

var errStaleBody = errors.New("stale body")

type ghReq struct {
	method, path string
	query        url.Values
	body         map[string]interface{}
}

// localGH answers one gh call from the local record.
func localGH(stdin []byte, errw io.Writer, args []string) ([]byte, bool) {
	r := ghReq{method: "GET"}
	input := ""
	for i := 0; i < len(args); i++ {
		switch a := args[i]; a {
		case "api", "--paginate":
		case "--method":
			i++
			r.method = args[i]
		case "--input":
			i++
			input = args[i]
		case "-H":
			i++
		default:
			r.path = a
		}
	}
	if input != "" {
		b := stdin
		if input != "-" {
			b, _ = os.ReadFile(input)
		}
		if v, ok := decode(b); ok {
			r.body, _ = v.(map[string]interface{})
		}
	}
	if i := strings.IndexByte(r.path, '?'); i >= 0 {
		r.query, _ = url.ParseQuery(r.path[i+1:])
		r.path = r.path[:i]
	}
	// Its refusals carry GitHub's status, which callers match, but name the
	// local record: no gh and no GitHub took part.
	out, code := local.answer(r)
	switch code {
	case 0:
		return out, true
	case 404:
		writeErr(errw, "local record: Not Found (HTTP 404)\n")
	case 422:
		writeErr(errw, "local record: Validation Failed (HTTP 422)\n")
	default:
		writeErr(errw, "local record: "+string(out)+"\n")
	}
	return nil, false
}

func writeErr(w io.Writer, s string) {
	if w != nil {
		io.WriteString(w, s)
	}
}

var (
	issuePathRx = regexp.MustCompile(`^issues/([0-9]+)(/.*)?$`)
	commentRx   = regexp.MustCompile(`^issues/comments/([0-9]+)$`)
)

// answer is one request; code 0 is a success, else an HTTP status.
func (s *store) answer(r ghReq) ([]byte, int) {
	base := "repos/" + repo
	if r.path == base {
		return js(obj{{"full_name", repo}, {"private", true}, {"has_issues", true}, {"default_branch", "local"}}), 0
	}
	if !strings.HasPrefix(r.path, base+"/") {
		return nil, 404
	}
	p := strings.TrimPrefix(r.path, base+"/")
	switch {
	case strings.HasPrefix(p, "git/"):
		return s.boardAnswer(r, strings.TrimPrefix(p, "git/"))
	case p == "labels" && r.method == "GET":
		return js(s.labelList()), 0
	case strings.HasPrefix(p, "labels/") && r.method == "GET":
		name, _ := url.PathUnescape(strings.TrimPrefix(p, "labels/"))
		for _, l := range s.labelList() {
			if l.get("name") == name {
				return js(l), 0
			}
		}
		return nil, 404
	case p == "issues" && r.method == "GET":
		return js(s.issueList(r.query.Get("state"))), 0
	case p == "issues" && r.method == "POST":
		return s.openItem(r.body)
	case p == "issues/comments" && r.method == "GET":
		since := r.query.Get("since")
		return js(s.cachedComments(since)), 0
	}
	if m := commentRx.FindStringSubmatch(p); m != nil && r.method == "GET" {
		id, _ := strconv.ParseInt(m[1], 10, 64)
		c := s.commentByID(id)
		if c == nil {
			return nil, 404
		}
		return js(c), 0
	}
	m := issuePathRx.FindStringSubmatch(p)
	if m == nil {
		return nil, 404
	}
	n, _ := strconv.ParseInt(m[1], 10, 64)
	it := s.itemByNumber(n)
	if it == nil {
		return nil, 404
	}
	f := s.foldItem(it.key)
	switch rest := m[2]; {
	case rest == "" && r.method == "GET":
		bodySeen[n] = f.bodyE
		return js(s.issueJSON(f)), 0
	case rest == "" && r.method == "PATCH":
		return s.patchItem(f, r.body)
	case rest == "/comments" && r.method == "GET":
		if it.pr {
			return js([]interface{}{}), 0
		}
		return js(s.issueComments(it.key, n)), 0
	case rest == "/comments" && r.method == "POST":
		return s.addNote(f, r.body)
	case rest == "/labels" && r.method == "POST":
		return s.addLabels(f, r.body)
	case strings.HasPrefix(rest, "/labels/") && r.method == "DELETE":
		name, _ := url.PathUnescape(strings.TrimPrefix(rest, "/labels/"))
		return s.removeLabel(f, name)
	case rest == "/sub_issues" && r.method == "GET":
		return js(s.children(f.key)), 0
	case rest == "/sub_issues" && r.method == "POST":
		return s.adopt(f, r.body)
	}
	return nil, 404
}

func js(v interface{}) []byte { return []byte(compact(v)) }

func (s *store) foldItem(key string) *fItem {
	evs, _ := loadEvents(s.db, s.remote, key)
	return fold(key, evs)
}

// The labels a local record has: the four of Bunker memory and every other
// label its items carry.
func (s *store) labelList() []obj {
	out := []obj{}
	for _, l := range canon() {
		out = append(out, obj{{"name", l.name}, {"color", l.color}, {"description", l.description}})
	}
	rows, err := s.db.Query(`select distinct j.value from item, json_each(item.labels) j order by j.value`)
	if err != nil {
		return out
	}
	defer rows.Close()
	for rows.Next() {
		var n string
		rows.Scan(&n)
		dup := false
		for _, l := range out {
			if lword(l.get("name").(string)) == lword(n) {
				dup = true
			}
		}
		if !dup {
			out = append(out, obj{{"name", n}, {"color", "ededed"}, {"description", ""}})
		}
	}
	return out
}

func stateLabels(ls []string) []string {
	out := []string{}
	for _, l := range ls {
		if isStateWord(lword(l)) {
			out = append(out, l)
		}
	}
	return out
}

// issueJSON is an item as GitHub sends an Issue, with the fields coord reads.
func (s *store) issueJSON(f *fItem) obj {
	return s.issueObj(f, s.subCounts([]string{f.key})[f.key])
}

// issuesJSON is issueJSON of each item keys names, in that order, with
// their children counted in one query.
func (s *store) issuesJSON(keys []string) []interface{} {
	subs := s.subCounts(keys)
	out := []interface{}{}
	for _, k := range keys {
		out = append(out, s.issueObj(s.foldItem(k), subs[k]))
	}
	return out
}

// subCounts is how many children each of keys has and how many of them are
// closed, as GitHub's sub_issues_summary counts them; a key with none is
// left out.
func (s *store) subCounts(keys []string) map[string][2]int {
	out := map[string][2]int{}
	kj, _ := json.Marshal(keys)
	rows, err := s.db.Query(`select parent, count(*), coalesce(sum(open = 0), 0) from item
		where parent in (select value from json_each(?)) group by parent`, string(kj))
	if err != nil {
		return out
	}
	defer rows.Close()
	for rows.Next() {
		var k string
		var c [2]int
		if rows.Scan(&k, &c[0], &c[1]) == nil {
			out[k] = c
		}
	}
	return out
}

// issueObj is issueJSON with the item's child counts given.
func (s *store) issueObj(f *fItem, sub [2]int) obj {
	labels := []interface{}{}
	states := stateLabels(f.labels)
	if sh, ok := shownStates[f.number]; ok {
		states = sh
	}
	for _, l := range f.labels {
		if !isStateWord(lword(l)) {
			labels = append(labels, obj{{"name", l}})
		}
	}
	for _, l := range states {
		labels = append(labels, obj{{"name", l}})
	}
	state, reason, closed := "open", interface{}(nil), interface{}(nil)
	if !f.open {
		state, reason, closed = "closed", nz(f.closeReason), ghTime(f.closedAt)
	}
	total, done := sub[0], sub[1]
	comments := 0
	for _, nt := range f.notes {
		if !nt.pending && nt.id != 0 && nt.hasTxt {
			comments++
		}
	}
	n, pn := strconv.FormatInt(f.number, 10), strconv.FormatInt(f.parent, 10)
	node, page, up := f.nodeID, "https://github.com/"+repo+"/issues/"+n, "https://api.github.com/repos/"+repo+"/issues/"+pn
	if local != nil {
		node, page, up = "local:"+f.key, repo+"#"+n, repo+"/issues/"+pn
	}
	o := obj{
		{"id", f.number}, {"node_id", node}, {"number", f.number}, {"html_url", page},
		{"title", f.title}, {"body", f.body}, {"state", state}, {"state_reason", reason}, {"labels", labels},
		{"comments", comments},
		{"created_at", ghTime(f.openedAt)}, {"updated_at", ghTime(f.updatedAt)}, {"closed_at", closed},
		{"sub_issues_summary", obj{{"total", total}, {"completed", done}}},
	}
	if f.parent > 0 {
		o = append(o, kv{"parent_issue_url", up})
	}
	if f.kind == "pr" {
		o = append(o, kv{"pull_request", obj{}})
	}
	return o
}

// issueList is the Issues listing, newest first, as GitHub orders it.
func (s *store) issueList(state string) []interface{} {
	rows, err := s.db.Query(`select id, open from item where number is not null order by number desc`)
	if err != nil {
		return nil
	}
	var keys []string
	for rows.Next() {
		var k string
		var open int
		rows.Scan(&k, &open)
		if state == "all" || (state == "closed") == (open == 0) {
			keys = append(keys, k)
		}
	}
	rows.Close()
	return s.issuesJSON(keys)
}

func (s *store) children(key string) []interface{} {
	rows, err := s.db.Query(`select id from item where parent = ? order by number`, key)
	if err != nil {
		return nil
	}
	var keys []string
	for rows.Next() {
		var k string
		rows.Scan(&k)
		keys = append(keys, k)
	}
	rows.Close()
	return s.issuesJSON(keys)
}

func (s *store) commentByID(id int64) map[string]interface{} {
	evID := eventByRef(s.db, s.remote, id)
	var item string
	if evID == "" || s.db.QueryRow(`select item from event where id = ?`, evID).Scan(&item) != nil {
		return nil
	}
	f := s.foldItem(item)
	nt := f.byEvent[evID]
	if nt == nil || !nt.hasTxt {
		return nil
	}
	return nt.commentJSON(repo, f.number)
}

// write appends events and refolds their items in one transaction; mk builds
// them inside it, so a number or an id it takes from the record is the next
// free one.
func (s *store) write(mk func(tx *sql.Tx) ([]*ev, error)) ([]*ev, error) {
	var evs []*ev
	err := s.tx(func(tx *sql.Tx) error {
		var err error
		if evs, err = mk(tx); err != nil {
			return err
		}
		fc := newFoldCache(tx, s.remote)
		done := map[string]bool{}
		for _, e := range evs {
			if e.origin == "" {
				e.origin = s.instance
			}
			if e.actor == "" {
				e.actor = localActor()
			}
			if err := insertEvent(tx, e); err != nil {
				return err
			}
		}
		for _, e := range evs {
			if !done[e.item] {
				done[e.item] = true
				if err := fc.write(e.item); err != nil {
					return err
				}
			}
		}
		return fixKeys(tx)
	})
	return evs, err
}

// errFull is a link to a parent that has missionCap sub-issues, which
// GitHub refuses too: a local record keeps its limit, so it stays movable.
var errFull = errors.New("the parent has 100 sub-issues")

// errHasParent is a link of an Issue that has another parent: GitHub gives
// an Issue one.
var errHasParent = errors.New("the Issue has another parent")

// full says whether parent n has missionCap sub-issues, closed ones
// included, as the write's transaction reads it.
func (s *store) full(tx *sql.Tx, n int64) (bool, error) {
	var c int
	err := tx.QueryRow(`select count(*) from item where parent = (select id from item where number = ?)`, n).Scan(&c)
	return c >= missionCap, err
}

func errOrFull(err error) error {
	if err != nil {
		return err
	}
	return errFull
}

func writeFailed(err error) ([]byte, int) {
	if isBusy(err) {
		return []byte("the local record is busy (another coord is writing it); nothing written"), 503
	}
	return []byte("cannot write the local record: " + err.Error()), 500
}

func (s *store) openItem(b map[string]interface{}) ([]byte, int) {
	t, _ := b["title"].(string)
	body, _ := b["body"].(string)
	if t == "" {
		return nil, 422
	}
	labels := []string{}
	for _, l := range dStrs(b, "labels") {
		labels = append(labels, l)
	}
	var n int64
	evs, err := s.write(func(tx *sql.Tx) ([]*ev, error) {
		if err := tx.QueryRow(`select coalesce(max(number), 0) + 1 from item`).Scan(&n); err != nil {
			return nil, err
		}
		now := ghTime(nowMS())
		d := map[string]interface{}{"number": n, "title": t, "body": body, "kind": "issue", "labels": labels,
			"state": "open", "created_at": now, "updated_at": now}
		// issue-new names its parent in the same event (§4); the sub-issue
		// call that follows finds it there.
		if cmdName == "issue-new" && parent != "" {
			p, _ := strconv.ParseInt(parent, 10, 64)
			if full, err := s.full(tx, p); err != nil || full {
				return nil, errOrFull(err)
			}
			d["parent"] = p
		}
		e := &ev{id: newULID(), kind: "item.open", data: d}
		e.item = e.id
		return []*ev{e}, nil
	})
	if errors.Is(err, errFull) {
		return nil, 422
	}
	if err != nil {
		return writeFailed(err)
	}
	return js(s.issueJSON(s.foldItem(evs[0].item))), 0
}

// addNote writes a comment: a state.set for coord state's note, else a
// note.add. Its id is the record's next comment id.
func (s *store) addNote(f *fItem, b map[string]interface{}) ([]byte, int) {
	text, ok := b["body"].(string)
	if !ok || text == "" {
		return nil, 422
	}
	before := stateLabels(f.labels)
	var e *ev
	_, err := s.write(func(tx *sql.Tx) ([]*ev, error) {
		var id int64
		if err := tx.QueryRow(`select coalesce(max(cast(json_extract(data, '$.id') as integer)), 0) + 1 from event
			where kind in ('note.add', 'state.set')`).Scan(&id); err != nil {
			return nil, err
		}
		now := ghTime(nowMS())
		d := map[string]interface{}{"text": text, "id": id, "created_at": now, "updated_at": now}
		kind := "note.add"
		if h := heading(text); h != nil && keySet {
			d["key"] = *h
		}
		if cmdName == "state" && stateWord != "" {
			kind, d["state"] = "state.set", stateWord
		}
		e = &ev{id: newULID(), item: f.key, kind: kind, actor: hfieldOr(text, "Actor"), data: d}
		return []*ev{e}, nil
	})
	if err != nil {
		return writeFailed(err)
	}
	after := s.foldItem(f.key)
	if _, held := shownStates[f.number]; !held && !sameSet(before, stateLabels(after.labels)) {
		shownStates[f.number] = before
	}
	return js(after.byEvent[e.id].commentJSON(repo, f.number)), 0
}

func hfieldOr(text, k string) string {
	if v := hfield(headerLines(text), k); v != nil {
		return *v
	}
	return ""
}

func sameSet(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	x := append([]string{}, a...)
	y := append([]string{}, b...)
	sort.Strings(x)
	sort.Strings(y)
	for i := range x {
		if x[i] != y[i] {
			return false
		}
	}
	return true
}

// stateOp moves a state label this command is moving: the labels it shows
// change, and once they match the record's the Issue reads as the record.
// It reports false when the Issue shows no such held labels.
func stateOp(f *fItem, name string, add bool) (ok, held bool) {
	sh, held := shownStates[f.number]
	if !held {
		return false, false
	}
	has := false
	for _, l := range sh {
		if l == name {
			has = true
		}
	}
	if add {
		if !has {
			sh = append(sh, name)
		}
	} else {
		if !has {
			return false, true
		}
		sh = without(sh, name)
	}
	if sameSet(sh, stateLabels(f.labels)) {
		delete(shownStates, f.number)
	} else {
		shownStates[f.number] = sh
	}
	return true, true
}

func (s *store) addLabels(f *fItem, b map[string]interface{}) ([]byte, int) {
	var add []string
	for _, l := range dStrs(b, "labels") {
		if isStateWord(lword(l)) {
			if _, held := stateOp(f, l, true); held {
				continue
			}
		}
		has := false
		for _, x := range f.labels {
			if x == l {
				has = true
			}
		}
		if !has {
			add = append(add, l)
		}
	}
	if len(add) > 0 {
		if _, err := s.write(func(*sql.Tx) ([]*ev, error) {
			return []*ev{{id: newULID(), item: f.key, kind: "item.edit", data: map[string]interface{}{"labels_add": add}}}, nil
		}); err != nil {
			return writeFailed(err)
		}
		f = s.foldItem(f.key)
	}
	return js(s.issueJSON(f).get("labels")), 0
}

func (s *store) removeLabel(f *fItem, name string) ([]byte, int) {
	if isStateWord(lword(name)) {
		if ok, held := stateOp(f, name, false); held {
			if !ok {
				return nil, 404
			}
			return js([]interface{}{}), 0
		}
		// coord close takes the state labels off an open Issue just before
		// it closes it, and the close clears the state (§4).
		if cmdName == "close" && f.open {
			shownStates[f.number] = stateLabels(f.labels)
			if ok, _ := stateOp(f, name, false); !ok {
				delete(shownStates, f.number)
				return nil, 404
			}
			return js([]interface{}{}), 0
		}
	}
	has := false
	for _, x := range f.labels {
		if x == name {
			has = true
		}
	}
	if !has {
		return nil, 404
	}
	if _, err := s.write(func(*sql.Tx) ([]*ev, error) {
		return []*ev{{id: newULID(), item: f.key, kind: "item.edit", data: map[string]interface{}{"labels_remove": []string{name}}}}, nil
	}); err != nil {
		return writeFailed(err)
	}
	return js([]interface{}{}), 0
}

func (s *store) patchItem(f *fItem, b map[string]interface{}) ([]byte, int) {
	var e *ev
	switch {
	case b["state"] == "closed":
		r, _ := b["state_reason"].(string)
		if r == "" {
			r = "completed"
		}
		e = &ev{kind: "item.close", data: map[string]interface{}{"reason": r}}
	case b["state"] == "open":
		e = &ev{kind: "item.reopen", data: map[string]interface{}{}}
	case b["body"] != nil:
		body, _ := b["body"].(string)
		e = &ev{kind: "body.revise", data: map[string]interface{}{"body": body, "base": f.bodyE}}
	case b["title"] != nil:
		t, _ := b["title"].(string)
		e = &ev{kind: "item.edit", data: map[string]interface{}{"title": t}}
	default:
		return nil, 422
	}
	e.id, e.item = newULID(), f.key
	_, err := s.write(func(tx *sql.Tx) ([]*ev, error) {
		if e.kind == "body.revise" {
			// The body this command read must still be the record's.
			seen, read := bodySeen[f.number]
			var now string
			tx.QueryRow(`select body_event from item where id = ?`, f.key).Scan(&now)
			if read && now != seen {
				return nil, errStaleBody
			}
			e.data["base"] = now
		}
		return []*ev{e}, nil
	})
	if errors.Is(err, errStaleBody) {
		errf("coord: the body of #%d changed after this command read it (another writer edited it); nothing written: read it and run again\n", f.number)
		exit(3)
	}
	if err != nil {
		return writeFailed(err)
	}
	return js(s.issueJSON(s.foldItem(f.key))), 0
}

// adopt makes the Issue whose id (in a local record, its number) the body
// names a sub-issue of f.
func (s *store) adopt(f *fItem, b map[string]interface{}) ([]byte, int) {
	n, ok := num(b["sub_issue_id"])
	if !ok {
		return nil, 422
	}
	child := s.itemByNumber(int64(n))
	if child == nil {
		return nil, 404
	}
	// The child's parent and the Mission's count are read in the write's
	// own transaction, so of two writers only one links it, once.
	if _, err := s.write(func(tx *sql.Tx) ([]*ev, error) {
		var p sql.NullString
		if err := tx.QueryRow(`select parent from item where id = ?`, child.key).Scan(&p); err != nil {
			return nil, err
		}
		switch {
		case p.String == f.key:
			return nil, nil
		case p.String != "":
			return nil, errHasParent
		}
		if full, err := s.full(tx, f.number); err != nil || full {
			return nil, errOrFull(err)
		}
		return []*ev{{id: newULID(), item: child.key, kind: "item.edit", data: map[string]interface{}{"parent": f.number}}}, nil
	}); errors.Is(err, errFull) || errors.Is(err, errHasParent) {
		return nil, 422
	} else if err != nil {
		return writeFailed(err)
	}
	return js(s.issueJSON(s.foldItem(f.key))), 0
}

// mediaDir is where a local record keeps the files coord store keeps:
// media/<sha256>.<ext> beside the record.
func (s *store) mediaDir() string { return filepath.Join(filepath.Dir(s.path), "media") }

// storeMedia keeps b as media/<name> beside the local record, or finds it
// there. It returns the link, relative to the record.
func storeMedia(name string, b []byte) (string, error) {
	dir := local.mediaDir()
	p := filepath.Join(dir, name)
	if have, err := os.ReadFile(p); err == nil {
		if sha256Hex(have) != sha256Hex(b) {
			return "", fmt.Errorf("media/%s in %s holds other content", name, dir)
		}
		fmt.Printf("media/%s is already in %s\n", name, dir)
		return "media/" + name, nil
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", fmt.Errorf("cannot create %s (%v)", dir, err)
	}
	st, _ := os.Stat(filepath.Dir(dir))
	if st != nil && groupShared(st) {
		// A record shared with a group (§9.3) shares its files.
		os.Chmod(dir, 0o2770|os.ModeSetgid)
	}
	tmp, err := os.CreateTemp(dir, ".coord-store.")
	if err != nil {
		return "", fmt.Errorf("cannot write in %s", dir)
	}
	addScratch(tmp.Name())
	_, werr := tmp.Write(b)
	cerr := tmp.Close()
	if werr != nil || cerr != nil {
		return "", fmt.Errorf("cannot write media/%s in %s", name, dir)
	}
	mode := os.FileMode(0o600)
	if st != nil && groupShared(st) {
		mode = 0o660
	}
	os.Chmod(tmp.Name(), mode)
	if err := os.Rename(tmp.Name(), p); err != nil {
		return "", fmt.Errorf("cannot write media/%s in %s", name, dir)
	}
	if have, err := os.ReadFile(p); err != nil || sha256Hex(have) != sha256Hex(b) {
		return "", fmt.Errorf("media/%s did not read back as written", name)
	}
	fmt.Printf("stored media/%s in %s\n", name, dir)
	return "media/" + name, nil
}

var _ = json.Number("")
