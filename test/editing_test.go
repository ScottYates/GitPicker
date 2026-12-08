package gitpicker_test

// Tests for the keys that edit a line of text: the delete key, and home and
// end, in the commit message and in the new branch name.

import (
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/ScottYates/GitPicker/gitpicker"
)

func TestDeleteRemovesTheCharacterTheCaretIsOn(t *testing.T) {
	m := testModel("master")
	m.Phase = gitpicker.PhaseMessage
	m.MessageBuf = "a message"
	m.MessagePos = 2

	next, _ := m.HandleKey(keyMsg("delete"))
	m = next.(gitpicker.Model)

	if m.MessageBuf != "a essage" {
		t.Fatalf("the character under the caret should be gone, got %q", m.MessageBuf)
	}
	if m.MessagePos != 2 {
		t.Fatalf("the caret should not have moved, got %d", m.MessagePos)
	}
}

func TestDeleteAtTheEndOfALineJoinsTheNextLine(t *testing.T) {
	m := testModel("master")
	m.Phase = gitpicker.PhaseMessage
	m.MessageBuf = "one\ntwo"
	m.MessagePos = 3

	next, _ := m.HandleKey(keyMsg("delete"))
	m = next.(gitpicker.Model)

	if m.MessageBuf != "onetwo" {
		t.Fatalf("the line break should have been removed, got %q", m.MessageBuf)
	}
}

func TestDeleteAtTheEndOfTheMessageDoesNothing(t *testing.T) {
	m := testModel("master")
	m.Phase = gitpicker.PhaseMessage
	m.MessageBuf = "one"
	m.MessagePos = 3

	next, _ := m.HandleKey(keyMsg("delete"))
	m = next.(gitpicker.Model)

	if m.MessageBuf != "one" {
		t.Fatalf("there is nothing after the caret to remove, got %q", m.MessageBuf)
	}
}

func TestHomeAndEndMoveToTheEndsOfTheLine(t *testing.T) {
	m := testModel("master")
	m.Phase = gitpicker.PhaseMessage
	m.MessageBuf = "first line\nsecond line\nthird"
	m.MessagePos = 14 // three characters into the second line

	next, _ := m.HandleKey(keyMsg("home"))
	m = next.(gitpicker.Model)
	if m.MessagePos != 11 {
		t.Fatalf("home should go to the start of the second line, got %d", m.MessagePos)
	}

	next, _ = m.HandleKey(keyMsg("end"))
	m = next.(gitpicker.Model)
	if m.MessagePos != 22 {
		t.Fatalf("end should go to the end of the second line, got %d", m.MessagePos)
	}
	if got := m.MessageBuf[m.MessagePos]; got != '\n' {
		t.Fatalf("end should stop at the line break, got %q", got)
	}
}

func TestDeleteInTheBranchName(t *testing.T) {
	m := testModel("master")
	m.Phase = gitpicker.PhaseName
	m.NameBuf = "feature/x"

	// The caret starts at the beginning, so it is walked to the slash.
	for i := 0; i < 7; i++ {
		next, _ := m.HandleKey(keyMsg("right"))
		m = next.(gitpicker.Model)
	}
	next, _ := m.HandleKey(keyMsg("delete"))
	m = next.(gitpicker.Model)

	if m.NameBuf != "featurex" {
		t.Fatalf("the character under the caret should be gone, got %q", m.NameBuf)
	}
}

func TestHomeAndEndInTheBranchName(t *testing.T) {
	m := testModel("master")
	m.Phase = gitpicker.PhaseName
	m.NameBuf = "feature/x"

	// The caret is not visible to the test, so what it does is shown by
	// where a character that is typed afterwards ends up.
	next, _ := m.HandleKey(keyMsg("end"))
	m = next.(gitpicker.Model)
	next, _ = m.HandleKey(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("!")})
	m = next.(gitpicker.Model)
	if m.NameBuf != "feature/x!" {
		t.Fatalf("end should have gone to the end, got %q", m.NameBuf)
	}

	next, _ = m.HandleKey(keyMsg("home"))
	m = next.(gitpicker.Model)
	next, _ = m.HandleKey(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("!")})
	m = next.(gitpicker.Model)
	if m.NameBuf != "!feature/x!" {
		t.Fatalf("home should have gone to the start, got %q", m.NameBuf)
	}
}

func TestTheEditingKeysAreSentAsTheConsoleSendsThem(t *testing.T) {
	// The handler matches the name bubbletea gives the key, so a test that
	// sent the text of the name would not be testing the key at all.
	if got := keyMsg("delete").String(); got != "delete" {
		t.Fatalf("the delete key should be the key type, got %q", got)
	}
	if got := keyMsg("home").String(); got != "home" {
		t.Fatalf("the home key should be the key type, got %q", got)
	}
	if got := keyMsg("end").String(); got != "end" {
		t.Fatalf("the end key should be the key type, got %q", got)
	}
}
