package gitpicker_test

// Tests for the picker itself: paging, the sort toggle, the command panel
// and the row rendering.

import (
	"regexp"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/ScottYates/GitPicker/gitpicker"
)

// keyMsg builds the key press a test wants to send.
//
// The page keys are sent as the key type bubbletea gives them, because a
// test that sends the text "pgdown" would not be testing the key the
// console sends.
func keyMsg(name string) tea.KeyMsg {
	switch name {
	case "enter":
		return tea.KeyMsg{Type: tea.KeyEnter}
	case "esc":
		return tea.KeyMsg{Type: tea.KeyEsc}
	case "backspace":
		return tea.KeyMsg{Type: tea.KeyBackspace}
	case "up":
		return tea.KeyMsg{Type: tea.KeyUp}
	case "down":
		return tea.KeyMsg{Type: tea.KeyDown}
	case "pgup":
		return tea.KeyMsg{Type: tea.KeyPgUp}
	case "pgdown", "pgdn":
		return tea.KeyMsg{Type: tea.KeyPgDown}
	case "delete":
		return tea.KeyMsg{Type: tea.KeyDelete}
	case "home":
		return tea.KeyMsg{Type: tea.KeyHome}
	case "end":
		return tea.KeyMsg{Type: tea.KeyEnd}
	case "ctrl+p":
		return tea.KeyMsg{Type: tea.KeyCtrlP}
	case "ctrl+n":
		return tea.KeyMsg{Type: tea.KeyCtrlN}
	case "ctrl+o":
		return tea.KeyMsg{Type: tea.KeyCtrlO}
	case "ctrl+u":
		return tea.KeyMsg{Type: tea.KeyCtrlU}
	case "ctrl+a":
		return tea.KeyMsg{Type: tea.KeyCtrlA}
	case "ctrl+t":
		return tea.KeyMsg{Type: tea.KeyCtrlT}
	case "ctrl+e":
		return tea.KeyMsg{Type: tea.KeyCtrlE}
	case "ctrl+i":
		return tea.KeyMsg{Type: tea.KeyCtrlI}
	case "ctrl+l":
		return tea.KeyMsg{Type: tea.KeyCtrlL}
	case "ctrl+s":
		return tea.KeyMsg{Type: tea.KeyCtrlS}
	case "ctrl+r":
		return tea.KeyMsg{Type: tea.KeyCtrlR}
	case "ctrl+enter":
		// Ctrl+Enter is the same byte as ctrl+j, which is the name
		// bubbletea gives it.
		return tea.KeyMsg{Type: tea.KeyCtrlJ}
	}
	return tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(name)}
}

// runCmd runs a command and returns the message it produced.
//
// The picker runs the git command and the spinner together, so the command
// is a batch and the message has to be looked for inside it.
func runCmd(t *testing.T, cmd tea.Cmd) tea.Msg {
	t.Helper()
	if cmd == nil {
		t.Fatal("there was no command to run")
	}
	msg := cmd()
	batch, ok := msg.(tea.BatchMsg)
	if !ok {
		return msg
	}
	for _, c := range batch {
		if c == nil {
			continue
		}
		result := c()
		if _, isBatch := result.(tea.BatchMsg); isBatch {
			continue
		}
		return result
	}
	return nil
}

// ansiPattern matches the escape sequences lipgloss adds, so a rendered
// string can be measured in visible characters.
var ansiPattern = regexp.MustCompile("\x1b\\[[0-9;]*m")

// visible strips the styling so the printed width can be checked.
func visible(text string) string {
	return ansiPattern.ReplaceAllString(text, "")
}

// testModel builds a picker over a fixed set of branches.
func testModel(names ...string) gitpicker.Model {
	branches := make([]gitpicker.Branch, 0, len(names))
	for _, name := range names {
		branches = append(branches, gitpicker.Branch{Name: name, Timestamp: testNow})
	}
	ch := make(chan gitpicker.FetchResult, 1)
	return gitpicker.NewModel(`C:\repo`, "repo", "master", branches, ch, nil)
}

