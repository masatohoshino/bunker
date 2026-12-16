package main

import "syscall"

// networkFS names the network filesystem dir is on, "" for a local one; ok
// is false when it cannot be told.
func networkFS(dir string) (string, bool) {
	var st syscall.Statfs_t
	if syscall.Statfs(dir, &st) != nil {
		return "", false
	}
	var b []byte
	for _, c := range st.Fstypename {
		if c == 0 {
			break
		}
		b = append(b, byte(c))
	}
	switch t := string(b); t {
	case "nfs", "smbfs", "afpfs", "webdav", "cifs", "macfuse", "osxfuse":
		return t, true
	}
	return "", true
}
