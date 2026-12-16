package main

import (
	"fmt"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"unicode/utf8"
)

// The record's files: the page at its root, which every session reads, and
// the entries it links, in folders named by what they hold. coord reads
// nothing else of a repository or of the folder beside a local record.
const pagePath = "BUNKER.md"

// archivePage lists the entries kept from before the page.
const archivePage = "archive/README.md"

var entryDirs = []string{"decisions", "lessons", "cells", "archive"}

// pageTemplate is the page a new Bunker memory is given.
const pageTemplate = "# Bunker memory\n\n## Settings\n\n## Map\n\n## Preferences\n"

// recordPathRx is a path coord show reads: the page or an entry.
var recordPathRx = regexp.MustCompile(`^(BUNKER\.md|(decisions|lessons|cells|archive)/[A-Za-z0-9._/-]+\.md)$`)

// recordFile says whether p, relative to the record's root, is the page or a
// .md file under one of the entry folders.
func recordFile(p string) bool {
	if p == pagePath {
		return true
	}
	if !strings.HasSuffix(p, ".md") || strings.Contains(p, "..") || strings.Contains(p, "//") {
		return false
	}
	for _, d := range entryDirs {
		if strings.HasPrefix(p, d+"/") {
			return true
		}
	}
	return false
}

// The layout before this one kept everything under one folder; only the
// mover (doctor --fix) and doctor's row that names it read these names.
const (
	oldDir     = "context"
	oldPage    = "context/INDEX.md"
	oldArchive = "context/ARCHIVE.md"
	oldFormat  = "context/README.md"
	oldTitle   = "# Index"
)

// retitled gives a moved page the title a new one has, when it still has
// the one the old Setup gave it, so a moved record and a new one look alike.
func retitled(page string) string {
	first, rest, _ := strings.Cut(page, "\n")
	if strings.TrimRight(first, " \t\r") != oldTitle {
		return page
	}
	title, _, _ := strings.Cut(pageTemplate, "\n")
	if strings.HasSuffix(first, "\r") {
		title += "\r"
	}
	return title + "\n" + rest
}

// cellsOf are the cells a page names: its "### <cell>" headings under
// Settings and Map.
func cellsOf(page string) map[string]bool {
	cells := map[string]bool{}
	on := false
	for _, l := range strings.Split(strings.ReplaceAll(page, "\r", ""), "\n") {
		t := strings.TrimRight(l, " \t")
		switch {
		case strings.HasPrefix(t, "# ") || strings.HasPrefix(t, "## "):
			on = t == "## Settings" || t == "## Map"
		case on && strings.HasPrefix(t, "### "):
			if c := strings.TrimSpace(t[4:]); c != "" && !strings.ContainsAny(c, "/ ") {
				cells[c] = true
			}
		}
	}
	return cells
}

// movedPath is where a path under the old folder goes (a file or a folder):
// the index becomes the page, the archive index the archive page, a folder
// named as an entry folder or as a cell keeps its name under the root or
// under cells/, and anything else goes to archive/.
func movedPath(p string, cells map[string]bool) string {
	if p == oldDir {
		return ""
	}
	rest := strings.TrimPrefix(p, oldDir+"/")
	switch p {
	case oldPage:
		return pagePath
	case oldArchive:
		return archivePage
	}
	first, _, _ := strings.Cut(rest, "/")
	for _, d := range entryDirs {
		if first == d {
			return rest
		}
	}
	if cells[first] && !strings.HasSuffix(first, ".md") {
		return "cells/" + rest
	}
	return "archive/" + rest
}

func underOld(p string) bool { return p == oldDir || strings.HasPrefix(p, oldDir+"/") }

// oldLayoutHint is what a read that finds no page says when the record
// still has the old one.
const oldLayoutHint = "the record is still in the old layout (" + oldPage + "): run coord doctor --fix once to move it to " + pagePath

