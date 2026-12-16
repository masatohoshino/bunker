package main

import (
	"path/filepath"
	"strings"
	"syscall"
	"unsafe"
)

var getDriveType = syscall.NewLazyDLL("kernel32.dll").NewProc("GetDriveTypeW")

// networkFS names the network filesystem dir is on, "" for a local one; ok
// is false when it cannot be told. Windows tells a share by its path
// (\\server\share) and a drive letter by its type.
func networkFS(dir string) (string, bool) {
	abs, err := filepath.Abs(dir)
	if err != nil {
		return "", false
	}
	vol := filepath.VolumeName(abs)
	if strings.HasPrefix(vol, `\\`) && !strings.HasPrefix(vol, `\\?\`) && !strings.HasPrefix(vol, `\\.\`) {
		return "a network share", true
	}
	root, err := syscall.UTF16PtrFromString(vol + `\`)
	if err != nil {
		return "", false
	}
	switch t, _, _ := getDriveType.Call(uintptr(unsafe.Pointer(root))); t {
	case 4: // DRIVE_REMOTE
		return "a network drive", true
	case 0, 1: // DRIVE_UNKNOWN, DRIVE_NO_ROOT_DIR
		return "", false
	}
	return "", true
}
