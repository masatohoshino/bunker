//go:build windows

package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"golang.org/x/sys/windows"
)

// On Windows a folder is the account's when its owner and access list, and
// those of the folders above it up to the user folder, let no other account
// change it; the rules and the launchers name paths in forward slashes, as
// the Bash tool runs them and Git Bash lists them; a launcher needs no
// execute bit to count as set up.
func TestClaudeWindows(t *testing.T) {
	home := t.TempDir()
	tok, err := windows.GetCurrentProcessToken().GetTokenUser()
	if err != nil {
		t.Fatal(err)
	}
	own := func(p, extra string) {
		sd, err := windows.SecurityDescriptorFromString("D:P(A;OICI;FA;;;" + tok.User.Sid.String() + ")(A;OICI;FA;;;SY)" + extra)
		if err != nil {
			t.Fatal(err)
		}
		dacl, _, _ := sd.DACL()
		if err := windows.SetNamedSecurityInfo(p, windows.SE_FILE_OBJECT, windows.DACL_SECURITY_INFORMATION|windows.PROTECTED_DACL_SECURITY_INFORMATION, nil, nil, dacl, nil); err != nil {
			t.Fatal(err)
		}
	}
	own(home, "")
	t.Setenv("USERPROFILE", home)
	in := filepath.Join(home, ".claude")
	os.Mkdir(in, 0o700)
	if err := mine(in); err != nil {
		t.Errorf("mine inside: %v", err)
	}
	open := filepath.Join(home, "open")
	os.Mkdir(open, 0o700)
	own(open, "(A;;0x1301bf;;;BU)")
	if err := mine(open); err == nil || !strings.Contains(err.Error(), "can be changed by") {
		t.Errorf("a folder Users may change passed: %v", err)
	}
	read := filepath.Join(home, "read")
	os.Mkdir(read, 0o700)
	own(read, "(A;;0x1200a9;;;BU)")
	if err := mine(read); err != nil {
		t.Errorf("a folder Users may only read: %v", err)
	}
	out := home + "x"
	os.Mkdir(out, 0o700)
	own(out, "")
	for _, p := range []string{out, filepath.Dir(home)} {
		if err := mine(p); err == nil || !strings.Contains(err.Error(), "outside your user folder") {
			t.Errorf("%s, outside the user folder: %v", p, err)
		}
	}
	inherit := filepath.Join(home, "inherit")
	os.Mkdir(inherit, 0o700)
	own(inherit, "(A;OICIIO;0x1301bf;;;BU)(A;OICIIO;FA;;;CO)")
	if err := mine(inherit); err == nil || !strings.Contains(err.Error(), "can be changed by") {
		t.Errorf("a folder whose new files Users may change passed: %v", err)
	}
	creator := filepath.Join(home, "creator")
	os.Mkdir(creator, 0o700)
	own(creator, "(A;OICIIO;FA;;;CO)")
	if err := mine(creator); err != nil {
		t.Errorf("CREATOR OWNER's placeholder: %v", err)
	}
	if err := mine(filepath.Join(creator, ".")); err != nil {
		t.Errorf("by another spelling: %v", err)
	}
	dir := filepath.Join(in, "bunker")
	if r := claudeRules(dir)[0]; r != "Bash("+filepath.ToSlash(dir)+"/coord *)" || strings.Contains(r, `\`) {
		t.Errorf("rule %s", r)
	}
	os.Mkdir(dir, 0o700)
	p := filepath.Join(dir, "coord")
	os.WriteFile(p, []byte("x"), 0o644)
	if !launcherOK(p, "x", true) {
		t.Errorf("a launcher without an execute bit did not count")
	}
	root := filepath.Join(in, "plugins", "cache", "bunker", "bunker", "9.9.9")
	os.MkdirAll(filepath.Join(root, "claude"), 0o700)
	os.WriteFile(filepath.Join(root, "claude", "launcher"), []byte("plugins='@PLUGINS@' bunker=@BUNKER@\n"), 0o644)
	if l, ok := launcherText(root, "C:/Users/x/AppData/Local/bunker"); !ok || strings.Contains(l, `\`) {
		t.Errorf("the launcher names its folders as %q, which Git Bash cannot list", l)
	}
}
