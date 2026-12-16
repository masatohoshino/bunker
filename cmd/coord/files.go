package main

import (
	"encoding/base64"
	"errors"
	"fmt"
	"mime"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"strings"
)

// Files in text (OPERATE §9; REFERENCE, Files). Each place a file can be is a
// fileStore: put keeps bytes under their sha256, exists says by the hash
// alone whether the store holds them, and get gives them back. Reading asks
// the stores in REFERENCE's order and uses only bytes that hash to the hash.

// fileLoc is where a store holds one file.
type fileLoc struct {
	key  string   // the place, so one place is read once per command
	name string   // the name the file has there
	from string   // the place, in words
	ref  string   // what get needs: an asset id, a path
	blob string   // a file in Git: its blob id
	link string   // its URL, where it has one
	next *fileLoc // another copy the same store holds, read when this one is bad
}

type fileStore interface {
	exists(sha string) (*fileLoc, error)
	get(l *fileLoc) ([]byte, error)
	put(f fileIn) (*fileLoc, error)
}

// fileIn is a file to keep: its bytes, its name <sha256>.<ext>, its media
// type and the path it was read from.
type fileIn struct {
	path, name, typ, sha string
	b                    []byte
}

var (
	errNoPut = errors.New("this store keeps no new file")

	// fileNameRx is the name a file is kept under: its sha256 and an
	// optional extension.
	fileNameRx = regexp.MustCompile(`^([0-9a-f]{64})(\.[a-z0-9]+)?$`)
)

// keptName reports whether name is kept under sha: its first 64 characters
// are the hash, and the rest is an extension or nothing.
func keptName(name, sha string) bool {
	m := fileNameRx.FindStringSubmatch(name)
	return m != nil && m[1] == sha
}

// ghFail is a gh call that failed, with gh's error text.
type ghFail struct {
	what string
	e    []byte
}

func (g *ghFail) Error() string { return g.what }

// --- The cache of fetched files: cache/files/<sha256> beside the cache.

// filesDir is the folder of fetched files: cache/files in bunker's data
// directory, or beside the database BUNKER_DB names.
func filesDir() string {
	base := dataDir()
	if cacheFile != "" {
		base = filepath.Dir(cacheFile)
	} else if p := os.Getenv("BUNKER_DB"); p != "" {
		base = filepath.Dir(p)
	}
	return filepath.Join(base, "cache", "files")
}

type cacheStore struct{ dir string }

func (c cacheStore) exists(sha string) (*fileLoc, error) {
	p := filepath.Join(c.dir, sha)
	st, err := os.Stat(p)
	if err != nil || !st.Mode().IsRegular() {
		return nil, nil
	}
	return &fileLoc{key: "cache " + sha, name: sha, from: "the cache", ref: p}, nil
}

func (c cacheStore) get(l *fileLoc) ([]byte, error) { return os.ReadFile(l.ref) }

// put keeps the bytes as cache/files/<sha256>, written whole or not at all.
func (c cacheStore) put(f fileIn) (*fileLoc, error) {
	if err := os.MkdirAll(c.dir, 0o700); err != nil {
		return nil, err
	}
	tmp, err := os.CreateTemp(c.dir, ".coord-file.")
	if err != nil {
		return nil, err
	}
	addScratch(tmp.Name())
	_, werr := tmp.Write(f.b)
	if cerr := tmp.Close(); werr == nil {
		werr = cerr
	}
	if werr == nil {
		werr = os.Rename(tmp.Name(), filepath.Join(c.dir, f.sha))
	}
	if werr != nil {
		os.Remove(tmp.Name())
		return nil, werr
	}
	return &fileLoc{key: "cache " + f.sha, name: f.sha, from: "the cache", ref: filepath.Join(c.dir, f.sha)}, nil
}

// --- A release of the record's repository: media-0 to media-f, and media.

type releaseStore struct {
	tag     string
	read    bool
	missing bool // the release does not exist
	rel     interface{}
	assets  []interface{}
	next    string // the next page of its assets, "" once all are read
}

var releases = map[string]*releaseStore{}

// release is the store of one release, read once per command.
func release(tag string) *releaseStore {
	if r := releases[repo+" "+tag]; r != nil {
		return r
	}
	r := &releaseStore{tag: tag}
	releases[repo+" "+tag] = r
	return r
}

func (r *releaseStore) load() error {
	if r.read {
		return nil
	}
	out, e, ok := ghErr(nil, "repos/"+repo+"/releases/tags/"+r.tag)
	if !ok {
		if has404(e) {
			r.read, r.missing = true, true
			return nil
		}
		return &ghFail{"cannot read release " + r.tag + " in " + repo, e}
	}
	r.rel, _ = decode(out)
	r.read, r.missing = true, false
	r.next = "repos/" + repo + "/releases/" + jRaw(jGet(r.rel, "id")) + "/assets?per_page=100"
	return nil
}

// find is the first asset whose name match takes, reading the release's
// assets page by page only as far as needed.
func (r *releaseStore) find(match func(string) bool) (interface{}, error) {
	if err := r.load(); err != nil || r.missing {
		return nil, err
	}
	for i := 0; ; i++ {
		for ; i < len(r.assets); i++ {
			if s, isStr := jGet(r.assets[i], "name").(string); isStr && match(s) {
				return r.assets[i], nil
			}
		}
		if r.next == "" {
			return nil, nil
		}
		path := r.next
		g := ghI(path, "")
		if g.status != 200 {
			return nil, &ghFail{"cannot list the assets of release " + r.tag + " in " + repo, []byte(g.errTxt)}
		}
		r.assets = append(r.assets, decodePage(path, g.body)...)
		r.next = g.next
		i--
	}
}

func (r *releaseStore) loc(a interface{}) *fileLoc {
	name, _ := jGet(a, "name").(string)
	return &fileLoc{key: "asset " + jRaw(jGet(a, "id")), name: name, from: "release asset " + r.tag + "/" + name,
		ref: jRaw(jGet(a, "id")), link: jRawOr(jGet(a, "browser_download_url"), "")}
}