func TestPagingClampsAtBothEnds(t *testing.T) {
	names := make([]string, 0, 40)
	for i := 0; i < 40; i++ {
		names = append(names, string(rune('a'+i%26))+strings.Repeat("x", i))
	}
	m := testModel(names...)
	m.Height = 24

	// A page down from the top lands one screenful down.
	m.MovePage(1)
	if m.Cursor != m.PageRows() {
		t.Fatalf("after a page down: got cursor %d, want %d", m.Cursor, m.PageRows())
	}

	// Paging past the end stops at the last item rather than wrapping.
	m.MovePage(10)
	if m.Cursor != len(m.Matches)-1 {
		t.Fatalf("paging past the end: got cursor %d, want %d", m.Cursor, len(m.Matches)-1)
	}

	// And paging back before the start stops at the top.
	m.Cursor = 0
	m.MovePage(-1)
	if m.Cursor != 0 {
		t.Fatalf("paging before the start: got cursor %d, want 0", m.Cursor)
	}
}

func TestPagingKeepsThePointerVisible(t *testing.T) {
	m := testModel("a", "b", "c", "d", "e")
	m.Height = 24
	m.Cursor = 4
	m.ScrollIntoView()
	if m.Offset > m.Cursor {
		t.Fatalf("the pointer scrolled out of view: offset %d, cursor %d", m.Offset, m.Cursor)
	}
}

func TestSortToggleKeepsTheSelection(t *testing.T) {
	m := testModel("zulu", "master", "alpha")
	m.Cursor = 1
	selected := m.BranchAt(m.Matches[m.Cursor]).Name

	m.ToggleSort()
	if m.SortMode != gitpicker.SortName {
		t.Fatalf("sort mode: got %q, want %q", m.SortMode, gitpicker.SortName)
	}
	if got := m.BranchAt(m.Matches[m.Cursor]).Name; got != selected {
		t.Fatalf("the selection moved: got %q, want %q", got, selected)
	}

	m.ToggleSort()
	if m.SortMode != gitpicker.SortTime {
		t.Fatalf("sort mode: got %q, want %q", m.SortMode, gitpicker.SortTime)
	}
	if got := m.BranchAt(m.Matches[m.Cursor]).Name; got != selected {
		t.Fatalf("the selection moved: got %q, want %q", got, selected)
	}
}

func TestSortToggleKeepsPinsFirst(t *testing.T) {
	m := testModel("aaa", "master", "zzz")
	m.ToggleSort()
	if got := m.BranchAt(m.Matches[0]).Name; got != "master" {
		t.Fatalf("the pinned branch should still lead, got %q", got)
	}
}

func TestToggleSortReordersTheList(t *testing.T) {
	m := testModel("zulu", "alpha", "mike")
	m.ToggleSort()
	got := []string{}
	for _, entry := range m.Matches {
		got = append(got, m.BranchAt(entry).Name)
	}
	want := []string{"alpha", "mike", "zulu"}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("alphabetical order: got %v, want %v", got, want)
		}
	}
}

func TestTheSpinnerShowsWhileGitIsWorking(t *testing.T) {
	m := testModel("master")
	m.Width = 80
	m.Height = 24
	m.Status = "switching to master..."
	m.Busy = true

	view := visible(m.View())
	if !strings.Contains(view, "| switching to master...") {
		t.Fatalf("the spinner should be in the status line:\n%s", view)
	}

	// And it is gone once the work is done.
	m.Busy = false
	view = visible(m.View())
	if strings.Contains(view, "| switching to master...") {
		t.Fatalf("the spinner should be gone when git is done:\n%s", view)
	}
}

func TestTheSpinnerGoesOnAndStops(t *testing.T) {
	m := testModel("master")
	m.Busy = true

	next, cmd := m.Update(gitpicker.SpinnerTickMsg{})
	m = next.(gitpicker.Model)
	if m.SpinnerFrame != 1 {
		t.Fatalf("the spinner should have moved on, got frame %d", m.SpinnerFrame)
	}
	if cmd == nil {
		t.Fatal("the spinner should keep going while git works")
	}

	// The frames go round and round.
	next, _ = m.Update(gitpicker.SpinnerTickMsg{})
	m = next.(gitpicker.Model)
	next, _ = m.Update(gitpicker.SpinnerTickMsg{})
	m = next.(gitpicker.Model)
	next, _ = m.Update(gitpicker.SpinnerTickMsg{})
	m = next.(gitpicker.Model)
	if m.SpinnerFrame != 0 {
		t.Fatalf("the spinner should have come round, got frame %d", m.SpinnerFrame)
	}

	// And it stops when git is done.
	m.Busy = false
	next, cmd = m.Update(gitpicker.SpinnerTickMsg{})
	m = next.(gitpicker.Model)
	if cmd != nil {
		t.Fatal("the spinner should stop when git is done")
	}
}

