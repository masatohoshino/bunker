package main

import (
	"crypto/rand"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"time"

	_ "modernc.org/sqlite" // the SQLite driver, pure Go
)

// The local cache of the record (store spec v1, Mission #503). With GitHub,
// GitHub is the record: this SQLite file is a cache that can be deleted and
// rebuilt from it at any time, plus an outbox of the writes made while GitHub
// could not be reached. It grants no authority.

const (
	schemaVersion  = 1 // event, the *_ref tables, outbox, sync_mark
	derivedVersion = 5 // fold rules, parsing and normalization of item, note, link, context_entry, and the search index
)

// version is the bunker release, set by tools/build-coord.
var version = "dev"

const schemaSQL = `
create table meta(key text primary key, value text not null);
create table event(
  seq    integer primary key,
  id     text not null unique,
  item   text not null,
  kind   text not null,
  actor  text not null,
  origin text not null,
  at     text not null,
  data   text not null);
create index event_item on event(item, seq);
create table remote_ref(event text not null, remote text not null, ref text not null,
  primary key(event, remote));
create index remote_ref_ref on remote_ref(remote, ref);
create table item_ref(item text not null, remote text not null, number integer not null, node_id text not null,
  primary key(item, remote), unique(remote, node_id));
create table outbox(event text primary key references event(id), tries integer not null default 0,
  last_error text, next_at text, holder text, held_until text);
create table sync_mark(remote text not null, stream text not null, mark text, etag text,
  primary key(remote, stream));
create table item(id text primary key, number integer, kind text not null,
  title text not null, body text not null, body_event text not null,
  parent text, labels text not null,
  state text, state_event text, due text,
  open integer not null, close_reason text,
  opened_at text not null, updated_at text not null, closed_at text,
  pending integer not null default 0,
  search text not null);
create unique index item_number on item(number);
create table note(event text primary key, item text not null, at text not null, actor text not null,
  marker_kind text, run text, heading text, headers text not null,
  login text, app text,
  text text, edited_at text, search text not null);
create index note_item on note(item, at);
create table link(src text not null, dst text not null, kind text not null,
  primary key(src, dst, kind));
create table context_entry(path text primary key, sha text not null, title text, type text,
  status text, text text not null, search text not null);
`

// A note's text is, unless an edit changed it, the text of the event that
// added it, which event.data already holds: note.text is then NULL rather
// than a second copy, and every query reads the text through noteText. NULL,
// not "", since an edit can empty a note, and a query that read note.text
// alone gets NULL, which no string takes, instead of an empty text.

// noteText is the SQL for the text of the note row n.
func noteText(n string) string {
	return `coalesce(` + n + `.text, (select json_extract(ne.data, '$.text') from event ne where ne.id = ` + n + `.event))`
}

// noteTextValue is the SQL a fold writes note.text with, taking the text and
// the note's event: NULL when json_extract gives that very text back from
// the event, so noteText reads what was written.
const noteTextValue = `nullif(?, (select json_extract(data, '$.text') from event where id = ?))`

// indexSQL adds the indexes that keep lookups from growing with the record:
// an item's children and their count (item_parent), a local record's next
// comment id and a comment found by its id (event_comment_id), and the newest
// decisions (note_decided). Every open runs it, so a file an earlier coord
// made gets them; they change no row, so neither version changes, and an
// earlier coord reads the file and keeps them up to date as it writes.
const indexSQL = `
create index if not exists item_parent on item(parent, open);
create index if not exists event_comment_id on event(cast(json_extract(data, '$.id') as integer))
  where kind in ('note.add', 'state.set');
create index if not exists note_decided on note(at) where json_extract(headers, '$."Decided-by"') is not null;
`

