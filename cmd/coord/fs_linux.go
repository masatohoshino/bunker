package main

import "syscall"

// networkFS names the network filesystem dir is on, "" for a local one; ok
// is false when it cannot be told.
func networkFS(dir string) (string, bool) {
	var st syscall.Statfs_t
	if syscall.Statfs(dir, &st) != nil {
		return "", false
	}
	switch uint32(st.Type) {
	case 0x6969:
		return "nfs", true
	case 0x517b, 0xff534d42, 0xfe534d42:
		return "smb", true
	case 0x01021997:
		return "9p", true
	case 0x65735546:
		return "fuse", true
	}
	return "", true
}