// oldLayoutLeft says whether the record still has the old layout's page.
func oldLayoutLeft() bool {
	if local != nil {
		return isFile(filepath.Join(local.recordDir(), filepath.FromSlash(oldPage)))
	}
	_, ok := ghQuiet("repos/" + repo + "/contents/" + oldPage)
	return ok
}

// linksIntoOld are the .md files among paths, outside the old folder, that
// link into it: the move does not change them, so doctor names each.
func linksIntoOld(paths []string, read func(string) ([]byte, bool)) []string {
	var out []string
	for _, p := range paths {
		if !strings.HasSuffix(p, ".md") || underOld(p) {
			continue
		}
		b, ok := read(p)
		if !ok {
			continue
		}
		into := false
		eachLink(validUTF8(b), func(t string) string {
			q, _, _ := splitLink(t)
			if r, ok := resolve(p, q); ok && underOld(r) {
				into = true
			}
			return t
		})
		if into {
			out = append(out, p)
		}
	}
	sort.Strings(out)
	return out
}

// outsideRows are doctor's rows for linksIntoOld.
func outsideRows(files []string) {
	for _, p := range files {
		row("info", "  "+p+" links into "+oldDir+"/ and is not moved: point its links at the new places by hand")
	}
}

var (
	inlineLinkRx = regexp.MustCompile(`\]\(([^)\s]*)`)
	refDefRx     = regexp.MustCompile(`^( {0,3}\[[^\]]+\]:[ \t]*)(\S+)`)
	fenceRx      = regexp.MustCompile("^ {0,3}(```|~~~)")
)

// localLink says whether a link target names a file of the repository: not
// a URL, an anchor or an absolute path.
func localLink(t string) bool {
	return t != "" && t[0] != '#' && t[0] != '/' && t[0] != '<' && !strings.Contains(t, ":")
}

// eachLink calls f on each local link target of a Markdown text outside
// code (fenced, indented by four spaces or a tab, or a `span`): inline links
// and reference definitions; it puts what f returns in its place.
func eachLink(text string, f func(string) string) string {
	ls := strings.Split(text, "\n")
	fence := ""
	// An indented line is code after a blank line or more code, unless a
	// list item above makes it the item's own text.
	blank, code, list := true, false, false
	for i, l := range ls {
		if m := fenceRx.FindStringSubmatch(l); m != nil {
			switch {
			case fence == "":
				fence = m[1]
			case fence == m[1]:
				fence = ""
			}
			continue
		}
		if fence != "" {
			continue
		}
		if strings.TrimSpace(l) == "" {
			blank = true
			continue
		}
		indented := strings.HasPrefix(l, "    ") || strings.HasPrefix(l, "\t")
		code = indented && (code || blank) && !list
		blank = false
		if code {
			continue
		}
		if !indented {
			list = listItemRx.MatchString(l)
		}
		if m := refDefRx.FindStringSubmatchIndex(l); m != nil && localLink(l[m[4]:m[5]]) {
			l = l[:m[4]] + f(l[m[4]:m[5]]) + l[m[5]:]
		}
		ls[i] = outsideSpans(l, func(s string) string {
			return inlineLinkRx.ReplaceAllStringFunc(s, func(s string) string {
				if t := s[2:]; localLink(t) {
					return "](" + f(t)
				}
				return s
			})
		})
	}
	return strings.Join(ls, "\n")
}

var listItemRx = regexp.MustCompile(`^ {0,3}([-*+]|[0-9]+[.)])( |$)`)

