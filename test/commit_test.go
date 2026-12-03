package gitpicker_test

// Tests for the commit flow: the file selection, the commit message with
// its history, and the git work behind them.

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"

	"github.com/ScottYates/GitPicker/gitpicker"
)

// runGitIn runs a git command in a directory and returns its output.
func runGitIn(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(),
		"GIT_AUTHOR_NAME=test", "GIT_AUTHOR_EMAIL=test@test",
		"GIT_COMMITTER_NAME=test", "GIT_COMMITTER_EMAIL=test@test",
	)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
	return string(out)
}

// withHome points the history file at a temporary folder for the duration
// of a test.
func withHome(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	old := gitpicker.HomeDir
	gitpicker.HomeDir = func() (string, error) { return dir, nil }
	t.Cleanup(func() { gitpicker.HomeDir = old })
	return dir
}

func TestHistoryRoundTrip(t *testing.T) {
	dir := withHome(t)

	if got := gitpicker.LoadHistory(); len(got) != 0 {
		t.Fatalf("expected no history, got %v", got)
	}

	messages := gitpicker.RememberMessage(nil, "first message")
	messages = gitpicker.RememberMessage(messages, "second message")
	if err := gitpicker.SaveHistory(messages); err != nil {
		t.Fatal(err)
	}

	loaded := gitpicker.LoadHistory()
	if len(loaded) != 2 {
		t.Fatalf("expected 2 messages, got %v", loaded)
	}
	if loaded[0] != "second message" || loaded[1] != "first message" {
		t.Fatalf("the newest message should be first, got %v", loaded)
	}

	// The file is a dot file in the home folder.
	if _, err := os.Stat(filepath.Join(dir, gitpicker.HistoryFileName)); err != nil {
		t.Fatalf("the history file was not written: %v", err)
	}
}

func TestHistoryKeepsTheLastTen(t *testing.T) {
	withHome(t)

	messages := []string{}
	for i := 0; i < 15; i++ {
		messages = gitpicker.RememberMessage(messages, "message "+string(rune('a'+i)))
	}
	if len(messages) != gitpicker.HistoryLimit {
		t.Fatalf("expected %d messages, got %d", gitpicker.HistoryLimit, len(messages))
	}
	if messages[0] != "message o" {
		t.Fatalf("the newest message should be first, got %q", messages[0])
	}
}

func TestHistoryDoesNotRepeatAMessage(t *testing.T) {
	withHome(t)

	messages := gitpicker.RememberMessage(nil, "same message")
	messages = gitpicker.RememberMessage(messages, "another")
	messages = gitpicker.RememberMessage(messages, "same message")

	if len(messages) != 2 {
		t.Fatalf("expected 2 messages, got %v", messages)
	}
	if messages[0] != "same message" {
		t.Fatalf("the repeated message should be at the front, got %q", messages[0])
	}
}

func TestHistorySurvivesARubbishFile(t *testing.T) {
	dir := withHome(t)

	if err := os.WriteFile(filepath.Join(dir, gitpicker.HistoryFileName), []byte("not json"), 0o600); err != nil {
		t.Fatal(err)
	}
	if got := gitpicker.LoadHistory(); len(got) != 0 {
		t.Fatalf("a rubbish file should give no history, got %v", got)
	}
}

func TestSpaceTogglesAFile(t *testing.T) {
	m := testModel("master")
	m.Phase = gitpicker.PhaseFiles
	m.Files = []gitpicker.FileStatus{{Code: " M", Path: "a.go"}, {Code: "??", Path: "b.go"}}
	m.FileSelected = map[string]bool{}

	space := tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{' '}}
	next, _ := m.HandleKey(space)
	m = next.(gitpicker.Model)
	if !m.FileSelected["a.go"] {
		t.Fatal("space should have selected the file")
	}

	// Space again takes the selection back off.
	next, _ = m.HandleKey(space)
	m = next.(gitpicker.Model)
	if m.FileSelected["a.go"] {
		t.Fatal("space should have taken the selection off")
	}

	// Moving down and selecting picks the other file.
	next, _ = m.HandleKey(keyMsg("down"))
	m = next.(gitpicker.Model)
	next, _ = m.HandleKey(space)
	m = next.(gitpicker.Model)
	if !m.FileSelected["b.go"] {
		t.Fatalf("the second file should be selected, got %v", m.FileSelected)
	}
}

