//go:build windows

package main

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"unsafe"

	"golang.org/x/sys/windows"
)

// killWhole leaves c as it is: a cancel ends c, and a gh it started ends
// with Codex's job object at the latest.
func killWhole(*exec.Cmd) {}

// writable is test -w: Windows keeps no write bit a test could read, so a
// directory counts as writable when a file can be made in it.
func writable(path string) bool {
	f, err := os.CreateTemp(path, ".coord-w.")
	if err != nil {
		return false
	}
	f.Close()
	os.Remove(f.Name())
	return true
}

func newFileMode() os.FileMode { return 0o666 }

// gidOf: Windows files have no POSIX group.
func gidOf(os.FileInfo) int { return -1 }

// uidOf: Windows files have no POSIX owner.
func uidOf(os.FileInfo) int { return -1 }

// groupOf: Windows files have no POSIX group.
func groupOf(os.FileInfo) string { return "" }

// linksOf: a page on Windows is taken as having one name.
func linksOf(os.FileInfo) int { return 1 }

// changeRights are the rights that let an account replace a file or what a
// folder holds, or give itself those rights.
// FILE_DELETE_CHILD is 0x40; the ACE types are winnt.h's, which
// x/sys/windows does not name: allowed-callback 9, allowed-object 5,
// allowed-callback-object 11.
const (
	changeRights = windows.FILE_WRITE_DATA | windows.FILE_APPEND_DATA | 0x40 |
		windows.DELETE | windows.WRITE_DAC | windows.WRITE_OWNER | windows.GENERIC_WRITE | windows.GENERIC_ALL
	aceAllowedCallback       = 9
	aceAllowedObject         = 5
	aceAllowedCallbackObject = 11
)

// aclMine says why p, by its real path, or a folder above it up to the
// user folder (%USERPROFILE%), may be changed by an account other than
// this one, SYSTEM and the Administrators group: it lies outside that
// folder, its owner is another, it has no access list, or an entry of its
// list grants another a right to change it or what a folder will hold
// (CREATOR OWNER, there only a placeholder for the new item's owner, is
// none).
func aclMine(p string) error {
	home, err := os.UserHomeDir()
	if err == nil {
		home, err = filepath.EvalSymlinks(home)
	}
	if err != nil {
		return err
	}
	real, err := filepath.EvalSymlinks(p)
	if err != nil {
		return err
	}
	if rel, err := filepath.Rel(home, real); err != nil || rel == ".." || strings.HasPrefix(rel, `..\`) || filepath.IsAbs(rel) {
		return errors.New(p + " is outside your user folder " + home + ", where another account may change it")
	}
	tok, err := windows.GetCurrentProcessToken().GetTokenUser()
	if err != nil {
		return err
	}
	writers := []*windows.SID{tok.User.Sid}
	for _, s := range []string{"S-1-5-18", "S-1-5-32-544", "S-1-3-0"} {
		sid, err := windows.StringToSid(s)
		if err != nil {
			return err
		}
		writers = append(writers, sid)
	}
	owners := writers[:3]
	for q := real; ; q = filepath.Dir(q) {
		if err := aclOf(q, owners, writers); err != nil {
			return err
		}
		if strings.EqualFold(q, home) || filepath.Dir(q) == q {
			return nil
		}
	}
}

func among(sid *windows.SID, set []*windows.SID) bool {
	for _, o := range set {
		if sid.Equals(o) {
			return true
		}
	}
	return false
}

// aclOf reads one path's owner and access list.
func aclOf(q string, owners, writers []*windows.SID) error {
	sd, err := windows.GetNamedSecurityInfo(q, windows.SE_FILE_OBJECT, windows.OWNER_SECURITY_INFORMATION|windows.DACL_SECURITY_INFORMATION)
	if err != nil {
		return errors.New(q + ": its access list cannot be read (" + err.Error() + ")")
	}
	owner, _, err := sd.Owner()
	if err != nil || owner == nil {
		return errors.New(q + " has no owner Windows reports")
	}
	if !among(owner, owners) {
		return errors.New(q + " belongs to " + account(owner))
	}
	dacl, _, err := sd.DACL()
	if err != nil || dacl == nil {
		return errors.New(q + " has no access list, so every account can change it")
	}
	for i := uint32(0); i < uint32(dacl.AceCount); i++ {
		var ace *windows.ACCESS_ALLOWED_ACE
		if err := windows.GetAce(dacl, i, &ace); err != nil {
			return errors.New(q + ": its access list cannot be read (" + err.Error() + ")")
		}
		if ace.Mask&changeRights == 0 {
			continue
		}
		switch ace.Header.AceType {
		case windows.ACCESS_ALLOWED_ACE_TYPE, aceAllowedCallback:
		case aceAllowedObject, aceAllowedCallbackObject:
			return errors.New(q + " has an access entry of a kind bunker does not read")
		default:
			continue
		}
		if sid := (*windows.SID)(unsafe.Pointer(&ace.SidStart)); !among(sid, writers) {
			return errors.New(q + " can be changed by " + account(sid))
		}
	}
	return nil
}

// account names a SID as Windows shows it, or by its number.
func account(sid *windows.SID) string {
	if a, d, _, err := sid.LookupAccount(""); err == nil {
		if d != "" {
			return d + "\\" + a
		}
		return a
	}
	return sid.String()
}
