package main

import (
	"encoding/json"
	"fmt"
	"math"
	"strconv"
	"strings"
)

// JSON as GitHub sends it is read into interface{} values (numbers kept as
// json.Number); what coord prints is built from ordered objects, so its keys
// come out in a fixed order, indented by two spaces.

// kv is one member of an ordered object.
type kv struct {
	k string
	v interface{}
}

// obj is an object whose members print in the order given.
type obj []kv

func (o obj) get(k string) interface{} {
	for _, m := range o {
		if m.k == k {
			return m.v
		}
	}
	return nil
}

// set replaces a member, or appends it.
func (o obj) set(k string, v interface{}) obj {
	for i, m := range o {
		if m.k == k {
			o[i].v = v
			return o
		}
	}
	return append(o, kv{k, v})
}

func (o obj) del(k string) obj {
	out := obj{}
	for _, m := range o {
		if m.k != k {
			out = append(out, m)
		}
	}
	return out
}

// jGet walks object members; anything missing is null.
func jGet(v interface{}, keys ...string) interface{} {
	for _, k := range keys {
		switch m := v.(type) {
		case map[string]interface{}:
			v = m[k]
		case obj:
			v = m.get(k)
		default:
			return nil
		}
	}
	return v
}

// truthy is jq's notion: everything but null and false.
func truthy(v interface{}) bool {
	if v == nil {
		return false
	}
	if b, ok := v.(bool); ok {
		return b
	}
	return true
}

// jRaw is a value as jq -r prints it.
func jRaw(v interface{}) string {
	switch x := v.(type) {
	case nil:
		return "null"
	case string:
		return x
	case *string:
		if x == nil {
			return "null"
		}
		return *x
	}
	var b strings.Builder
	encode(&b, v, -1, 0)
	return b.String()
}

// jRawOr is jq's .x // DEFAULT, printed raw.
func jRawOr(v interface{}, def string) string {
	if !truthy(v) {
		return def
	}
	if p, ok := v.(*string); ok && p == nil {
		return def
	}
	return jRaw(v)
}

// num is a JSON number as a float, the way jq holds every number.
func num(v interface{}) (float64, bool) {
	switch x := v.(type) {
	case json.Number:
		f, err := strconv.ParseFloat(string(x), 64)
		return f, err == nil
	case float64:
		return x, true
	case int:
		return float64(x), true
	case int64:
		return float64(x), true
	}
	return 0, false
}

// fmtNum prints a number as jq 1.6 does: the shortest digits that read back
// as the same double, in exponent form when the decimal point would fall four
// or more places before them or more than fifteen places after them.
func fmtNum(f float64) string {
	if f == 0 {
		if math.Signbit(f) {
			return "-0"
		}
		return "0"
	}
	e := strconv.FormatFloat(f, 'e', -1, 64)
	sign := ""
	if e[0] == '-' {
		sign, e = "-", e[1:]
	}
	at := strings.IndexByte(e, 'e')
	digits := strings.Replace(e[:at], ".", "", 1)
	exp, _ := strconv.Atoi(e[at+1:])
	decpt := exp + 1
	n := len(digits)
	switch {
	case decpt <= -4 || decpt > n+15:
		m := digits[:1]
		if n > 1 {
			m += "." + digits[1:]
		}
		es := "+"
		if exp < 0 {
			es, exp = "-", -exp
		}
		x := strconv.Itoa(exp)
		if len(x) < 2 {
			x = "0" + x
		}
		return sign + m + "e" + es + x
	case decpt <= 0:
		return sign + "0." + strings.Repeat("0", -decpt) + digits
	case decpt >= n:
		return sign + digits + strings.Repeat("0", decpt-n)
	default:
		return sign + digits[:decpt] + "." + digits[decpt:]
	}
}

// encodeString writes a JSON string as jq does: UTF-8 kept, control
// characters and DEL escaped.
func encodeString(b *strings.Builder, s string) {
	b.WriteByte('"')
	for _, r := range s {
		switch r {
		case '"':
			b.WriteString(`\"`)
		case '\\':
			b.WriteString(`\\`)
		case '\b':
			b.WriteString(`\b`)
		case '\f':
			b.WriteString(`\f`)
		case '\n':
			b.WriteString(`\n`)
		case '\r':
			b.WriteString(`\r`)
		case '\t':
			b.WriteString(`\t`)
		default:
			if r < 0x20 || r == 0x7f {
				fmt.Fprintf(b, `\u%04x`, r)
			} else {
				b.WriteRune(r)
			}
		}
	}
	b.WriteByte('"')
}

// encode writes v; indent < 0 writes it on one line (jq -c).
func encode(b *strings.Builder, v interface{}, indent, depth int) {
	nl := func(d int) {
		if indent >= 0 {
			b.WriteByte('\n')
			b.WriteString(strings.Repeat(" ", indent*d))
		}
	}
	colon := ":"
	if indent >= 0 {
		colon = ": "
	}
	switch x := v.(type) {
	case nil:
		b.WriteString("null")
	case bool:
		if x {
			b.WriteString("true")
		} else {
			b.WriteString("false")
		}
	case string:
		encodeString(b, x)
	case *string:
		if x == nil {
			b.WriteString("null")
		} else {
			encodeString(b, *x)
		}
	case *int64:
		if x == nil {
			b.WriteString("null")
		} else {
			b.WriteString(strconv.FormatInt(*x, 10))
		}
	case int:
		b.WriteString(strconv.Itoa(x))
	case int64:
		b.WriteString(strconv.FormatInt(x, 10))
	case rawJSON:
		b.WriteString(string(x))
	case json.Number, float64:
		f, _ := num(x)
		b.WriteString(fmtNum(f))
	case []string:
		a := make([]interface{}, len(x))
		for i, s := range x {
			a[i] = s
		}
		encode(b, a, indent, depth)
	case []int64:
		a := make([]interface{}, len(x))
		for i, s := range x {
			a[i] = s
		}
		encode(b, a, indent, depth)
	case []interface{}:
		if len(x) == 0 {
			b.WriteString("[]")
			return
		}
		b.WriteByte('[')
		for i, e := range x {
			if i > 0 {
				b.WriteByte(',')
			}
			nl(depth + 1)
			encode(b, e, indent, depth+1)
		}
		nl(depth)
		b.WriteByte(']')
	case []obj:
		a := make([]interface{}, len(x))
		for i, s := range x {
			a[i] = s
		}
		encode(b, a, indent, depth)
	case obj:
		if len(x) == 0 {
			b.WriteString("{}")
			return
		}
		b.WriteByte('{')
		for i, m := range x {
			if i > 0 {
				b.WriteByte(',')
			}
			nl(depth + 1)
			encodeString(b, m.k)
			b.WriteString(colon)
			encode(b, m.v, indent, depth+1)
		}
		nl(depth)
		b.WriteByte('}')
	case map[string]interface{}:
		// Only an object read from GitHub is printed this way; jq keeps its
		// members in the order they came, which a map has lost, so they sort.
		keys := make([]string, 0, len(x))
		for k := range x {
			keys = append(keys, k)
		}
		sortStrings(keys)
		o := obj{}
		for _, k := range keys {
			o = append(o, kv{k, x[k]})
		}
		encode(b, o, indent, depth)
	default:
		b.WriteString("null")
	}
}

// pretty is jq's default output of one value, with its newline.
func pretty(v interface{}) string {
	var b strings.Builder
	encode(&b, v, 2, 0)
	b.WriteByte('\n')
	return b.String()
}

// compact is jq -c.
func compact(v interface{}) string {
	var b strings.Builder
	encode(&b, v, -1, 0)
	return b.String()
}