func TestSelectedPaths(t *testing.T) {
	m := testModel("master")
	m.Phase = gitpicker.PhaseFiles
	m.Files = []gitpicker.FileStatus{{Path: "a.go"}, {Path: "b.go"}, {Path: "c.go"}}
	m.FileSelected = map[string]bool{"a.go": true, "c.go": true}

	paths := m.SelectedPaths()
	if len(paths) != 2 || paths[0] != "a.go" || paths[1] != "c.go" {
		t.Fatalf("selected paths: got %v", paths)
	}
}

// TestCtrlEExcludesTheFile checks that ctrl+e puts the file the pointer is
// on into the .gitignore and takes it out of the commit, and that the file
// stays on the list.
func TestCtrlEExcludesTheFile(t *testing.T) {
	dir := t.TempDir()
	m := testModel("master")
	m.Root = dir
	m.Phase = gitpicker.PhaseFiles
	m.Files = []gitpicker.FileStatus{
		{Code: "??", Path: "src/brand_new.go"},
		{Code: " M", Path: "src/ui.go"},
	}
	m.FileSelected = map[string]bool{"src/brand_new.go": true}

	next, _ := m.HandleKey(keyMsg("ctrl+e"))
	m = next.(gitpicker.Model)

	data, err := os.ReadFile(filepath.Join(dir, ".gitignore"))
	if err != nil {
		t.Fatalf("the .gitignore should have been written: %v", err)
	}
	if strings.TrimSpace(string(data)) != "src/brand_new.go" {
		t.Fatalf("the .gitignore holds %q", string(data))
	}

	// It is not going in the commit, so it is not ticked.
	if m.FileSelected["src/brand_new.go"] {
		t.Fatal("the excluded file should not be ticked")
	}

	// It stays on the list, so that it can be seen and brought back.
	if len(m.Files) != 2 {
		t.Fatalf("both files should still be on the list, got %v", m.Files)
	}
	if len(m.FileExcluded) != 1 || m.FileExcluded[0].Path != "src/brand_new.go" {
		t.Fatalf("the file should be excluded, got %v", m.FileExcluded)
	}
	if !strings.Contains(m.Status, "excluded") {
		t.Fatalf("the status should say what happened: %q", m.Status)
	}
}

// TestCtrlEBringsTheFileBack checks that ctrl+e on a file that is already
// excluded takes it out of the .gitignore again, so that it can go in the
// commit.
func TestCtrlEBringsTheFileBack(t *testing.T) {
	dir := t.TempDir()
	m := testModel("master")
	m.Root = dir
	m.Phase = gitpicker.PhaseFiles
	m.Files = []gitpicker.FileStatus{{Code: "??", Path: "src/brand_new.go"}}

	next, _ := m.HandleKey(keyMsg("ctrl+e"))
	m = next.(gitpicker.Model)

	next, _ = m.HandleKey(keyMsg("ctrl+e"))
	m = next.(gitpicker.Model)

	if _, err := os.Stat(filepath.Join(dir, ".gitignore")); !os.IsNotExist(err) {
		t.Fatal("the .gitignore should have gone, as it has nothing left in it")
	}
	if len(m.FileExcluded) != 0 {
		t.Fatalf("the file should not be excluded any more, got %v", m.FileExcluded)
	}
	if !strings.Contains(m.Status, "back") {
		t.Fatalf("the status should say what happened: %q", m.Status)
	}
}

// TestCtrlALeavesTheExcludedFilesAlone checks that ctrl+a does not tick a
// file that is excluded, because a file git is ignoring cannot be put in a
// commit.
func TestCtrlALeavesTheExcludedFilesAlone(t *testing.T) {
	m := testModel("master")
	m.Phase = gitpicker.PhaseFiles
	m.Files = []gitpicker.FileStatus{{Path: "a.go"}, {Path: "b.go"}}
	m.FileSelected = map[string]bool{}
	m.FileExcluded = []gitpicker.FileStatus{{Path: "a.go"}}

	next, _ := m.HandleKey(keyMsg("ctrl+a"))
	m = next.(gitpicker.Model)

	if m.FileSelected["a.go"] {
		t.Fatal("the excluded file should not be ticked")
	}
	if !m.FileSelected["b.go"] {
		t.Fatalf("the other file should be ticked, got %v", m.FileSelected)
	}
	paths := m.SelectedPaths()
	if len(paths) != 1 || paths[0] != "b.go" {
		t.Fatalf("only the other file should go in the commit, got %v", paths)
	}
}

