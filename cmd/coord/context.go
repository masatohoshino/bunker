package main

import (
	"database/sql"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
)

const contextTypes = "decision fact convention lesson reference"

// The page every session reads, BUNKER.md, has these three sections; the
// entries kept from before it are listed on the archive page.
var pageSections = []string{"Settings", "Map", "Preferences"}

// contextMaxDays is context-check's default age for an entry's verification
// and a line's date, and how far back the lead digest shows changes to the
// page.
const contextMaxDays = 90

var (
	indexLinkRx = regexp.MustCompile(`\]\(([^)#:]*\.md)\)`)
	ymdRx       = regexp.MustCompile(`^[0-9]{4}-[0-9]{2}-[0-9]{2}$`)
	lineDateRx  = regexp.MustCompile(`[0-9]{4}-[0-9]{2}-[0-9]{2}`)
	lineLinkRx  = regexp.MustCompile(`\]\([^)\s]+\)`)
	lineURLRx   = regexp.MustCompile(`\]\([^)]*\)`)
)

// pageLine is one line of the page under one of its three sections.
type pageLine struct {
	n       int // its line number in the file, from 1
	section string
	text    string
}

// pageRead reads the page: whether it has all three section headings
// ("## Settings", "## Map", "## Preferences"), and its lines under them that
// are not blank and not headings (a "### <cell>" under Settings is a heading).
// A section runs to the next "## " or "# " heading.
func pageRead(text string) (bool, []pageLine) {
	have := map[string]bool{}
	var lines []pageLine
	sec := ""
	for i, l := range strings.Split(strings.ReplaceAll(text, "\r", ""), "\n") {
		t := strings.TrimRight(l, " \t")
		if strings.HasPrefix(t, "# ") || strings.HasPrefix(t, "## ") {
			sec = ""
			for _, s := range pageSections {
				if t == "## "+s {
					sec = s
					have[s] = true
				}
			}
			continue
		}
		if sec == "" || strings.TrimSpace(t) == "" || strings.HasPrefix(t, "#") {
			continue
		}
		lines = append(lines, pageLine{i + 1, sec, t})
	}
	return len(have) == len(pageSections), lines
}

// pageSection is the lines of one section of the page, blank lines and
// subheadings included, with no blank line at either end; false when the
// page has no such section.
func pageSection(text, name string) ([]string, bool) {
	var out []string
	on, found := false, false
	for _, l := range strings.Split(strings.ReplaceAll(text, "\r", ""), "\n") {
		t := strings.TrimRight(l, " \t")
		if strings.HasPrefix(t, "# ") || strings.HasPrefix(t, "## ") {
			on = t == "## "+name
			found = found || on
			continue
		}
		if on && (len(out) > 0 || t != "") {
			out = append(out, t)
		}
	}
	for len(out) > 0 && out[len(out)-1] == "" {
		out = out[:len(out)-1]
	}
	return out, found
}

// awkRecords are a file's lines as awk reads them.
func awkRecords(path string) []string {
	return awkLines(string(readBytes(path)))
}

// front is the value of KEY in a file's leading --- block, or nothing.
func front(lines []string, key string) string {
	for n, l := range lines {
		if n == 0 {
			if l != "---" {
				return ""
			}
			continue
		}
		if l == "---" {
			return ""
		}
		if i := strings.IndexByte(l, ':'); i > 0 && l[:i] == key {
			v := strings.TrimLeft(l[i+1:], " \t")
			return strings.TrimRight(v, " \t\r")
		}
	}
	return ""
}