// The search index (store spec §8.3): one FTS5 trigram index over the search
// column of items, notes and context entries, kept by triggers. A document's
// rowid in it is its row's rowid times 4, plus 0 for an item, 1 for a note
// and 2 for a context entry. It holds no text of its own (contentless). It
// has two columns, ti (the title) and bo (the rest), so find's bm25 weighs a
// title match above a body match: an item's or a context entry's search
// column is its title, a line break and its body, and a note has no title.
// Each column is indexed with two spaces after it, so every character starts
// a trigram and a column's token count is its length in characters: a term of
// one or two characters is found, and counted for its score, through the
// trigrams it starts (search_vocab, search_inst), and a longer one as the
// phrase of its trigrams. Query terms never hold white space, so the padding
// never matches one. Beside it, search_doc holds what ranking needs of each
// document (its item, or empty for a context entry; its time, or a context
// entry's verified date; its length), so a
// common term's thousands of matches are ranked without reading their rows.
// Both are derived: a derived-version change rebuilds them.
const searchDropSQL = `
drop trigger if exists item_search_i;
drop trigger if exists item_search_d;
drop trigger if exists item_search_u;
drop trigger if exists note_search_i;
drop trigger if exists note_search_d;
drop trigger if exists note_search_u;
drop trigger if exists context_search_i;
drop trigger if exists context_search_d;
drop trigger if exists context_search_u;
drop table if exists search_vocab;
drop table if exists search_inst;
drop table if exists search_doc;
drop table if exists search_fts;
`

// searchSQL fills a template: TI(x) and BO(x) are the ti and bo columns of a
// search column x holding a title, a line break and a body; VER(x) is the
// verified date in a context entry's text x.
func searchSQL(t string) string {
	t = regexp.MustCompile(`TI\((\w+\.\w+)\)`).ReplaceAllString(t, "substr($1, 1, instr($1, char(10)) - 1) || '  '")
	t = regexp.MustCompile(`BO\((\w+\.\w+)\)`).ReplaceAllString(t, "substr($1, instr($1, char(10)) + 1) || '  '")
	return regexp.MustCompile(`VER\((\w+\.\w+)\)`).ReplaceAllString(t,
		"case when instr($1, char(10) || 'verified:') > 0 then substr(trim(substr($1, instr($1, char(10) || 'verified:') + 10, 40), ' \"'), 1, 10) else '' end")
}

var searchCreateSQL = searchSQL(`
create virtual table search_fts using fts5(ti, bo, content='', contentless_delete=1, tokenize='trigram case_sensitive 1');
create virtual table search_vocab using fts5vocab(search_fts, 'row');
create virtual table search_inst using fts5vocab(search_fts, 'instance');
create table search_doc(rid integer primary key, item text not null, at text not null, len integer not null);
create trigger item_search_i after insert on item when new.kind != 'pr' begin
  insert into search_fts(rowid, ti, bo) values(new.rowid*4, TI(new.search), BO(new.search));
  insert into search_doc values(new.rowid*4, new.id, new.updated_at, length(new.search) - 1); end;
create trigger item_search_d after delete on item when old.kind != 'pr' begin
  delete from search_fts where rowid = old.rowid*4;
  delete from search_doc where rid = old.rowid*4; end;
create trigger item_search_u after update of search, kind, updated_at on item begin
  delete from search_fts where rowid = old.rowid*4 and old.kind != 'pr';
  delete from search_doc where rid = old.rowid*4;
  insert into search_fts(rowid, ti, bo) select new.rowid*4, TI(new.search), BO(new.search) where new.kind != 'pr';
  insert into search_doc select new.rowid*4, new.id, new.updated_at, length(new.search) - 1 where new.kind != 'pr'; end;
create trigger note_search_i after insert on note begin
  insert into search_fts(rowid, ti, bo) values(new.rowid*4+1, '', new.search || '  ');
  insert into search_doc values(new.rowid*4+1, new.item, new.at, length(new.search)); end;
create trigger note_search_d after delete on note begin
  delete from search_fts where rowid = old.rowid*4+1;
  delete from search_doc where rid = old.rowid*4+1; end;
create trigger note_search_u after update of search, item, at on note begin
  delete from search_fts where rowid = old.rowid*4+1;
  delete from search_doc where rid = old.rowid*4+1;
  insert into search_fts(rowid, ti, bo) values(new.rowid*4+1, '', new.search || '  ');
  insert into search_doc values(new.rowid*4+1, new.item, new.at, length(new.search)); end;
create trigger context_search_i after insert on context_entry begin
  insert into search_fts(rowid, ti, bo) values(new.rowid*4+2, TI(new.search), BO(new.search));
  insert into search_doc values(new.rowid*4+2, '', VER(new.text), length(new.search) - 1); end;
create trigger context_search_d after delete on context_entry begin
  delete from search_fts where rowid = old.rowid*4+2;
  delete from search_doc where rid = old.rowid*4+2; end;
create trigger context_search_u after update of search, text on context_entry begin
  delete from search_fts where rowid = old.rowid*4+2;
  delete from search_doc where rid = old.rowid*4+2;
  insert into search_fts(rowid, ti, bo) values(new.rowid*4+2, TI(new.search), BO(new.search));
  insert into search_doc values(new.rowid*4+2, '', VER(new.text), length(new.search) - 1); end;
`)

