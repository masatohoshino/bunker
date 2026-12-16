package main

import (
	"fmt"
	"strconv"
	"strings"
)

// needIssue stops unless s is an Issue number.
func needIssue(s string) {
	if s == "" || s[0] == '0' || strings.Trim(s, "0123456789") != "" {
		die("expected an Issue number, got '" + s + "'")
	}
}

// normRun reads a Run id, r4 or r04, as r04.
func normRun(s string) string {
	bad := "expected a Run id like r04, got '" + s + "'"
	if len(s) < 2 || s[0] != 'r' || s[1] < '0' || s[1] > '9' {
		die(bad)
	}
	d := s[1:]
	if strings.Trim(d, "0123456789") != "" {
		die(bad)
	}
	n := int64(0)
	if t := strings.TrimLeft(d, "0"); t != "" {
		var err error
		if n, err = strconv.ParseInt(t, 10, 64); err != nil {
			die(bad)
		}
	}
	return fmt.Sprintf("r%02d", n)
}

func arg(i int) string {
	if i < len(args) {
		return args[i]
	}
	return ""
}

func idStrings(a []int64) string {
	s := make([]string, len(a))
	for i, x := range a {
		s[i] = strconv.FormatInt(x, 10)
	}
	return strings.Join(s, " ")
}

// issueNumber is an Issue number as jq prints the --argjson it was given.
func issueNumber(s string) interface{} {
	f, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return s
	}
	return f
}

func cmdStatus() {
	needIssue(arg(0))
	tokenUser(false)
	raw, itemKey := readComments(arg(0))
	all := parseAll(raw)
	for _, c := range all {
		c.Marks = marks(c, me)
	}
	rs := runs(live(all))
	pick := func(f func(*Comment) bool) []int64 {
		out := []int64{}
		for _, c := range all {
			if f(c) {
				out = append(out, c.ID)
			}
		}
		return out
	}
	unmarked := pick(func(c *Comment) bool { return c.Kind == "unmarked" })
	noRun := pick(func(c *Comment) bool { return c.Run == nil && c.Kind == "note" })
	missing := pick(func(c *Comment) bool { return c.Run == nil && (c.Kind == "request" || c.Kind == "result") })
	invalid := pick(func(c *Comment) bool { return c.Kind == "invalid" })
	ignored := pick(func(c *Comment) bool { return c.WithdrawsIgnored })
	wd := withdrawn(all)
	mk := []obj{}
	for _, c := range all {
		if len(c.Marks) > 0 {
			mk = append(mk, obj{{"id", c.ID}, {"marks", c.Marks}})
		}
	}
	off := []int64{}
	for _, r := range rs {
		off = append(off, r.OffChain...)
	}
	var b strings.Builder
	if jsonOut {
		ro := []obj{}
		for _, r := range rs {
			ro = append(ro, r.obj())
		}
		b.WriteString(pretty(obj{
			{"repo", repo}, {"issue", issueNumber(arg(0))}, {"runs", ro}, {"unmarked", unmarked},
			{"notes_without_run", noRun}, {"missing_run", missing}, {"invalid", invalid},
			{"withdraws_ignored", ignored}, {"withdrawn", wd}, {"marks", mk}, {"off_chain", off},
		}))
	} else {
		sw := []int{4, 10, 11, 20, 13, 11, 0}
		line := func(s string) { b.WriteString(s + "\n") }
		line(cols([]interface{}{"RUN", "STATE", "STATUS", "ACTOR", "SIZE req/res", "RESULT", "KINDS"}, sw))
		for _, r := range rs {
			st := r.State
			if r.Results > 1 {
				st += "*" + strconv.Itoa(r.Results)
			}
			actor := r.Actor
			if !truthyS(actor) && truthyS(r.Worker) {
				actor = sp("->" + *r.Worker)
			} else if !truthyS(actor) {
				actor = nil
			}
			kinds := strings.Join(r.Kinds, ",")
			if r.Format != "v1" {
				kinds += " (" + r.Format + ")"
			}
			line(cols([]interface{}{r.Run, st, cut(r.Status, 11), cut(actor, 19),
				kb(r.RequestSize) + "/" + kb(r.ResultSize), r.ResultID, kinds}, sw))
		}
		if len(rs) == 0 {
			line("no Runs")
		}
		list := func(label string, a []int64) {
			if len(a) > 0 {
				line(label + idStrings(a))
			}
		}
		list("unmarked comments: ", unmarked)
		list("notes without a Run: ", noRun)
		list("requests or results without a Run id: ", missing)
		list("comments with an invalid v1 marker: ", invalid)
		list("Withdraws lines outside a note header (no effect): ", ignored)
		list("withdrawn requests: ", wd)
		list("results off the Supersedes chain: ", off)
		b.WriteString(pendingLines(itemKey))
		if len(mk) > 0 {
			var ms []string
			for _, m := range mk {
				ms = append(ms, fmt.Sprintf("%d[%s]", m.get("id"), strings.Join(m.get("marks").([]string), ",")))
			}
			line("source marks, check on GitHub: " + strings.Join(ms, " "))
		}
	}
	fmt.Print(stripTrailing(b.String()))
}

// truthyS is jq's truth of a string that may be null.
func truthyS(p *string) bool { return p != nil }

func cmdNextID() string {
	needIssue(arg(0))
	max := 0.0
	raw, _ := readComments(arg(0))
	for _, c := range live(parseAll(raw)) {
		if c.Run == nil {
			continue
		}
		n, ok := runNumber(*c.Run)
		if !ok {
			errf("jq: error: Cannot parse '%s' as JSON\n", strings.TrimPrefix(*c.Run, "r"))
			exit(2)
		}
		if n > max {
			max = n
		}
	}
	n := max + 1
	p := ""
	if n < 10 {
		p = "0"
	}
	return "r" + p + fmtNum(n)
}

// showMarks prints a comment's source marks to stderr, before its body, so
// stdout stays the body alone.
func showMarks(v interface{}) {
	c, ok := parse(v)
	if !ok {
		return
	}
	if m := marks(c, me); len(m) > 0 {
		errf("coord: source marks, check on GitHub: %d[%s]\n", c.ID, strings.Join(m, ","))
	}
}

func isDigits(s string) bool { return s != "" && strings.Trim(s, "0123456789") == "" }

func cmdShow() {
	a := arg(0)
	switch {
	case len(a) > 1 && a[0] == '#' && isDigits(a[1:]):
		showItem(a[1:])
		return
	case recordPathRx.MatchString(a):
		showContext(a)
		return
	case !isDigits(a) && !isULID(a):
		die("expected a comment id, '#N' (quoted in a shell), " + pagePath + " or the path of an entry (decisions/, lessons/, cells/ or archive/)")
	}
	if cachedShow(arg(0)) {
		return
	}
	if !isDigits(arg(0)) {
		die("no queued note " + arg(0) + " in the cache of " + repo)
	}
	out, ok := gh("repos/" + repo + "/issues/comments/" + arg(0))
	if !ok {
		die("cannot read comment " + arg(0) + " in " + repo)
	}
	tokenUser(false)
	v, good := decode(out)
	if !good {
		jqFail("comment " + arg(0))
	}
	showMarks(v)
	fmt.Println(jRaw(jGet(v, "body")))
}