// TestSpaceDoesNotTickAnExcludedFile checks that a file that is excluded
// cannot be ticked, and that the picker says why.
func TestSpaceDoesNotTickAnExcludedFile(t *testing.T) {
	m := testModel("master")
	m.Phase = gitpicker.PhaseFiles
	m.Files = []gitpicker.FileStatus{{Path: "a.go"}}
	m.FileExcluded = []gitpicker.FileStatus{{Path: "a.go"}}

	next, _ := m.HandleKey(keyMsg(" "))
	m = next.(gitpicker.Model)

	if m.FileSelected["a.go"] {
		t.Fatal("the excluded file should not be ticked")
	}
	if !strings.Contains(m.Status, "excluded") {
		t.Fatalf("the status should say why: %q", m.Status)
	}
}

// TestTheExcludedRowIsInRed checks that a file that is excluded is drawn in
// red, so that it is clear at a glance that it is not going in the commit.
//
// The colour is turned on for the test, because a terminal that has no
// colour cannot show it, and the test would pass either way.
func TestTheExcludedRowIsInRed(t *testing.T) {
	old := lipgloss.ColorProfile()
	lipgloss.SetColorProfile(termenv.TrueColor)
	defer lipgloss.SetColorProfile(old)

	m := testModel("master")
	m.Phase = gitpicker.PhaseFiles
	m.Files = []gitpicker.FileStatus{{Code: "??", Path: "a.go"}}
	m.FileExcluded = []gitpicker.FileStatus{{Code: "??", Path: "a.go"}}
	m.FileWidth = m.FileColumnWidth()

	view := m.View()

	red := lipgloss.NewStyle().Foreground(lipgloss.Color(gitpicker.ExcludedColor))
	if !strings.Contains(view, red.Render("[-] ?? a.go")) {
		t.Fatalf("the excluded file should be drawn in red:\n%q", view)
	}
	if !strings.Contains(visible(view), "[-] ?? a.go") {
		t.Fatalf("the excluded file should be marked:\n%s", visible(view))
	}
}

// TestAnExcludedFileComesBackWithTheList checks that a file that was
// excluded is still on the list when it is loaded again, because git does
// not report a file it is ignoring.
func TestAnExcludedFileComesBackWithTheList(t *testing.T) {
	files := []gitpicker.FileStatus{{Code: "??", Path: "b.go"}}
	excluded := []gitpicker.FileStatus{{Code: "??", Path: "a.go"}}

	got := gitpicker.WithExcluded(files, excluded)

	if len(got) != 2 {
		t.Fatalf("both files should be on the list, got %v", got)
	}
	if got[1].Path != "a.go" {
		t.Fatalf("the excluded file should be on the list, got %v", got)
	}
}

// TestWithExcludedDoesNotRepeatAFile checks that a file git still reports
// is not put on the list twice.
func TestWithExcludedDoesNotRepeatAFile(t *testing.T) {
	files := []gitpicker.FileStatus{{Code: " M", Path: "a.go"}}
	excluded := []gitpicker.FileStatus{{Code: " M", Path: "a.go"}}

	got := gitpicker.WithExcluded(files, excluded)

	if len(got) != 1 {
		t.Fatalf("the file should be on the list once, got %v", got)
	}
}

// TestCtrlEOnATrackedFileSaysSo checks that a file git is tracking is not
// described as ignored, because .gitignore does not apply to it.
func TestCtrlEOnATrackedFileSaysSo(t *testing.T) {
	dir := t.TempDir()
	m := testModel("master")
	m.Root = dir
	m.Phase = gitpicker.PhaseFiles
	m.Files = []gitpicker.FileStatus{{Code: " M", Path: "src/ui.go"}}
	m.FileSelected = map[string]bool{"src/ui.go": true}

	next, _ := m.HandleKey(keyMsg("ctrl+e"))
	m = next.(gitpicker.Model)

	if !strings.Contains(m.Status, "tracked") {
		t.Fatalf("the status should say it is tracked: %q", m.Status)
	}
	if m.FileSelected["src/ui.go"] {
		t.Fatal("the file should not be ticked")
	}
}

// TestCtrlEWithNothingThereIsSafe checks that the key does nothing when
// there are no files to ignore.
func TestCtrlEWithNothingThereIsSafe(t *testing.T) {
	m := testModel("master")
	m.Phase = gitpicker.PhaseFiles

	next, _ := m.HandleKey(keyMsg("ctrl+e"))
	m = next.(gitpicker.Model)

	if len(m.Files) != 0 {
		t.Fatalf("there should be no files, got %v", m.Files)
	}
}