func TestPanelShowsTheCommands(t *testing.T) {
	m := testModel("master", "feature/x")
	m.Width = 80
	m.Height = 24
	m.Branches[0].Upstream = "origin/master"

	lines := m.PanelLines()
	if len(lines) != 3 {
		t.Fatalf("the panel should be three rows, got %d", len(lines))
	}

	title := visible(lines[0])
	if !strings.HasPrefix(title, gitpicker.CornerTop+gitpicker.Horizontal+" will run ") {
		t.Fatalf("panel title: got %q", title)
	}
	if gitpicker.DisplayWidth(title) != 80 {
		t.Fatalf("the panel should fill the width: got %d cells", gitpicker.DisplayWidth(title))
	}

	body := visible(lines[1])
	if !strings.HasPrefix(body, gitpicker.Vertical+" git switch master") {
		t.Fatalf("panel body: got %q", body)
	}
	if gitpicker.DisplayWidth(body) != 80 {
		t.Fatalf("the panel body should fill the width: got %d cells", gitpicker.DisplayWidth(body))
	}
}

func TestPanelWarnsWhenThereIsNoUpstream(t *testing.T) {
	m := testModel("master")
	m.Width = 80
	m.Height = 24

	lines := m.PanelLines()
	if len(lines) < 3 {
		t.Fatalf("the panel should be three rows, got %d", len(lines))
	}
	if !strings.Contains(visible(lines[2]), "no upstream") {
		t.Fatalf("the panel should warn about the missing upstream: got %q", visible(lines[2]))
	}
}

func TestPanelHasAWidthFloor(t *testing.T) {
	m := testModel("master")
	m.Width = 10
	m.Height = 24

	lines := m.PanelLines()
	if len(visible(lines[0])) < gitpicker.MinPanelWidth {
		t.Fatalf("the panel should not go below %d cells, got %d", gitpicker.MinPanelWidth, len(visible(lines[0])))
	}
}

func TestStyledLabelKeepsItsWidth(t *testing.T) {
	m := testModel("master", "feature/x")
	m.Width = 80
	m.Height = 24

	label := m.Labels[0]
	styled := gitpicker.StyleLabel(m.BranchAt(m.Matches[0]).Name, label, []int{2, 3}, true)
	if len(visible(styled)) != len(label) {
		t.Fatalf("styling changed the width: got %d, want %d", len(visible(styled)), len(label))
	}
}

func TestViewFitsTheTerminalHeight(t *testing.T) {
	m := testModel("master", "feature/x", "release/1")
	m.Width = 80
	m.Height = 20

	lines := strings.Split(m.View(), "\n")
	if len(lines) != m.Height {
		t.Fatalf("the view should fill the screen: got %d rows, want %d", len(lines), m.Height)
	}
}

func TestViewShowsTheRepositoryName(t *testing.T) {
	m := testModel("master")
	m.Width = 80
	m.Height = 20

	if !strings.Contains(m.View(), "repo") {
		t.Fatal("the repository name should be in the header")
	}
}

func TestViewShowsThePosition(t *testing.T) {
	m := testModel("master", "feature/x")
	m.Width = 80
	m.Height = 20

	if !strings.Contains(visible(m.View()), "[1/2]") {
		t.Fatalf("the position readout is missing: %q", visible(m.View()))
	}
}

func TestViewShowsTheSortMode(t *testing.T) {
	m := testModel("master")
	m.Width = 80
	m.Height = 20

	if !strings.Contains(visible(m.View()), "sort: time") {
		t.Fatalf("the sort mode is missing: %q", visible(m.View()))
	}
}

func TestQueryFiltersAndReportsTheCount(t *testing.T) {
	m := testModel("master", "feature/x", "release/1")
	m.Width = 80
	m.Height = 20
	m.Query = "master"
	m.Refilter()

	view := visible(m.View())
	if !strings.Contains(view, "(1 of 3 match)") {
		t.Fatalf("the match count is missing: %q", view)
	}
}

func TestNewBranchPromptShowsBothCommands(t *testing.T) {
	m := testModel("master", "feature/x")
	m.Width = 80
	m.Height = 20
	m.Phase = gitpicker.PhaseName
	m.NameBuf = "my-branch"

	view := visible(m.View())
	if !strings.Contains(view, "git switch master") {
		t.Fatalf("the switch command is missing: %q", view)
	}
	if !strings.Contains(view, "git switch -c my-branch") {
		t.Fatalf("the create command is missing: %q", view)
	}
}

