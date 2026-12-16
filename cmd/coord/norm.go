package main

import (
	"strings"
	"unicode"

	"golang.org/x/text/cases"
	unorm "golang.org/x/text/unicode/norm"
)

// Search normalization (store spec §8.2): search = casefold(NFKC(text)). NFC
// and NFD input then match, full-width and half-width forms match, and ß
// folds to ss. The original text is kept for display.

var folder = cases.Fold()

// normSearch is the normalized form find matches against.
func normSearch(s string) string {
	return folder.String(unorm.NFKC.String(s))
}

// normSegments walks s one NFKC segment at a time, giving each segment's
// byte offset in s and its normalized, case-folded form. A segment never
// splits a character and its combining marks, and case folding maps runes one
// by one, so the segments joined equal casefold(NFKC(s)); find uses the
// offsets to cut a snippet of the original text around a match.
func normSegments(s string, f func(at int, seg string)) {
	var it unorm.Iter
	it.InitString(unorm.NFKC, s)
	for !it.Done() {
		at := it.Pos()
		f(at, folder.String(string(it.Next())))
	}
}

// normTerms are a query's terms: normalized, then split on white space.
func normTerms(q string) []string {
	return strings.FieldsFunc(normSearch(q), unicode.IsSpace)
}