// TestCtrlELeavesTheOtherTicksAlone checks that ignoring one file does not
// take the ticks off the others.
func TestCtrlELeavesTheOtherTicksAlone(t *testing.T) {
	dir := t.TempDir()
	m := testModel("master")
	m.Root = dir
	m.Phase = gitpicker.PhaseFiles
	m.Files = []gitpicker.FileStatus{
		{Code: "??", Path: "a.go"},
		{Code: "??", Path: "b.go"},
	}
	m.FileSelected = map[string]bool{"a.go": true, "b.go": true}

	next, _ := m.HandleKey(keyMsg("ctrl+e"))
	m = next.(gitpicker.Model)

	if !m.FileSelected["b.go"] {
		t.Fatalf("the other file should still be ticked, got %v", m.FileSelected)
	}
}

// TestCtrlASelectsEveryFile checks that ctrl+a ticks every file there is.
func TestCtrlASelectsEveryFile(t *testing.T) {
	m := testModel("master")
	m.Phase = gitpicker.PhaseFiles
	m.Files = []gitpicker.FileStatus{{Path: "a.go"}, {Path: "b.go"}, {Path: "c.go"}}
	m.FileSelected = map[string]bool{}

	next, _ := m.HandleKey(keyMsg("ctrl+a"))
	m = next.(gitpicker.Model)

	paths := m.SelectedPaths()
	if len(paths) != 3 {
		t.Fatalf("every file should be selected, got %v", paths)
	}
	for _, path := range []string{"a.go", "b.go", "c.go"} {
		if !m.FileSelected[path] {
			t.Fatalf("%s should be selected, got %v", path, m.FileSelected)
		}
	}
}

// TestCtrlATicksTheFilesThatAreAlreadyTicked checks that ctrl+a does not
// turn a tick off.
func TestCtrlATicksTheFilesThatAreAlreadyTicked(t *testing.T) {
	m := testModel("master")
	m.Phase = gitpicker.PhaseFiles
	m.Files = []gitpicker.FileStatus{{Path: "a.go"}, {Path: "b.go"}}
	m.FileSelected = map[string]bool{"a.go": true}

	next, _ := m.HandleKey(keyMsg("ctrl+a"))
	m = next.(gitpicker.Model)

	if !m.FileSelected["a.go"] || !m.FileSelected["b.go"] {
		t.Fatalf("both files should be selected, got %v", m.FileSelected)
	}
}

// TestCtrlTTakesTheSelectionOffAgain checks that ctrl+t turns the ticks
// off and the unticks on.
func TestCtrlTTakesTheSelectionOffAgain(t *testing.T) {
	m := testModel("master")
	m.Phase = gitpicker.PhaseFiles
	m.Files = []gitpicker.FileStatus{{Path: "a.go"}, {Path: "b.go"}, {Path: "c.go"}}
	m.FileSelected = map[string]bool{"a.go": true, "c.go": true}

	next, _ := m.HandleKey(keyMsg("ctrl+t"))
	m = next.(gitpicker.Model)

	if m.FileSelected["a.go"] || m.FileSelected["c.go"] {
		t.Fatalf("the ticked files should be unticked, got %v", m.FileSelected)
	}
	if !m.FileSelected["b.go"] {
		t.Fatalf("the unticked file should be ticked, got %v", m.FileSelected)
	}
}

// TestCtrlTTwiceLeavesTheSelectionAsItWas checks that inverting twice gives
// back what was there before.
func TestCtrlTTwiceLeavesTheSelectionAsItWas(t *testing.T) {
	m := testModel("master")
	m.Phase = gitpicker.PhaseFiles
	m.Files = []gitpicker.FileStatus{{Path: "a.go"}, {Path: "b.go"}}
	m.FileSelected = map[string]bool{"a.go": true}

	next, _ := m.HandleKey(keyMsg("ctrl+t"))
	m = next.(gitpicker.Model)
	next, _ = m.HandleKey(keyMsg("ctrl+t"))
	m = next.(gitpicker.Model)

	if !m.FileSelected["a.go"] || m.FileSelected["b.go"] {
		t.Fatalf("the selection should be as it was, got %v", m.FileSelected)
	}
}