// searchFillSQL indexes every row at once, after a rebuild has folded them
// with the index dropped: FTS5 flushes at each statement, so the triggers
// would flush once per row.
var searchFillSQL = searchSQL(`
insert into search_fts(rowid, ti, bo) select i.rowid*4, TI(i.search), BO(i.search) from item i where i.kind != 'pr';
insert into search_doc select i.rowid*4, i.id, i.updated_at, length(i.search) - 1 from item i where i.kind != 'pr';
insert into search_fts(rowid, ti, bo) select n.rowid*4+1, '', n.search || '  ' from note n;
insert into search_doc select n.rowid*4+1, n.item, n.at, length(n.search) from note n;
insert into search_fts(rowid, ti, bo) select c.rowid*4+2, TI(c.search), BO(c.search) from context_entry c;
insert into search_doc select c.rowid*4+2, '', VER(c.text), length(c.search) - 1 from context_entry c;
`)

// The tables the derived version covers; a mismatch rebuilds them from event.
var derivedTables = []string{"item", "note", "link", "context_entry"}

type store struct {
	db       *sql.DB
	path     string // the file, or "" for an in-memory cache
	where    string // "dir" (the bunker directory or BUNKER_DB), "tmp" or "memory"
	remote   string // github:owner/name, lower case
	instance string
	synced   string // when the last sync completed, "" for never

	// A local record (local.go): its mode (local or moved), name, the remote
	// it moves to, and whether that move is done.
	mode, name, target string
	done               bool

	upgraded bool // this run upgraded the file's derived layer (upgradeDerived)
}

// querier is a connection or an open transaction. With one connection, a
// query inside a transaction must go through that transaction.
type querier interface {
	Exec(string, ...interface{}) (sql.Result, error)
	Query(string, ...interface{}) (*sql.Rows, error)
	QueryRow(string, ...interface{}) *sql.Row
}

var cache *store

var errNewerSchema = errors.New("newer schema")

// errOlderQueued: a cache of an older schema still holds queued writes, which
// a rebuild would lose.
var errOlderQueued = errors.New("queued writes in a cache of an older coord")

// dataDir is BUNKER_DIR, else the platform's bunker data directory, as the
// launcher finds it.
func dataDir() string {
	if d := os.Getenv("BUNKER_DIR"); d != "" {
		return d
	}
	home, _ := os.UserHomeDir()
	switch runtime.GOOS {
	case "darwin":
		return filepath.Join(home, "Library", "Application Support", "bunker")
	case "windows":
		if d := os.Getenv("LOCALAPPDATA"); d != "" {
			return filepath.Join(d, "bunker")
		}
		return filepath.Join(home, "AppData", "Local", "bunker")
	}
	if d := os.Getenv("XDG_DATA_HOME"); d != "" {
		return filepath.Join(d, "bunker")
	}
	return filepath.Join(home, ".local", "share", "bunker")
}

// cacheName is the file name of the cache of an OWNER/NAME repository.
func cacheName(r string) string {
	o, n := r, r
	if i := strings.Index(r, "/"); i >= 0 {
		o, n = r[:i], r[i+1:]
	}
	return "github-" + asciiLower(o) + "-" + asciiLower(n) + ".db"
}

// cachePath is where the cache of r lives: BUNKER_DB, else the bunker
// directory.
func cachePath(r string) string {
	if cacheFile != "" {
		return cacheFile
	}
	if p := os.Getenv("BUNKER_DB"); p != "" {
		return p
	}
	return filepath.Join(dataDir(), cacheName(r))
}

