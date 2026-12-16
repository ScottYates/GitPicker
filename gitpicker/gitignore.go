package gitpicker

// Putting a file in the .gitignore of the repository.
//
// The .gitignore lives in the root of the repository, and the patterns in
// it are read from there. The paths git reports are from the root of the
// repository too, so a path can be written as it is.

import (
	"os"
	"path/filepath"
	"strings"
)

// GitignoreName is the name of the file that says what git should leave
// alone.
const GitignoreName = ".gitignore"

// AddToGitignore puts a path in the .gitignore of the repository.
//
// The path is written as it is, because that is how git reports it and how
// a person would write it.
//
// A path that is in the file already is left alone, so the file does not
// fill up with the same line over and over.
func AddToGitignore(root, path string) error {
	name := filepath.Join(root, GitignoreName)

	existing, err := os.ReadFile(name)
	if err != nil && !os.IsNotExist(err) {
		return err
	}
	text := string(existing)
	if ignoredAlready(text, path) {
		return nil
	}

	var b strings.Builder
	b.WriteString(text)
	if text != "" && !strings.HasSuffix(text, "\n") {
		// The last line has to end before another one can start.
		b.WriteString("\n")
	}
	b.WriteString(path + "\n")

	return os.WriteFile(name, []byte(b.String()), 0o644)
}

// RemoveFromGitignore takes a path out of the .gitignore of the repository.
//
// Only the lines that name the path are taken away. Everything else stays
// as it is, comments and blank lines included.
//
// A file that is left with nothing in it is removed, because a repository
// without a .gitignore is the same as one with an empty one.
func RemoveFromGitignore(root, path string) error {
	name := filepath.Join(root, GitignoreName)

	existing, err := os.ReadFile(name)
	if err != nil {
		if os.IsNotExist(err) {
			// There is nothing to take out.
			return nil
		}
		return err
	}
	text := string(existing)

	lines := strings.Split(text, "\n")
	kept := make([]string, 0, len(lines))
	found := false
	for _, line := range lines {
		if lineNames(line, path) {
			found = true
			continue
		}
		kept = append(kept, line)
	}
	if !found {
		return nil
	}

	out := strings.Join(kept, "\n")
	if strings.TrimSpace(out) == "" {
		// Nothing left to say, so the file goes.
		if err := os.Remove(name); err != nil && !os.IsNotExist(err) {
			return err
		}
		return nil
	}
	return os.WriteFile(name, []byte(out), 0o644)
}

// ignoredAlready reports whether the path is in the text already.
//
// The lines are compared as they were written, because that is how git
// reads them. A comment is not a pattern.
func ignoredAlready(text, path string) bool {
	for _, line := range strings.Split(text, "\n") {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || strings.HasPrefix(trimmed, "#") {
			continue
		}
		if lineNames(line, path) {
			return true
		}
	}
	return false
}

// lineNames tells whether a line of the .gitignore names the path.
//
// The line is compared as it was written, with only the end of the line
// taken off, because git reads a pattern that way: a name that starts with a
// space is a different name from one that does not. Taking the spaces off
// both ends would make " leading.txt" and "leading.txt" the same path, so
// bringing one back would take the other one's line out, and a file could
// never be brought back at all.
func lineNames(line, path string) bool {
	return strings.TrimRight(line, "\r") == path
}
