package gitpicker_test

// Tests for the help panel, the output toggle and the hint that wraps.

import (
	"strings"
	"testing"

	"github.com/ScottYates/GitPicker/gitpicker"
)

func TestTheHeaderHasNoPointerOnIt(t *testing.T) {
	m := testModel("master")
	m.Width = 80
	m.Height = 20

	head := strings.SplitN(visible(m.View()), "\n", 2)[0]
	if strings.Contains(head, gitpicker.Pointer) {
		t.Fatalf("the header should not have the pointer on it: %q", head)
	}
	if strings.Contains(head, "?") {
		t.Fatalf("the header should not have a question mark in it: %q", head)
	}
}

func TestThePointerIsOnlyOnTheRowThatIsPicked(t *testing.T) {
	m := testModel("master", "feature/x")
	m.Width = 80
	m.Height = 20

	lines := strings.Split(visible(m.View()), "\n")
	for i, line := range lines {
		if !strings.HasPrefix(line, gitpicker.Pointer) {
			continue
		}
		// The pointer is on the branch that is picked, which is the
		// only line that has the name of a branch on it.
		if !strings.Contains(line, "master") && !strings.Contains(line, "feature/x") {
			t.Fatalf("the pointer is on a line that is not a branch: %q", line)
		}
		if i == 0 {
			t.Fatal("the pointer should not be on the header")
		}
	}
}

// TestTheHintSaysAboutEveryKey checks that the hint under the branch list
// names every key and says what it does.
//
// The keys are written in columns, so the description of a key is not
// necessarily next to it. They are looked for on their own.
func TestTheHintSaysAboutEveryKey(t *testing.T) {
	joined := strings.Join(gitpicker.InstructionLines(200), " ")
	for _, entry := range gitpicker.BranchHotkeys {
		if !strings.Contains(joined, entry.Key) {
			t.Fatalf("the hint is missing the key %q: %q", entry.Key, joined)
		}
		if !strings.Contains(joined, entry.What) {
			t.Fatalf("the hint is missing what %q does: %q", entry.Key, joined)
		}
	}
}

// TestTheHintSaysAboutThePull checks that the hint under the branch list
// tells the reader about ctrl+l.
func TestTheHintSaysAboutThePull(t *testing.T) {
	joined := strings.Join(gitpicker.InstructionLines(80), " ")
	for _, want := range []string{"ctrl+l", "pull", "ctrl+p", "push", "ctrl+c", "commit"} {
		if !strings.Contains(joined, want) {
			t.Fatalf("the hint is missing %q: %q", want, joined)
		}
	}
}

// TestTheHintKeepsTheWholeTextUntilItHasToChange checks that a narrow
// window gets the shorter forms, but only when the columns will not fit.
func TestTheHintKeepsTheWholeTextUntilItHasToChange(t *testing.T) {
	narrow := gitpicker.InstructionLines(40)
	if len(narrow) != 1 {
		t.Fatalf("a narrow window should get a one line hint: got %d", len(narrow))
	}
}

// TestTheHintLinesTheKeysUp checks that the keys of each column of the
// hint start at the same place.
//
// This is the whole point of the layout: a key can be found by going down
// a column rather than by reading along a line.
func TestTheHintLinesTheKeysUp(t *testing.T) {
	const width = 200
	lines := gitpicker.InstructionLines(width)
	columns := gitpicker.HotkeyColumnCount(gitpicker.BranchHotkeys, width)
	if columns < 1 {
		t.Fatal("the hint should be laid out in columns")
	}
	if len(lines) < 2 {
		t.Fatalf("the hint should be on more than one line: got %d", len(lines))
	}

	keyWidths, whatWidths := gitpicker.HotkeyColumnWidths(gitpicker.BranchHotkeys, columns)

	// Where the writing of each column of the grid starts.
	starts := make([]int, columns)
	at := 0
	for column := range starts {
		starts[column] = at
		at += keyWidths[column] + 1 + whatWidths[column] + len(gitpicker.HotkeyGap)
	}

	for index, entry := range gitpicker.BranchHotkeys {
		row := index / columns
		column := index % columns
		if row >= len(lines) {
			t.Fatalf("the hint is missing a row: %q", lines)
		}
		line := lines[row]
		if len(line) < starts[column] {
			t.Fatalf("the row %q is too short for column %d", line, column)
		}

		// The key starts the cell.
		if !strings.HasPrefix(line[starts[column]:], entry.Key) {
			t.Fatalf("the key %q should start at %d of the row %q",
				entry.Key, starts[column], line)
		}

		// The description follows it, in its own column.
		what := starts[column] + keyWidths[column] + 1
		if entry.Phrase {
			what = starts[column] + gitpicker.DisplayWidth(entry.Key) + 1
		}
		if !strings.HasPrefix(line[what:], entry.What) {
			t.Fatalf("the description %q should follow the key %q: %q",
				entry.What, entry.Key, line)
		}
	}
}