// tmpCacheDir is the per-session fallback: $TMPDIR (a per-session one where
// the harness sets it), in a directory of this OS user.
func tmpCacheDir() string {
	u := "user"
	if id := os.Getuid(); id >= 0 {
		u = strconv.Itoa(id)
	}
	return filepath.Join(os.TempDir(), "bunker-"+u)
}

// openCache opens the cache of repo, falling back to $TMPDIR and then to an
// in-memory cache built for this run. It returns nil when no cache can serve
// this repository (one written by a newer coord stops the command instead).
func openCache(r string) *store {
	remote := "github:" + asciiLower(r)
	p := cachePath(r)
	s, err := tryOpen(p, remote)
	if err == nil {
		s.where = "dir"
		s.keepLogin()
		return s
	}
	if errors.Is(err, errNewerSchema) {
		die("the cache " + p + " was written by a newer coord; update bunker (nothing written)")
	}
	if errors.Is(err, errOlderQueued) {
		die("queued writes in a cache of an older coord (" + p + "); run that coord's push first (nothing written)")
	}
	if errors.Is(err, errOtherRemote) {
		warn("the cache " + p + " holds another repository; reading " + r + " from GitHub without a cache")
		return nil
	}
	if isBusy(err) {
		// Another coord holds the file past the busy timeout: a cache in
		// $TMPDIR would hide this one's queued writes from the next command.
		die("the cache " + p + " is busy (another coord is opening it); run this again (nothing written)")
	}
	if codexSandboxBlocked(filepath.Dir(p)) {
		// A cache in $TMPDIR would queue writes no later command sends.
		codexSandboxStop("cannot use the cache "+p+" ("+err.Error()+")", filepath.Dir(p))
	}
	first := err
	tp := filepath.Join(tmpCacheDir(), cacheName(r))
	if s, err = tryOpen(tp, remote); err == nil {
		s.where = "tmp"
		warn("cannot use the cache " + p + " (" + first.Error() + "); using " + tp + " for this session")
		s.keepLogin()
		return s
	}
	if s, err = tryOpen("", remote); err == nil {
		s.where = "memory"
		warn("cannot use the cache " + p + " (" + first.Error() + ") or one in $TMPDIR; using an in-memory cache, which costs a full sync on every command")
		s.keepLogin()
		return s
	}
	warn("cannot open any cache (" + err.Error() + "); reading GitHub directly")
	return nil
}

var errOtherRemote = errors.New("the cache holds another repository")

func tryOpen(p, remote string) (*store, error) {
	s := &store{path: p, remote: remote}
	if err := s.open(true, s.prepare); err != nil {
		return nil, err
	}
	return s, nil
}

// open opens s.path (a new file when create is set) and runs prep on it.
func (s *store) open(create bool, prep func() error) error {
	p := s.path
	dsn := ":memory:"
	if p != "" {
		if err := os.MkdirAll(filepath.Dir(p), 0o700); err != nil {
			return err
		}
		flags := os.O_RDWR
		if create {
			flags |= os.O_CREATE
		}
		f, err := os.OpenFile(p, flags, 0o600)
		if err != nil {
			return err
		}
		f.Close()
		dsn = p
	}
	// recursive_triggers is a safeguard for the search index: if an INSERT
	// OR REPLACE ever removed a row, the row would fire its delete trigger.
	// No write relies on it today: fold deletes an item, its notes and
	// links before it inserts them again.
	// journal_size_limit: once a checkpoint has copied the WAL back, the
	// file is cut to SQLite's automatic checkpoint size (1000 pages of 4096
	// bytes), not left at the largest write it held, which the next command
	// would read again; closeStores removes it at exit.
	dsn += "?_pragma=busy_timeout(5000)&_pragma=journal_mode(WAL)&_pragma=foreign_keys(1)&_pragma=synchronous(NORMAL)&_pragma=recursive_triggers(1)&_pragma=journal_size_limit(4096000)&_txlock=immediate"
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return err
	}
	db.SetMaxOpenConns(1)
	s.db = db
	openDBs = append(openDBs, db)
	// busy_timeout does not cover the lock a first connection takes to turn a
	// new file to WAL, so another process creating the cache at the same
	// moment answers SQLITE_BUSY at once: retry for as long as the timeout
	// promises, rather than leave the shared cache.
	// While a compaction runs (compact), the coord running it holds the
	// file for longer than the timeout on a large record: wait it out.
	start := time.Now()
	for wait := start.Add(openWait); ; {
		err = prep()
		if err == nil || !isBusy(err) {
			break
		}
		if s.compactRunning() {
			wait = start.Add(s.compactWait())
		}
		if time.Now().After(wait) {
			break
		}
		time.Sleep(50 * time.Millisecond)
	}
	if err != nil {
		db.Close()
		return err
	}
	// Without it every fold is a whole one (foldCache.changed).
	db.Exec(foldChangedSQL)
	s.compact()
	return nil
}