// TestTheFileListHintSaysAboutTheNewKeys checks that the hint under the
// file list tells the reader about ctrl+a and ctrl+t.
func TestTheFileListHintSaysAboutTheNewKeys(t *testing.T) {
	joined := strings.Join(gitpicker.FilesInstructionLines(200), " ")
	for _, entry := range gitpicker.FilesHotkeys {
		if !strings.Contains(joined, entry.Key) {
			t.Fatalf("the hint is missing the key %q: %q", entry.Key, joined)
		}
		if !strings.Contains(joined, entry.What) {
			t.Fatalf("the hint is missing what %q does: %q", entry.Key, joined)
		}
	}
}

// TestTheFileListHintGetsShorterInANarrowWindow checks that the hint is cut
// short rather than run past the edge of a narrow window.
func TestTheFileListHintGetsShorterInANarrowWindow(t *testing.T) {
	for _, width := range []int{20, 30, 40, 55, 60, 80, 120} {
		for _, line := range gitpicker.FilesInstructionLines(width) {
			if len(line) > width && width >= 20 {
				t.Fatalf("the hint is wider than the window at %d: %q", width, line)
			}
		}
	}
}

func TestEnterWithNothingSelectedIsRefused(t *testing.T) {
	m := testModel("master")
	m.Phase = gitpicker.PhaseFiles
	m.Files = []gitpicker.FileStatus{{Path: "a.go"}}
	m.FileSelected = map[string]bool{}

	next, _ := m.HandleKey(keyMsg("enter"))
	m = next.(gitpicker.Model)
	if m.Phase != gitpicker.PhaseFiles {
		t.Fatalf("the message box should not open, got phase %d", m.Phase)
	}
	if m.Status == "" {
		t.Fatal("there should be a message about selecting a file")
	}
}

func TestEnterWithASelectionOpensTheMessageBox(t *testing.T) {
	m := testModel("master")
	m.Phase = gitpicker.PhaseFiles
	m.Files = []gitpicker.FileStatus{{Path: "a.go"}}
	m.FileSelected = map[string]bool{"a.go": true}

	next, _ := m.HandleKey(keyMsg("enter"))
	m = next.(gitpicker.Model)
	if m.Phase != gitpicker.PhaseMessage {
		t.Fatalf("the message box should open, got phase %d", m.Phase)
	}
}

func TestHistoryRecallWalksBackAndForth(t *testing.T) {
	m := testModel("master")
	m.Phase = gitpicker.PhaseMessage
	m.History = []string{"newest", "older", "oldest"}
	m.HistoryIndex = -1

	next, _ := m.HandleKey(keyMsg("ctrl+p"))
	m = next.(gitpicker.Model)
	if m.MessageBuf != "newest" {
		t.Fatalf("ctrl+p should recall the newest message, got %q", m.MessageBuf)
	}

	next, _ = m.HandleKey(keyMsg("ctrl+p"))
	m = next.(gitpicker.Model)
	if m.MessageBuf != "older" {
		t.Fatalf("ctrl+p should move to the older message, got %q", m.MessageBuf)
	}

	next, _ = m.HandleKey(keyMsg("ctrl+p"))
	m = next.(gitpicker.Model)
	if m.MessageBuf != "oldest" {
		t.Fatalf("ctrl+p should reach the oldest message, got %q", m.MessageBuf)
	}

	next, _ = m.HandleKey(keyMsg("ctrl+n"))
	m = next.(gitpicker.Model)
	if m.MessageBuf != "older" {
		t.Fatalf("ctrl+n should move back, got %q", m.MessageBuf)
	}

	next, _ = m.HandleKey(keyMsg("ctrl+n"))
	m = next.(gitpicker.Model)
	if m.MessageBuf != "newest" {
		t.Fatalf("ctrl+n should reach the newest message, got %q", m.MessageBuf)
	}

	// And all the way down to an empty message.
	next, _ = m.HandleKey(keyMsg("ctrl+n"))
	m = next.(gitpicker.Model)
	if m.MessageBuf != "" {
		t.Fatalf("ctrl+n should clear the message, got %q", m.MessageBuf)
	}
}

func TestTypingLeavesTheHistory(t *testing.T) {
	m := testModel("master")
	m.Phase = gitpicker.PhaseMessage
	m.History = []string{"newest"}
	m.HistoryIndex = -1

	next, _ := m.HandleKey(keyMsg("ctrl+p"))
	m = next.(gitpicker.Model)
	next, _ = m.HandleKey(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'x'}})
	m = next.(gitpicker.Model)

	if m.HistoryIndex != -1 {
		t.Fatalf("typing should leave the history, got index %d", m.HistoryIndex)
	}
	if m.MessageBuf != "newestx" {
		t.Fatalf("the typed text should follow the recalled message, got %q", m.MessageBuf)
	}
}

