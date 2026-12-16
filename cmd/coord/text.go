package main

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Three notions of whitespace meet in coord, each from the tool the bash coord
// used for the step, so that a value is judged the same way it always was.

// isWS is \s of the record parser: Unicode White_Space.
func isWS(r rune) bool {
	return (r >= '\t' && r <= '\r') || r == 0x85 || unicode.Is(unicode.Z, r)
}

// isSpace is [[:space:]] where a line is trimmed (sed, awk): ASCII
// whitespace and the Unicode spaces of the C library, which leaves out the
// no-break spaces.
func isSpace(r rune) bool {
	switch {
	case r == ' ' || (r >= '\t' && r <= '\r'):
		return true
	case r == 0x1680, r >= 0x2000 && r <= 0x2006, r >= 0x2008 && r <= 0x200a,
		r == 0x2028, r == 0x2029, r == 0x205f, r == 0x3000:
		return true
	}
	return false
}

// isGrepSpace is [[:space:]] where a file or value is searched (grep): ASCII
// whitespace and every space separator.
func isGrepSpace(r rune) bool {
	return r == ' ' || (r >= '\t' && r <= '\r') || unicode.Is(unicode.Zs, r)
}

const (
	wsClass    = `[\t-\r\x{85}\p{Z}]`
	nonWSClass = `[^\t-\r\x{85}\p{Z}]`
)

// rx compiles a pattern of the record parser, where \s and \S are Unicode.
func rx(p string) *regexp.Regexp {
	p = strings.ReplaceAll(p, `\s`, wsClass)
	p = strings.ReplaceAll(p, `\S`, nonWSClass)
	return regexp.MustCompile(p)
}

func trimWS(s string) string      { return strings.TrimFunc(s, isWS) }
func trimRightWS(s string) string { return strings.TrimRightFunc(s, isWS) }

// collapseWS replaces each run of whitespace with one space.
func collapseWS(s string) string {
	var b strings.Builder
	in := false
	for _, r := range s {
		if isWS(r) {
			if !in {
				b.WriteByte(' ')
			}
			in = true
			continue
		}
		in = false
		b.WriteRune(r)
	}
	return b.String()
}

// linesOf splits on newlines after dropping carriage returns; an empty text
// has no lines.
func linesOf(s string) []string {
	s = strings.ReplaceAll(s, "\r", "")
	if s == "" {
		return []string{}
	}
	return strings.Split(s, "\n")
}

// runeLen and runeSlice count characters, not bytes.
func runeLen(s string) int { return utf8.RuneCountInString(s) }

func runeSlice(s string, from, to int) string {
	r := []rune(s)
	if from < 0 {
		from = 0
	}
	if to > len(r) {
		to = len(r)
	}
	if from >= to {
		return ""
	}
	return string(r[from:to])
}

// validUTF8 replaces invalid bytes with U+FFFD, as a file read as text is.
func validUTF8(b []byte) string {
	if utf8.Valid(b) {
		return string(b)
	}
	return strings.ToValidUTF8(string(b), "�")
}

func asciiLower(s string) string {
	b := []byte(s)
	for i, c := range b {
		if c >= 'A' && c <= 'Z' {
			b[i] = c + 32
		}
	}
	return string(b)
}

func asciiUpper(s string) string {
	b := []byte(s)
	for i, c := range b {
		if c >= 'a' && c <= 'z' {
			b[i] = c - 32
		}
	}
	return string(b)
}

// sedTrim trims each line of a value and drops trailing newlines, as a
// value trimmed through sed and read back from a command substitution.
func sedTrim(v string) string {
	ls := strings.Split(v, "\n")
	for i, l := range ls {
		ls[i] = strings.TrimFunc(l, isSpace)
	}
	return strings.TrimRight(strings.Join(ls, "\n"), "\n")
}

// stripTrailing drops the whitespace at the end of every line of an output.
func stripTrailing(s string) string {
	ls := strings.Split(s, "\n")
	for i, l := range ls {
		ls[i] = strings.TrimRightFunc(l, isSpace)
	}
	return strings.Join(ls, "\n")
}

// hasNonSpace reports a character other than whitespace.
func hasNonSpace(s string) bool {
	for _, r := range s {
		if !isGrepSpace(r) {
			return true
		}
	}
	return false
}

// A v1 or pre-v1 Run marker anywhere in a value, matched case-insensitively
// line by line: the coord: namespace, a run-request, run-result or
// run-superseded marker under any prefix, or a run marker carrying a Run id
// (run:rNN, run-reconcile:rNN, run-result id=rNN). An unrelated HTML comment
// such as a truncated-run-log placeholder is not a marker.
var markerRx = regexp.MustCompile(`<!--[\t-\r \p{Zs}]*(coord:|([a-z0-9]+[:-])*run(-(request|result|superseded)([^a-z]|$)|(-[a-z]+)?(:|[\t-\r \p{Zs}]+id=)r[0-9]))`)

