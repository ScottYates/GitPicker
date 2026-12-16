package gitpicker

// Putting a file in the .gitignore of the repository.
//
// The .gitignore lives in the root of the repository, and the patterns in
// it are read from there. The paths git reports are from the root of the
// repository too, so a path is written as it is, except that the characters
// a pattern is made of are escaped: git reads a line of the .gitignore as a
// pattern and not as a name.

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// GitignoreName is the name of the file that says what git should leave
// alone.
const GitignoreName = ".gitignore"

// AddToGitignore puts a path in the .gitignore of the repository.
//
// The path is written as a pattern, because that is how git reads a line of
// the .gitignore. A name with a * in it would otherwise ignore every file
// that matches, and a name that starts with a # would be read as a comment
// and ignore nothing at all.
//
// A path that is in the file already is left alone, so the file does not
// fill up with the same line over and over.
func AddToGitignore(root, path string) error {
	pattern, err := gitignorePattern(path)
	if err != nil {
		return err
	}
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
	b.WriteString(pattern + "\n")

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
// A comment is not a pattern.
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
//
// The line is compared with the pattern the path is written as, and with
// the path itself, because a line written by an older build was the path as
// it was. A line written by hand is either of the two.
func lineNames(line, path string) bool {
	line = strings.TrimRight(line, "\r")
	if line == path {
		return true
	}
	pattern, err := gitignorePattern(path)
	if err != nil {
		// The path cannot be written as a pattern, so no line names it.
		return false
	}
	return line == pattern
}

// gitignorePattern is the path as a line of a .gitignore.
//
// Git reads a line as a pattern, so the characters a pattern is made of are
// escaped: a # or a ! at the start, the wildcards * ? [ ], a backslash, and
// the spaces at the end of the name. A name with a space in the middle is
// written as it is, because git reads that literally.
//
// A name with a line break in it cannot be written at all, because a line of
// a .gitignore ends at a line break. It is refused rather than written as
// two patterns that ignore other files.
func gitignorePattern(path string) (string, error) {
	if strings.ContainsAny(path, "\n\r") {
		return "", fmt.Errorf("%q cannot go in a .gitignore: a name with a line break in it cannot be written as a pattern", path)
	}

	runes := []rune(path)
	// The spaces at the end of a pattern are dropped by git unless they are
	// escaped, so every one of them is.
	end := len(runes)
	for end > 0 && runes[end-1] == ' ' {
		end--
	}

	var b strings.Builder
	for i, r := range runes {
		switch {
		case r == '\\' || r == '*' || r == '?' || r == '[' || r == ']':
			b.WriteRune('\\')
			b.WriteRune(r)
		case (r == '#' || r == '!') && i == 0:
			b.WriteRune('\\')
			b.WriteRune(r)
		case r == ' ' && i >= end:
			b.WriteString(`\ `)
		default:
			b.WriteRune(r)
		}
	}
	return b.String(), nil
}