// held says whether an asset holds its file: GitHub lists an upload that
// has not finished, or that broke off, under its name with another state
// ("open", or "starter" after a 502), and such an asset is not used.
func held(a interface{}) bool { return jGet(a, "state") == "uploaded" }

// exists gives every asset of the release kept under the hash, in name
// order, as media/ does: the same bytes may be kept under two extensions,
// and a bad copy is followed by the next.
func (r *releaseStore) exists(sha string) (*fileLoc, error) {
	if _, err := r.find(func(string) bool { return false }); err != nil {
		return nil, err
	}
	var as []interface{}
	for _, a := range r.assets {
		if n, isStr := jGet(a, "name").(string); isStr && keptName(n, sha) && held(a) {
			as = append(as, a)
		}
	}
	sort.SliceStable(as, func(i, j int) bool { return jRaw(jGet(as[i], "name")) < jRaw(jGet(as[j], "name")) })
	var first *fileLoc
	for i := len(as) - 1; i >= 0; i-- {
		l := r.loc(as[i])
		l.next = first
		first = l
	}
	return first, nil
}

func (r *releaseStore) get(l *fileLoc) ([]byte, error) {
	out, e, ok := ghErr(nil, "repos/"+repo+"/releases/assets/"+l.ref, "-H", "Accept: application/octet-stream")
	if !ok {
		return nil, &ghFail{"cannot read " + l.from, e}
	}
	return out, nil
}

// A release holds up to 1000 assets, each under 2 GiB (GitHub's About
// releases); past either, GitHub refuses the upload.
const (
	assetsPerRelease = 1000
	assetLimit       = 2 << 30
)

// refusedRx is GitHub's answer to a write that clashes with what is there:
// a release or an asset of the same name, which another writer may have
// just made.
var refusedRx = regexp.MustCompile(`\(HTTP 422\)`)

// reread forgets what was read of the release, so the next find reads it
// again from GitHub.
func (r *releaseStore) reread() {
	r.read, r.missing, r.rel, r.assets, r.next = false, false, nil, nil, ""
}

// create makes the release, published and never marked latest: a draft's
// asset URL changes when it is published, and a URL written in a text cannot
// be rewritten. When GitHub refuses it, another writer may have made it
// first: it is read again, and used when it is there.
func (r *releaseStore) create() error {
	about := "Files kept in Bunker memory's text, each named by its sha256; the text that shows one describes it."
	body := pretty(obj{{"tag_name", r.tag}, {"name", r.tag}, {"make_latest", "false"}, {"body", about}})
	out, e, ok := ghErr([]byte(body), "--method", "POST", "repos/"+repo+"/releases", "--input", "-")
	if ok {
		r.rel, _ = decode(out)
		r.missing, r.assets = false, nil
		r.next = "repos/" + repo + "/releases/" + jRaw(jGet(r.rel, "id")) + "/assets?per_page=100"
		fmt.Printf("created release %s in %s\n", r.tag, repo)
		return nil
	}
	if refusedRx.Match(e) {
		for n := 1; n <= 2; n++ {
			if n > 1 {
				settle()
			}
			r.reread()
			if err := r.load(); err != nil {
				return err
			}
			if !r.missing {
				fmt.Printf("release %s in %s was created by another writer\n", r.tag, repo)
				return nil
			}
		}
	}
	return &ghFail{"cannot create release " + r.tag + " in " + repo, e}
}

// put uploads the file as an asset named f.name, or finds one of that name,
// and checks it reads back as sent. The first file a release gets creates
// it. An upload GitHub refuses because an asset of that name came first
// (another writer's) is read again and used when it is the same bytes.
func (r *releaseStore) put(f fileIn) (*fileLoc, error) {
	if len(f.b) >= assetLimit {
		return nil, fmt.Errorf("%s is %d bytes, and GitHub takes a release asset only under 2 GiB", f.name, len(f.b))
	}
	if err := r.load(); err != nil {
		return nil, err
	}
	if r.missing {
		if err := r.create(); err != nil {
			return nil, err
		}
	}
	named := func(n string) bool { return n == f.name }
	a, err := r.find(named)
	if err != nil {
		return nil, err
	}
	if a == nil {
		if len(r.assets) >= assetsPerRelease {
			return nil, fmt.Errorf("release %s holds %d assets, as many as GitHub takes in one release", r.tag, len(r.assets))
		}
		url := jRaw(jGet(r.rel, "upload_url"))
		if i := strings.IndexByte(url, '{'); i >= 0 {
			url = url[:i]
		}
		// The bytes go from a file: gh sends a length only for a file, and
		// GitHub's uploads host refuses a body without one (gh reads --input -
		// to its end and sends it chunked: "Bad Content-Length (HTTP 400)").
		// The file goes when the call returns, or at exit if the call stops
		// coord.
		tmp, terr := os.CreateTemp("", "coord-upload.")
		if terr != nil {
			return nil, errors.New("cannot write a scratch file")
		}
		addScratch(tmp.Name())
		_, werr := tmp.Write(f.b)
		if cerr := tmp.Close(); werr == nil {
			werr = cerr
		}
		if werr != nil {
			os.Remove(tmp.Name())
			return nil, errors.New("cannot write a scratch file")
		}
		out, e, ok := ghErr(nil, "--method", "POST", url+"?name="+f.name, "-H", "Content-Type: "+f.typ, "--input", tmp.Name())
		os.Remove(tmp.Name())
		switch {
		case ok:
			a, _ = decode(out)
			r.assets = append(r.assets, a)
			fmt.Printf("uploaded %s as an asset of release %s\n", f.name, r.tag)
		case refusedRx.Match(e):
			for n := 1; n <= 2 && a == nil; n++ {
				if n > 1 {
					settle()
				}
				r.reread()
				if a, err = r.find(named); err != nil {
					return nil, err
				}
			}
			if a == nil {
				return nil, &ghFail{"GitHub did not take " + f.name + " as an asset of release " + r.tag, e}
			}
			fmt.Printf("%s is already an asset of release %s, uploaded by another writer\n", f.name, r.tag)
		default:
			return nil, &ghFail{"GitHub did not take " + f.name + " as an asset of release " + r.tag + "; read the release before trying again", e}
		}
	} else if held(a) {
		fmt.Printf("%s is already an asset of release %s\n", f.name, r.tag)
	}
	if !held(a) {
		return nil, fmt.Errorf("asset %s of release %s holds no file: GitHub lists it as %s, not uploaded (an upload under way, or one that broke off); read the release, and delete the asset if it stays so, before trying again",
			f.name, r.tag, jRawOr(jGet(a, "state"), "no state"))
	}
	// What GitHub records of the asset: its size, and its sha256 digest when
	// it has one.
	size, isNum := num(jGet(a, "size"))
	d := jGet(a, "digest")
	ds, dStr := d.(string)
	if !isNum || size != float64(len(f.b)) || !(d == nil || (dStr && ds == "sha256:"+f.sha)) {
		return nil, errors.New("release asset " + f.name + " is not recorded as the bytes sent (its size or digest differs)")
	}
	return r.loc(a), nil
}

