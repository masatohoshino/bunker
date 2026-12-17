package main

import (
	"database/sql"
	"path/filepath"
	"sort"
	"strings"
	"testing"
	"time"
)

// Commit details are derived, and kept in the cache file apart from the
// command's own use of it, a page's under its path: keeping them deletes
// what the listing no longer names; reading and keeping never wait for another coord's write (keeping
// skips it), and never migrate a cache of another schema.
func TestCommitDetailsKeep(t *testing.T) {
	p := filepath.Join(t.TempDir(), "cache.db")
	t.Setenv("BUNKER_DB", p)
	oldRepo, oldLocal := repo, local
	repo, local = "example/coord-demo", nil
	defer func() { repo, local = oldRepo, oldLocal }()
	s, err := tryOpen(p, testRemote)
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range [][3]string{{refDetail, "a", "A"}, {refDetail, "b", "B"}, {pageDetail("OTHER.md"), "p", `["+other"]`}} {
		if _, err := s.db.Exec(`insert into commit_detail(kind, sha, data) values(?, ?, ?)`, r[0], r[1], r[2]); err != nil {
			t.Fatal(err)
		}
	}
	s.db.Close()
	db, err := sql.Open("sqlite", p+"?_pragma=busy_timeout(5000)")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	rows := func() string {
		t.Helper()
		r, err := db.Query(`select sha || '=' || data from commit_detail where kind = ?`, refDetail)
		if err != nil {
			t.Fatal(err)
		}
		defer r.Close()
		var got []string
		for r.Next() {
			var v string
			r.Scan(&v)
			got = append(got, v)
		}
		sort.Strings(got)
		return strings.Join(got, " ")
	}
	noRead := func(sh string) string { t.Fatalf("read %s from GitHub, which the cache keeps", sh); return "" }
	reduce := func(b []byte) (string, bool, bool) { return string(b), true, true }

	// The listing names a alone: a comes from the cache, and b goes.
	d := readDetails(refDetail, []string{"a"}, noRead, reduce)
	if d.got["a"] != "A" || len(d.got) != 1 || len(d.failed) != 0 {
		t.Fatalf("got %v, failed %v; want a=A from the cache", d.got, d.failed)
	}
	d.keep()
	if got := rows(); got != "a=A" {
		t.Fatalf("kept %q after a listing of a alone, want a=A", got)
	}

	// A page's details are kept under its path: another file's change in
	// the same commit is not the page's.
	if d := readDetails(pageDetail(pagePath), nil, noRead, reduce); len(d.kept) != 0 {
		t.Fatalf("the page %s read the details kept for another file: %v", pagePath, d.kept)
	}

	// Another coord holds the cache's write lock: the read goes on, and the
	// keeping skips at once instead of waiting.
	tx, err := db.Begin()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := tx.Exec(`insert into meta(key, value) values('held', '1')`); err != nil {
		t.Fatal(err)
	}
	start := time.Now()
	d = readDetails(refDetail, []string{"a"}, noRead, reduce)
	if d.got["a"] != "A" {
		t.Fatalf("a read beside a held write got %v", d.got)
	}
	details{kind: refDetail, read: map[string]string{"c": "C"}, live: map[string]bool{"a": true, "c": true}}.keep()
	if waited := time.Since(start); waited > time.Second {
		t.Fatalf("waited %v for another coord's write", waited)
	}
	tx.Rollback()
	if got := rows(); got != "a=A" {
		t.Fatalf("kept %q beside a held write, want a=A alone", got)
	}

	// A cache of another schema is neither read nor written, and stays as
	// it was: an open that migrated it would drop its tables.
	if _, err := db.Exec(`update meta set value = ? where key = 'schema_version'`, itoa(schemaVersion-1)); err != nil {
		t.Fatal(err)
	}
	d = readDetails(refDetail, nil, noRead, reduce)
	if len(d.kept) != 0 {
		t.Fatalf("read %v from a cache of another schema", d.kept)
	}
	details{kind: refDetail, read: map[string]string{"c": "C"}, live: map[string]bool{"c": true}}.keep()
	var n int
	db.QueryRow(`select count(*) from sqlite_master where type = 'table' and name = 'item'`).Scan(&n)
	if v := metaGet(db, "schema_version"); v != itoa(schemaVersion-1) || n != 1 || rows() != "a=A" {
		t.Fatalf("a cache of another schema changed: schema %s, item table %d, kept %q", v, n, rows())
	}
}