// openDBs are the databases this run opened, which closeStores closes.
var openDBs []*sql.DB

// closeStores closes every database at exit: the last connection to a file
// copies its WAL back and removes it, so no WAL is left between commands.
// A connection still in use (exit inside a transaction) stays open, and its
// write is rolled back as before.
func closeStores() {
	for _, db := range openDBs {
		db.Close()
	}
	openDBs = nil
}

// compact runs once after an upgrade (upgradeDerived): it merges the search
// index, which the writes since its last rebuild left in many segments, and
// gives back the pages the upgrade freed. Each step is its own transaction
// and safe to run again; the mark, the time of the upgrade, stays until
// both are done. It needs about twice the file's size free on disk for a
// moment: the WAL and VACUUM's copy.
//
// The coord that upgraded the file runs it. Another one that finds it due
// runs it only once the mark is older than compactWait, the upgrading coord
// having stopped before it was done, and only if no coord holds the file;
// until it is done, that coord's open and writes wait for the file. One
// that fails for a reason other than a held file (a full disk) moves the
// mark a day ahead, so that at most one command a day pays for another
// try, and every command until then works as without a mark.
func (s *store) compact() {
	at, due := s.compactMark()
	if !due {
		return
	}
	now := time.Now()
	if !s.upgraded {
		switch {
		case now.Before(at):
			return
		case now.Sub(at) < s.compactWait():
			s.db.Exec(`pragma busy_timeout = ` + strconv.FormatInt(s.compactWait().Milliseconds(), 10))
			return
		}
		s.db.Exec(`pragma busy_timeout = 0`)
	}
	_, err := s.db.Exec(`insert into search_fts(search_fts) values('optimize')`)
	if err == nil {
		_, err = s.db.Exec(`vacuum`)
	}
	s.db.Exec(`pragma busy_timeout = 5000`)
	switch {
	case err == nil:
		s.db.Exec(`delete from meta where key = 'compact'`)
	case !isBusy(err):
		metaSet(s.db, "compact", now.Add(compactRetry).UTC().Format("2006-01-02T15:04:05.000Z"))
	}
}

// compactRetry is how long a failed compaction waits before the next try.
const compactRetry = 24 * time.Hour

// compactMark is the time of the file's compaction mark, and whether it has
// one; a mark that is not a time reads as long past.
func (s *store) compactMark() (time.Time, bool) {
	if s.path == "" {
		return time.Time{}, false
	}
	m := metaGet(s.db, "compact")
	if m == "" {
		return time.Time{}, false
	}
	t, _ := time.Parse(time.RFC3339, m)
	return t, true
}

// compactRunning says a compaction is most likely running in another coord:
// the mark is younger than compactWait.
func (s *store) compactRunning() bool {
	at, due := s.compactMark()
	return due && !time.Now().Before(at) && time.Since(at) < s.compactWait()
}

// compactWait is how long a coord waits for a compaction another runs: at
// least openWait, and three times what one took where it was measured,
// about 130 MB a second (1.4 GB in 11 seconds, 150 MB in 1).
func (s *store) compactWait() time.Duration {
	d := openWait
	if fi, err := os.Stat(s.path); err == nil {
		if c := time.Duration(fi.Size()/(130<<20/3)) * time.Second; c > d {
			d = c
		}
	}
	return d
}

