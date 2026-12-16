package main

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

// Setup refuses when managed settings make Claude Code ignore the user's
// rules: the key may sit in managed-settings.json or in a drop-in file of
// managed-settings.d; false, another key or no file leaves setup free.
func TestManagedRulesOnly(t *testing.T) {
	for _, c := range []struct {
		name, file, text string
		want             bool
	}{
		{"main file", "managed-settings.json", `{"allowManagedPermissionRulesOnly": true}`, true},
		{"drop-in", "managed-settings.d/20-sec.json", `{"permissions": {}, "allowManagedPermissionRulesOnly": true}`, true},
		{"false", "managed-settings.json", `{"allowManagedPermissionRulesOnly": false}`, false},
		{"other key", "managed-settings.json", `{"allowManagedHooksOnly": true}`, false},
		{"none", "", "", false},
	} {
		d := t.TempDir()
		if c.file != "" {
			os.MkdirAll(filepath.Dir(filepath.Join(d, c.file)), 0o755)
			os.WriteFile(filepath.Join(d, c.file), []byte(c.text), 0o644)
		}
		if got := managedRulesOnly([]string{d}); got != c.want {
			t.Errorf("%s: got %v, want %v", c.name, got, c.want)
		}
	}
}

// A rule names a configuration folder whose path the Bash tool takes
// unquoted: on Windows letters outside ASCII too (a Japanese account), never
// a space of any width or a quote mark.
func TestRuleNamable(t *testing.T) {
	win := runtime.GOOS == "windows"
	for _, c := range []struct {
		dir  string
		want bool
	}{
		{"/home/ada/.claude/bunker", true},
		{"/home/山田/.claude/bunker", win},
		{"/home/José/.claude/bunker", win},
		{"/home/Jane Doe/.claude/bunker", false},
		{"/home/山田　太郎/.claude/bunker", false},
		{"/home/a’b/.claude/bunker", false},
		{"/home/a'b/.claude/bunker", false},
		{"/home/a;b/.claude/bunker", false},
	} {
		if got := ruleNamable(filepath.FromSlash(c.dir)); got != c.want {
			t.Errorf("%q: got %v, want %v", c.dir, got, c.want)
		}
	}
}