// TestTheHintStartsWithTheQuestionMark checks that the phrase is the first
// thing in the hint.
//
// It is the one thing in the list that is not a hotkey, so it is written
// as a phrase rather than as a key and a description.
func TestTheHintStartsWithTheQuestionMark(t *testing.T) {
	lines := gitpicker.InstructionLines(200)
	if !strings.HasPrefix(lines[0], "? for help") {
		t.Fatalf("the hint should start with the question mark: %q", lines[0])
	}
}

// TestTheHintHasNoOtherPhrases checks that the phrase is the only one.
//
// Every other thing in the list is a key to hold down with another one.
func TestTheHintHasNoOtherPhrases(t *testing.T) {
	phrases := 0
	for _, entry := range gitpicker.BranchHotkeys {
		if entry.Phrase {
			phrases++
		}
	}
	if phrases != 1 {
		t.Fatalf("the hint should have one phrase: got %d", phrases)
	}
}

// TestTheHintFitsTheWindow checks that no line of the hint runs past the
// edge of the window, at any width.
func TestTheHintFitsTheWindow(t *testing.T) {
	for _, width := range []int{20, 30, 40, 50, 55, 60, 65, 80, 100, 120, 200} {
		for _, line := range gitpicker.InstructionLines(width) {
			if len(line) > width {
				t.Fatalf("the hint is wider than the window at %d: %q", width, line)
			}
		}
	}
}

// TestTheHintTakesFewRows checks that the hint does not eat the screen.
func TestTheHintTakesFewRows(t *testing.T) {
	for _, width := range []int{40, 60, 80, 120, 200} {
		if rows := len(gitpicker.InstructionLines(width)); rows > gitpicker.MaxHotkeyRows {
			t.Fatalf("the hint should take at most %d rows at %d wide: got %d",
				gitpicker.MaxHotkeyRows, width, rows)
		}
	}
}

func TestTheViewStillFillsTheScreenWhenTheHintWraps(t *testing.T) {
	for _, width := range []int{60, 80, 100, 120} {
		m := testModel("master", "feature/x", "release/1")
		m.Width = width
		m.Height = 20

		lines := strings.Split(m.View(), "\n")
		if len(lines) != m.Height {
			t.Fatalf("the view should fill the screen at %d wide: got %d rows, want %d", width, len(lines), m.Height)
		}
	}
}

func TestTheHintIsOnTheScreenWhenThereIsRoom(t *testing.T) {
	m := testModel("master")
	m.Width = 200
	m.Height = 20

	view := visible(m.View())
	for _, line := range gitpicker.InstructionLines(m.Width) {
		if !strings.Contains(view, line) {
			t.Fatalf("the whole hint should be on the screen: %q", view)
		}
	}
}

func TestTheQuestionMarkOpensTheHelp(t *testing.T) {
	m := testModel("master")
	m.Width = 80
	m.Height = 20

	next, _ := m.HandleKey(keyMsg("?"))
	m = next.(gitpicker.Model)
	if m.Phase != gitpicker.PhaseHelp {
		t.Fatalf("the question mark should open the help: phase %d", m.Phase)
	}

	view := visible(m.View())
	for _, want := range []string{"ctrl+o", "ctrl+u", "esc"} {
		if !strings.Contains(view, want) {
			t.Fatalf("the help is missing %q: %q", want, view)
		}
	}
}

// TestTheHelpSaysWhichVersionIsRunning checks that the version of the
// program is on the help screen.
//
// The build that is running is worth knowing without having to go and ask
// the shell for it.
func TestTheHelpSaysWhichVersionIsRunning(t *testing.T) {
	m := testModel("master")
	m.Width = 80
	m.Height = 20
	m.Phase = gitpicker.PhaseHelp

	view := visible(m.View())
	if !strings.Contains(view, gitpicker.Version) {
		t.Fatalf("the help should say the version %q: %q", gitpicker.Version, view)
	}
	if !strings.Contains(view, "git-picker "+gitpicker.Version) {
		t.Fatalf("the help should name the program and the version: %q", view)
	}
}

