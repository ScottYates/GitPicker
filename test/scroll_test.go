package gitpicker_test

// Tests for the text panels that scroll: the output panel, the error panel
// and the current branch at the top of the list.

import (
	"strings"
	"testing"

	"github.com/ScottYates/GitPicker/gitpicker"
)

func TestClampScrollKeepsThePositionInsideTheText(t *testing.T) {
	cases := []struct {
		name   string
		offset int
		total  int
		rows   int
		want   int
	}{
		{"at the top", 0, 40, 10, 0},
		{"in the middle", 12, 40, 10, 12},
		{"past the end", 39, 40, 10, 30},
		{"before the top", -5, 40, 10, 0},
		{"shorter than the panel", 5, 4, 10, 0},
		{"no rows at all", 3, 40, 0, 3},
	}
	for _, c := range cases {
		if got := gitpicker.ClampScroll(c.offset, c.total, c.rows); got != c.want {
			t.Errorf("%s: got %d, want %d", c.name, got, c.want)
		}
	}
}

func TestScrollPositionSaysWhereTheReaderIs(t *testing.T) {
	if got := gitpicker.ScrollPosition(0, 40, 10); got != "1 of 40" {
		t.Fatalf("the position should be the first line, got %q", got)
	}
	if got := gitpicker.ScrollPosition(30, 40, 10); got != "end of 40" {
		t.Fatalf("the last page should say so, got %q", got)
	}
}

func TestPageDownScrollsTheOutput(t *testing.T) {
	m := testModel("master")
	m.Width = 70
	m.Height = 10
	m.Phase = gitpicker.PhaseOutput
	m.Output = strings.Repeat("a line of output\n", 40)

	next, _ := m.HandleKey(keyMsg("pgdown"))
	m = next.(gitpicker.Model)

	if m.OutputScroll != m.OutputRows() {
		t.Fatalf("a page down should have moved a screenful, got %d", m.OutputScroll)
	}

	// The panel still has text on it.
	panel := visible(m.View())
	if !strings.Contains(panel, "a line of output") {
		t.Fatalf("the panel should still show the output:\n%s", panel)
	}
}

func TestPageDownStopsAtTheEndOfTheOutput(t *testing.T) {
	m := testModel("master")
	m.Width = 70
	m.Height = 10
	m.Phase = gitpicker.PhaseOutput
	m.Output = strings.Repeat("a line of output\n", 40)

	rows := m.OutputRows()
	for i := 0; i < 20; i++ {
		next, _ := m.HandleKey(keyMsg("pgdown"))
		m = next.(gitpicker.Model)
	}

	// The last page shows the last line of the text at the bottom, so the
	// scroll stops there rather than running past it.
	lines := m.OutputLines(m.PanelWidth() - 2)
	want := len(lines) - rows
	if m.OutputScroll != want {
		t.Fatalf("the scroll should have stopped at %d, got %d", want, m.OutputScroll)
	}

	// A panel scrolled past the end would be empty, which looks like the
	// picker has hung.
	panel := visible(m.View())
	if !strings.Contains(panel, "a line of output") {
		t.Fatalf("the panel should still show the output:\n%s", panel)
	}
}

func TestPageUpGoesBackToTheTopOfTheOutput(t *testing.T) {
	m := testModel("master")
	m.Width = 70
	m.Height = 10
	m.Phase = gitpicker.PhaseOutput
	m.Output = strings.Repeat("a line of output\n", 40)

	next, _ := m.HandleKey(keyMsg("pgdown"))
	m = next.(gitpicker.Model)
	next, _ = m.HandleKey(keyMsg("pgup"))
	m = next.(gitpicker.Model)

	if m.OutputScroll != 0 {
		t.Fatalf("a page up should have gone back to the top, got %d", m.OutputScroll)
	}
}

