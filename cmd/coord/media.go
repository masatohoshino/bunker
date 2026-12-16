package main

import (
	"bytes"
	"crypto/sha1"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
)

// Files of any type (OPERATE §9). A file is named by its sha256, so the same
// bytes always land on the same name and a rerun finds them. The release
// "media" holds files coord store kept before the releases media-0 to
// media-f; it is read, and given no new file.
const mediaTag = "media"

func sha256Hex(b []byte) string {
	s := sha256.Sum256(b)
	return hex.EncodeToString(s[:])
}

// blobSHA is Git's blob id of a file, which the contents API returns as its sha.
func blobSHA(b []byte) string {
	h := sha1.New()
	fmt.Fprintf(h, "blob %d\x00", len(b))
	h.Write(b)
	return hex.EncodeToString(h.Sum(nil))
}

var secretRx = regexp.MustCompile(`(jwt|X-Amz-[A-Za-z]+|token|sig)=[^&\t-\r \x{1680}\x{2000}-\x{2006}\x{2008}-\x{200a}\x{2028}\x{2029}\x{205f}\x{3000}"]*`)

// ghErrOut prints gh's error text without a signed URL's token in it (a
// release asset is served through a signed redirect), at most three lines.
func ghErrOut(e []byte) {
	s := secretRx.ReplaceAllString(string(e), "${1}=…")
	n := 0
	for i := 0; i < len(s); i++ {
		if s[i] == '\n' {
			n++
			if n == 3 {
				s = s[:i+1]
				break
			}
		}
	}
	os.Stderr.WriteString(s)
}

func has404(e []byte) bool { return bytes.Contains(e, []byte("HTTP 404")) }

var (
	typeRx = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9.+_-]*/[A-Za-z0-9][A-Za-z0-9.+_-]*$`)
	mimeRx = regexp.MustCompile(`^[a-z0-9.+_-]+/[a-z0-9.+_-]+$`)
	extRx  = regexp.MustCompile(`^[a-z0-9]+$`)
)

// mimeType asks file(1) for the type, as the bash coord did.
func mimeType(path string) (string, bool) {
	if _, err := exec.LookPath("file"); err != nil {
		return "", false
	}
	out, err := exec.Command("file", "-b", "--mime-type", path).Output()
	if err != nil {
		return "", false
	}
	t := strings.TrimRight(string(out), "\n")
	return t, mimeRx.MatchString(t)
}

func readable(path string) bool {
	f, err := os.Open(path)
	if err != nil {
		return false
	}
	f.Close()
	return true
}

func cmdStore() {
	issue, file := arg(0), nativePath(arg(1))
	needIssue(issue)
	if file == "" {
		die("store needs a file: coord store <issue> <file> --source TEXT --body-file F")
	}
	if !isFile(file) || !readable(file) {
		die(file + " is not a file that can be read")
	}
	if len(args) > 2 {
		die("store takes one file")
	}
	needActor()
	if source == "" {
		die("store needs --source: who or what made the file (a camera, a screenshot of what, a tool)")
	}
	oneLine("--source", source)
	noMention("--source", hereString(source))
	if bodyFile == "" {
		die("store needs --body-file: a text description of the file, for a reader that cannot open it")
	}
	desc := checkBody(bodyFile)
	nonblank(bodyFile, desc)
	base := filepath.Base(file)
	if !keySet {
		key = base
	}
	oneLine("--key", key)
	key = sedTrim(key)
	if key == "" {
		die("--key is empty; give the heading of the note")
	}
	noMention("--key", hereString(key))
	typ := ""
	if typeOpt != "" {
		if !typeRx.MatchString(typeOpt) {
			die("--type '" + typeOpt + "' is not a media type such as image/png")
		}
		typ = asciiLower(typeOpt)
	} else {
		typ = typeOf(file, extOf(file), " (pass --type to name it)")
	}
	f := fileFor(file, readBytes(file), typ)
	inFiles = true
	link, err := keepFile(f)
	inFiles = false
	if err != nil {
		if g, isGH := err.(*ghFail); isGH {
			ghErrOut(g.e)
		}
		errf("coord: cannot keep %s: %s; nothing written\n", file, err.Error())
		exit(1)
	}
	var t strings.Builder
	fmt.Fprintf(&t, "<!-- coord:v1 kind=note -->\nActor: %s\n", actor)
	fmt.Fprintf(&t, "Media: [%s](%s) (%s, %d bytes)\n", lastName(link), link, typ, len(f.b))
	fmt.Fprintf(&t, "Source: %s\n\n## %s\n\n", source, key)
	t.Write(desc)
	if len(desc) > 0 && desc[len(desc)-1] != '\n' {
		t.WriteString("\n")
	}
	// The file itself, an image shown and any other type linked, its
	// description as the text (OPERATE §9).
	fmt.Fprintf(&t, "\n%s\n", fileRef(altText(string(desc)), link, f))
	// A rerun finds its note: one with this very text stands.
	for _, c := range comments(issue) {
		if s, isStr := jGet(c, "body").(string); isStr && sameText(s, t.String()) {
			fmt.Printf("the note for %s is already on #%s: comment %s; not posted again\n", f.name, issue, jRawOr(jGet(c, "id"), ""))
			return
		}
	}
	id, code := post(issue, t.String())
	if code != 0 {
		exit(1)
	}
	fmt.Printf("posted note on #%s: comment %s\n", issue, id)
}