// TestTheVersionOnTheHelpFitsThePanel checks that the rule at the top of
// the help panel holds the version without running past the edge of it.
func TestTheVersionOnTheHelpFitsThePanel(t *testing.T) {
	for _, width := range []int{24, 30, 40, 60, 80, 120} {
		m := testModel("master")
		m.Width = width
		m.Height = 20
		m.Phase = gitpicker.PhaseHelp

		view := visible(m.View())
		for _, line := range strings.Split(view, "\n") {
			if !strings.Contains(line, gitpicker.CornerTop) {
				continue
			}
			if visibleWidth(line) > width {
				t.Fatalf("the rule is wider than the panel at %d: %q", width, line)
			}
		}
	}
}

// TestTheVersionIsLeftOutWhenThePanelIsTooNarrow checks that a narrow
// panel gets a plain rule rather than one that runs past the edge.
func TestTheVersionIsLeftOutWhenThePanelIsTooNarrow(t *testing.T) {
	m := testModel("master")
	m.Width = gitpicker.MinPanelWidth
	m.Height = 20
	m.Phase = gitpicker.PhaseHelp

	rule := gitpicker.HelpRule(gitpicker.MinPanelWidth)
	if rule == "" {
		t.Fatal("the rule should always be drawn")
	}
	if visibleWidth(rule) > gitpicker.MinPanelWidth {
		t.Fatalf("the rule is wider than the panel: %q", rule)
	}
}

// visibleWidth is the width of a string in visible characters.
func visibleWidth(text string) int {
	return len([]rune(visible(text)))
}

func TestTheHelpClosesOnEscape(t *testing.T) {
	m := testModel("master")
	m.Width = 80
	m.Height = 20
	m.Phase = gitpicker.PhaseHelp

	next, _ := m.HandleKey(keyMsg("esc"))
	m = next.(gitpicker.Model)
	if m.Phase != gitpicker.PhaseList {
		t.Fatalf("escape should leave the help: phase %d", m.Phase)
	}
}

func TestTheQuestionMarkStillFiltersInTheSearch(t *testing.T) {
	// The question mark is only a key in the branch list. In the commit
	// message it is ordinary text.
	m := testModel("master")
	m.Phase = gitpicker.PhaseMessage
	m.MessageBuf = ""
	m.MessagePos = 0

	next, _ := m.HandleKey(keyMsg("?"))
	m = next.(gitpicker.Model)
	if m.MessageBuf != "?" {
		t.Fatalf("the question mark should be typed into the message: %q", m.MessageBuf)
	}
}

func TestCtrlOShowsWhatGitLastSaid(t *testing.T) {
	m := testModel("master")
	m.Width = 80
	m.Height = 20
	m.AddOutput("git switch master", "Switched to branch 'master'")

	// The output is closed, and the text is kept.
	m.Output = ""
	m.OutputTitle = ""

	next, _ := m.HandleKey(keyMsg("ctrl+o"))
	m = next.(gitpicker.Model)
	if m.Phase != gitpicker.PhaseOutput {
		t.Fatalf("ctrl+o should open the output: phase %d", m.Phase)
	}
	if !strings.Contains(visible(m.View()), "Switched to branch") {
		t.Fatalf("the output should be on screen: %q", visible(m.View()))
	}
}

func TestCtrlOHidesTheOutputAgain(t *testing.T) {
	m := testModel("master")
	m.Width = 80
	m.Height = 20
	m.AddOutput("git switch master", "Switched to branch 'master'")
	m.ShowOutput()

	next, _ := m.HandleKey(keyMsg("ctrl+o"))
	m = next.(gitpicker.Model)
	if m.Phase != gitpicker.PhaseList {
		t.Fatalf("ctrl+o should close the output: phase %d", m.Phase)
	}
}

func TestCtrlOSaysWhenThereIsNothingToShow(t *testing.T) {
	m := testModel("master")
	m.Width = 80
	m.Height = 20

	next, _ := m.HandleKey(keyMsg("ctrl+o"))
	m = next.(gitpicker.Model)
	if m.Phase != gitpicker.PhaseList {
		t.Fatalf("the output should stay away: phase %d", m.Phase)
	}
	if !strings.Contains(m.Status, "nothing from git") {
		t.Fatalf("the status should say there is nothing: %q", m.Status)
	}
}

func TestTheOutputIsKeptAfterItIsClosed(t *testing.T) {
	m := testModel("master")
	m.Width = 80
	m.Height = 20
	m.AddOutput("git push", "Everything up to date")
	m.ShowOutput()

	next, _ := m.HandleKey(keyMsg("esc"))
	m = next.(gitpicker.Model)
	if m.LastOutput == "" {
		t.Fatal("the output should be kept after the panel is closed")
	}
}