// openWait is how long opening a cache waits for another process's lock.
const openWait = 5 * time.Second

func isBusy(err error) bool {
	m := err.Error()
	return strings.Contains(m, "SQLITE_BUSY") || strings.Contains(m, "database is locked")
}

func metaGet(q querier, k string) string {
	var v string
	if q.QueryRow(`select value from meta where key = ?`, k).Scan(&v) != nil {
		return ""
	}
	return v
}

func metaSet(q querier, k, v string) error {
	_, err := q.Exec(`insert into meta(key, value) values(?, ?) on conflict(key) do update set value = excluded.value`, k, v)
	return err
}

// prepare creates the schema of a new cache, migrates an older one (for a
// cache: delete and resync), refuses a newer one, and rebuilds the derived
// layer when its version differs.
func (s *store) prepare() error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var n int
	if err := tx.QueryRow(`select count(*) from sqlite_master where type = 'table' and name = 'meta'`).Scan(&n); err != nil {
		return err
	}
	sv := 0
	if n > 0 {
		sv, _ = strconv.Atoi(metaGet(tx, "schema_version"))
	}
	switch {
	case sv > schemaVersion:
		return errNewerSchema
	case n > 0 && sv < schemaVersion:
		// An older cache: GitHub holds the record, so it is rebuilt from
		// there; but not its queued writes, which only that coord can send.
		var queued int
		if tx.QueryRow(`select count(*) from outbox`).Scan(&queued) == nil && queued > 0 {
			return errOlderQueued
		}
		// The search index first: its own tables, listed before it once a
		// VACUUM has rewritten the file, cannot go before it.
		if _, err := tx.Exec(searchDropSQL); err != nil {
			return err
		}
		rows, err := tx.Query(`select name from sqlite_master where type = 'table' and name not like 'sqlite_%'`)
		if err != nil {
			return err
		}
		var drops []string
		for rows.Next() {
			var name string
			if err := rows.Scan(&name); err != nil {
				rows.Close()
				return err
			}
			drops = append(drops, name)
		}
		rows.Close()
		if err := rows.Err(); err != nil {
			return err
		}
		for _, t := range drops {
			if _, err := tx.Exec(`drop table if exists "` + t + `"`); err != nil {
				return err
			}
		}
		n = 0
	}
	if n == 0 {
		if _, err := tx.Exec(schemaSQL + searchCreateSQL); err != nil {
			return err
		}
		for _, kv := range [][2]string{
			{"schema_version", strconv.Itoa(schemaVersion)},
			{"derived_version", strconv.Itoa(derivedVersion)},
			{"instance", newULID()},
			{"mode", "github"},
			{"remote", s.remote},
			{"created_at", nowMS()},
		} {
			if err := metaSet(tx, kv[0], kv[1]); err != nil {
				return err
			}
		}
	}
	if r := metaGet(tx, "remote"); r != s.remote {
		return errOtherRemote
	}
	if _, err := tx.Exec(commitDetailSQL); err != nil {
		return err
	}
	s.instance = metaGet(tx, "instance")
	if dv, _ := strconv.Atoi(metaGet(tx, "derived_version")); dv != derivedVersion {
		if dv > derivedVersion {
			return errNewerSchema
		}
		if err := s.upgradeDerived(tx, dv); err != nil {
			return err
		}
	}
	if _, err := tx.Exec(indexSQL); err != nil {
		return err
	}
	tx.QueryRow(`select mark from sync_mark where remote = ? and stream = 'synced'`, s.remote).Scan(&s.synced)
	return tx.Commit()
}

// upgradeDerived brings the derived layer of a file an earlier coord wrote,
// at derived version dv, to this one. From 4 only note.text changed: the
// copies of event texts are cleared in place, under a second on a record of
// 880 items, where a rebuild takes ten and holds every other coord's write
// off the file meanwhile. An older version is rebuilt. Either way the file
// is compacted once the transaction is in (compact).
func (s *store) upgradeDerived(tx *sql.Tx, dv int) error {
	if err := relaxNoteText(tx); err != nil {
		return err
	}
	if dv == 4 {
		if _, err := tx.Exec(`update note set text = null
			where text = (select json_extract(e.data, '$.text') from event e where e.id = note.event)`); err != nil {
			return err
		}
	} else if err := rebuildDerived(tx, s.remote); err != nil {
		return err
	}
	if err := metaSet(tx, "derived_version", strconv.Itoa(derivedVersion)); err != nil {
		return err
	}
	s.upgraded = true
	return metaSet(tx, "compact", nowMS())
}

