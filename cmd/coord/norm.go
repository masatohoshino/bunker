package main

import (
	"strings"
	"unicode"
	"unicode/utf8"

	"golang.org/x/text/cases"
	unorm "golang.org/x/text/unicode/norm"
)

// Search normalization (store spec §8.2): search = casefold(NFKC(text)), with
// a hyphen between two letters dropped. NFC and NFD input then match,
// full-width and half-width forms match, ß folds to ss, and to-do matches
// todo. The original text is kept for display. A query term also matches
// as two whole words with one space between them (termForms, termMatches),
// so todo matches to do: a word written whole, with a hyphen or as two words
// is one word to find.

var folder = cases.Fold()

// normSearch is the normalized form find matches against.
func normSearch(s string) string {
	var b strings.Builder
	normSegments(s, func(_ int, seg string) { b.WriteString(seg) })
	return b.String()
}

// isHyphen is a hyphen inside a word: the ASCII one and U+2010, to which
// NFKC maps the non-breaking hyphen.
func isHyphen(seg string) bool { return seg == "-" || seg == "\u2010" }

// firstRune and lastRune are s's first and last rune, or -1 when s is empty.
func firstRune(s string) rune {
	for _, r := range s {
		return r
	}
	return -1
}

func lastRune(s string) rune {
	if r, n := utf8.DecodeLastRuneInString(s); n > 0 {
		return r
	}
	return -1
}

// normSegments walks s one NFKC segment at a time, giving each segment's
// byte offset in s and its normalized, case-folded form. A segment never
// splits a character and its combining marks, and case folding maps runes one
// by one, so the segments joined equal normSearch(s); a hyphen between two
// letters is given as an empty segment. find uses the offsets to cut a
// snippet of the original text around a match.
func normSegments(s string, f func(at int, seg string)) {
	var it unorm.Iter
	it.InitString(unorm.NFKC, s)
	var ats []int
	var segs []string
	for !it.Done() {
		ats = append(ats, it.Pos())
		segs = append(segs, folder.String(string(it.Next())))
	}
	for i, seg := range segs {
		if isHyphen(seg) && i > 0 && i+1 < len(segs) &&
			unicode.IsLetter(lastRune(segs[i-1])) && unicode.IsLetter(firstRune(segs[i+1])) {
			seg = ""
		}
		f(ats[i], seg)
	}
}

// termForms are the strings a normalized query term matches: the term, then
// the term with one space between two of its letters, where each side is two
// characters or more ("todo": "to do"; "setup": "set up"). One character on a
// side would match nearly any text ("a pple"), so it is left out; a hyphen
// needs no form of its own, since normSearch drops it on both sides.
func termForms(t string) []string {
	forms := []string{t}
	r := []rune(t)
	for i := 2; i <= len(r)-2; i++ {
		if unicode.IsLetter(r[i-1]) && unicode.IsLetter(r[i]) {
			forms = append(forms, string(r[:i])+" "+string(r[i:]))
		}
	}
	return forms
}

// wordRune is a rune a word is made of: a letter or a digit.
func wordRune(r rune) bool { return unicode.IsLetter(r) || unicode.IsDigit(r) }

// termMatches calls f with the byte offset of each place the normalized
// text s holds the query term t, until f returns false. The term itself
// matches anywhere, as every term does; a form with a space matches only as
// two whole words, with no letter or digit just before or after it, so todo
// finds "to do" and not "how to document", nor "auto do".
func termMatches(s, t string, f func(at int) bool) {
	forms := termForms(t)
	for i := 0; ; {
		j := strings.Index(s[i:], t)
		if j < 0 {
			break
		}
		if !f(i + j) {
			return
		}
		i += j + len(t)
	}
	for _, form := range forms[1:] {
		step := utf8.RuneLen(firstRune(form))
		for i := 0; ; {
			j := strings.Index(s[i:], form)
			if j < 0 {
				break
			}
			at, end := i+j, i+j+len(form)
			if !wordRune(lastRune(s[:at])) && !wordRune(firstRune(s[end:])) {
				if !f(at) {
					return
				}
			}
			i = at + step
		}
	}
}

// countTerm is how many times the normalized text s holds the query term t.
func countTerm(s, t string) int {
	n := 0
	termMatches(s, t, func(int) bool { n++; return true })
	return n
}

// holdsTerm says whether the normalized text s holds the query term t.
func holdsTerm(s, t string) bool {
	held := false
	termMatches(s, t, func(int) bool { held = true; return false })
	return held
}

// firstTerm is the byte offset of the first place s holds t, or -1.
func firstTerm(s, t string) int {
	first := -1
	termMatches(s, t, func(at int) bool {
		if first < 0 || at < first {
			first = at
		}
		return true
	})
	return first
}

// normTerms are a query's terms: normalized, then split on white space. A
// hyphen at a term's start or end that touches a letter is dropped too, as
// the text drops one between two letters: bunker- finds bunker-memory,
// which the text holds as bunkermemory.
func normTerms(q string) []string {
	var ts []string
	for _, t := range strings.FieldsFunc(normSearch(q), unicode.IsSpace) {
		for len(t) > 1 && isHyphen(string(firstRune(t))) && unicode.IsLetter(firstRune(t[utf8.RuneLen(firstRune(t)):])) {
			t = t[utf8.RuneLen(firstRune(t)):]
		}
		for len(t) > 1 && isHyphen(string(lastRune(t))) && unicode.IsLetter(lastRune(t[:len(t)-utf8.RuneLen(lastRune(t))])) {
			t = t[:len(t)-utf8.RuneLen(lastRune(t))]
		}
		ts = append(ts, t)
	}
	return ts
}
