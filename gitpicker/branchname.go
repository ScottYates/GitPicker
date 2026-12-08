package gitpicker

// The rules for the name of a branch.
//
// Git refuses more names than most people expect, and a refusal that comes
// after the branch was asked for is a nuisance. So the picker checks the
// name first, says what is wrong with it, and offers a name that git would
// take rather than leaving the reader to work one out.

import (
	"fmt"
	"strings"
	"unicode"
)

// branchRefused are the characters git will not take in a branch name.
const branchRefused = "~^:?*[\\"

// ValidBranchName rejects the names git itself would refuse.
//
// The rules are the ones git documents for a reference name, plus the one
// that keeps the name from being read as an option by the command it is
// passed to.
func ValidBranchName(name string) error {
	switch {
	case name == "":
		return fmt.Errorf("a branch name is needed")
	case name == "@":
		return fmt.Errorf("a branch name cannot be just @")
	case strings.HasPrefix(name, "-"):
		return fmt.Errorf("a branch name cannot start with a dash")
	case strings.HasPrefix(name, "/") || strings.HasSuffix(name, "/") || strings.Contains(name, "//"):
		return fmt.Errorf("a branch name cannot start or end with a slash, or hold two in a row")
	case strings.ContainsAny(name, " \t\n\r"):
		return fmt.Errorf("a branch name cannot contain spaces")
	case strings.ContainsAny(name, branchRefused):
		return fmt.Errorf("a branch name cannot contain ~ ^ : ? * [ or backslash")
	case strings.Contains(name, ".."):
		return fmt.Errorf("a branch name cannot contain two dots in a row")
	case strings.Contains(name, "@{"):
		return fmt.Errorf("a branch name cannot contain @{")
	case strings.HasSuffix(name, "."):
		return fmt.Errorf("a branch name cannot end with a dot")
	case strings.HasSuffix(name, ".lock"):
		return fmt.Errorf("a branch name cannot end with .lock")
	case hasDotPart(name):
		return fmt.Errorf("a branch name cannot have a part that starts with a dot")
	case hasControl(name):
		return fmt.Errorf("a branch name cannot contain control characters")
	}
	return nil
}

// hasDotPart tells whether any part of the name starts with a dot.
func hasDotPart(name string) bool {
	for _, part := range strings.Split(name, "/") {
		if strings.HasPrefix(part, ".") {
			return true
		}
	}
	return false
}

// hasControl tells whether the name holds a control character.
func hasControl(name string) bool {
	for _, r := range name {
		if unicode.IsControl(r) {
			return true
		}
	}
	return false
}

// FixBranchName turns a name into one git will accept.
//
// Spaces and the characters git refuses become dashes, and the shapes git
// refuses are taken out: a leading dash or dot, two dots in a row, a dot or
// a slash at the end, a .lock ending and an @{ in the middle. A run of
// dashes or slashes collapses, so "a   b" becomes "a-b" rather than
// "a---b".
//
// It returns "" when nothing is left that could be a name. The result is
// still checked with ValidBranchName before it is offered, so a name that
// cannot be mended is never suggested.
func FixBranchName(name string) string {
	// The characters git refuses become dashes.
	var b strings.Builder
	for _, r := range name {
		switch {
		case r == ' ' || r == '\t' || r == '\n' || r == '\r':
			b.WriteRune('-')
		case strings.ContainsRune(branchRefused, r):
			b.WriteRune('-')
		case unicode.IsControl(r):
			b.WriteRune('-')
		default:
			b.WriteRune(r)
		}
	}
	fixed := b.String()

	// Two dots in a row and an @{ are shapes rather than characters.
	for strings.Contains(fixed, "..") {
		fixed = strings.ReplaceAll(fixed, "..", ".")
	}
	fixed = strings.ReplaceAll(fixed, "@{", "-")

	fixed = collapseRuns(fixed, '-')
	fixed = collapseRuns(fixed, '/')

	// No part may start with a dot or end with .lock, and a part that is
	// nothing but a dot is not a part at all.
	parts := strings.Split(fixed, "/")
	kept := make([]string, 0, len(parts))
	for _, part := range parts {
		part = strings.TrimLeft(part, ".")
		for strings.HasSuffix(part, ".lock") {
			part = strings.TrimSuffix(part, ".lock")
		}
		part = strings.TrimRight(part, ".")
		if part == "" {
			continue
		}
		kept = append(kept, part)
	}
	fixed = strings.Join(kept, "/")

	// The whole name may not end with a dot or a slash, nor start with a
	// dash, because the dash would be read as an option. A dash left at
	// the end by a character that was taken out goes as well, because a
	// name that ends in a dash is not one anybody meant to type.
	fixed = strings.TrimRight(fixed, "./-")
	fixed = strings.TrimLeft(fixed, "-")

	if fixed == "@" {
		return ""
	}
	return fixed
}

// collapseRuns turns a run of a character into one of them.
func collapseRuns(text string, r rune) string {
	var b strings.Builder
	var last rune = -1
	for _, c := range text {
		if c == r && last == r {
			continue
		}
		b.WriteRune(c)
		last = c
	}
	return b.String()
}