func TestCtrlUAsksForTheNewestBuild(t *testing.T) {
	m := testModel("master")
	m.Width = 80
	m.Height = 20

	next, cmd := m.HandleKey(keyMsg("ctrl+u"))
	m = next.(gitpicker.Model)
	if !m.Updating {
		t.Fatal("ctrl+u should start the update")
	}
	if cmd == nil {
		t.Fatal("ctrl+u should run a command")
	}
}

func TestTheUpdateSaysWhenThereIsNothingNewer(t *testing.T) {
	m := testModel("master")
	m.Width = 80
	m.Height = 20

	// The published build is the one that is running, so there is nothing
	// newer. The version of the program is used, so that the test does not
	// have to be changed every time the version is.
	next, _ := m.Update(gitpicker.UpdateDoneMsg{Version: gitpicker.Version})
	m = next.(gitpicker.Model)
	if m.Updating {
		t.Fatal("the update should be finished")
	}
	if m.Phase == gitpicker.PhaseUpdateConfirm {
		t.Fatal("there should be no question when nothing was replaced")
	}
	if !strings.Contains(m.Status, "newest build") {
		t.Fatalf("the status should say the build is the newest: %q", m.Status)
	}
}

func TestTheUpdateAsksWhetherToStartTheNewBuild(t *testing.T) {
	m := testModel("master")
	m.Width = 80
	m.Height = 20
	m.Updating = true

	next, _ := m.Update(gitpicker.UpdateDoneMsg{Version: "v1.11", Updated: true})
	m = next.(gitpicker.Model)
	if m.Phase != gitpicker.PhaseUpdateConfirm {
		t.Fatalf("the picker should ask about the new build: phase %d", m.Phase)
	}

	view := visible(m.View())
	if !strings.Contains(view, "v1.11") {
		t.Fatalf("the question should say what was installed: %q", view)
	}
}

func TestSayingNoKeepsThePickerOpen(t *testing.T) {
	m := testModel("master")
	m.Width = 80
	m.Height = 20
	m.Phase = gitpicker.PhaseUpdateConfirm
	m.UpdatedTo = "v1.11"

	next, _ := m.HandleKey(keyMsg("n"))
	m = next.(gitpicker.Model)
	if m.Phase != gitpicker.PhaseList {
		t.Fatalf("the picker should stay open: phase %d", m.Phase)
	}
	if !strings.Contains(m.Status, "v1.11") {
		t.Fatalf("the status should say what happened: %q", m.Status)
	}
}

func TestSayingYesHandsTheConsoleOver(t *testing.T) {
	m := testModel("master")
	m.Width = 80
	m.Height = 20
	m.Phase = gitpicker.PhaseUpdateConfirm
	m.UpdatedTo = "v1.11"

	next, cmd := m.HandleKey(keyMsg("y"))
	m = next.(gitpicker.Model)
	if m.Relaunch == "" {
		t.Fatal("the new build should be named")
	}
	if cmd == nil {
		t.Fatal("the picker should quit")
	}
}

func TestTheFailedUpdateSaysWhatWentWrong(t *testing.T) {
	m := testModel("master")
	m.Width = 80
	m.Height = 20
	m.Updating = true

	next, _ := m.Update(gitpicker.UpdateDoneMsg{Err: errTest("the network is down")})
	m = next.(gitpicker.Model)
	if m.Phase == gitpicker.PhaseUpdateConfirm {
		t.Fatal("a failed update should not ask about a new build")
	}
	if !strings.Contains(m.Status, "the network is down") {
		t.Fatalf("the status should say what went wrong: %q", m.Status)
	}
}

// errTest is an error with a message.
type errTest string

func (e errTest) Error() string { return string(e) }

// theHelpScrolls keeps the pointer of the help inside the panel.
func TestTheHelpScrollsAndStopsAtTheEnd(t *testing.T) {
	m := testModel("master")
	m.Width = 80
	m.Height = 20
	m.Phase = gitpicker.PhaseHelp

	for i := 0; i < 50; i++ {
		next, _ := m.HandleKey(keyMsg("down"))
		m = next.(gitpicker.Model)
	}
	if m.HelpScroll <= 0 {
		t.Fatal("the help should scroll")
	}
	if m.HelpScroll > len(gitpicker.HelpLines()) {
		t.Fatalf("the help scrolled past the end: %d of %d", m.HelpScroll, len(gitpicker.HelpLines()))
	}
}
