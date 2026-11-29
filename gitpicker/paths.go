package gitpicker

// Path helpers. These use path/filepath, which follows the conventions of the
// platform the program was built for, so they behave the same way Python's
// os.path does on that platform.

import (
	"os"
	"path/filepath"
)

// pathExists reports whether a path exists.
func PathExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

// absPath is the absolute form of a path.
func absPath(path string) string {
	full, err := filepath.Abs(path)
	if err != nil {
		return path
	}
	return full
}

// dirName is the parent directory of a path.
func dirName(path string) string {
	return filepath.Dir(path)
}

// joinPath puts a path onto another one.
//
// The separator is the one the platform uses, so a path built here works on
// Windows and on Linux and macOS alike. Joining by hand with a backslash
// only works on Windows.
func joinPath(base string, name string) string {
	return filepath.Join(base, name)
}