// relaxNoteText lets note.text of a file made before derived version 5 be
// NULL: SQLite changes no stored row for it, so the table's definition is
// edited as its documentation describes for removing a NOT NULL constraint
// (lang_altertable.html, "Making Other Kinds Of Table Schema Changes"):
// in the transaction, with the schema version raised so every connection
// reads the definition again.
func relaxNoteText(tx *sql.Tx) error {
	const notNull, null = "text text not null, edited_at", "text text, edited_at"
	var def string
	if err := tx.QueryRow(`select sql from sqlite_master where type = 'table' and name = 'note'`).Scan(&def); err != nil {
		return err
	}
	if !strings.Contains(def, notNull) {
		return nil
	}
	var v int
	if err := tx.QueryRow(`pragma schema_version`).Scan(&v); err != nil {
		return err
	}
	for _, q := range []string{
		`pragma writable_schema = on`,
		`update sqlite_master set sql = replace(sql, '` + notNull + `', '` + null + `') where type = 'table' and name = 'note'`,
		`pragma schema_version = ` + strconv.Itoa(v+1),
		`pragma writable_schema = off`,
	} {
		if _, err := tx.Exec(q); err != nil {
			return err
		}
	}
	return nil
}

// rebuildDerived refolds every item from its events and rebuilds the search
// index. context_entry is not folded from events: its rows keep their text,
// and their parsed fields and search column are derived from it again, so a
// rebuild needs no network.
func rebuildDerived(tx *sql.Tx, remote string) error {
	if _, err := tx.Exec(searchDropSQL); err != nil {
		return err
	}
	for _, t := range derivedTables {
		if t == "context_entry" {
			continue
		}
		if _, err := tx.Exec(`delete from ` + t); err != nil {
			return err
		}
	}
	if err := rederiveContext(tx); err != nil {
		return err
	}
	rows, err := tx.Query(`select distinct item from event`)
	if err != nil {
		return err
	}
	var items []string
	for rows.Next() {
		var k string
		rows.Scan(&k)
		items = append(items, k)
	}
	rows.Close()
	fc := newFoldCache(tx, remote)
	for _, k := range items {
		if err := fc.write(k); err != nil {
			return err
		}
	}
	// An item folded before its parent or a linked item holds "#N".
	if err := fixKeys(tx); err != nil {
		return err
	}
	if _, err = tx.Exec(searchCreateSQL + searchFillSQL); err != nil {
		return err
	}
	// The fill leaves the index in many segments, which the writes after it
	// go on merging, each a large write; merged into one here, they stay
	// small. Only here: a write adds one small segment.
	_, err = tx.Exec(`insert into search_fts(search_fts) values('optimize')`)
	return err
}

// contextFields are a context entry's derived fields: its title (the first
// "# " line), the type and status of its front matter, and its search text.
func contextFields(t string) (title, typ, status interface{}, search string) {
	L := linesOf(t)
	ti := ""
	for _, l := range L {
		if strings.HasPrefix(l, "# ") {
			ti = trimWS(l[2:])
			break
		}
	}
	// The search column: the title, a line break, and the text without its
	// title line, so the index weighs the title as a title, once.
	var rest []string
	seen := false
	for _, l := range L {
		if !seen && strings.HasPrefix(l, "# ") {
			seen = true
			continue
		}
		rest = append(rest, l)
	}
	return nz(ti), nz(front(L, "type")), nz(front(L, "status")), normSearch(ti) + "\n" + normSearch(strings.Join(rest, "\n"))
}