func TestValidNameStartsTheWork(t *testing.T) {
	m := testModel("master", "feature/x")
	m.Phase = gitpicker.PhaseName
	m.NameBuf = " my-branch "
	next, cmd := m.HandleNameKey(keyMsg("enter"))
	m = next.(gitpicker.Model)

	if m.Phase != gitpicker.PhaseList {
		t.Fatalf("the prompt should close, got phase %d", m.Phase)
	}
	if cmd == nil {
		t.Fatal("no work was started")
	}
	if !m.Busy {
		t.Fatal("the picker should be busy while git works")
	}
}

func TestEmptyNameIsRejected(t *testing.T) {
	m := testModel("master")
	m.Phase = gitpicker.PhaseName
	next, cmd := m.HandleNameKey(keyMsg("enter"))
	m = next.(gitpicker.Model)

	if cmd != nil {
		t.Fatal("an empty name should not start any work")
	}
	if m.NameErr == "" {
		t.Fatal("an empty name should show an error")
	}
	if m.Phase != gitpicker.PhaseName {
		t.Fatalf("the prompt should stay open, got phase %d", m.Phase)
	}
}

func TestInvalidNameIsRejected(t *testing.T) {
	m := testModel("master")
	m.Phase = gitpicker.PhaseName
	m.NameBuf = "has space"
	next, cmd := m.HandleNameKey(keyMsg("enter"))
	m = next.(gitpicker.Model)

	if cmd != nil {
		t.Fatal("an invalid name should not start any work")
	}
	if m.NameErr == "" {
		t.Fatal("an invalid name should show an error")
	}
}

func TestEscapeInTheNamePromptGoesBack(t *testing.T) {
	m := testModel("master")
	m.Phase = gitpicker.PhaseName
	next, _ := m.HandleNameKey(keyMsg("esc"))
	m = next.(gitpicker.Model)

	if m.Phase != gitpicker.PhaseList {
		t.Fatalf("escape should return to the list, got phase %d", m.Phase)
	}
}

func TestEscapeLeavesThePicker(t *testing.T) {
	m := testModel("master")
	next, cmd := m.HandleKey(keyMsg("esc"))
	_ = next

	if cmd == nil {
		t.Fatal("escape should quit the picker")
	}
}

func TestCtrlCStartsACommit(t *testing.T) {
	// Ctrl+C is the commit key now, so it must not leave the picker.
	m := testModel("master")
	next, cmd := m.HandleKey(keyMsg("ctrl+c"))
	m = next.(gitpicker.Model)

	if cmd == nil {
		t.Fatal("ctrl+c should have started looking for changes")
	}
	if m.Phase != gitpicker.PhaseFiles {
		t.Fatalf("ctrl+c should open the file selection, got phase %d", m.Phase)
	}
}

func TestCtrlPStartsAPush(t *testing.T) {
	m := testModel("master")
	next, cmd := m.HandleKey(keyMsg("ctrl+p"))
	m = next.(gitpicker.Model)

	if cmd == nil {
		t.Fatal("ctrl+p should have started the push")
	}
	if !m.Busy {
		t.Fatal("the picker should be busy while git works")
	}
}

// TestCtrlLStartsAPull checks that ctrl+l pulls the branch that is checked
// out, which is what git pull does in a shell.
func TestCtrlLStartsAPull(t *testing.T) {
	m := testModel("master")
	m.Branches[0].Upstream = "origin/master"

	next, cmd := m.HandleKey(keyMsg("ctrl+l"))
	m = next.(gitpicker.Model)

	if cmd == nil {
		t.Fatal("ctrl+l should have started the pull")
	}
	if !m.Pulling {
		t.Fatal("the picker should be pulling")
	}
	if m.Status != "pulling master..." {
		t.Fatalf("the status should say it is pulling, got %q", m.Status)
	}
}

// TestCtrlLOnABranchWithNoUpstreamSaysSo checks that ctrl+l on a branch
// that has nothing to pull from says so, rather than running a command
// that would fail and taking the picker down with it.
func TestCtrlLOnABranchWithNoUpstreamSaysSo(t *testing.T) {
	m := testModel("master")

	next, cmd := m.HandleKey(keyMsg("ctrl+l"))
	m = next.(gitpicker.Model)

	if cmd != nil {
		t.Fatal("ctrl+l should not have started anything")
	}
	if m.Status != "master has no upstream to pull from" {
		t.Fatalf("the status should say there is no upstream, got %q", m.Status)
	}
	if m.Pulling {
		t.Fatal("the picker should not be pulling")
	}
}