func TestTheMessageBoxRemembersWhatWasTyped(t *testing.T) {
	withHome(t)

	m := testModel("master")
	m.Phase = gitpicker.PhaseMessage
	m.History = []string{}
	m.HistoryIndex = -1
	m.Files = []gitpicker.FileStatus{{Path: "a.go"}}
	m.FileSelected = map[string]bool{"a.go": true}

	next, _ := m.HandleKey(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("a message")})
	m = next.(gitpicker.Model)
	next, _ = m.HandleKey(keyMsg("ctrl+enter"))
	m = next.(gitpicker.Model)

	if m.Phase != gitpicker.PhaseList {
		t.Fatalf("the commit should leave the message box, got phase %d", m.Phase)
	}
	if len(m.History) != 1 || m.History[0] != "a message" {
		t.Fatalf("the message should have been remembered, got %v", m.History)
	}
	loaded := gitpicker.LoadHistory()
	if len(loaded) != 1 || loaded[0] != "a message" {
		t.Fatalf("the message should have been saved, got %v", loaded)
	}
}

func TestSpaceIsTypedIntoTheMessage(t *testing.T) {
	// Bubbletea turns a single space into its own key type rather than a
	// rune, so it has to be picked out separately or every space in a
	// commit message would be dropped.
	m := testModel("master")
	m.Phase = gitpicker.PhaseMessage

	next, _ := m.HandleKey(tea.KeyMsg{Type: tea.KeySpace})
	m = next.(gitpicker.Model)
	if m.MessageBuf != " " {
		t.Fatalf("the space should have been typed, got %q", m.MessageBuf)
	}

	next, _ = m.HandleKey(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("a message")})
	m = next.(gitpicker.Model)
	if m.MessageBuf != " a message" {
		t.Fatalf("the message should have kept its space, got %q", m.MessageBuf)
	}
}

func TestEnterAddsALineToTheMessage(t *testing.T) {
	m := testModel("master")
	m.Phase = gitpicker.PhaseMessage

	next, _ := m.HandleKey(keyMsg("enter"))
	m = next.(gitpicker.Model)

	if m.Phase != gitpicker.PhaseMessage {
		t.Fatalf("enter should not leave the message box, got phase %d", m.Phase)
	}
	if m.MessageBuf != "\n" {
		t.Fatalf("enter should have added a line, got %q", m.MessageBuf)
	}
}

func TestCtrlEnterCommitsAMessageOfMoreThanOneLine(t *testing.T) {
	withHome(t)

	m := testModel("master")
	m.Phase = gitpicker.PhaseMessage
	m.History = []string{}
	m.HistoryIndex = -1
	m.Files = []gitpicker.FileStatus{{Path: "a.go"}}
	m.FileSelected = map[string]bool{"a.go": true}

	next, _ := m.HandleKey(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("first")})
	m = next.(gitpicker.Model)
	next, _ = m.HandleKey(keyMsg("enter"))
	m = next.(gitpicker.Model)
	next, _ = m.HandleKey(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("second")})
	m = next.(gitpicker.Model)

	if m.MessageBuf != "first\nsecond" {
		t.Fatalf("the message: got %q", m.MessageBuf)
	}

	next, cmd := m.HandleKey(keyMsg("ctrl+enter"))
	m = next.(gitpicker.Model)
	if m.Phase != gitpicker.PhaseList {
		t.Fatalf("ctrl+enter should leave the message box, got phase %d", m.Phase)
	}
	if cmd == nil {
		t.Fatal("ctrl+enter should have started the commit")
	}

	// The message that is committed is the whole thing, lines and all.
	if len(m.History) != 1 || m.History[0] != "first\nsecond" {
		t.Fatalf("the message should have been remembered whole, got %v", m.History)
	}
}

func TestUpAndDownMoveTheCaretBetweenTheLines(t *testing.T) {
	m := testModel("master")
	m.Phase = gitpicker.PhaseMessage
	m.MessageBuf = "first\nsecond"
	m.MessagePos = len(m.MessageBuf)

	next, _ := m.HandleKey(keyMsg("up"))
	m = next.(gitpicker.Model)
	if m.MessagePos != 5 {
		t.Fatalf("up should move the caret to the end of the first line, got %d", m.MessagePos)
	}

	next, _ = m.HandleKey(keyMsg("down"))
	m = next.(gitpicker.Model)
	if m.MessagePos != 11 {
		t.Fatalf("down should move the caret back, got %d", m.MessagePos)
	}
}

