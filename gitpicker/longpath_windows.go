//go:build windows

package gitpicker

// Windows path helpers.

import (
	"syscall"
	"unsafe"
)

var (
	Kernel32             = syscall.NewLazyDLL("Kernel32.dll")
	procGetLongPathName  = Kernel32.NewProc("GetLongPathNameW")
	procGetShortPathName = Kernel32.NewProc("GetShortPathNameW")
)

// LongPath expands a Windows 8.3 short path into its real long form.
//
// A process launched from a short path keeps that spelling in its working
// directory, so the header would show 'BTS-MA~2' instead of the folder name.
// GetLongPathNameW is the documented way to undo it. Every failure returns
// the input unchanged: a wrong header is far better than a picker that
// refuses to start.
func LongPath(path string) string {
	if path == "" {
		return path
	}
	handle, err := syscall.UTF16PtrFromString(path)
	if err != nil {
		return path
	}
	// A zero-length buffer asks the API for the size it needs, counting the
	// terminating null. Zero back means the path does not resolve.
	needed, _, _ := procGetLongPathName.Call(uintptr(unsafe.Pointer(handle)), 0, 0)
	if needed == 0 {
		return path
	}
	buf := make([]uint16, needed)
	written, _, _ := procGetLongPathName.Call(
		uintptr(unsafe.Pointer(handle)),
		uintptr(unsafe.Pointer(&buf[0])),
		needed,
	)
	if written == 0 {
		return path
	}
	return syscall.UTF16ToString(buf)
}

// ShortPath is the 8.3 alias Windows gives a long folder name, and is what
// the picker has to be able to expand again.
func ShortPath(path string) string {
	handle, err := syscall.UTF16PtrFromString(path)
	if err != nil {
		return ""
	}
	buf := make([]uint16, 260)
	written, _, _ := procGetShortPathName.Call(
		uintptr(unsafe.Pointer(handle)),
		uintptr(unsafe.Pointer(&buf[0])),
		uintptr(len(buf)),
	)
	if written == 0 {
		return ""
	}
	return syscall.UTF16ToString(buf)
}