// outsideSpans is line with f applied to each part outside a code span: a
// run of backticks up to the next run of the same length.
func outsideSpans(line string, f func(string) string) string {
	var b strings.Builder
	start := 0
	for i := 0; i < len(line); {
		if line[i] != '`' {
			i++
			continue
		}
		n := i
		for n < len(line) && line[n] == '`' {
			n++
		}
		run := line[i:n]
		end := -1
		for j := n; j < len(line); {
			if line[j] != '`' {
				j++
				continue
			}
			k := j
			for k < len(line) && line[k] == '`' {
				k++
			}
			if line[j:k] == run {
				end = k
				break
			}
			j = k
		}
		if end < 0 {
			i = n
			continue
		}
		b.WriteString(f(line[start:i]))
		b.WriteString(line[i:end])
		start, i = end, end
	}
	b.WriteString(f(line[start:]))
	return b.String()
}

// splitLink is a link target's path, its trailing slash and its #fragment.
func splitLink(t string) (p, slash, frag string) {
	p, frag, _ = strings.Cut(t, "#")
	if frag != "" || strings.HasSuffix(t, "#") {
		frag = "#" + frag
	}
	if strings.HasSuffix(p, "/") {
		slash = "/"
	}
	return
}

// resolve is a link target's path from the root, or false when it leaves
// the repository.
func resolve(from, target string) (string, bool) {
	r := path.Join(path.Dir(from), target)
	if r == ".." || strings.HasPrefix(r, "../") {
		return "", false
	}
	if r == "." {
		r = ""
	}
	return r, true
}

// relPath is target, a path from the root, as a link from folder dir.
func relPath(dir, target string) string {
	split := func(s string) []string {
		if s == "." || s == "" {
			return nil
		}
		return strings.Split(s, "/")
	}
	a, b := split(dir), split(target)
	i := 0
	for i < len(a) && i < len(b) && a[i] == b[i] {
		i++
	}
	var out []string
	for range a[i:] {
		out = append(out, "..")
	}
	out = append(out, b[i:]...)
	if len(out) == 0 {
		return "."
	}
	return strings.Join(out, "/")
}

// relinked is the text of a .md file moved from from to to, with each link
// into the old folder pointed at where its target goes, and each link
// elsewhere pointed at the same file from the new place; a link that still
// reads the same is left as it was. A superseded-by path, which names an
// entry from the old folder, names it from the root.
func relinked(text, from, to string, cells map[string]bool) string {
	text = eachLink(text, func(t string) string {
		p, slash, frag := splitLink(t)
		r, ok := resolve(from, p)
		if !ok {
			return t
		}
		if underOld(r) {
			r = movedPath(r, cells)
		}
		if n, ok := resolve(to, p); ok && n == r {
			return t
		}
		return relPath(path.Dir(to), r) + slash + frag
	})
	lines := strings.Split(text, "\n")
	if len(lines) > 0 && strings.TrimRight(lines[0], "\r") == "---" {
		for i := 1; i < len(lines); i++ {
			l := strings.TrimRight(lines[i], "\r")
			if l == "---" {
				break
			}
			if v, ok := strings.CutPrefix(l, "superseded-by:"); ok {
				v = strings.TrimSpace(v)
				if localLink(v) {
					if r, ok := resolve(oldDir+"/x", v); ok && underOld(r) {
						if n := movedPath(r, cells); n != v {
							lines[i] = "superseded-by: " + n + lines[i][len(l):]
						}
					}
				}
			}
		}
		text = strings.Join(lines, "\n")
	}
	return text
}

// deadLinks are the local links of the record's .md files (texts, by path)
// that name no file or folder exists reports, sorted.
func deadLinks(texts map[string]string, exists func(string) bool) []string {
	var paths []string
	for p := range texts {
		paths = append(paths, p)
	}
	sort.Strings(paths)
	var out []string
	for _, p := range paths {
		seen := map[string]bool{}
		eachLink(texts[p], func(t string) string {
			q, _, _ := splitLink(t)
			if q == "" || seen[q] {
				return t
			}
			seen[q] = true
			if r, ok := resolve(p, q); !ok || !exists(r) {
				out = append(out, p+" links "+q+", which does not exist")
			}
			return t
		})
	}
	return out
}

