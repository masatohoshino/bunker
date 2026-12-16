package main

import (
	"math"
	"testing"
)

// coord prints what the bash coord printed through jq 1.6, so its numbers,
// strings and escapes are the bytes jq 1.6 writes. tests/run-tests.sh checks
// the commands; these rows check the encodings at values its fixtures do not
// reach. Each expected value is jq 1.6's output for that input.

func TestNumbersPrintAsJq(t *testing.T) {
	for _, c := range []struct {
		in   float64
		want string
	}{
		{0, "0"},
		{math.Copysign(0, -1), "-0"},
		{100, "100"},
		{1234567.5, "1234567.5"},
		{1e15, "1000000000000000"},
		{12e15, "12000000000000000"},
		{1e16, "1e+16"},
		{1e17, "1e+17"},
		{123456789012345678, "123456789012345680"},
		{1.25e20, "1.25e+20"},
		{3e300, "3e+300"},
		{0.1, "0.1"},
		{0.0001, "0.0001"},
		{0.00012, "0.00012"},
		{0.00001, "1e-05"},
		{-5e-5, "-5e-05"},
		{1e-7, "1e-07"},
	} {
		if got := fmtNum(c.in); got != c.want {
			t.Errorf("fmtNum(%v) = %q, want %q", c.in, got, c.want)
		}
	}
}

func TestSizesPrintAsTheTables(t *testing.T) {
	for _, c := range []struct {
		in   int64
		want string
	}{
		{0, "0b"},
		{999, "999b"},
		{1000, "1k"},
		{1099, "1k"},
		{1550, "1.5k"},
		{12399, "12.3k"},
	} {
		n := c.in
		if got := kb(&n); got != c.want {
			t.Errorf("kb(%d) = %q, want %q", c.in, got, c.want)
		}
	}
	if got := kb(nil); got != "-" {
		t.Errorf("kb(nil) = %q, want \"-\"", got)
	}
}

func TestURIEscapeAsJq(t *testing.T) {
	// jq 1.6's @uri keeps letters, digits and -_.!~*'() and escapes every
	// other byte, UTF-8 bytes one by one.
	in := "a b/ü!~*()'#?Z9-_."
	want := "a%20b%2F%C3%BC!~*()'%23%3FZ9-_."
	if got := uriEscape(in); got != want {
		t.Errorf("uriEscape(%q) = %q, want %q", in, got, want)
	}
}

func TestJSONAsJq(t *testing.T) {
	v := obj{
		{"s", "q\"b\\\x7f\x01é\t\n"},
		{"n", nil},
		{"a", []interface{}{true, 1.5}},
		{"e", []interface{}{}},
		{"o", obj{}},
	}
	wantC := `{"s":"q\"b\\\u007f\u0001é\t\n","n":null,"a":[true,1.5],"e":[],"o":{}}`
	if got := compact(v); got != wantC {
		t.Errorf("compact = %s, want %s", got, wantC)
	}
	wantP := "{\n  \"s\": \"q\\\"b\\\\\\u007f\\u0001é\\t\\n\",\n  \"n\": null,\n  \"a\": [\n    true,\n    1.5\n  ],\n  \"e\": [],\n  \"o\": {}\n}\n"
	if got := pretty(v); got != wantP {
		t.Errorf("pretty =\n%s\nwant\n%s", got, wantP)
	}
}