func hasMarker(text string) bool {
	for _, l := range strings.Split(text, "\n") {
		if markerRx.MatchString(asciiLower(l)) {
			return true
		}
	}
	return false
}

// A value that becomes one header line: one line, and no marker.
func oneLine(name, v string) {
	if strings.ContainsAny(v, "\n\r") {
		die(name + " must be one line")
	}
	if hasMarker(v) {
		die(name + " contains a literal Run marker; say it in words")
	}
}

// A mention (an at-sign that starts a word, before a login or an App's name)
// can start a GitHub App's work that no launch authorized (OPERATE §2). coord
// writes none in a body, heading, title or header value. GitHub makes one only
// from plain text, so plainText first blanks what it renders as code or a
// link, keeping the lines: fenced code blocks, code spans and the URLs it
// links by itself (http or https, or www., then a domain with a dot). Another
// scheme, or no domain, stays plain text, and so does a quote. The at-sign
// inside an actor or an email address follows a letter and is not one; the
// Actor: line is never checked. It works on bytes.
var (
	fenceOpenRx = regexp.MustCompile("^ ? ? ?((?:[-*+]|[0-9]{1,9}[.)]) +)?(```|~~~)")
	fenceRunRx  = regexp.MustCompile("(`+|~+)")
	ticksRx     = regexp.MustCompile("`+")
	urlRx       = regexp.MustCompile(`(https?://|www\.)[A-Za-z0-9_-]+(\.[A-Za-z0-9_-]+)+[^ \t<>]*`)
	mentionRx   = regexp.MustCompile(`(^|[^A-Za-z0-9_])@[A-Za-z0-9][A-Za-z0-9_-]*`)
)

func plainLines(text string) []string {
	ls := strings.Split(text, "\n")
	if strings.HasSuffix(text, "\n") {
		ls = ls[:len(ls)-1]
	}
	out := make([]string, 0, len(ls))
	fenced := fencedLines(ls)
	for i, line := range ls {
		if fenced[i] {
			out = append(out, "")
			continue
		}
		s, o := line, ""
		for {
			loc := ticksRx.FindStringIndex(s)
			if loc == nil {
				break
			}
			start, n := loc[0], loc[1]-loc[0]
			rest := s[loc[1]:]
			r, off, end := rest, 0, -1
			for {
				l2 := ticksRx.FindStringIndex(r)
				if l2 == nil {
					break
				}
				if l2[1]-l2[0] == n {
					end = off + l2[1]
					break
				}
				off += l2[1]
				r = r[l2[1]:]
			}
			if end >= 0 {
				o += s[:start] + " "
				s = rest[end:]
			} else {
				o += s[:start+n]
				s = rest
			}
		}
		s = o + s
		s = urlRx.ReplaceAllString(s, " ")
		out = append(out, s)
	}
	return out
}

// fencedLines marks the lines of ls that open, are inside or close a fenced
// code block: a run of three backticks or tildes that starts its own line,
// indented by at most three spaces, or a list item's text.
func fencedLines(ls []string) []bool {
	f := make([]bool, len(ls))
	fence := ""
	var closeRx *regexp.Regexp
	for i, line := range ls {
		if fence != "" {
			if closeRx.MatchString(line) {
				fence = ""
			}
			f[i] = true
			continue
		}
		m := fenceOpenRx.FindStringSubmatchIndex(line)
		if m == nil {
			continue
		}
		loc := fenceRunRx.FindStringIndex(line)
		run := line[loc[0]:loc[1]]
		if run[0] == '`' && strings.Contains(line[loc[1]:], "`") {
			continue
		}
		// A fence opened in a list item closes at the item's indent, and
		// with a run of at least its own characters.
		indent := 0
		if m[2] >= 0 {
			indent = loc[0]
		}
		fence = run
		closeRx = regexp.MustCompile("^ {0," + strconv.Itoa(indent+3) + "}" + regexp.QuoteMeta(fence) + "+[ \t]*$")
		f[i] = true
	}
	return f
}

// noMention stops before anything is written when a value mentions anyone.
func noMention(name, text string) {
	for i, l := range plainLines(text) {
		m := mentionRx.FindString(l)
		if m == "" {
			continue
		}
		at := strings.IndexByte(m, '@')
		die(fmt.Sprintf("%s mentions @%s (line %d) in plain text, which can start a GitHub App's work; write the name without the at-sign, or in a code span, and run again. Nothing was written", name, m[at+1:], i+1))
	}
}

// uriEscape percent-encodes every byte but the unreserved ones.
func uriEscape(s string) string {
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		c := s[i]
		if (c >= 'A' && c <= 'Z') || (c >= 'a' && c <= 'z') || (c >= '0' && c <= '9') || strings.IndexByte("-_.!~*'()", c) >= 0 {
			b.WriteByte(c)
		} else {
			fmt.Fprintf(&b, "%%%02X", c)
		}
	}
	return b.String()
}