func TestTheMessageBoxShowsEveryLine(t *testing.T) {
	m := testModel("master")
	m.Phase = gitpicker.PhaseMessage
	m.MessageBuf = "first\nsecond"
	m.MessagePos = len(m.MessageBuf)
	m.Height = 24

	view := visible(m.View())
	if !strings.Contains(view, "first") || !strings.Contains(view, "second") {
		t.Fatalf("the box should show both lines:\n%s", view)
	}
}

func TestASuccessfulCommitAsksAboutThePush(t *testing.T) {
	m := testModel("master")
	m.Phase = gitpicker.PhaseList

	next, _ := m.Update(gitpicker.CommitDoneMsg{Message: "a message", Files: 1})
	m = next.(gitpicker.Model)

	// What git said about the commit comes first.
	if m.Phase != gitpicker.PhaseOutput {
		t.Fatalf("the output should be on screen, got phase %d", m.Phase)
	}
	if m.AfterOutput != gitpicker.AfterPushConfirm {
		t.Fatalf("the push should be offered after the output, got %q", m.AfterOutput)
	}

	// Closing the output leads to the question.
	next, _ = m.HandleKey(keyMsg("esc"))
	m = next.(gitpicker.Model)

	if m.Phase != gitpicker.PhasePushConfirm {
		t.Fatalf("the push should be offered, got phase %d", m.Phase)
	}
	if m.PushChoice != 0 {
		t.Fatal("yes should be the starting answer")
	}
}

func TestAFailedCommitDoesNotAskAboutThePush(t *testing.T) {
	m := testModel("master")
	m.Phase = gitpicker.PhaseList

	next, _ := m.Update(gitpicker.CommitDoneMsg{Message: "a message", Err: os.ErrInvalid})
	m = next.(gitpicker.Model)

	if m.Phase == gitpicker.PhasePushConfirm {
		t.Fatal("a failed commit should not offer a push")
	}
	// A failed commit is one of the failures that ends the picker.
	if m.Phase != gitpicker.PhaseError {
		t.Fatalf("a failed commit should end the picker, got phase %d", m.Phase)
	}
}

func TestAnsweringYesPushes(t *testing.T) {
	m := testModel("master")
	m.Phase = gitpicker.PhasePushConfirm

	next, cmd := m.HandleKey(keyMsg("y"))
	m = next.(gitpicker.Model)

	if cmd == nil {
		t.Fatal("yes should have started the push")
	}
	if m.Phase != gitpicker.PhaseList {
		t.Fatalf("the picker should be back on the list, got phase %d", m.Phase)
	}
}

func TestAnsweringNoDoesNotPush(t *testing.T) {
	m := testModel("master")
	m.Phase = gitpicker.PhasePushConfirm

	next, cmd := m.HandleKey(keyMsg("n"))
	m = next.(gitpicker.Model)

	if cmd != nil {
		t.Fatal("no should not have started anything")
	}
	if m.Phase != gitpicker.PhaseList {
		t.Fatalf("the picker should be back on the list, got phase %d", m.Phase)
	}
}

func TestThePushQuestionCanBeAnsweredWithTheArrowKeys(t *testing.T) {
	m := testModel("master")
	m.Phase = gitpicker.PhasePushConfirm

	// Down moves to no, and enter takes it.
	next, _ := m.HandleKey(keyMsg("down"))
	m = next.(gitpicker.Model)
	if m.PushChoice != 1 {
		t.Fatalf("down should have moved to no, got %d", m.PushChoice)
	}
	next, cmd := m.HandleKey(keyMsg("enter"))
	m = next.(gitpicker.Model)
	if cmd != nil {
		t.Fatal("no should not have started anything")
	}
	if m.Phase != gitpicker.PhaseList {
		t.Fatalf("the picker should be back on the list, got phase %d", m.Phase)
	}
}

