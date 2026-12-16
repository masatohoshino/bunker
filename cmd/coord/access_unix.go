//go:build !windows

package main

import (
	"os"
	"os/exec"
	"os/user"
	"syscall"
)

// killWhole runs c in a process group of its own, which a cancel ends whole,
// so no gh it started is left running.
func killWhole(c *exec.Cmd) {
	c.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	c.Cancel = func() error { return syscall.Kill(-c.Process.Pid, syscall.SIGKILL) }
}

// writable is test -w.
func writable(path string) bool { return syscall.Access(path, 2) == nil }

// newFileMode is the mode a new file gets under the current umask.
func newFileMode() os.FileMode {
	u := syscall.Umask(0)
	syscall.Umask(u)
	return os.FileMode(0o666 &^ u)
}

// gidOf is the group id of a file.
func gidOf(st os.FileInfo) int {
	if sys, ok := st.Sys().(*syscall.Stat_t); ok {
		return int(sys.Gid)
	}
	return -1
}

// uidOf is the user id of a file's owner.
func uidOf(st os.FileInfo) int {
	if sys, ok := st.Sys().(*syscall.Stat_t); ok {
		return int(sys.Uid)
	}
	return -1
}

// groupOf names the group of a file, as " group G", for doctor's mode row.
func groupOf(st os.FileInfo) string {
	sys, ok := st.Sys().(*syscall.Stat_t)
	if !ok {
		return ""
	}
	id := itoa(int(sys.Gid))
	if g, err := user.LookupGroupId(id); err == nil {
		return " group " + g.Name
	}
	return " group " + id
}

// linksOf is a file's count of hard links.
func linksOf(st os.FileInfo) int {
	if sys, ok := st.Sys().(*syscall.Stat_t); ok {
		return int(sys.Nlink)
	}
	return 1
}

// aclMine: owner and write bits, which mine reads, say it all here.
func aclMine(string) error { return nil }