// cmdContextCheck lints a record's folder (a checkout of the repository, or
// the folder beside a local record): the page or the archive page lists
// every entry, entries carry their front matter, each line of the page's
// three sections carries a date and a link, and old verifications and old
// lines are reported. It reads no GitHub.
func cmdContextCheck() {
	dir := nativePath(arg(0))
	if dir == "" {
		dir = "."
	}
	max := maxAge
	if max == "" {
		max = strconv.Itoa(contextMaxDays)
	}
	if !isDigits(max) {
		die("--max-age takes a number of days")
	}
	if !isDir(dir) {
		die("no directory " + dir)
	}
	days, err := strconv.ParseInt(max, 10, 64)
	if err != nil {
		die("--max-age takes a number of days")
	}
	root := strings.TrimSuffix(dir, "/")
	if root == "" {
		root = "/"
	}
	at := func(rel string) string { return root + "/" + rel }
	index := at(pagePath)
	now := time.Now().UTC()
	cutoff := now.Add(-time.Duration(days) * 24 * time.Hour).Format("2006-01-02")
	// A line written today east of UTC carries tomorrow's UTC date.
	tomorrow := now.Add(24 * time.Hour).Format("2006-01-02")
	errors, warnings, entries := 0, 0, 0
	er := func(s string) { fmt.Printf("error: %s\n", s); errors++ }
	wr := func(s string) { fmt.Printf("warning: %s\n", s); warnings++ }
	haveIndex := isFile(index)
	// onPage and onArchive are the entries each page links, as paths from
	// the root: an entry either lists is listed.
	onPage, onArchive := map[string]bool{}, map[string]bool{}
	switch {
	case !haveIndex && isFile(at(oldPage)):
		er(index + " is missing: " + oldLayoutHint + ", rather than adding a page")
	case !haveIndex:
		er(index + " is missing: give it the three section headings")
	default:
		pageText := string(readBytes(index))
		if strings.Count(pageText, "\n") > 200 {
			wr(index + " has more than 200 lines: merge or remove lines")
		}
		// Each line under the page's three sections carries a date and a
		// link to where it came from; an old date is reported as an old
		// verification is. A date is a real calendar date outside the link's
		// target, and not later than tomorrow.
		_, lines := pageRead(pageText)
		for _, l := range lines {
			at := index + " line " + strconv.Itoa(l.n) + " (" + l.section + ")"
			var ds []string
			for _, d := range lineDateRx.FindAllString(lineURLRx.ReplaceAllString(l.text, "]"), -1) {
				if _, err := time.Parse("2006-01-02", d); err == nil {
					ds = append(ds, d)
				}
			}
			if len(ds) == 0 {
				er(at + " has no date: give it the YYYY-MM-DD it was written or last confirmed")
			}
			if !lineLinkRx.MatchString(l.text) {
				er(at + " has no link: link where it came from (a note, an Issue or an entry)")
			}
			if len(ds) > 0 {
				sort.Strings(ds)
				if d := ds[len(ds)-1]; d > tomorrow {
					er(at + " is dated " + d + ", a day still to come: give it the date it was written or last confirmed")
				} else if d < cutoff {
					wr(at + " is dated " + d + " (older than " + max + " days): confirm it with the human and change its date, or remove it")
				}
			}
		}
		// Every local link to a .md file on either page must name an
		// existing file.
		for _, ix := range []struct {
			rel  string
			seen map[string]bool
		}{{pagePath, onPage}, {archivePage, onArchive}} {
			if !isFile(at(ix.rel)) {
				continue
			}
			var rels []string
			for _, l := range strings.Split(string(readBytes(at(ix.rel))), "\n") {
				for _, m := range indexLinkRx.FindAllStringSubmatch(l, -1) {
					r, ok := resolve(ix.rel, m[1])
					if ok && !ix.seen[r] {
						ix.seen[r] = true
						rels = append(rels, r)
					}
					if !ok {
						er(at(ix.rel) + " links " + m[1] + ", which is outside the record")
					}
				}
			}
			sort.Strings(rels)
			for _, rel := range rels {
				if !isFile(at(rel)) {
					er(at(ix.rel) + " links " + rel + ", which does not exist")
				}
			}
		}
	}
	var files []string
	for _, d := range entryDirs {
		filepath.WalkDir(at(d), func(p string, e fs.DirEntry, err error) error {
			if err != nil {
				return nil
			}
			if e.Type().IsRegular() && strings.HasSuffix(e.Name(), ".md") {
				if r, err := filepath.Rel(root, p); err == nil {
					files = append(files, filepath.ToSlash(r))
				}
			}
			return nil
		})
	}
	sort.Strings(files)
	for _, rel := range files {
		if rel == archivePage {
			continue
		}
		entries++
		f := at(rel)
		if haveIndex && !onPage[rel] && !onArchive[rel] {
			er(rel + " is not listed in " + pagePath + " or " + archivePage)
		}
		lines := awkRecords(f)
		if len(lines) == 0 || lines[0] != "---" {
			er(rel + " has no front matter")
			continue
		}
		t := front(lines, "type")
		if !strings.Contains(" "+contextTypes+" ", " "+t+" ") {
			er(rel + ": type must be one of: " + contextTypes)
		}
		if front(lines, "source") == "" {
			er(rel + ": source is missing (the Issue or Run it came from)")
		}
		// An entry only the archive page lists is frozen: it is not
		// verified again, so its age is not reported.
		archived := onArchive[rel] && !onPage[rel]
		v := front(lines, "verified")
		if ymdRx.MatchString(v) {
			if front(lines, "status") == "active" && v < cutoff && !archived {
				wr(rel + " was last verified " + v + " (older than " + max + " days): re-verify it or retire it")
			}
		} else {
			er(rel + ": verified must be a YYYY-MM-DD date")
		}
		switch front(lines, "status") {
		case "active":
		case "superseded":
			if front(lines, "superseded-by") == "" {
				er(rel + ": a superseded entry names superseded-by")
			}
		default:
			er(rel + ": status must be active or superseded")
		}
	}
	fmt.Printf("%d entries, %d error(s), %d warning(s)\n", entries, errors, warnings)
	if errors != 0 {
		exit(1)
	}
}