// rederiveContext derives every context entry's fields from its text again.
func rederiveContext(tx *sql.Tx) error {
	rows, err := tx.Query(`select path, text from context_entry`)
	if err != nil {
		return err
	}
	texts := map[string]string{}
	for rows.Next() {
		var p, t string
		rows.Scan(&p, &t)
		texts[p] = t
	}
	rows.Close()
	for p, t := range texts {
		ti, ty, st, se := contextFields(t)
		if _, err := tx.Exec(`update context_entry set title = ?, type = ?, status = ?, search = ? where path = ?`, ti, ty, st, se, p); err != nil {
			return err
		}
	}
	return nil
}

// tx runs f in one BEGIN IMMEDIATE transaction.
func (s *store) tx(f func(*sql.Tx) error) error {
	t, err := s.db.Begin()
	if err != nil {
		return err
	}
	if err := f(t); err != nil {
		t.Rollback()
		return err
	}
	return t.Commit()
}

func (s *store) label() string {
	if s.path == "" {
		return "an in-memory cache"
	}
	return s.path
}

// nowMS is the time as events carry it: UTC, RFC 3339, milliseconds.
func nowMS() string { return time.Now().UTC().Format("2006-01-02T15:04:05.000Z") }

// atMS reads a GitHub time into the event form; "" stays "".
func atMS(s string) string {
	t, err := time.Parse(time.RFC3339, s)
	if err != nil {
		return s
	}
	return t.UTC().Format("2006-01-02T15:04:05.000Z")
}

// ULIDs: 48 bits of milliseconds and 80 random bits, Crockford base32,
// monotonic within the process.
var (
	ulidMu   sync.Mutex
	ulidMS   uint64
	ulidRand [10]byte
)

const crockford = "0123456789ABCDEFGHJKMNPQRSTVWXYZ"

func newULID() string {
	ulidMu.Lock()
	defer ulidMu.Unlock()
	ms := uint64(time.Now().UnixMilli())
	if ms <= ulidMS {
		ms = ulidMS
		for i := 9; i >= 0; i-- { // increment the random part
			ulidRand[i]++
			if ulidRand[i] != 0 {
				break
			}
		}
	} else {
		rand.Read(ulidRand[:])
	}
	ulidMS = ms
	var b [16]byte
	for i := 0; i < 6; i++ {
		b[i] = byte(ms >> (40 - 8*uint(i)))
	}
	copy(b[6:], ulidRand[:])
	// 128 bits as 26 characters of 5 bits, the first holding 3.
	out := make([]byte, 26)
	var acc uint64
	var bits uint
	j := 25
	for i := 15; i >= 0; i-- {
		acc |= uint64(b[i]) << bits
		bits += 8
		for bits >= 5 && j >= 0 {
			out[j] = crockford[acc&31]
			acc >>= 5
			bits -= 5
			j--
		}
	}
	for j >= 0 {
		out[j] = crockford[acc&31]
		acc >>= 5
		j--
	}
	return string(out)
}

func isULID(s string) bool {
	if len(s) != 26 || s[0] > '7' {
		return false
	}
	for i := 0; i < len(s); i++ {
		if !strings.ContainsRune(crockford, rune(s[i])) {
			return false
		}
	}
	return true
}

// getMark reads a stream's position.
func (s *store) getMark(stream string) (mark, etag string) {
	var m, e sql.NullString
	s.db.QueryRow(`select mark, etag from sync_mark where remote = ? and stream = ?`, s.remote, stream).Scan(&m, &e)
	return m.String, e.String
}

func setMark(q querier, remote, stream, mark, etag string) error {
	_, err := q.Exec(`insert into sync_mark(remote, stream, mark, etag) values(?, ?, ?, ?)
		on conflict(remote, stream) do update set mark = excluded.mark, etag = excluded.etag`, remote, stream, mark, etag)
	return err
}

func (s *store) counts() (items, notes, pending int) {
	s.db.QueryRow(`select count(*) from item where kind != 'pr'`).Scan(&items)
	s.db.QueryRow(`select count(*) from note`).Scan(&notes)
	s.db.QueryRow(`select count(*) from outbox`).Scan(&pending)
	return
}

func plural(n int, one, many string) string {
	if n == 1 {
		return fmt.Sprintf("%d %s", n, one)
	}
	return fmt.Sprintf("%d %s", n, many)
}
