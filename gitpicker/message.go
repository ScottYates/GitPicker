package gitpicker

// The commit message the user types.
//
// The message is one string with the line breaks in it, and the caret is a
// place in that string, so a message of more than one line needs nothing
// more than a single line of state.

import "strings"

// messageLines splits the message into the lines it is made of.
func messageLines(text string) []string {
	return strings.Split(text, "\n")
}

// caret is where the caret is in the message: the line it is on and how far
// along that line it is.
type caret struct {
	Line   int
	Column int
}

// caretPlace works out where the caret is in the message.
//
// The place is counted in characters and not in bytes, so a message with
// anything outside ASCII in it still puts the caret in the right spot.
func CaretPlace(text string, pos int) caret {
	runes := []rune(text)
	if pos < 0 {
		pos = 0
	}
	if pos > len(runes) {
		pos = len(runes)
	}

	place := caret{}
	for i := 0; i < pos; i++ {
		if runes[i] == '\n' {
			place.Line++
			place.Column = 0
			continue
		}
		place.Column++
	}
	return place
}

// lineStart is the place in the message where a line begins.
func LineStart(text string, line int) int {
	if line <= 0 {
		return 0
	}
	runes := []rune(text)
	count := 0
	for i, r := range runes {
		if r == '\n' {
			count++
			if count == line {
				return i + 1
			}
		}
	}
	return len(runes)
}

// moveCaretLine moves the caret a line up or down.
//
// The caret keeps its column where the line is long enough for it and goes
// to the end of the line where it is not, which is what any editor does.
// A caret that is already on the first or the last line stays where it is.
func MoveCaretLine(text string, pos, step int) int {
	place := CaretPlace(text, pos)
	lines := messageLines(text)
	target := place.Line + step
	if target < 0 || target >= len(lines) {
		return pos
	}

	column := place.Column
	width := len([]rune(lines[target]))
	if column > width {
		column = width
	}
	return LineStart(text, target) + column
}

// insertText puts text into the message at the caret.
//
// The new place of the caret is worked out as well, so the caret stays
// behind what was typed.
func InsertText(text string, pos int, insert string) (string, int) {
	runes := []rune(text)
	if pos < 0 {
		pos = 0
	}
	if pos > len(runes) {
		pos = len(runes)
	}
	out := string(runes[:pos]) + insert + string(runes[pos:])
	return out, pos + len([]rune(insert))
}

// deleteBack removes the character before the caret.
//
// At the start of a line it removes the line break, so the two lines are
// joined, which is what backspace does in any editor.
func DeleteBack(text string, pos int) (string, int) {
	runes := []rune(text)
	if pos <= 0 {
		return text, 0
	}
	if pos > len(runes) {
		pos = len(runes)
	}
	return string(runes[:pos-1]) + string(runes[pos:]), pos - 1
}

// DeleteForward removes the character the caret is on.
//
// At the end of a line it removes the line break, so the next line is
// joined onto this one, which is what the delete key does in any editor.
func DeleteForward(text string, pos int) (string, int) {
	runes := []rune(text)
	if pos < 0 {
		pos = 0
	}
	if pos >= len(runes) {
		return text, len(runes)
	}
	return string(runes[:pos]) + string(runes[pos+1:]), pos
}

// CaretLineStart moves the caret to the start of the line it is on.
func CaretLineStart(text string, pos int) int {
	return LineStart(text, CaretPlace(text, pos).Line)
}

// CaretLineEnd moves the caret to the end of the line it is on.
func CaretLineEnd(text string, pos int) int {
	runes := []rune(text)
	if pos < 0 {
		pos = 0
	}
	if pos > len(runes) {
		pos = len(runes)
	}
	for i := pos; i < len(runes); i++ {
		if runes[i] == '\n' {
			return i
		}
	}
	return len(runes)
}

// messageScroll is the first line the box shows.
//
// The box follows the caret, so the line the caret is on is always on
// screen. A message that fits needs no scrolling at all.
func MessageScroll(lines []string, caretLine, rows int) int {
	if len(lines) <= rows {
		return 0
	}
	start := caretLine - rows + 1
	if start < 0 {
		start = 0
	}
	if start > len(lines)-rows {
		start = len(lines) - rows
	}
	return start
}