// cmdPageLine adds a line to the Preferences of a local record's page, or
// with --key changes the one line there that starts with that text (also
// to renew its date): the
// statement, today's date and a link to the Issue it came from, the form
// context-check asks of every line. The same write posts a note on that
// Issue, the page's history on a record that keeps none. Run again, it
// changes nothing.
func cmdPageLine() {
	path := filepath.Join(local.recordDir(), pagePath)
	if len(args) > 1 {
		die("page-line takes one word, the section: Preferences; nothing written")
	}
	if sec := arg(0); sec != "Preferences" {
		die("page-line writes a line of Preferences only; a Settings or Map line, a removal or a table is an edit of " + path + " (coord guide page), then coord context-check " + filepath.Dir(path) + "; nothing written")
	}
	if bodyFile == "" || !bodyInline {
		die("page-line takes the line's statement as --body '<text>'")
	}
	stmt := strings.TrimSpace(string(readFile(bodyFile)))
	stmt = strings.TrimSpace(strings.TrimPrefix(stmt, "- "))
	if stmt == "" || strings.ContainsAny(stmt, "\r\n") {
		die("page-line takes one line of text as --body")
	}
	if keySet && strings.TrimSpace(key) == "" {
		die("--key is empty; give the start of the line to change")
	}
	needIssue(issueOpt)
	needActor()
	n, _ := strconv.ParseInt(issueOpt, 10, 64)
	it := local.itemByNumber(n)
	if it == nil || it.pr {
		die("#" + issueOpt + " is no Issue of this record; --issue names the Mission, Task or topic Issue the line comes from; nothing written")
	}
	line := "- " + stmt + " " + time.Now().Format("2006-01-02") + " [#" + issueOpt + "](#" + issueOpt + ")"
	same := regexp.MustCompile(`^- ` + regexp.QuoteMeta(stmt) + `( [0-9]{4}-[0-9]{2}-[0-9]{2} \[#[0-9]+\]\(#[0-9]+\))?$`)
	var note string
	_, err := local.write(func(tx *sql.Tx) ([]*ev, error) {
		st, err := os.Lstat(path)
		if err != nil {
			return nil, fmt.Errorf("cannot read the page %s (%v): coord doctor names the next step; nothing written", path, err)
		}
		if !st.Mode().IsRegular() || linksOf(st) > 1 {
			return nil, fmt.Errorf("%s is a link or has other names; page-line writes a plain file only, so edit it by hand; nothing written", path)
		}
		b, err := os.ReadFile(path)
		if err != nil {
			return nil, fmt.Errorf("cannot read the page %s (%v); nothing written", path, err)
		}
		if ok, _ := pageRead(strings.ReplaceAll(string(b), "\r", "")); !ok {
			return nil, fmt.Errorf("%s has no three sections (Settings, Map, Preferences) yet: coord guide page, Moving an older index; nothing written", path)
		}
		last := ""
		if strings.HasSuffix(string(b), "\n") {
			last = "\n"
		}
		ls := strings.Split(strings.TrimSuffix(string(b), "\n"), "\n")
		eol := ""
		if strings.HasSuffix(ls[0], "\r") {
			eol = "\r"
		}
		in, fence, at, end, match := false, false, -1, -1, []int{}
		for i, l := range ls {
			t := strings.TrimRight(l, " \t\r")
			if strings.HasPrefix(t, "```") || strings.HasPrefix(t, "~~~") {
				fence = !fence
			}
			if !fence && (strings.HasPrefix(t, "# ") || strings.HasPrefix(t, "## ")) {
				if in {
					break
				}
				in, at = t == "## Preferences", i
				continue
			}
			if !in {
				continue
			}
			if strings.TrimSpace(t) != "" {
				end = i
			}
			if (!keySet && same.MatchString(t)) || t == line {
				return nil, errSameLine
			}
			if keySet && strings.HasPrefix(t, "- ") && strings.HasPrefix(strings.TrimPrefix(t, "- "), key) {
				match = append(match, i)
			}
		}
		switch {
		case keySet && len(match) == 0:
			return nil, fmt.Errorf("no line under Preferences starts with '%s'; nothing written", key)
		case keySet && len(match) > 1:
			return nil, fmt.Errorf("%d lines under Preferences start with '%s': give more of the one to change; nothing written", len(match), key)
		case keySet:
			note = "Page: Preferences line changed: " + line + " (was: " + strings.TrimRight(ls[match[0]], " \t\r") + ")"
			ls[match[0]] = line + eol
		default:
			note = "Page: Preferences line added: " + line
			add := []string{line + eol}
			if end < 0 {
				end = at
				if end+1 < len(ls) && strings.TrimSpace(ls[end+1]) == "" {
					end++
				} else {
					add = []string{eol, line + eol}
				}
			}
			if end+1 < len(ls) && strings.HasPrefix(ls[end+1], "#") {
				add = append(add, eol)
			}
			if end+1 == len(ls) && !strings.HasSuffix(ls[end], eol) {
				ls[end] += eol
			}
			if end+1 == len(ls) && last == "" {
				add[len(add)-1] = strings.TrimSuffix(add[len(add)-1], eol)
			}
			ls = append(ls[:end+1], append(add, ls[end+1:]...)...)
		}
		tmp, err := os.CreateTemp(filepath.Dir(path), ".coord-page.")
		if err != nil {
			return nil, fmt.Errorf("cannot write in %s (%v); nothing written", filepath.Dir(path), err)
		}
		addScratch(tmp.Name())
		_, werr := tmp.WriteString(strings.Join(ls, "\n") + last)
		cerr := tmp.Close()
		if werr != nil || cerr != nil || os.Chmod(tmp.Name(), st.Mode().Perm()) != nil {
			return nil, fmt.Errorf("cannot write in %s; nothing written", filepath.Dir(path))
		}
		if g := gidOf(st); g >= 0 {
			if err := os.Chown(tmp.Name(), -1, g); err != nil {
				return nil, fmt.Errorf("cannot give the new page the group of %s (%v); nothing written", path, err)
			}
		}
		if now, err := os.ReadFile(path); err != nil || string(now) != string(b) {
			return nil, fmt.Errorf("%s changed while page-line read it; run it again; nothing written", path)
		}
		var id int64
		if err := tx.QueryRow(`select coalesce(max(cast(json_extract(data, '$.id') as integer)), 0) + 1 from event
			where kind in ('note.add', 'state.set')`).Scan(&id); err != nil {
			return nil, err
		}
		if err := os.Rename(tmp.Name(), path); err != nil {
			return nil, fmt.Errorf("cannot replace %s (%v); nothing written", path, err)
		}
		now := ghTime(nowMS())
		text := "<!-- coord:v1 kind=note -->\nActor: " + actor + "\n\n" + note + "\n"
		return []*ev{{id: newULID(), item: it.key, kind: "note.add", actor: actor,
			data: map[string]interface{}{"text": text, "id": id, "created_at": now, "updated_at": now}}}, nil
	})
	switch {
	case err == errSameLine:
		fmt.Println("the page's Preferences already has that line; nothing written")
		return
	case err != nil && isBusy(err):
		die("the local record is busy (another coord is writing it); nothing written")
	case err != nil:
		die(err.Error())
	}
	fmt.Printf("%s\nin %s; noted on #%s\n", note, path, issueOpt)
}

var errSameLine = errors.New("same line")