// existsIn is exists over a list of file paths: a file, a folder holding
// one, or the root.
func existsIn(files []string) func(string) bool {
	have := map[string]bool{"": true}
	for _, f := range files {
		have[f] = true
		for d := path.Dir(f); d != "."; d = path.Dir(d) {
			have[d] = true
		}
	}
	return func(p string) bool { return have[p] }
}

// layoutMove is one file of the old folder: moved to to, or removed when
// to is empty (why says why); text is its new text when relinked changed it.
type layoutMove struct {
	from, to, why string
	mode, sha     string // its blob on GitHub
	text          string
	changed       bool
}

// layoutPlan is the move of a record from the old folder: every file under
// it, or the asks that stop it before anything is written.
type layoutPlan struct {
	moves []layoutMove
	asks  []string
}

// planLayout plans the move of files (the paths under the old folder,
// sorted): read gives a file's bytes, sha its blob sha, and have the blob sha
// of a file already at a new path ("" when there is none). A file whose new
// path already holds the same bytes is removed; one with other bytes there,
// two files bound for one path, or a format file that may be the human's own
// stop the move, naming them.
func planLayout(files []string, read func(string) ([]byte, bool), sha func(string) string, have func(string) string) layoutPlan {
	var pl layoutPlan
	// The cells come from the old page, or from the page already moved when
	// a move stopped after it (or the human moved it), so the rest of a
	// cell's folder still goes under cells/.
	cells, src := map[string]bool{}, ""
	if have(pagePath) != "" {
		src = pagePath
	}
	for _, f := range files {
		if f == oldPage {
			src = oldPage
		}
	}
	if src != "" {
		if b, ok := read(src); ok {
			cells = cellsOf(string(b))
		}
	}
	bound := map[string]string{}
	for _, f := range files {
		if f == oldFormat {
			b, ok := read(f)
			if ok && lineMatch(datedRx, string(b)) != "" {
				pl.moves = append(pl.moves, layoutMove{from: f, why: "the page's format, which the bunker-memory skill now holds"})
			} else {
				pl.asks = append(pl.asks, f+" has no Revision line, so it may be your own text: move it out of "+oldDir+"/ or remove it, then run coord doctor --fix again")
			}
			continue
		}
		m := layoutMove{from: f, to: movedPath(f, cells), sha: sha(f)}
		if strings.HasSuffix(f, ".md") {
			b, ok := read(f)
			if !ok {
				pl.asks = append(pl.asks, f+" cannot be read; nothing moved: run coord doctor --fix again")
				continue
			}
			if utf8.Valid(b) {
				t := relinked(string(b), f, m.to, cells)
				if f == oldPage {
					t = retitled(t)
				}
				if t != string(b) {
					m.text, m.changed, m.sha = t, true, blobSHA([]byte(t))
				}
			}
		}
		if o, dup := bound[m.to]; dup {
			pl.asks = append(pl.asks, o+" and "+f+" would both move to "+m.to+": rename one of them, then run coord doctor --fix again")
			continue
		}
		bound[m.to] = f
		switch h := have(m.to); {
		case h == "":
		case h == m.sha:
			m.to, m.why = "", m.to+" already holds the same"
		default:
			pl.asks = append(pl.asks, m.to+" already exists with other content than "+f+" would have there: keep one of them, then run coord doctor --fix again")
			continue
		}
		pl.moves = append(pl.moves, m)
	}
	return pl
}