func TestStatusFiles(t *testing.T) {
	repo := makeTestRepo(t)

	if err := os.WriteFile(filepath.Join(repo, "new.txt"), []byte("hello"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(repo, "tracked.txt"), []byte("one"), 0o644); err != nil {
		t.Fatal(err)
	}
	runGitIn(t, repo, "add", "tracked.txt")
	runGitIn(t, repo, "commit", "-q", "-m", "add tracked")
	if err := os.WriteFile(filepath.Join(repo, "tracked.txt"), []byte("two"), 0o644); err != nil {
		t.Fatal(err)
	}

	files, _, err := gitpicker.StatusFiles(repo)
	if err != nil {
		t.Fatal(err)
	}
	if len(files) != 2 {
		t.Fatalf("expected 2 files, got %v", files)
	}

	codes := map[string]string{}
	for _, file := range files {
		codes[file.Path] = file.Code
	}
	if codes["new.txt"] != "??" {
		t.Errorf("an untracked file should be ??, got %q", codes["new.txt"])
	}
	if !strings.Contains(codes["tracked.txt"], "M") {
		t.Errorf("a modified file should be marked M, got %q", codes["tracked.txt"])
	}
}

func TestCommitFilesCommitsOnlyWhatWasChosen(t *testing.T) {
	repo := makeTestRepo(t)

	chosen := filepath.Join(repo, "chosen.txt")
	other := filepath.Join(repo, "other.txt")
	if err := os.WriteFile(chosen, []byte("one"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(other, []byte("two"), 0o644); err != nil {
		t.Fatal(err)
	}

	if _, err := gitpicker.CommitFiles(repo, "a commit message", []string{"chosen.txt"}); err != nil {
		t.Fatal(err)
	}

	subject := runGitIn(t, repo, "log", "-1", "--format=%s")
	if strings.TrimSpace(subject) != "a commit message" {
		t.Fatalf("commit message: got %q", strings.TrimSpace(subject))
	}

	// The chosen file is in the commit and the other one is not.
	files := runGitIn(t, repo, "show", "--name-only", "--format=", "HEAD")
	if !strings.Contains(files, "chosen.txt") {
		t.Fatalf("the chosen file should be in the commit, got %q", files)
	}
	if strings.Contains(files, "other.txt") {
		t.Fatalf("the other file should not be in the commit, got %q", files)
	}

	// And the other file is still waiting to be committed.
	remaining, _, err := gitpicker.StatusFiles(repo)
	if err != nil {
		t.Fatal(err)
	}
	if len(remaining) != 1 || remaining[0].Path != "other.txt" {
		t.Fatalf("the other file should still be there, got %v", remaining)
	}
}

func TestCommitFilesCommitsAMessageOfMoreThanOneLine(t *testing.T) {
	repo := makeTestRepo(t)

	chosen := filepath.Join(repo, "chosen.txt")
	if err := os.WriteFile(chosen, []byte("one"), 0o644); err != nil {
		t.Fatal(err)
	}

	if _, err := gitpicker.CommitFiles(repo, "first line\nsecond line", []string{"chosen.txt"}); err != nil {
		t.Fatal(err)
	}

	// Git takes the message as it is, so both lines are in the commit.
	body := runGitIn(t, repo, "log", "-1", "--format=%B")
	if !strings.Contains(body, "first line") {
		t.Fatalf("the first line should be in the commit, got %q", body)
	}
	if !strings.Contains(body, "second line") {
		t.Fatalf("the second line should be in the commit, got %q", body)
	}
}

func TestCommitFilesRefusesAnEmptyMessage(t *testing.T) {
	repo := makeTestRepo(t)
	if _, err := gitpicker.CommitFiles(repo, "  ", []string{"a.txt"}); err == nil {
		t.Fatal("an empty message should be refused")
	}
	if _, err := gitpicker.CommitFiles(repo, "a message", nil); err == nil {
		t.Fatal("no files should be refused")
	}
}

func TestPush(t *testing.T) {
	dir := t.TempDir()
	bare := filepath.Join(dir, "remote.git")
	repo := filepath.Join(dir, "work")

	runGitIn(t, dir, "init", "-q", "--bare", bare)
	runGitIn(t, dir, "init", "-q", "-b", "main", repo)
	runGitIn(t, repo, "config", "user.email", "t@t.t")
	runGitIn(t, repo, "config", "user.name", "t")
	runGitIn(t, repo, "commit", "-q", "--allow-empty", "-m", "first")
	runGitIn(t, repo, "remote", "add", "origin", bare)
	runGitIn(t, repo, "push", "-q", "-u", "origin", "main")

	// A second commit to push.
	runGitIn(t, repo, "commit", "-q", "--allow-empty", "-m", "second")
	if _, err := gitpicker.Push(repo); err != nil {
		t.Fatalf("the push failed: %v", err)
	}

	// The remote has the commit.
	remote := runGitIn(t, bare, "log", "-1", "--format=%s", "main")
	if strings.TrimSpace(remote) != "second" {
		t.Fatalf("the remote should have the commit, got %q", strings.TrimSpace(remote))
	}
}