// TestCtrlLIsHeldBackWhileGitIsWorking checks that a pull that arrives
// while git is busy waits its turn.
func TestCtrlLIsHeldBackWhileGitIsWorking(t *testing.T) {
	m := testModel("master")
	m.Busy = true

	next, cmd := m.HandleKey(keyMsg("ctrl+l"))
	m = next.(gitpicker.Model)

	if cmd != nil {
		t.Fatal("the pull should not have been started")
	}
	if m.Pending == nil {
		t.Fatal("the pull should have been held back")
	}
	if m.Pending.Kind != gitpicker.ActionPull {
		t.Fatalf("the wrong action was held back: %q", m.Pending.Kind)
	}
}

func TestKeysAreHeldBackWhileGitIsWorking(t *testing.T) {
	m := testModel("master", "feature/x")
	m.Busy = true
	m.Cursor = 0

	// A switch that arrives while git is working waits its turn, because
	// git will not let two commands touch the index at once.
	next, cmd := m.HandleKey(keyMsg("enter"))
	m = next.(gitpicker.Model)
	if cmd != nil {
		t.Fatal("a second switch should not have been started")
	}
	if m.Pending == nil {
		t.Fatal("the switch should have been held back")
	}
	if m.Pending.Branch.Name != "master" {
		t.Fatalf("the wrong branch was held back: %q", m.Pending.Branch.Name)
	}
}

func TestEscapeLeavesEvenWhileGitIsWorking(t *testing.T) {
	m := testModel("master")
	m.Busy = true
	m.Pulling = true

	next, cmd := m.HandleKey(keyMsg("esc"))
	m = next.(gitpicker.Model)
	if cmd == nil {
		t.Fatal("escape should quit the picker even while git is working")
	}
}

func TestControlByteOpensTheNewBranchPrompt(t *testing.T) {
	// A console in virtual terminal input mode hands over the raw control
	// byte with no modifier flag, so ctrl+n arrives as an ordinary rune.
	m := testModel("master", "feature/x")
	next, _ := m.HandleKey(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{0x0e}})
	m = next.(gitpicker.Model)

	if m.Phase != gitpicker.PhaseName {
		t.Fatalf("ctrl+n should open the name prompt, got phase %d", m.Phase)
	}
}

func TestControlByteTogglesTheSort(t *testing.T) {
	m := testModel("master", "feature/x")
	next, _ := m.HandleKey(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{0x12}})
	m = next.(gitpicker.Model)

	if m.SortMode != gitpicker.SortName {
		t.Fatalf("ctrl+r should toggle the sort, got %q", m.SortMode)
	}
}

func TestControlByteNeverReachesTheSearchBox(t *testing.T) {
	// A stray control byte in the search box filters the list away, which
	// leaves nothing to select and makes the app look broken.
	m := testModel("master", "feature/x")
	next, _ := m.HandleKey(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{0x0e}})
	m = next.(gitpicker.Model)

	if m.Query != "" {
		t.Fatalf("the search box should be empty, got %q", m.Query)
	}
	if len(m.Matches) != 2 {
		t.Fatalf("the list should be whole, got %d rows", len(m.Matches))
	}
}

func TestControlKeyName(t *testing.T) {
	cases := []struct {
		r    rune
		want string
	}{
		{0x01, "ctrl+a"},
		{0x0e, "ctrl+n"},
		{0x13, "ctrl+s"},
		{0x1a, "ctrl+z"},
		{0x09, "tab"},
		{0x0d, "enter"},
		{0x1b, "esc"},
		{0x7f, "backspace"},
	}
	for _, c := range cases {
		got, ok := gitpicker.ControlKeyName(c.r)
		if !ok || got != c.want {
			t.Errorf("controlKeyName(%#x): got %q (%v), want %q", c.r, got, ok, c.want)
		}
	}
	if _, ok := gitpicker.ControlKeyName('a'); ok {
		t.Error("a printable character is not a control key")
	}
}

func TestStripControl(t *testing.T) {
	if got := gitpicker.StripControl("ma\x0ein"); got != "main" {
		t.Fatalf("stripControl: got %q, want %q", got, "main")
	}
}

func TestSwitchingKeepsThePickerOpen(t *testing.T) {
	m := testModel("master", "feature/x")
	next, cmd := m.HandleKey(keyMsg("enter"))
	m = next.(gitpicker.Model)

	if cmd == nil {
		t.Fatal("enter should start the switch")
	}
	if m.Busy != true {
		t.Fatal("the picker should be busy while git works")
	}
}