// rows prints the plan: a fix row (an ask while hold, or while the plan has
// asks), then each planned move, a folder at a time.
func (pl layoutPlan) rows(where, hold string) {
	n := len(pl.moves) + len(pl.asks)
	head := fmt.Sprintf("old layout: %s%s/ holds %s; --fix moves them to %s, decisions/, lessons/, cells/ and archive/%s and points their links at the new places",
		where, oldDir, plural(n, "file", "files"), pagePath, map[bool]string{true: " in one commit", false: ""}[where == ""])
	switch {
	case len(pl.asks) > 0:
		row("ask", head+"; nothing moves while the rows below ask")
		for _, a := range pl.asks {
			row("ask", a)
		}
	case hold != "":
		row("ask", head+" only once "+hold)
	default:
		row("fix", head)
	}
	type group struct {
		from, to string
		n        int
	}
	var gs []group
	relinks := 0
	for _, m := range pl.moves {
		if m.changed {
			relinks++
		}
		if m.to == "" {
			row("info", "  "+m.from+": removed, "+m.why)
			continue
		}
		rest := strings.TrimPrefix(m.from, oldDir+"/")
		if d, _, ok := strings.Cut(rest, "/"); ok {
			from := oldDir + "/" + d
			to := movedPath(from, cellsOfMove(m, from))
			if len(gs) > 0 && gs[len(gs)-1].from == from+"/" {
				gs[len(gs)-1].n++
				continue
			}
			gs = append(gs, group{from + "/", to + "/", 1})
			continue
		}
		gs = append(gs, group{m.from, m.to, 0})
	}
	for _, g := range gs {
		if g.n == 0 {
			row("info", "  "+g.from+" -> "+g.to)
		} else {
			row("info", "  "+g.from+" ("+plural(g.n, "file", "files")+") -> "+g.to)
		}
	}
	if relinks > 0 {
		row("info", "  links pointed at the new places in "+plural(relinks, "file", "files"))
	}
}

// cellsOfMove gives movedPath the one cell a move shows: a folder that went
// under cells/.
func cellsOfMove(m layoutMove, from string) map[string]bool {
	rest := strings.TrimPrefix(m.from, oldDir+"/")
	if strings.HasPrefix(m.to, "cells/") && !strings.HasPrefix(rest, "cells/") {
		return map[string]bool{strings.TrimPrefix(from, oldDir+"/"): true}
	}
	return nil
}

// gitTree is a repository's files on its default branch: each blob's mode
// and sha by path, with the commit and tree they were read from.
type gitTree struct {
	branch, commit, tree string
	paths                []string
	mode, sha            map[string]string
}

// readGitTree reads the files of branch; an empty repository has none. It
// returns gh's error line when GitHub does not answer.
func readGitTree(branch string) (gitTree, string) {
	t := gitTree{branch: branch, mode: map[string]string{}, sha: map[string]string{}}
	out, e, ok := ghErr(nil, "repos/"+repo+"/git/ref/heads/"+branch)
	if !ok {
		if has404(e) || strings.Contains(string(e), "HTTP 409") {
			return t, ""
		}
		return t, firstLine(strings.TrimSpace(string(e)))
	}
	v, _ := decode(out)
	t.commit = jRawOr(jGet(v, "object", "sha"), "")
	out, e, ok = ghErr(nil, "repos/"+repo+"/git/trees/"+t.commit+"?recursive=1")
	if !ok {
		return t, firstLine(strings.TrimSpace(string(e)))
	}
	v, _ = decode(out)
	if b, _ := jGet(v, "truncated").(bool); b {
		return t, "GitHub gives only part of its tree"
	}
	t.tree = jRawOr(jGet(v, "sha"), "")
	tree, _ := jGet(v, "tree").([]interface{})
	for _, x := range tree {
		p, _ := jGet(x, "path").(string)
		if jGet(x, "type") != "blob" || p == "" {
			continue
		}
		t.paths = append(t.paths, p)
		t.mode[p] = jRawOr(jGet(x, "mode"), "100644")
		t.sha[p], _ = jGet(x, "sha").(string)
	}
	sort.Strings(t.paths)
	return t, ""
}

// old lists the tree's files under the old folder.
func (t gitTree) old() []string {
	var out []string
	for _, p := range t.paths {
		if underOld(p) {
			out = append(out, p)
		}
	}
	return out
}