// --- media/ on the default branch of the record's repository, from before
// the release assets.

type repoMediaStore struct {
	of        string // the repository read
	read      bool
	files     map[string]string // name in media/ -> blob id
	truncated bool
}

var repoMedia = &repoMediaStore{}

// load reads the Git tree once, since the contents API lists at most 1,000
// files of a folder.
func (m *repoMediaStore) load() error {
	if m.read && m.of == repo {
		return nil
	}
	m.of, m.read = repo, false
	out, e, ok := ghErr(nil, "repos/"+repo+"/git/trees/HEAD?recursive=1")
	m.files = map[string]string{}
	if !ok {
		// An empty repository has no tree, so no media/.
		if has404(e) || strings.Contains(string(e), "HTTP 409") {
			m.read = true
			return nil
		}
		return &ghFail{"cannot read the tree of " + repo, e}
	}
	v, good := decode(out)
	if !good {
		jqFail("the tree of " + repo)
	}
	m.read = true
	m.truncated = jGet(v, "truncated") == true
	tree, _ := jGet(v, "tree").([]interface{})
	for _, t := range tree {
		p, _ := jGet(t, "path").(string)
		if strings.HasPrefix(p, "media/") && jGet(t, "type") == "blob" {
			m.files[strings.TrimPrefix(p, "media/")], _ = jGet(t, "sha").(string)
		}
	}
	return nil
}

func (m *repoMediaStore) exists(sha string) (*fileLoc, error) {
	if err := m.load(); err != nil {
		return nil, err
	}
	// The same bytes may be kept under two extensions: every copy, in name
	// order, so a bad one is followed by the next.
	var names []string
	for name := range m.files {
		if keptName(name, sha) {
			names = append(names, name)
		}
	}
	if len(names) == 0 {
		if m.truncated {
			warn("the tree of " + repo + " is longer than GitHub lists at once; media/ may hold a file not seen")
		}
		return nil, nil
	}
	sort.Strings(names)
	var first *fileLoc
	for i := len(names) - 1; i >= 0; i-- {
		name := names[i]
		first = &fileLoc{key: "media/" + name, name: name, from: "media/" + name + " of " + repo, ref: "media/" + name, blob: m.files[name], next: first}
	}
	return first, nil
}

func (m *repoMediaStore) get(l *fileLoc) ([]byte, error) {
	out, e, ok := ghErr(nil, "repos/"+repo+"/contents/"+l.ref, "-H", "Accept: application/vnd.github.raw")
	if !ok {
		return nil, &ghFail{"cannot read " + l.from, e}
	}
	return out, nil
}

// put keeps nothing: new files go to the releases media-0 to media-f.
func (m *repoMediaStore) put(fileIn) (*fileLoc, error) { return nil, errNoPut }

// --- A local record's media/ folder, beside the record.

type localMediaStore struct{ dir string }

