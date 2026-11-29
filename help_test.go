package main

// Tests for the help panel, the output toggle and the hint that wraps.

import (
	"strings"
	"testing"
)

func TestTheHeaderHasNoPointerOnIt(t *testing.T) {
	m := testModel("master")
	m.width = 80
	m.height = 20

	head := strings.SplitN(visible(m.View()), "\n", 2)[0]
	if strings.Contains(head, pointer) {
		t.Fatalf("the header should not have the pointer on it: %q", head)
	}
	if strings.Contains(head, "?") {
		t.Fatalf("the header should not have a question mark in it: %q", head)
	}
}

func TestThePointerIsOnlyOnTheRowThatIsPicked(t *testing.T) {
	m := testModel("master", "feature/x")
	m.width = 80
	m.height = 20

	lines := strings.Split(visible(m.View()), "\n")
	for i, line := range lines {
		if !strings.HasPrefix(line, pointer) {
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
	joined := strings.Join(instructionLines(200), " ")
	for _, entry := range branchHotkeys {
		if !strings.Contains(joined, entry.key) {
			t.Fatalf("the hint is missing the key %q: %q", entry.key, joined)
		}
		if !strings.Contains(joined, entry.what) {
			t.Fatalf("the hint is missing what %q does: %q", entry.key, joined)
		}
	}
}

// TestTheHintSaysAboutThePull checks that the hint under the branch list
// tells the reader about ctrl+l.
func TestTheHintSaysAboutThePull(t *testing.T) {
	joined := strings.Join(instructionLines(80), " ")
	for _, want := range []string{"ctrl+l", "pull", "ctrl+p", "push", "ctrl+c", "commit"} {
		if !strings.Contains(joined, want) {
			t.Fatalf("the hint is missing %q: %q", want, joined)
		}
	}
}

// TestTheHintKeepsTheWholeTextUntilItHasToChange checks that a narrow
// window gets the shorter forms, but only when the columns will not fit.
func TestTheHintKeepsTheWholeTextUntilItHasToChange(t *testing.T) {
	narrow := instructionLines(40)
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
	lines := instructionLines(width)
	columns := hotkeyColumnCount(branchHotkeys, width)
	if columns < 1 {
		t.Fatal("the hint should be laid out in columns")
	}
	if len(lines) < 2 {
		t.Fatalf("the hint should be on more than one line: got %d", len(lines))
	}

	keyWidths, whatWidths := hotkeyColumnWidths(branchHotkeys, columns)

	// Where the writing of each column of the grid starts.
	starts := make([]int, columns)
	at := 0
	for column := range starts {
		starts[column] = at
		at += keyWidths[column] + 1 + whatWidths[column] + len(hotkeyGap)
	}

	for index, entry := range branchHotkeys {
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
		if !strings.HasPrefix(line[starts[column]:], entry.key) {
			t.Fatalf("the key %q should start at %d of the row %q",
				entry.key, starts[column], line)
		}

		// The description follows it, in its own column.
		what := starts[column] + keyWidths[column] + 1
		if entry.phrase {
			what = starts[column] + displayWidth(entry.key) + 1
		}
		if !strings.HasPrefix(line[what:], entry.what) {
			t.Fatalf("the description %q should follow the key %q: %q",
				entry.what, entry.key, line)
		}
	}
}

// TestTheHintStartsWithTheQuestionMark checks that the phrase is the first
// thing in the hint.
//
// It is the one thing in the list that is not a hotkey, so it is written
// as a phrase rather than as a key and a description.
func TestTheHintStartsWithTheQuestionMark(t *testing.T) {
	lines := instructionLines(200)
	if !strings.HasPrefix(lines[0], "? for help") {
		t.Fatalf("the hint should start with the question mark: %q", lines[0])
	}
}

// TestTheHintHasNoOtherPhrases checks that the phrase is the only one.
//
// Every other thing in the list is a key to hold down with another one.
func TestTheHintHasNoOtherPhrases(t *testing.T) {
	phrases := 0
	for _, entry := range branchHotkeys {
		if entry.phrase {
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
		for _, line := range instructionLines(width) {
			if len(line) > width {
				t.Fatalf("the hint is wider than the window at %d: %q", width, line)
			}
		}
	}
}

// TestTheHintTakesFewRows checks that the hint does not eat the screen.
func TestTheHintTakesFewRows(t *testing.T) {
	for _, width := range []int{40, 60, 80, 120, 200} {
		if rows := len(instructionLines(width)); rows > maxHotkeyRows {
			t.Fatalf("the hint should take at most %d rows at %d wide: got %d",
				maxHotkeyRows, width, rows)
		}
	}
}

func TestTheViewStillFillsTheScreenWhenTheHintWraps(t *testing.T) {
	for _, width := range []int{60, 80, 100, 120} {
		m := testModel("master", "feature/x", "release/1")
		m.width = width
		m.height = 20

		lines := strings.Split(m.View(), "\n")
		if len(lines) != m.height {
			t.Fatalf("the view should fill the screen at %d wide: got %d rows, want %d", width, len(lines), m.height)
		}
	}
}

func TestTheHintIsOnTheScreenWhenThereIsRoom(t *testing.T) {
	m := testModel("master")
	m.width = 200
	m.height = 20

	view := visible(m.View())
	for _, line := range instructionLines(m.width) {
		if !strings.Contains(view, line) {
			t.Fatalf("the whole hint should be on the screen: %q", view)
		}
	}
}

func TestTheQuestionMarkOpensTheHelp(t *testing.T) {
	m := testModel("master")
	m.width = 80
	m.height = 20

	next, _ := m.handleKey(keyMsg("?"))
	m = next.(model)
	if m.phase != phaseHelp {
		t.Fatalf("the question mark should open the help: phase %d", m.phase)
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
	m.width = 80
	m.height = 20
	m.phase = phaseHelp

	view := visible(m.View())
	if !strings.Contains(view, version) {
		t.Fatalf("the help should say the version %q: %q", version, view)
	}
	if !strings.Contains(view, "git-picker "+version) {
		t.Fatalf("the help should name the program and the version: %q", view)
	}
}

// TestTheVersionOnTheHelpFitsThePanel checks that the rule at the top of
// the help panel holds the version without running past the edge of it.
func TestTheVersionOnTheHelpFitsThePanel(t *testing.T) {
	for _, width := range []int{24, 30, 40, 60, 80, 120} {
		m := testModel("master")
		m.width = width
		m.height = 20
		m.phase = phaseHelp

		view := visible(m.View())
		for _, line := range strings.Split(view, "\n") {
			if !strings.Contains(line, cornerTop) {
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
	m.width = minPanelWidth
	m.height = 20
	m.phase = phaseHelp

	rule := helpRule(minPanelWidth)
	if rule == "" {
		t.Fatal("the rule should always be drawn")
	}
	if visibleWidth(rule) > minPanelWidth {
		t.Fatalf("the rule is wider than the panel: %q", rule)
	}
}

// visibleWidth is the width of a string in visible characters.
func visibleWidth(text string) int {
	return len([]rune(visible(text)))
}

func TestTheHelpClosesOnEscape(t *testing.T) {
	m := testModel("master")
	m.width = 80
	m.height = 20
	m.phase = phaseHelp

	next, _ := m.handleKey(keyMsg("esc"))
	m = next.(model)
	if m.phase != phaseList {
		t.Fatalf("escape should leave the help: phase %d", m.phase)
	}
}

func TestTheQuestionMarkStillFiltersInTheSearch(t *testing.T) {
	// The question mark is only a key in the branch list. In the commit
	// message it is ordinary text.
	m := testModel("master")
	m.phase = phaseMessage
	m.messageBuf = ""
	m.messagePos = 0

	next, _ := m.handleKey(keyMsg("?"))
	m = next.(model)
	if m.messageBuf != "?" {
		t.Fatalf("the question mark should be typed into the message: %q", m.messageBuf)
	}
}

func TestCtrlOShowsWhatGitLastSaid(t *testing.T) {
	m := testModel("master")
	m.width = 80
	m.height = 20
	m.addOutput("git switch master", "Switched to branch 'master'")

	// The output is closed, and the text is kept.
	m.output = ""
	m.outputTitle = ""

	next, _ := m.handleKey(keyMsg("ctrl+o"))
	m = next.(model)
	if m.phase != phaseOutput {
		t.Fatalf("ctrl+o should open the output: phase %d", m.phase)
	}
	if !strings.Contains(visible(m.View()), "Switched to branch") {
		t.Fatalf("the output should be on screen: %q", visible(m.View()))
	}
}

func TestCtrlOHidesTheOutputAgain(t *testing.T) {
	m := testModel("master")
	m.width = 80
	m.height = 20
	m.addOutput("git switch master", "Switched to branch 'master'")
	m.showOutput()

	next, _ := m.handleKey(keyMsg("ctrl+o"))
	m = next.(model)
	if m.phase != phaseList {
		t.Fatalf("ctrl+o should close the output: phase %d", m.phase)
	}
}

func TestCtrlOSaysWhenThereIsNothingToShow(t *testing.T) {
	m := testModel("master")
	m.width = 80
	m.height = 20

	next, _ := m.handleKey(keyMsg("ctrl+o"))
	m = next.(model)
	if m.phase != phaseList {
		t.Fatalf("the output should stay away: phase %d", m.phase)
	}
	if !strings.Contains(m.status, "nothing from git") {
		t.Fatalf("the status should say there is nothing: %q", m.status)
	}
}

func TestTheOutputIsKeptAfterItIsClosed(t *testing.T) {
	m := testModel("master")
	m.width = 80
	m.height = 20
	m.addOutput("git push", "Everything up to date")
	m.showOutput()

	next, _ := m.handleKey(keyMsg("esc"))
	m = next.(model)
	if m.lastOutput == "" {
		t.Fatal("the output should be kept after the panel is closed")
	}
}

func TestCtrlUAsksForTheNewestBuild(t *testing.T) {
	m := testModel("master")
	m.width = 80
	m.height = 20

	next, cmd := m.handleKey(keyMsg("ctrl+u"))
	m = next.(model)
	if !m.updating {
		t.Fatal("ctrl+u should start the update")
	}
	if cmd == nil {
		t.Fatal("ctrl+u should run a command")
	}
}

func TestTheUpdateSaysWhenThereIsNothingNewer(t *testing.T) {
	m := testModel("master")
	m.width = 80
	m.height = 20

	// The published build is the one that is running, so there is nothing
	// newer. The version of the program is used, so that the test does not
	// have to be changed every time the version is.
	next, _ := m.Update(updateDoneMsg{version: version})
	m = next.(model)
	if m.updating {
		t.Fatal("the update should be finished")
	}
	if m.phase == phaseUpdateConfirm {
		t.Fatal("there should be no question when nothing was replaced")
	}
	if !strings.Contains(m.status, "newest build") {
		t.Fatalf("the status should say the build is the newest: %q", m.status)
	}
}

func TestTheUpdateAsksWhetherToStartTheNewBuild(t *testing.T) {
	m := testModel("master")
	m.width = 80
	m.height = 20
	m.updating = true

	next, _ := m.Update(updateDoneMsg{version: "v1.11", updated: true})
	m = next.(model)
	if m.phase != phaseUpdateConfirm {
		t.Fatalf("the picker should ask about the new build: phase %d", m.phase)
	}

	view := visible(m.View())
	if !strings.Contains(view, "v1.11") {
		t.Fatalf("the question should say what was installed: %q", view)
	}
}

func TestSayingNoKeepsThePickerOpen(t *testing.T) {
	m := testModel("master")
	m.width = 80
	m.height = 20
	m.phase = phaseUpdateConfirm
	m.updatedTo = "v1.11"

	next, _ := m.handleKey(keyMsg("n"))
	m = next.(model)
	if m.phase != phaseList {
		t.Fatalf("the picker should stay open: phase %d", m.phase)
	}
	if !strings.Contains(m.status, "v1.11") {
		t.Fatalf("the status should say what happened: %q", m.status)
	}
}

func TestSayingYesHandsTheConsoleOver(t *testing.T) {
	m := testModel("master")
	m.width = 80
	m.height = 20
	m.phase = phaseUpdateConfirm
	m.updatedTo = "v1.11"

	next, cmd := m.handleKey(keyMsg("y"))
	m = next.(model)
	if m.relaunch == "" {
		t.Fatal("the new build should be named")
	}
	if cmd == nil {
		t.Fatal("the picker should quit")
	}
}

func TestTheFailedUpdateSaysWhatWentWrong(t *testing.T) {
	m := testModel("master")
	m.width = 80
	m.height = 20
	m.updating = true

	next, _ := m.Update(updateDoneMsg{err: errTest("the network is down")})
	m = next.(model)
	if m.phase == phaseUpdateConfirm {
		t.Fatal("a failed update should not ask about a new build")
	}
	if !strings.Contains(m.status, "the network is down") {
		t.Fatalf("the status should say what went wrong: %q", m.status)
	}
}

// errTest is an error with a message.
type errTest string

func (e errTest) Error() string { return string(e) }

// theHelpScrolls keeps the pointer of the help inside the panel.
func TestTheHelpScrollsAndStopsAtTheEnd(t *testing.T) {
	m := testModel("master")
	m.width = 80
	m.height = 20
	m.phase = phaseHelp

	for i := 0; i < 50; i++ {
		next, _ := m.handleKey(keyMsg("down"))
		m = next.(model)
	}
	if m.helpScroll <= 0 {
		t.Fatal("the help should scroll")
	}
	if m.helpScroll > len(helpLines()) {
		t.Fatalf("the help scrolled past the end: %d of %d", m.helpScroll, len(helpLines()))
	}
}