// blob reads one file's bytes by its sha.
func (t gitTree) blob(p string) ([]byte, bool) {
	return ghQuiet("-H", "Accept: application/vnd.github.raw+json", "repos/"+repo+"/git/blobs/"+t.sha[p])
}

// ghSend is a write that returns GitHub's answer, or gh's last error line.
func gitSend(method, path string, body interface{}) (interface{}, string, bool) {
	out, e, ok := ghErr([]byte(strings.TrimSuffix(pretty(body), "\n")), "--method", method, path, "--input", "-")
	if !ok {
		last := ""
		for _, l := range strings.Split(string(e), "\n") {
			if strings.TrimSpace(l) != "" {
				last = l
			}
		}
		return nil, last, false
	}
	v, _ := decode(out)
	return v, "", true
}

// commitMove writes the plan as one commit on the branch it was read from:
// one tree that adds each new path and removes each old one, a commit on the
// branch's head, and the branch moved to it only as a fast-forward, so a
// commit pushed meanwhile stops it with nothing changed. It returns the new
// commit's sha, or what failed.
func (pl layoutPlan) commitMove(t gitTree) (string, string) {
	var entries []interface{}
	for _, m := range pl.moves {
		if m.to != "" {
			e := obj{{"path", m.to}, {"mode", t.mode[m.from]}, {"type", "blob"}}
			if m.changed {
				e = append(e, kv{"content", m.text})
			} else {
				e = append(e, kv{"sha", t.sha[m.from]})
			}
			entries = append(entries, e)
		}
		entries = append(entries, obj{{"path", m.from}, {"mode", t.mode[m.from]}, {"type", "blob"}, {"sha", nil}})
	}
	v, e, ok := gitSend("POST", "repos/"+repo+"/git/trees", obj{{"base_tree", t.tree}, {"tree", entries}})
	if !ok {
		return "", "writing the new tree failed (" + e + ")"
	}
	v, e, ok = gitSend("POST", "repos/"+repo+"/git/commits", obj{
		{"message", "Move " + oldDir + "/ to " + pagePath + ", decisions/, lessons/, cells/ and archive/ (coord doctor --fix)"},
		{"tree", jRawOr(jGet(v, "sha"), "")}, {"parents", []interface{}{t.commit}}})
	if !ok {
		return "", "writing the commit failed (" + e + ")"
	}
	c := jRawOr(jGet(v, "sha"), "")
	if _, e, ok := gitSend("PATCH", "repos/"+repo+"/git/refs/heads/"+t.branch, obj{{"sha", c}, {"force", false}}); !ok {
		return "", "moving " + t.branch + " to the commit failed (" + e + "), so nothing changed"
	}
	return c, ""
}

// landed says whether a tree read after the move holds every new path at
// the sha planned, and nothing under the old folder.
func (pl layoutPlan) landed(t gitTree) bool {
	if len(t.old()) > 0 {
		return false
	}
	for _, m := range pl.moves {
		if m.to != "" && t.sha[m.to] != m.sha {
			return false
		}
	}
	return true
}

// recordTexts are the page and entries among files, read by read.
func recordTexts(files []string, read func(string) ([]byte, bool)) map[string]string {
	texts := map[string]string{}
	for _, p := range files {
		if recordFile(p) {
			if b, ok := read(p); ok {
				texts[p] = validUTF8(b)
			}
		}
	}
	return texts
}

// linkRows are doctor's asks for links that point nowhere.
func linkRows(texts map[string]string, exists func(string) bool) {
	for _, d := range deadLinks(texts, exists) {
		row("ask", d+": point it at the file it means, or remove it")
	}
}

// recordTexts are the page and entries the cache holds, by path.
func (s *store) recordTexts() map[string]string {
	texts := map[string]string{}
	rows, err := s.db.Query(`select path, text from context_entry`)
	if err != nil {
		return texts
	}
	defer rows.Close()
	for rows.Next() {
		var p, t string
		rows.Scan(&p, &t)
		texts[p] = t
	}
	return texts
}