func (s localMediaStore) exists(sha string) (*fileLoc, error) {
	ents, err := os.ReadDir(s.dir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	// Every copy, in name order (ReadDir sorts), as in media/ on GitHub.
	var first *fileLoc
	for i := len(ents) - 1; i >= 0; i-- {
		if e := ents[i]; keptName(e.Name(), sha) && e.Type().IsRegular() {
			first = &fileLoc{key: "local " + e.Name(), name: e.Name(), from: "media/" + e.Name() + " of the local record",
				ref: filepath.Join(s.dir, e.Name()), link: "media/" + e.Name(), next: first}
		}
	}
	return first, nil
}

func (s localMediaStore) get(l *fileLoc) ([]byte, error) { return os.ReadFile(l.ref) }

func (s localMediaStore) put(f fileIn) (*fileLoc, error) {
	link, err := storeMedia(f.name, f.b)
	if err != nil {
		return nil, err
	}
	return &fileLoc{key: "local " + f.name, name: f.name, from: link + " of the local record", ref: filepath.Join(s.dir, f.name), link: link}, nil
}

// --- The place a text's URL names, when it is in the record's repository.

type urlStore struct{ url string }

var refRx = regexp.MustCompile(`^[A-Za-z0-9._/-]+$`)

// exists is the place the URL names: a release asset by its exact name, or
// a file of a branch, read as it is written. It checks no hash; the reader
// checks the bytes.
func (u urlStore) exists(sha string) (*fileLoc, error) {
	rest := u.url
	if i := strings.IndexAny(rest, "?#"); i >= 0 {
		rest = rest[:i]
	}
	rest = rest[len("https://github.com/"+repo+"/"):]
	switch {
	case strings.HasPrefix(rest, "releases/download/") && strings.Contains(rest[len("releases/download/"):], "/"):
		rest = rest[len("releases/download/"):]
		i := strings.IndexByte(rest, '/')
		tag, name := rest[:i], rest[i+1:]
		if !refRx.MatchString(tag) || strings.Contains(name, "/") {
			return nil, nil
		}
		r := release(tag)
		a, err := r.find(func(n string) bool { return n == name })
		if a == nil || err != nil {
			return nil, err
		}
		return r.loc(a), nil
	case (strings.HasPrefix(rest, "blob/") || strings.HasPrefix(rest, "raw/")) && strings.Contains(rest[strings.IndexByte(rest, '/')+1:], "/"):
		rest = rest[strings.IndexByte(rest, '/')+1:]
		if !refRx.MatchString(rest) {
			warn("did not follow a URL with characters a ref or path of coord store does not have")
			return nil, nil
		}
		ref := blobRef(rest)
		path := strings.TrimPrefix(rest, ref+"/")
		if p := "/" + path + "/"; strings.Contains(p, "/../") || strings.Contains(p, "/./") || strings.Contains(p, "//") {
			warn("did not follow a URL with an unusual path")
			return nil, nil
		}
		return &fileLoc{key: "contents " + path + "@" + ref, name: path[strings.LastIndexByte("/"+path, '/'):],
			from: path + " of " + repo, ref: path + "?ref=" + strings.ReplaceAll(ref, "/", "%2F")}, nil
	}
	return nil, nil
}

func (u urlStore) get(l *fileLoc) ([]byte, error) {
	if strings.HasPrefix(l.key, "asset ") {
		return (&releaseStore{}).get(l)
	}
	out, e, ok := ghErr(nil, "repos/"+repo+"/contents/"+l.ref, "-H", "Accept: application/vnd.github.raw")
	if !ok {
		return nil, &ghFail{"cannot read " + l.from, e}
	}
	return out, nil
}

func (u urlStore) put(fileIn) (*fileLoc, error) { return nil, errNoPut }

// blobRef is the ref of a blob or raw link REF/PATH: the longest branch that
// starts it, since a branch name may hold slashes; else its first segment.
func blobRef(rest string) string {
	first := rest
	if i := strings.IndexByte(rest, '/'); i >= 0 {
		first = rest[:i]
	}
	out, ok := ghQuiet("repos/" + repo + "/git/matching-refs/heads/" + first)
	best, bestLen := "", -1
	if ok {
		v, _ := decode(out)
		refs, _ := v.([]interface{})
		for _, r := range refs {
			s, isStr := jGet(r, "ref").(string)
			if !isStr {
				continue
			}
			b := strings.TrimPrefix(s, "refs/heads/")
			if strings.HasPrefix(rest, b+"/") && runeLen(b) >= bestLen {
				best, bestLen = b, runeLen(b)
			}
		}
	}
	if best == "" {
		return first
	}
	return best
}

// --- Reading: the files of a text, and each one from the stores.

// textFile is one file a text shows: its hash, its description, its URL
// ("" when read by hash) and the name it is saved under.
type textFile struct {
	sha, desc, url, save string
}

// fileLinkRx is a Markdown image or link, with an optional title in double
// quotes; its text may hold a bracket escaped with a backslash.
var fileLinkRx = regexp.MustCompile(`(!?)\[((?:[^\]\\\n]|\\[^\n])*)\]\(([^\s()<>]+)(?:[ \t]+"([^"\n]*)")?\)`)

// inRecord says whether a URL points into the record: on GitHub, into its
// repository; on a local record, its media/ folder.
func inRecord(url string) bool {
	if local != nil {
		return strings.HasPrefix(url, "media/")
	}
	return strings.HasPrefix(asciiLower(url), "https://github.com/"+asciiLower(repo)+"/")
}

// lastName is a URL's last name, without its query or fragment.
func lastName(url string) string {
	if i := strings.IndexAny(url, "?#"); i >= 0 {
		url = url[:i]
	}
	return url[strings.LastIndexByte(url, '/')+1:]
}

// filesIn are the files a text shows (OPERATE §9, What is a file), each
// once, in the order the text first shows them.
func filesIn(body string) []textFile {
	var fs []textFile
	seen := map[string]bool{}
	for _, m := range fileLinkRx.FindAllStringSubmatch(body, -1) {
		desc, url, title := m[2], m[3], m[4]
		sha := ""
		if t := strings.TrimPrefix(title, "sha256:"); t != title && sha256Rx.MatchString(t) {
			sha = t
		} else if inRecord(url) {
			if n := fileNameRx.FindStringSubmatch(lastName(url)); n != nil {
				sha = n[1]
			}
		}
		if sha == "" || seen[sha] {
			continue
		}
		seen[sha] = true
		save := sha
		if n := lastName(url); keptName(n, sha) {
			save = n
		}
		fs = append(fs, textFile{sha: sha, desc: desc, url: url, save: save})
	}
	return fs
}

// readStores are the stores a reader asks for f, in REFERENCE's order.
func readStores(f textFile) []fileStore {
	if local != nil {
		return []fileStore{localMediaStore{local.mediaDir()}}
	}
	st := []fileStore{cacheStore{filesDir()}}
	if f.url != "" && strings.HasPrefix(asciiLower(f.url), "https://github.com/"+asciiLower(repo)+"/") {
		st = append(st, urlStore{f.url})
	}
	return append(st, release("media-"+f.sha[:1]), repoMedia, release(mediaTag))
}

var (
	failed      int
	missing     int
	cacheWarned bool
	sha256Rx    = regexp.MustCompile(`^[0-9a-f]{64}$`)
)

// fetchFile saves one file into the --out directory from the first store
// that gives bytes of its hash.
func fetchFile(f textFile) {
	what := f.save
	if f.desc != "" {
		what = "\"" + f.desc + "\""
	}
	dest := filepath.Join(outDir, f.save)
	if st, err := os.Stat(dest); err == nil {
		if have, err := os.ReadFile(dest); st.Mode().IsRegular() && err == nil && sha256Hex(have) == f.sha {
			fmt.Printf("already saved %s (%d bytes, sha256 %s)\n", dest, len(have), f.sha)
		} else {
			errf("coord: %s already exists with other content; left as it is, nothing saved\n", dest)
			failed++
		}
		return
	}
	// A place is read once, and Git bytes already read are not read again
	// under another path to them (a link to media/ on a branch, and media/).
	// A store that cannot be asked, or a copy that cannot be read, may hold
	// the file: the last line says so instead of calling it missing.
	tried, readBlobs, unread := map[string]bool{}, map[string]bool{}, 0
	for _, s := range readStores(f) {
		first, err := s.exists(f.sha)
		if err != nil {
			if g, isGH := err.(*ghFail); isGH {
				ghErrOut(g.e)
			}
			errf("coord: %s (%s)\n", err.Error(), what)
			unread++
			continue
		}
		for l := first; l != nil; l = l.next {
			if tried[l.key] || (l.blob != "" && readBlobs[l.blob]) {
				continue
			}
			tried[l.key] = true
			b, err := s.get(l)
			if err != nil {
				if g, isGH := err.(*ghFail); isGH {
					ghErrOut(g.e)
				}
				errf("coord: cannot read %s (%s)\n", l.from, what)
				unread++
				continue
			}
			readBlobs[blobSHA(b)] = true
			if got := sha256Hex(b); got != f.sha {
				errf("coord: %s hashes to %s, not %s; not used\n", l.from, got, f.sha)
				continue
			}
			if _, isCache := s.(cacheStore); !isCache && local == nil {
				if _, err := (cacheStore{filesDir()}).put(fileIn{sha: f.sha, b: b}); err != nil && !cacheWarned {
					cacheWarned = true
					warn("cannot keep fetched files in " + filesDir() + " (" + err.Error() + "); the next read fetches them again")
				}
			}
			saveFile(dest, b, f.sha, l.from)
			return
		}
	}
	if unread > 0 {
		errf("coord: %d of the places to look could not be read, and no other gives %s (sha256 %s); fetch it again later\n", unread, what, f.sha)
	} else {
		errf("coord: no store gives %s (sha256 %s); its description stands for it\n", what, f.sha)
	}
	missing++
}

// saveFile writes b as dest, whole or not at all.
func saveFile(dest string, b []byte, sha, from string) {
	// A missing --out is made once a file is to be saved in it.
	if !isDir(outDir) {
		os.MkdirAll(outDir, 0o777)
	}
	part, err := os.CreateTemp(outDir, ".coord-fetch.")
	if err != nil {
		die("cannot write in " + outDir)
	}
	pname := part.Name()
	addScratch(pname)
	_, werr := part.Write(b)
	if cerr := part.Close(); werr == nil {
		werr = cerr
	}
	// The scratch file is private; a saved file gets the mode of any new file.
	os.Chmod(pname, newFileMode())
	if werr != nil || os.Rename(pname, dest) != nil {
		os.Remove(pname)
		errf("coord: cannot save %s\n", dest)
		failed++
		return
	}
	fmt.Printf("saved %s (%d bytes, sha256 %s) from %s\n", dest, len(b), sha, from)
}

func cmdFetch() {
	what := arg(0)
	if len(args) > 1 {
		die("fetch takes one comment id, '#N' or sha256")
	}
	if outDir == "" {
		outDir = "."
	}
	if _, err := os.Stat(outDir); err == nil && (!isDir(outDir) || !writable(outDir)) {
		die("--out " + outDir + " is not a directory that can be written")
	}
	var fs []textFile
	holder := ""
	switch {
	case sha256Rx.MatchString(what):
		fs = []textFile{{sha: what, save: what}}
	case len(what) > 1 && what[0] == '#' && isDigits(what[1:]):
		holder = "#" + what[1:]
		out, ok := gh("repos/" + repo + "/issues/" + what[1:])
		if !ok {
			die("cannot read Issue " + holder + " in " + repo)
		}
		tokenUser(false)
		v, good := decode(out)
		if !good {
			jqFail("Issue " + holder)
		}
		body, _ := jGet(v, "body").(string)
		fs = filesIn(body)
	case isDigits(what):
		holder = "comment " + what
		out, ok := gh("repos/" + repo + "/issues/comments/" + what)
		if !ok {
			die("cannot read comment " + what + " in " + repo)
		}
		tokenUser(false)
		c, good := decode(out)
		if !good {
			jqFail("comment " + what)
		}
		showMarks(c)
		body, _ := jGet(c, "body").(string)
		fs = filesIn(body)
	default:
		die("expected a comment id, '#N' (quoted in a shell) or a sha256")
	}
	if len(fs) == 0 {
		errf("coord: %s shows no file\n", holder)
		exit(1)
	}
	for _, f := range fs {
		fetchFile(f)
	}
	if failed != 0 || missing != 0 {
		exit(1)
	}
}

// --- The fetched files on this host: their size, and clearing them.

// fetchedFiles counts the files of the cache: those named by a sha256.
func fetchedFiles(dir string) (n int, size int64, names []string) {
	ents, err := os.ReadDir(dir)
	if err != nil {
		return 0, 0, nil
	}
	for _, e := range ents {
		if !sha256Rx.MatchString(e.Name()) || !e.Type().IsRegular() {
			continue
		}
		if st, err := e.Info(); err == nil {
			n++
			size += st.Size()
			names = append(names, e.Name())
		}
	}
	return n, size, names
}

func doctorFiles() {
	dir := filesDir()
	n, size, _ := fetchedFiles(dir)
	if n == 0 {
		row("info", "fetched files: none in "+dir)
		return
	}
	row("info", fmt.Sprintf("fetched files: %d (%d bytes) in %s; coord doctor --clear-files deletes them, and a file deleted is fetched again when read", n, size, dir))
}

// clearFiles deletes the fetched files: the files of cache/files/ named by a
// sha256, and nothing else.
func clearFiles() {
	dir := filesDir()
	_, _, names := fetchedFiles(dir)
	n, size := 0, int64(0)
	for _, name := range names {
		p := filepath.Join(dir, name)
		st, err := os.Lstat(p)
		if err != nil {
			continue
		}
		if err := os.Remove(p); err != nil {
			errf("coord: cannot delete %s (%s)\n", p, err.Error())
			exit(1)
		}
		n++
		size += st.Size()
	}
	fmt.Printf("deleted %d fetched files (%d bytes) from %s\n", n, size, dir)
}

// --- Writing: the files a text names, stored before the text.

// fileCmds are the commands that take --file: each writes a text.
var fileCmds = map[string]bool{"note": true, "request": true, "result": true, "state": true,
	"issue-new": true, "body-set": true, "section-set": true, "result-set": true}

// fileOpts are the paths --file named, in order, each once.
var fileOpts []string

// namedFile is one file --file named: the path as given and the file read
// from it.
type namedFile struct {
	path string
	f    fileIn
}

var (
	named     []*namedFile
	inFiles   bool              // the files of the text are being stored
	replayed  bool              // replayFiles has read the queued bytes
	filesKept map[string]string // sha256 -> the URL the text shows
)

// drivePathRx is a path from a drive letter with forward slashes, C:/dir.
var drivePathRx = regexp.MustCompile(`^([A-Za-z]):(/.*)$`)

// nativePath gives a file or folder named in Git Bash's form (/c/dir, /tmp)
// in Windows' own, as cygpath -m prints it (C:/dir): the launcher has Git
// Bash hand coord every argument as written (MSYS2_ARG_CONV_EXCL), so only
// the arguments that name a file or folder are converted, here. Elsewhere,
// or when cygpath is missing or fails, the value stays as given.
func nativePath(p string) string {
	return winPath(runtime.GOOS, func(p string) (string, error) {
		out, err := exec.Command("cygpath", "-m", p).Output()
		return strings.TrimRight(string(out), "\r\n"), err
	}, p)
}

func winPath(goos string, cygpath func(string) (string, error), p string) string {
	if goos != "windows" || !strings.HasPrefix(p, "/") {
		return p
	}
	if q, err := cygpath(p); err == nil && q != "" {
		return q
	}
	return p
}

// pathBadRx are the characters no link to a path can hold, even in angle
// brackets.
var pathBadRx = regexp.MustCompile(`[\t\n\f\r<>]`)

// linkForms are the targets a writer's link to --file path may have: the
// path as written and, on Windows, its other spellings (C:\dir, C:/dir and
// Git Bash's /c/dir, to which nativePath has turned it); then the same with
// each space as %20.
func linkForms(goos, path string) (exact, enc []string) {
	forms := []string{path}
	if goos == "windows" {
		s := strings.ReplaceAll(path, `\`, "/")
		forms = append(forms, s, strings.ReplaceAll(s, "/", `\`))
		if m := drivePathRx.FindStringSubmatch(s); m != nil {
			forms = append(forms, "/"+asciiLower(m[1])+m[2])
		}
	}
	for _, f := range forms {
		if !inList(exact, f) {
			exact = append(exact, f)
		}
	}
	for _, f := range exact {
		if g := strings.ReplaceAll(f, " ", "%20"); g != f && !inList(enc, g) {
			enc = append(enc, g)
		}
	}
	return exact, enc
}

// fileLink is one Markdown link of a text: its span, its description's
// span, its whole destination, whether it has a title, and the --file
// operand it links (an index into paths), -1 for none.
type fileLink struct {
	start, end, ds, de int
	dest               string
	titled             bool
	owner              int
}

var (
	linkOpenRx  = regexp.MustCompile(`!?\[((?:[^\]\\\n]|\\[^\n])*)\]\(`)
	linkTitleRx = regexp.MustCompile(`^[ \t]+("[^"\n]*"|'[^'\n]*'|\([^()\n]*\))\)`)
	bareTitleRx = regexp.MustCompile(`[ \t]+("[^"\n]*"|'[^'\n]*'|\([^()\n]*\))$`)
)

// fileLinks reads each link of a text once and gives it the one --file
// operand its whole destination names: an operand spelled as the link is
// before one whose spaces the link writes as %20. A link two operands could
// own is refused, before anything is kept.
func fileLinks(goos, text string, paths []string) ([]fileLink, error) {
	exact, enc := make([][]string, len(paths)), make([][]string, len(paths))
	for i, p := range paths {
		exact[i], enc[i] = linkForms(goos, p)
	}
	owners := func(dest string, forms [][]string) []int {
		var o []int
		for i, f := range forms {
			if inList(f, dest) {
				o = append(o, i)
			}
		}
		return o
	}
	var out []fileLink
	last := 0
	for _, m := range linkOpenRx.FindAllStringSubmatchIndex(text, -1) {
		if m[0] < last {
			continue
		}
		l := fileLink{start: m[0], ds: m[2], de: m[3], owner: -1}
		i := m[1]
		if i < len(text) && text[i] == '<' {
			j := strings.IndexAny(text[i+1:], "<>\n")
			if j < 0 || text[i+1+j] != '>' {
				continue
			}
			l.dest, i = text[i+1:i+1+j], i+2+j
			if i < len(text) && text[i] == ')' {
				l.end = i + 1
			} else if t := linkTitleRx.FindStringIndex(text[i:]); t != nil {
				l.end, l.titled = i+t[1], true
			} else {
				continue
			}
		} else {
			depth, j := 0, i
			for ; j < len(text) && text[j] != '\n'; j++ {
				if c := text[j]; c == '\\' && j+1 < len(text) {
					j++
				} else if c == '(' {
					depth++
				} else if c == ')' {
					if depth == 0 {
						break
					}
					depth--
				}
			}
			if j >= len(text) || text[j] != ')' {
				continue
			}
			l.dest, l.end = text[i:j], j+1
			if t := bareTitleRx.FindStringIndex(l.dest); t != nil {
				l.dest, l.titled = l.dest[:t[0]], true
			}
		}
		o := owners(l.dest, exact)
		if len(o) == 0 {
			o = owners(l.dest, enc)
		}
		if len(o) > 1 {
			return nil, fmt.Errorf("the link to %s could be --file %s or --file %s: name each file once, linked as written", l.dest, paths[o[0]], paths[o[1]])
		}
		if len(o) == 1 {
			l.owner = o[0]
		}
		out = append(out, l)
		last = l.end
	}
	return out, nil
}

// prepFiles checks the files --file named, before anything is read from
// GitHub or written: each is a file that can be read, the text links it
// with a description, and the path can stand as a link's target. A replayed
// write reads the bytes the outbox kept, so it needs no file of the
// writer's.
func prepFiles() {
	if len(fileOpts) == 0 {
		return
	}
	if !fileCmds[cmdName] {
		die("unknown option --file")
	}
	if bodyFile == "" {
		die("--file needs the text that shows the file: give --body or --body-file, with a link [description](PATH) where the file belongs")
	}
	text := string(readFile(bodyFile))
	for _, p := range fileOpts {
		if pathBadRx.MatchString(p) {
			die("--file " + p + ": a link cannot name a path that holds <, > or a line break; copy or rename the file")
		}
	}
	links, err := fileLinks(runtime.GOOS, text, fileOpts)
	if err != nil {
		die(err.Error() + "; nothing written")
	}
	for i, p := range fileOpts {
		dest := p
		if strings.ContainsAny(p, " ()") {
			dest = "<" + p + ">"
		}
		mine, titled := 0, false
		for _, l := range links {
			if l.owner != i {
				continue
			}
			if l.titled {
				titled = true
				continue
			}
			mine++
			if strings.TrimFunc(text[l.ds:l.de], isSpace) == "" {
				die("a link to --file " + p + " has no description: say in words what the file shows, for a reader that cannot open it")
			}
		}
		if mine == 0 && titled {
			die("--file " + p + " is linked only with a title, and a titled link is left as written: drop the title, [description](" + dest + ")")
		}
		if mine == 0 {
			die("--file " + p + " is not linked from the text: write [description](" + dest + ") where the file belongs, ![description](" + dest + ") for an image")
		}
		if replayID != "" {
			// The bytes are the outbox's, read once the event is open.
			named = append(named, &namedFile{path: p})
			continue
		}
		if !isFile(p) || !readable(p) {
			die("--file " + p + " is not a file that can be read")
		}
		named = append(named, &namedFile{path: p, f: fileFor(p, readBytes(p), "")})
	}
}

// replayFiles reads the bytes of the files --file named from the queued
// event, as they were when the write was queued, once.
func replayFiles() {
	if replayID == "" || outEv == nil || replayed {
		return
	}
	replayed = true
	kept := asMap(asMap(outEv.data["replay"])["named"])
	for _, n := range named {
		v, ok := kept[n.path].(string)
		if !ok {
			die("the queued write keeps no bytes for --file " + n.path)
		}
		b, _ := base64.StdEncoding.DecodeString(v)
		// file(1) reads a copy, under the name the writer gave.
		dir, err := os.MkdirTemp("", "coord-file-")
		if err != nil {
			die("cannot write a scratch file")
		}
		addScratch(dir)
		read := filepath.Join(dir, filepath.Base(n.path))
		if os.WriteFile(read, b, 0o600) != nil {
			die("cannot write a scratch file")
		}
		n.f = fileFor(read, b, "")
	}
}

// fileFor is the file to keep for bytes read from path: named
// <sha256>.<ext> by the path's extension, of the type typ, file(1)'s, the
// extension's, or application/octet-stream.
func fileFor(path string, b []byte, typ string) fileIn {
	ext := extOf(path)
	if typ == "" {
		typ = typeOf(path, ext, "")
	}
	sha := sha256Hex(b)
	name := sha
	if ext != "" {
		name += "." + ext
	}
	return fileIn{path: path, name: name, typ: typ, sha: sha, b: b}
}

// extOf is the extension a file at path is kept under: its last one, in
// lowercase, when it is one a file name may have.
func extOf(path string) string {
	base := filepath.Base(path)
	ext := ""
	if i := strings.LastIndexByte(base, '.'); i >= 0 {
		ext = asciiLower(base[i+1:])
	}
	if !extRx.MatchString(ext) {
		return ""
	}
	return ext
}

// typeOf is the media type of the file at path: file(1)'s, unless it
// cannot tell (application/octet-stream), else the extension's, else
// application/octet-stream, with a warning that ends with hint.
func typeOf(path, ext, hint string) string {
	if t, ok := mimeType(path); ok && t != "application/octet-stream" {
		return t
	}
	if t, _, err := mime.ParseMediaType(mime.TypeByExtension("." + ext)); ext != "" && err == nil && mimeRx.MatchString(t) {
		return t
	}
	warn("cannot tell the type of " + path + "; keeping it as application/octet-stream" + hint)
	return "application/octet-stream"
}

// keptBytes are the bytes of the files --file named, for the outbox.
func keptBytes() map[string]interface{} {
	m := map[string]interface{}{}
	for _, n := range named {
		m[n.path] = base64.StdEncoding.EncodeToString(n.f.b)
	}
	return m
}

// takeFiles stores the files --file named, each once, and gives the text
// with each link to one in the form OPERATE §9 gives: an image shown, any
// other file linked, with the URL of its place and its sha256 as the title.
// A file not stored stops the command before any text is written. A text
// with no file is given back as it is.
func takeFiles(b []byte) []byte {
	if len(named) == 0 {
		return b
	}
	if filesKept == nil {
		replayFiles()
		inFiles = true
		filesKept = map[string]string{}
		for _, n := range named {
			if _, done := filesKept[n.f.sha]; done {
				continue
			}
			url, err := keepFile(n.f)
			if err != nil {
				if g, isGH := err.(*ghFail); isGH {
					ghErrOut(g.e)
				}
				errf("coord: cannot keep --file %s: %s; nothing written\n", n.path, err.Error())
				exit(1)
			}
			filesKept[n.f.sha] = url
		}
		inFiles = false
	}
	return linkFiles(b, filesKept)
}

// linkFiles gives the text with each link to a file --file named in the
// form OPERATE §9 gives, by the URL urls names for its sha256. A file urls
// has no URL for is left as linked.
func linkFiles(b []byte, urls map[string]string) []byte {
	text := string(b)
	paths := make([]string, len(named))
	for i, n := range named {
		paths[i] = n.path
	}
	links, err := fileLinks(runtime.GOOS, text, paths)
	if err != nil {
		die(err.Error() + "; nothing written")
	}
	var out strings.Builder
	last := 0
	for _, l := range links {
		if l.owner < 0 || l.titled {
			continue
		}
		url, has := urls[named[l.owner].f.sha]
		if !has {
			continue
		}
		out.WriteString(text[last:l.start])
		out.WriteString(fileRef(text[l.ds:l.de], url, named[l.owner].f))
		last = l.end
	}
	out.WriteString(text[last:])
	return []byte(out.String())
}

// asShownIn gives the text as it would read with each file --file named
// linked by the URL old, a text already in the record, shows that file's
// sha256 by. It keeps and reads nothing, so a write that compares itself
// with a text in the record (a note's --key, issue-new's title) is refused
// before any file is kept. A file old does not show is left as linked, so
// the text does not read as old.
func asShownIn(b []byte, old string) []byte {
	if len(named) == 0 {
		return b
	}
	replayFiles()
	urls := map[string]string{}
	for _, m := range fileLinkRx.FindAllStringSubmatch(old, -1) {
		if sha := strings.TrimPrefix(m[4], "sha256:"); len(m[4]) == len("sha256:")+64 && sha256Rx.MatchString(sha) {
			if _, has := urls[sha]; !has {
				urls[sha] = m[3]
			}
		}
	}
	return linkFiles(b, urls)
}

// fileRef is a file as a text shows it (OPERATE §9).
func fileRef(desc, url string, f fileIn) string {
	bang := ""
	if strings.HasPrefix(f.typ, "image/") {
		bang = "!"
	}
	return bang + "[" + desc + "](" + url + ` "sha256:` + f.sha + `")`
}

// altText is a description as one line of a link's text: its whitespace
// runs made one space, and the characters that would end the text escaped.
func altText(s string) string {
	s = strings.Join(strings.FieldsFunc(s, isSpace), " ")
	return strings.NewReplacer(`\`, `\\`, `[`, `\[`, `]`, `\]`).Replace(s)
}

// keepFile keeps f where the record keeps new files, or finds it kept
// under its hash, and gives the URL a text shows it by.
func keepFile(f fileIn) (string, error) {
	if local != nil {
		st := localMediaStore{local.mediaDir()}
		l, err := st.exists(f.sha)
		if err != nil {
			return "", err
		}
		for ; l != nil; l = l.next {
			if have, err := st.get(l); err == nil && sha256Hex(have) == f.sha {
				fmt.Printf("%s is already in %s\n", l.link, st.dir)
				return l.link, nil
			}
		}
		if l, err = st.put(f); err != nil {
			return "", err
		}
		return l.link, nil
	}
	return keepGitHub(f)
}

// keepGitHub keeps f in the repository repo names: the copy kept under its
// hash first, in the release media-<first hex digit>, media/ or the release
// media from before, and else a new asset of media-<first hex digit>. A
// copy whose recorded hash differs is not used.
func keepGitHub(f fileIn) (string, error) {
	own := release("media-" + f.sha[:1])
	for _, st := range []fileStore{own, repoMedia, release(mediaTag)} {
		l, err := st.exists(f.sha)
		if err != nil {
			return "", err
		}
		for ; l != nil; l = l.next {
			if l.blob != "" {
				if l.blob != blobSHA(f.b) {
					continue
				}
				branch, err := defaultBranch()
				if err != nil {
					return "", err
				}
				url := "https://github.com/" + repo + "/blob/" + branch + "/" + l.ref
				if strings.HasPrefix(f.typ, "image/") {
					url += "?raw=true"
				}
				fmt.Printf("%s is already in %s\n", l.ref, repo)
				return url, nil
			}
			if r, isRel := st.(*releaseStore); isRel && r.sameAsset(l, f) {
				fmt.Printf("%s is already an asset of release %s\n", l.name, r.tag)
				return l.link, nil
			}
		}
	}
	l, err := own.put(f)
	if err != nil {
		return "", err
	}
	return l.link, nil
}

// sameAsset says whether the asset at l holds f by what GitHub records of
// it: uploaded, its size, and its sha256 digest when it has one.
func (r *releaseStore) sameAsset(l *fileLoc, f fileIn) bool {
	for _, a := range r.assets {
		if jRaw(jGet(a, "id")) != l.ref {
			continue
		}
		size, isNum := num(jGet(a, "size"))
		d, _ := jGet(a, "digest").(string)
		return held(a) && isNum && size == float64(len(f.b)) && (d == "" || d == "sha256:"+f.sha)
	}
	return false
}

var branchOf = map[string]string{}

// defaultBranch is the default branch of repo, read once.
func defaultBranch() (string, error) {
	if b := branchOf[repo]; b != "" {
		return b, nil
	}
	out, e, ok := ghErr(nil, "repos/"+repo)
	v, _ := decode(out)
	b := jRawOr(jGet(v, "default_branch"), "")
	if !ok || b == "" {
		return "", &ghFail{"cannot read the default branch of " + repo, e}
	}
	branchOf[repo] = b
	return b, nil
}
