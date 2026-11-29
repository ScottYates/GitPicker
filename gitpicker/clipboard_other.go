//go:build !windows

package gitpicker

// Reading the clipboard on the platforms that are not Windows.
//
// There is no clipboard to read here, so there is never a clone to offer
// from one.

func ReadClipboard() string {
	return ""
}