func TestTheErrorPanelScrolls(t *testing.T) {
	m := testModel("master")
	m.Width = 70
	m.Height = 10
	m.Phase = gitpicker.PhaseError
	m.Fatal = &gitpicker.GitError{Code: 1, Message: "git pull failed", Detail: strings.Repeat("a line of the error\n", 40)}

	next, _ := m.HandleKey(keyMsg("pgdown"))
	m = next.(gitpicker.Model)

	if m.ErrorScroll != m.ErrorRows() {
		t.Fatalf("a page down should have moved a screenful, got %d", m.ErrorScroll)
	}

	panel := visible(m.View())
	if !strings.Contains(panel, "a line of the error") {
		t.Fatalf("the panel should still show the error:\n%s", panel)
	}

	// The end of the error is reachable and the panel is not empty there.
	for i := 0; i < 20; i++ {
		next, _ = m.HandleKey(keyMsg("pgdown"))
		m = next.(gitpicker.Model)
	}
	lines := m.ErrorLines(m.PanelWidth() - 2)
	if m.ErrorScroll != len(lines)-m.ErrorRows() {
		t.Fatalf("the scroll should have stopped at the end, got %d", m.ErrorScroll)
	}
	panel = visible(m.View())
	if !strings.Contains(panel, "a line of the error") {
		t.Fatalf("the panel should still show the error:\n%s", panel)
	}
}

func TestTheErrorPanelKeepsTheWholeText(t *testing.T) {
	m := testModel("master")
	m.Width = 70
	m.Height = 10
	m.Phase = gitpicker.PhaseError
	m.Fatal = &gitpicker.GitError{Code: 1, Message: "git pull failed", Detail: strings.Repeat("a line of the error\n", 40)}

	// Nothing is left out of the text any more, because the panel scrolls.
	lines := m.ErrorLines(68)
	if len(lines) != 41 {
		t.Fatalf("the whole error should be there, got %d lines", len(lines))
	}
	if strings.Contains(visible(m.View()), "more lines, see the terminal") {
		t.Fatalf("the note about the rest should be gone:\n%s", visible(m.View()))
	}
}

func TestTheCurrentBranchIsAtTheTop(t *testing.T) {
	m := testModel("master", "feature/x", "release/1")
	m.Width = 80
	m.Height = 20

	if m.BranchAt(m.Matches[0]).Name != "master" {
		t.Fatalf("the current branch should be first, got %q", m.BranchAt(m.Matches[0]).Name)
	}
	// The pointer is on it, so the reader starts where they are.
	if m.BranchAt(m.Matches[m.Cursor]).Name != "master" {
		t.Fatalf("the pointer should be on the current branch, got %q", m.BranchAt(m.Matches[m.Cursor]).Name)
	}
}

func TestTheCurrentBranchIsAtTheTopWhateverTheSort(t *testing.T) {
	m := testModel("master", "feature/x", "release/1")
	m.Width = 80
	m.Height = 20
	setCurrent(&m, "release/1")

	m.ToggleSort()
	if m.BranchAt(m.Matches[0]).Name != "release/1" {
		t.Fatalf("the current branch should be first by name, got %q", m.BranchAt(m.Matches[0]).Name)
	}

	m.ToggleSort()
	if m.BranchAt(m.Matches[0]).Name != "release/1" {
		t.Fatalf("the current branch should be first by time, got %q", m.BranchAt(m.Matches[0]).Name)
	}
}

func TestTheCurrentBranchStaysAtTheTopWhileTheQueryMatches(t *testing.T) {
	m := testModel("master", "feature/x", "release/1")
	m.Width = 80
	m.Height = 20
	setCurrent(&m, "feature/x")

	m.Query = "e"
	m.Refilter()
	if m.BranchAt(m.Matches[0]).Name != "feature/x" {
		t.Fatalf("the current branch should be first, got %q", m.BranchAt(m.Matches[0]).Name)
	}
}

func TestTheCurrentBranchGoesWhenTheQueryDoesNotMatchIt(t *testing.T) {
	m := testModel("master", "feature/x", "release/1")
	m.Width = 80
	m.Height = 20
	setCurrent(&m, "feature/x")

	m.Query = "master"
	m.Refilter()
	for _, entry := range m.Matches {
		if m.BranchAt(entry).Name == "feature/x" {
			t.Fatalf("the current branch should not be in the list")
		}
	}
}

func TestThePointerStartsOnTheCurrentBranch(t *testing.T) {
	m := testModel("main", "master", "feature/x")
	m.Width = 80
	m.Height = 20
	setCurrent(&m, "feature/x")

	view := visible(m.View())
	if !strings.Contains(view, gitpicker.Pointer+" * feature/x") {
		t.Fatalf("the pointer should be on the current branch:\n%s", view)
	}
}

// setCurrent changes the branch that is checked out and rebuilds the list,
// the way the picker does after a switch.
func setCurrent(m *gitpicker.Model, name string) {
	m.Current = name
	m.RebuildLabels()
	m.Refilter()
}
