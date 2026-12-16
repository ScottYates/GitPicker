package gitpicker

// The picker UI.
//
// The layout is the one the Python picker draws:
//
//	row 1        <repo>  Switch to branch:
//	row 2        <query>  [pos/count]  sort: mode
//	rows 3..n    the branch list, one row per branch
//	row n-2      +-- will run ---------------
//	row n-1      | git switch <branch>
//	row n        | git pull
//	row n+1      the instructions, on one row or two
//
// The pointer is only ever used for the row that is picked, so that the
// mark means the same thing everywhere it is seen.
//
// The branch that is checked out is at the top of the list, whatever the
// sort or the query says, because it is the branch the reader is most
// likely to want to see. The pointer starts on it.
//
// The list takes every row the chrome does not need, so it fills the screen
// and reflows when the window is resized.
//
// Switching does not close the picker. The branch is switched, the list is
// rebuilt from what git now reports and the picker carries on, so branches
// can be worked through one after another. Escape leaves.
//
// Ctrl+C starts a commit: the changed files are listed for selection, and
// then the commit message is asked for. The message can be more than one
// line, and ctrl+enter finishes it. Ctrl+P pushes.
//
// The status line carries a spinner while git is working, so a slow command
// does not look like a hang.
//
// The hint at the bottom wraps onto a second line before it is cut short, and
// the question mark opens a panel with every key there is. Ctrl+O shows or
// hides what git last said, and Ctrl+U fetches the newest build from the
// release page and puts it in place of the one that is running.
//
// The panels that show text scroll: the arrows move a line and the page keys
// move a screenful. The position never runs past the end of the text, so a
// panel is never left empty.

import (
	"fmt"
	"os"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

const (
	// pointer is the marker in front of the highlighted row.
	//
	// It is the arrow of the console's own character set, so it is drawn
	// the same way in every console font.
	Pointer = "\u25ba"

	// The characters the panels are drawn with.
	//
	// They are the line drawing characters of the console, and every
	// console font has them.
	CornerTop    = "\u250c"
	cornerBottom = "\u2514"
	Horizontal   = "\u2500"
	Vertical     = "\u2502"

	// previewRows is the height of the command panel: a title rule and two
	// command lines.
	previewRows = 3

	// minPanelWidth is the narrowest the panel is allowed to get.
	MinPanelWidth = 24

	// chromeRows are the rows the picker spends on everything except the
	// list and the instructions: the message line, the search line and the
	// command panel. The instructions are counted separately, because they
	// take one row, two or three.
	chromeRows = 2 + previewRows
)

// hotkey is a key and what it does.
//
// A phrase is a key and what it does written together, because it is not a
// hotkey but a thing to type.
type hotkey struct {
	Key  string
	What string
	// phrase is true when the key and the what are written together,
	// without the key column in between them.
	Phrase bool
}

// hotkeyGap is the space between one column of keys and the next.
const HotkeyGap = "  "

const (
	// maxHotkeyColumns is how many columns of keys the hint may have.
	//
	// Six columns are enough for every key of the branch list to sit in
	// two rows, and the width decides how many are used, so a window that
	// is too narrow for six gets fewer columns and one more row rather
	// than a hint that runs off the edge.
	maxHotkeyColumns = 6

	// maxHotkeyRows is how many rows the hint may take at the bottom of
	// the screen.
	MaxHotkeyRows = 4
)

// branchHotkeys are the keys of the branch list, in the order they are
// listed.
//
// The question mark comes first, and is the only one of them that is not a
// hotkey: it is a character to type rather than a key to hold down with
// another one. Typing to filter is not a hotkey either, so it is not
// listed.
var BranchHotkeys = []hotkey{
	{"?", "for help", true},
	{"ctrl+r", "sort", false},
	{"ctrl+n", "new", false},
	{"ctrl+c", "commit", false},
	{"ctrl+p", "push", false},
	{"ctrl+l", "pull", false},
	{"ctrl+s", "submodules", false},
	{"ctrl+g", "clone", false},
	{"ctrl+o", "output", false},
	{"ctrl+u", "update", false},
	{"esc", "exits", false},
}

// filesHotkeys are the keys of the file list, in the order they are listed.
var FilesHotkeys = []hotkey{
	{"arrows", "move", false},
	{"space", "select", false},
	{"ctrl+a", "all", false},
	{"ctrl+t", "toggle", false},
	{"ctrl+e", "exclude", false},
	{"enter", "continue", false},
	{"esc", "cancel", false},
}

// messageHotkeys are the keys of the message box, in the order they are
// listed.
var messageHotkeys = []hotkey{
	{"ctrl+enter", "commit", false},
	{"enter", "new line", false},
	{"up/down", "lines", false},
	{"ctrl+p/n", "history", false},
	{"esc", "back", false},
}

// shortFilesInstructions are the hint of the file list in fewer words, for a
// window that is too narrow for the columns.
var shortFilesInstructions = []string{
	"arrows to move, space to select, ctrl+a all, ctrl+t toggle, ctrl+e exclude, enter to continue, esc to cancel",
	"space to select, ctrl+a all, ctrl+t toggle, ctrl+e exclude, enter to continue, esc to cancel",
	"ctrl+a all, ctrl+t toggle, ctrl+e exclude, enter to continue, esc to cancel",
	"ctrl+a all, ctrl+t toggle, enter to continue",
	"space to select, enter to continue",
	"ctrl+a all, ctrl+t toggle",
}

// filesInstructionLines is the hint at the bottom of the file list.
func FilesInstructionLines(width int) []string {
	return hotkeyLines(FilesHotkeys, width, shortFilesInstructions)
}

// instructionLines is the hint at the bottom of the branch list.
func InstructionLines(width int) []string {
	return hotkeyLines(BranchHotkeys, width, shortInstructions)
}

// messageInstructionLines is the hint at the bottom of the message box.
func messageInstructionLines(width int) []string {
	return hotkeyLines(messageHotkeys, width, shortMessageInstructions)
}

// hotkeyLines lays the keys out in as many columns as the width allows.
//
// The keys are filled from the left, so they read in the order they are
// listed, and every column has a key column of its own, so the keys of a
// column line up with each other and the eye can go down one of them.
//
// A phrase is written as one piece of text, because it is not a key to hold
// down with another one. It is the first entry of the list, and it takes the
// first cell of the grid.
//
// The short forms are used when the window is too narrow for the columns.
func hotkeyLines(keys []hotkey, width int, short []string) []string {
	if columns := HotkeyColumnCount(keys, width); columns > 0 {
		return hotkeyRows(keys, columns)
	}
	for _, choice := range short {
		if len(choice) <= width {
			return []string{choice}
		}
	}
	return []string{"esc exits"}
}

// hotkeyColumnCount is how many columns of keys the hint is laid out in, at
// the given width.
//
// The columns that fit the width are worked out, and the one with the fewest
// rows is used, so the hint takes as little room at the bottom of the screen
// as it can. There are never more than a few columns or rows, so the hint
// stays a hint. Zero means that the window is too narrow for the columns.
func HotkeyColumnCount(keys []hotkey, width int) int {
	best := -1
	bestRows := 0
	bestWidth := 0
	for columns := 1; columns <= len(keys) && columns <= maxHotkeyColumns; columns++ {
		rows, used := hotkeyLayout(keys, columns)
		if used > width || rows > MaxHotkeyRows {
			continue
		}
		if best < 0 || rows < bestRows || (rows == bestRows && used < bestWidth) {
			best = columns
			bestRows = rows
			bestWidth = used
		}
	}
	if best < 0 {
		return 0
	}
	return best
}

// hotkeyLayout is how many rows the keys take in the given number of
// columns, and how wide they are.
func hotkeyLayout(keys []hotkey, columns int) (int, int) {
	keyWidths, whatWidths := HotkeyColumnWidths(keys, columns)

	used := (columns - 1) * len(HotkeyGap)
	for column := range keyWidths {
		used += keyWidths[column] + 1 + whatWidths[column]
	}

	rows := 0
	for index := range keys {
		if row := index/columns + 1; row > rows {
			rows = row
		}
	}
	return rows, used
}

// hotkeyColumnWidths is the width of the key column and the width of the
// description column of each column of keys.
//
// A phrase counts its key toward the key column and its description toward
// the description column, so the columns are as narrow as they can be.
func HotkeyColumnWidths(keys []hotkey, columns int) ([]int, []int) {
	keyWidths := make([]int, columns)
	whatWidths := make([]int, columns)
	for index, entry := range keys {
		column := index % columns
		if width := DisplayWidth(entry.Key); width > keyWidths[column] {
			keyWidths[column] = width
		}
		if width := DisplayWidth(entry.What); width > whatWidths[column] {
			whatWidths[column] = width
		}
	}
	return keyWidths, whatWidths
}

// hotkeyRows writes the keys out in the given number of columns.
//
// The keys are filled from the left and go down, so they read in the order
// they are listed.
func hotkeyRows(keys []hotkey, columns int) []string {
	keyWidths, whatWidths := HotkeyColumnWidths(keys, columns)

	rows := (len(keys) + columns - 1) / columns
	lines := make([]string, rows)
	for index, entry := range keys {
		row := index / columns
		column := index % columns

		cell := hotkeyCell(entry, keyWidths[column], whatWidths[column])
		if column > 0 {
			cell = HotkeyGap + cell
		}
		lines[row] += cell
	}
	for row, line := range lines {
		lines[row] = strings.TrimRight(line, " ")
	}
	return lines
}

// hotkeyCell writes one entry of the hint.
//
// A phrase is written as it is, because it is a thing to type rather than a
// key to hold down with another one. It still takes the whole width of the
// column, so the columns stay in line with each other.
func hotkeyCell(entry hotkey, keyWidth, whatWidth int) string {
	if entry.Phrase {
		return PadCells(entry.Key+" "+entry.What, keyWidth+1+whatWidth)
	}
	return PadCells(entry.Key, keyWidth) + " " + PadCells(entry.What, whatWidth)
}

// shortInstructions are the hint in fewer words, for a window that is too
// narrow for the whole of it.
var shortInstructions = []string{
	"? for help, ctrl+r sort, ctrl+n new, ctrl+c commit, ctrl+p push, ctrl+l pull, ctrl+s submodules, ctrl+g clone, ctrl+o output, ctrl+u update, esc exits",
	"ctrl+r sort, ctrl+n new, ctrl+c commit, ctrl+p push, ctrl+l pull, ctrl+s submodules, ctrl+g clone, ctrl+o output, ctrl+u update, esc exits",
	"ctrl+c commit, ctrl+p push, ctrl+l pull, ctrl+s submodules, ctrl+g clone, ctrl+o output, ctrl+u update, esc exits",
	"ctrl+p push, ctrl+l pull, ctrl+s submodules, ctrl+g clone, ctrl+o output, ctrl+u update, esc exits",
	"ctrl+l pull, ctrl+s submodules, ctrl+g clone, ctrl+o output, ctrl+u update, esc exits",
	"ctrl+o output, ctrl+u update, esc exits",
	"esc exits",
}

// shortMessageInstructions are the hint of the message box in fewer words.
var shortMessageInstructions = []string{
	"ctrl+enter to commit, enter for a new line, up/down for the lines, ctrl+p/n history, esc to go back",
	"ctrl+enter to commit, enter for a new line, esc to go back",
	"ctrl+enter to commit, esc to go back",
}

// ExcludedColor is the colour a file that is excluded is drawn in.
//
// It is a constant so that the colour can be checked without a terminal.
const ExcludedColor = "#e06c75"

// QuestionColor is the colour the picker draws a question in.
//
// Nothing else is drawn in it, so a question stands out from the rest of
// the screen. It is a constant so that the colour can be checked without a
// terminal.
const QuestionColor = "#ff9e64"

var (
	stylePointer = lipgloss.NewStyle().Foreground(lipgloss.Color("#61afef"))
	styleMatch   = lipgloss.NewStyle().Foreground(lipgloss.Color("#e5c07b")).Bold(true)
	styleInfo    = lipgloss.NewStyle().Foreground(lipgloss.Color("#5c6370"))
	styleBorder  = lipgloss.NewStyle().Foreground(lipgloss.Color("#5c6370"))
	styleTitle   = lipgloss.NewStyle().Foreground(lipgloss.Color("#e5c07b"))
	styleCmd     = lipgloss.NewStyle().Foreground(lipgloss.Color("#98c379"))
	styleWarn    = lipgloss.NewStyle().Foreground(lipgloss.Color("#e06c75"))
	styleCurrent = lipgloss.NewStyle().Foreground(lipgloss.Color("#98c379")).Bold(true)
	styleError   = lipgloss.NewStyle().Foreground(lipgloss.Color("#e06c75")).Bold(true)
	styleGood    = lipgloss.NewStyle().Foreground(lipgloss.Color("#98c379")).Bold(true)
	styleChecked = lipgloss.NewStyle().Foreground(lipgloss.Color("#98c379")).Bold(true)

	// styleExcluded is the color of a file that is out of the commit.
	styleExcluded = lipgloss.NewStyle().Foreground(lipgloss.Color(ExcludedColor))

	// styleQuestion is the colour of the question the picker is waiting
	// for an answer to, so that it is obvious the picker has stopped.
	styleQuestion = lipgloss.NewStyle().Foreground(lipgloss.Color(QuestionColor)).Bold(true)

	// styleCursor is the block drawn over the character the caret is on.
	//
	// The terminal's own cursor is hidden for the lifetime of a bubbletea
	// program, so a text field has to draw its own or the user types blind.
	styleCursor = lipgloss.NewStyle().Reverse(true)
)

// phase is which part of the picker has the keyboard.
type phase int

const (
	PhaseList phase = iota
	PhaseName
	PhaseNameFix
	PhaseFiles
	PhaseMessage
	PhasePushConfirm
	PhasePRConfirm
	PhaseError
	PhaseOutput
	PhaseClone
	PhaseClipboard
	PhaseRemove
	PhaseHelp
	PhaseUpdateConfirm
)

// What happens once the git output has been closed.
const (
	AfterNothing     = ""
	AfterPushConfirm = "push"
	AfterPRConfirm   = "pr"
)

// fetchResult is what the background fetch reports back.
type FetchResult struct {
	Branches []Branch
	Err      error
}

// fetchDoneMsg carries the result of the background fetch.
type FetchDoneMsg struct{ FetchResult }

// switchDoneMsg reports the result of a switch, and the branch the picker
// ended up on.
type SwitchDoneMsg struct {
	Branch  string
	NewName string
	Err     error
	output  string
}

// pullDoneMsg reports the result of a background pull.
type PullDoneMsg struct {
	Branch string
	Err    error
	output string
}

// submoduleDoneMsg reports the result of updating the submodules.
type SubmoduleDoneMsg struct {
	Err    error
	output string
}

// filesLoadedMsg carries the files git has changes in.
type FilesLoadedMsg struct {
	files []FileStatus
	Err   error
}

// commitDoneMsg reports the result of a commit.
type CommitDoneMsg struct {
	Message string
	Files   int
	Err     error
	output  string
}

// cloneDoneMsg reports the result of a clone, and the folder it went into.
type CloneDoneMsg struct {
	target string
	Err    error
	output string
}

// clipboardMsg carries the address that was found on the clipboard.
type ClipboardMsg struct{ Address string }

// pushDoneMsg reports the result of a push.
type PushDoneMsg struct {
	Err    error
	output string

	// prURL is the address of the pull request page, when the push printed
	// one.
	PrURL string
}

// browserDoneMsg reports that a page was opened in the browser.
type BrowserDoneMsg struct {
	URL string
	Err error
}

// spinnerTickMsg moves the spinner on.
type SpinnerTickMsg struct{}

// spinnerFrames are the frames of the spinner that shows while git works.
//
// The frames are plain ASCII, so they look the same everywhere.
var spinnerFrames = []string{"|", "/", "-", "\\"}

// switchAction is the git work to do when a branch is picked.
type SwitchAction struct {
	Branch  Branch
	NewName string
}

// pendingAction is a git action that has to wait for the current one. for the current one.
//
// Git will not let two commands touch the index at once, so an action that
// arrives while another one is running waits its turn rather than racing it.
type pendingAction struct {
	Kind    string
	Branch  Branch
	newName string
	message string
	paths   []string

	// oldPaths are the paths that renamed files had before, which go in
	// the commit as well.
	oldPaths []string
}

const (
	actionSwitch = "switch"
	actionCommit = "commit"
	actionPush   = "push"
	ActionPull   = "pull"

	actionSubmodules = "submodules"
)

// model is the picker state.
type Model struct {
	Root     string
	RepoName string
	Current  string

	Branches  []Branch
	Labels    []string
	nameWidth int

	Matches []match
	Query   string
	Cursor  int
	Offset  int

	SortMode string

	Width  int
	Height int
	now    int64

	Phase   phase
	NameBuf string
	namePos int
	NameErr string

	// NameFix is the name that would be accepted, offered when the one
	// that was typed is not. NameFixChoice is the answer to the question
	// about it, where 0 is yes.
	NameFix       string
	NameFixChoice int

	fetchMsg  string
	Status    string
	StatusErr bool
	Busy      bool

	// QuitAfterBrowser is set when the page that was opened was the pull
	// request page, which is the last thing the picker was asked to do.
	QuitAfterBrowser bool

	// spinnerFrame is the frame of the spinner that shows while git works.
	SpinnerFrame int

	// The file selection for a commit.
	Files        []FileStatus
	FileSelected map[string]bool
	fileCursor   int
	fileOffset   int
	FileWidth    int

	// FileExcluded holds the files that were put in the .gitignore.
	//
	// They are out of the commit, so they are never ticked. They stay on
	// the list and are drawn in red, so that it is clear they are there
	// on purpose.
	FileExcluded []FileStatus

	// The commit message and the history behind it.
	MessageBuf   string
	MessagePos   int
	History      []string
	HistoryIndex int

	// pushChoice is the yes or no answer to the push question.
	PushChoice int

	// prURL is the address of the pull request page, and prChoice is the
	// yes or no answer to the question about opening it.
	PrURL    string
	PrChoice int

	// The git output of the work in flight, and the commands that wrote
	// it. It is shown when the work is done.
	Output       string
	OutputTitle  string
	OutputScroll int

	// errorScroll is how far the error panel has been scrolled.
	ErrorScroll int

	// lastOutput is the output of the last thing git said, kept after the
	// panel has been closed so that it can be shown again.
	LastOutput      string
	lastOutputTitle string

	// afterOutput is what happens once the output has been closed.
	AfterOutput string

	// The clone address being typed, the address found on the clipboard,
	// and the folder to remove before a fresh clone.
	CloneBuf     string
	clonePos     int
	CloneAddress string
	ClipAddress  string
	RemoveTarget string

	// cloneDir is the directory a clone goes into.
	CloneDir string

	// fatal is the failure that ends the picker, if there is one.
	//
	// It is set when a git command the user asked for fails. The picker
	// shows it and then exits with the exit code git gave.
	Fatal *GitError

	// pulling is true while a background pull is running.
	Pulling bool
	Pending *pendingAction

	// The clock for the timings shown in the status line.
	switchStarted    time.Time
	pullStarted      time.Time
	submoduleStarted time.Time

	// helpScroll is how far the help panel has been scrolled.
	HelpScroll int

	// updating is true while the picker is fetching a newer build.
	Updating bool

	// updatedTo is the version that was put in place, and updateChoice is
	// the answer to the question about starting it.
	UpdatedTo    string
	updateChoice int

	// relaunch is the build that should take the console over when the
	// picker is done with it.
	Relaunch string

	fetchCh chan FetchResult
}

// newModel builds the picker state from the branches already on disk.
func NewModel(root, repoName, current string, branches []Branch, fetchCh chan FetchResult, history []string) Model {
	m := Model{
		Root:         root,
		RepoName:     repoName,
		Current:      current,
		SortMode:     SortTime,
		fetchCh:      fetchCh,
		History:      history,
		HistoryIndex: -1,
		FileSelected: map[string]bool{},
		now:          nowSeconds(),
		Width:        80,
		Height:       24,
	}
	m.SetBranches(branches)
	return m
}

// setBranches stores the branches, re-sorts them and rebuilds the labels.
func (m *Model) SetBranches(branches []Branch) {
	m.Branches = branches
	SortBranches(m.Branches, m.SortMode)
	m.nameWidth = labelNameWidth(m.Branches)
	// The age column is relative to now, so the clock is read again
	// whenever the list is replaced.
	m.now = nowSeconds()
	m.RebuildLabels()
	m.Refilter()
}

// rebuildLabels recomputes the display label of every branch.
//
// The label is what the fuzzy search matches against, exactly as in the
// Python picker, so a query can hit the age column or the [remote] tag.
func (m *Model) RebuildLabels() {
	m.Labels = make([]string, len(m.Branches))
	for i := range m.Branches {
		m.Labels[i] = DisplayLabel(m.Branches[i], m.Current, m.now, m.nameWidth)
	}
}

// refilter re-applies the query to the branch list.
func (m *Model) Refilter() {
	m.Matches = hoistCurrent(FilterBranches(m.Query, m.Branches, m.Labels), m.Branches, m.Current)
	m.clampCursor()
}

// clampCursor keeps the pointer inside the list.
func (m *Model) clampCursor() {
	if len(m.Matches) == 0 {
		m.Cursor = 0
		return
	}
	if m.Cursor >= len(m.Matches) {
		m.Cursor = len(m.Matches) - 1
	}
	if m.Cursor < 0 {
		m.Cursor = 0
	}
}

// branchAt returns the branch behind a filtered match.
func (m Model) BranchAt(entry match) *Branch {
	return &m.Branches[entry.Index]
}

// listRows is how many rows the list may occupy.
//
// The hint at the bottom takes a row, two or three, depending on how wide
// the window is, so the list gives up the rows the hint needs.
func (m *Model) listRows() int {
	rows := m.Height - chromeRows - len(InstructionLines(m.Width))
	if rows < 1 {
		rows = 1
	}
	return rows
}

// pageRows is how far PageUp and PageDown travel, keeping one line of
// context so the reader does not lose their place.
func (m *Model) PageRows() int {
	rows := m.listRows() - 1
	if rows < 1 {
		rows = 1
	}
	return rows
}

// scrollIntoView moves the window so the pointer is visible.
func (m *Model) ScrollIntoView() {
	rows := m.listRows()
	if m.Cursor < m.Offset {
		m.Offset = m.Cursor
	}
	if m.Cursor >= m.Offset+rows {
		m.Offset = m.Cursor - rows + 1
	}
	if m.Offset < 0 {
		m.Offset = 0
	}
}

// Init starts the background fetch and waits for it.
//
// The clipboard is only looked at when there is no repository, because
// that is the only time a clone from it makes sense.
func (m Model) Init() tea.Cmd {
	if m.Root == "" {
		return func() tea.Msg {
			return ClipboardMsg{Address: ReadClipboard()}
		}
	}
	ch := m.fetchCh
	return func() tea.Msg {
		result := <-ch
		return FetchDoneMsg{result}
	}
}

// Update handles the keyboard and the terminal size.
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.Width = msg.Width
		m.Height = msg.Height
		m.ScrollIntoView()
		return m, nil

	case FetchDoneMsg:
		if msg.Err != nil {
			m.fetchMsg = "fetch failed: " + firstLine(msg.Err.Error())
		} else if len(msg.Branches) > 0 {
			// Keep the pointer on the same branch across the refresh.
			selected := m.selectedName()
			m.SetBranches(msg.Branches)
			m.fetchMsg = ""
			m.selectByName(selected)
		}
		return m, nil

	case SwitchDoneMsg:
		m.Busy = false
		if msg.Err != nil {
			return m.Fail(msg.Err)
		}
		// The picker stays open, so the list and the current branch marker
		// have to catch up with what git just did.
		selected := m.selectedName()
		m.Current = msg.Branch
		if branches, err := ListBranches(m.Root); err == nil {
			m.SetBranches(branches)
		} else {
			m.RebuildLabels()
			m.Refilter()
		}
		m.selectByName(selected)
		if msg.NewName != "" {
			m.Status = fmt.Sprintf("Created and switched to %s (%.1fs)", msg.NewName, time.Since(m.switchStarted).Seconds())
			m.AddOutput("git switch -c "+msg.NewName, msg.output)
		} else {
			m.Status = fmt.Sprintf("Switched to %s (%.1fs)", msg.Branch, time.Since(m.switchStarted).Seconds())
			m.AddOutput("git switch "+msg.Branch, msg.output)
		}
		m.StatusErr = false
		// The pull is the slow part, so it runs in the background and the
		// picker carries on while it works. A branch with no upstream has
		// nothing to pull.
		if msg.NewName == "" && m.hasUpstream(msg.Branch) {
			m.Pulling = true
			m.pullStarted = time.Now()
			m.Status = "Switched to " + msg.Branch + ", pulling..."
			return m, PullCmd(m.Root, msg.Branch)
		}
		// The switch and the pull are one thing that was asked for, so
		// they are shown together once the work is done.
		m.showOutputIfIdle()
		return m.resumePending()

	case PullDoneMsg:
		m.Pulling = false
		if msg.Err != nil {
			return m.Fail(msg.Err)
		}
		m.Status = fmt.Sprintf("Pulled %s (%.1fs)", msg.Branch, time.Since(m.pullStarted).Seconds())
		m.StatusErr = false
		m.AddOutput("git pull", msg.output)
		m.showOutputIfIdle()
		return m.resumePending()

	case SubmoduleDoneMsg:
		m.Busy = false
		if msg.Err != nil {
			return m.Fail(msg.Err)
		}
		if msg.output == "" {
			// Git said nothing, which is what a repository with no
			// submodules, or one that is up to date, looks like.
			// There is no output to read, so the status says it.
			m.Status = "the submodules are up to date"
			m.StatusErr = false
			return m.resumePending()
		}
		m.Status = fmt.Sprintf("Submodules updated (%.1fs)", time.Since(m.submoduleStarted).Seconds())
		m.StatusErr = false
		m.AddOutput(SubmoduleCommand, msg.output)
		m.showOutputIfIdle()
		return m.resumePending()

	case FilesLoadedMsg:
		if msg.Err != nil {
			return m.Fail(msg.Err)
		}
		if len(msg.files) == 0 {
			m.Phase = PhaseList
			m.Status = "nothing to commit"
			m.StatusErr = false
			return m, nil
		}
		m.Files = WithExcluded(msg.files, m.FileExcluded)
		m.FileSelected = map[string]bool{}
		m.fileCursor = 0
		m.fileOffset = 0
		m.FileWidth = m.FileColumnWidth()
		m.Status = ""
		m.StatusErr = false
		return m, nil

	case CommitDoneMsg:
		m.Busy = false
		if msg.Err != nil {
			return m.Fail(msg.Err)
		}
		m.Status = fmt.Sprintf("Committed %s (%d file%s)", msg.Message, msg.Files, plural(msg.Files))
		m.StatusErr = false
		m.AddOutput("git commit", msg.output)
		if m.Phase != PhaseList {
			// The user is on another screen, so the output is not put in
			// front of them and the question about pushing is not asked.
			// What was asked for while the commit was running still goes.
			return m.resumePending()
		}
		// The output is shown first, and the question about pushing comes
		// after it has been read. A push that was asked for while the
		// commit was running is that question, so it must not run as well,
		// and it must not run at all when the answer is no.
		m.dropPendingPush()
		m.AfterOutput = AfterPushConfirm
		m.ShowOutput()
		return m, nil

	case CloneDoneMsg:
		m.Busy = false
		if msg.Err != nil {
			return m.Fail(msg.Err)
		}
		m.AddOutput("git clone", msg.output)
		// The picker moves into the repository that was just cloned, so
		// the branches in it are the ones on offer.
		if err := m.enterRepo(msg.target); err != nil {
			return m.Fail(err)
		}
		m.Status = "Cloned into " + msg.target
		m.StatusErr = false
		m.showOutputIfIdle()
		return m, nil

	case ClipboardMsg:
		// The clipboard is only looked at when there is no repository,
		// because that is the only time a clone makes sense.
		if m.Root != "" {
			return m, nil
		}
		address := GitAddress(msg.Address)
		if address == "" {
			return m, nil
		}
		m.ClipAddress = address
		m.Phase = PhaseClipboard
		return m, nil

	case PushDoneMsg:
		m.Busy = false
		if msg.Err != nil {
			return m.Fail(msg.Err)
		}
		m.Status = "Pushed " + m.Current
		m.StatusErr = false
		m.AddOutput("git push", msg.output)
		if m.Phase != PhaseList {
			// The user is on another screen, so the output is not put in
			// front of them and the question about the pull request page
			// is not asked. The address is in the output, which is kept.
			return m.resumePending()
		}
		// A push comes with the address of a pull request page when the
		// remote prints one, and the user is asked whether to open it.
		// The question comes after the output has been read. A push that
		// was asked for while this one was running is not run again.
		if msg.PrURL != "" {
			m.PrURL = msg.PrURL
			m.dropPendingPush()
			m.AfterOutput = AfterPRConfirm
			m.ShowOutput()
			return m, nil
		}
		m.ShowOutput()
		return m.resumePending()

	case BrowserDoneMsg:
		if msg.Err != nil {
			m.Status = "could not open the browser: " + firstLine(msg.Err.Error())
			m.StatusErr = true
			if m.QuitAfterBrowser {
				// The page was not opened, so the picker stays and asks
				// again with the address, rather than leaving with the
				// address lost.
				m.QuitAfterBrowser = false
				m.PrURL = msg.URL
				m.PrChoice = 0
				m.Phase = PhasePRConfirm
			}
			return m, nil
		}
		m.Status = "Opened the pull request page"
		m.StatusErr = false
		if m.QuitAfterBrowser {
			return m, tea.Quit
		}
		return m, nil

	case UpdateDoneMsg:
		m.Updating = false
		if msg.Err != nil {
			m.Status = "the update failed: " + firstLine(msg.Err.Error())
			m.StatusErr = true
			return m, nil
		}
		if !msg.Updated {
			if msg.Version == Version {
				m.Status = "already on the newest build (" + msg.Version + ")"
			} else {
				m.Status = "this build is newer than the published one (" + msg.Version + ")"
			}
			m.StatusErr = false
			return m, nil
		}
		// The new build is in place, so the user is asked whether it
		// should be started now.
		m.Phase = PhaseUpdateConfirm
		m.UpdatedTo = msg.Version
		m.updateChoice = 0
		m.Status = ""
		m.StatusErr = false
		return m, nil

	case SpinnerTickMsg:
		// The spinner only goes on while git is working, so it stops by
		// itself as soon as the work is done.
		if !m.gitBusy() {
			return m, nil
		}
		m.SpinnerFrame = (m.SpinnerFrame + 1) % len(spinnerFrames)
		return m, spinnerTick()

	case tea.KeyMsg:
		return m.HandleKey(msg)
	}
	return m, nil
}

// hasUpstream reports whether a branch can be pulled, which is what the
// branch list knows about it.
func (m Model) hasUpstream(name string) bool {
	for _, branch := range m.Branches {
		if branch.Name == name {
			return branch.Remote || branch.Upstream != ""
		}
	}
	return false
}

// plural is the extra letter a count needs.
func plural(count int) string {
	if count == 1 {
		return ""
	}
	return "s"
}

// addOutput adds what a git command said to the output on screen.
//
// The commands are named as well, because the output of a switch and the
// output of the pull that follows it are shown together and it should be
// clear that both are there.
//
// The text is also kept aside, so that it can be shown again after the
// panel has been closed.
func (m *Model) AddOutput(title string, output string) {
	if output == "" {
		return
	}
	if m.Output != "" {
		m.Output += "\n\n"
	}
	m.Output += output
	if m.OutputTitle == "" {
		m.OutputTitle = title
	} else {
		m.OutputTitle += ", " + title
	}
	m.LastOutput = m.Output
	m.lastOutputTitle = m.OutputTitle
}

// showOutput puts the git output on screen.
func (m *Model) ShowOutput() {
	m.Phase = PhaseOutput
	m.OutputScroll = 0
}

// showOutputIfIdle puts the git output on screen, unless the user is on
// another screen.
//
// A command that finishes while the user is reading the help, or typing a
// commit message, must not pull them out of it. The output is kept, so it
// can be shown with ctrl+o.
func (m *Model) showOutputIfIdle() {
	if m.Phase == PhaseList {
		m.ShowOutput()
	}
}

// enterRepo moves the picker into a repository.
//
// It is used after a clone, so the branches on offer are the ones in the
// repository that was just cloned.
func (m *Model) enterRepo(root string) error {
	branches, err := ListBranches(root)
	if err != nil {
		return err
	}
	m.Root = root
	m.RepoName = RepoLabel(root)
	m.Current = CurrentBranch(root)
	m.Query = ""
	m.Cursor = 0
	m.Offset = 0
	m.SetBranches(branches)
	// The files that were set aside belong to the repository that was left,
	// so they do not come into the one that was just cloned.
	m.Files = nil
	m.FileSelected = map[string]bool{}
	m.FileExcluded = nil
	return nil
}

// fail records a failure that ends the picker.
//
// The picker shows the error in full and waits for a key, and then it exits
// with the exit code git gave. The action that was held back is dropped,
// because the picker is on its way out.
func (m Model) Fail(err error) (tea.Model, tea.Cmd) {
	m.Fatal = fatalError(err)
	m.Phase = PhaseError
	m.Busy = false
	m.Pulling = false
	m.Pending = nil
	return m, nil
}

// fatalError turns an error into the GitError the picker exits with.
//
// A git failure carries its own exit code, which is what the process should
// end with. Anything else is a fault in the picker itself, so it exits 1.
func fatalError(err error) *GitError {
	if gitErr, ok := err.(*GitError); ok {
		return gitErr
	}
	message := err.Error()
	return &GitError{Code: 1, Message: message, Detail: message}
}

// resumePending starts the action that was held back, if there is one.
func (m *Model) resumePending() (tea.Model, tea.Cmd) {
	if m.Pending == nil {
		return *m, nil
	}
	// The output of the command that just finished is on screen and has to
	// be read, so the next one waits for the panel to be closed. Without
	// this the queued command would empty the panel the moment it opened,
	// and the screen would show an empty box with no sign that git is
	// working.
	if m.Phase == PhaseOutput {
		return *m, nil
	}
	action := *m.Pending
	m.Pending = nil
	return m.run(action)
}

// run starts a git action.
func (m *Model) run(action pendingAction) (tea.Model, tea.Cmd) {
	switch action.Kind {
	case actionCommit:
		return m.startCommit(action.message, action.paths, action.oldPaths)
	case actionPush:
		return m.startPush()
	case ActionPull:
		return m.startPull()
	case actionSubmodules:
		return m.startSubmodules()
	default:
		return m.startSwitch(action.Branch, action.newName)
	}
}

// startOrDefer starts a git action, or holds it back while git is already
// working.
func (m *Model) startOrDefer(action pendingAction) (tea.Model, tea.Cmd) {
	if m.gitBusy() {
		if m.Pending != nil {
			// The slot holds one action, so a second one would push the
			// first out without a word. Saying so is better than dropping
			// what was asked for first.
			m.Status = pendingName(m.Pending.Kind) + " is already waiting: let it finish first"
			m.StatusErr = false
			return *m, nil
		}
		m.Pending = &action
		m.Status = "waiting for the current git command to finish..."
		m.StatusErr = false
		return *m, nil
	}
	return m.run(action)
}

// pendingName is what a queued action is called in a message.
func pendingName(kind string) string {
	switch kind {
	case actionCommit:
		return "the commit"
	case actionPush:
		return "the push"
	case ActionPull:
		return "the pull"
	case actionSubmodules:
		return "the submodule update"
	default:
		return "the switch"
	}
}

// dropPendingPush takes a push out of the queue when a question about
// pushing is about to be asked.
//
// The question is that push, so it must not run a second time, and it must
// not run at all when the answer is no.
func (m *Model) dropPendingPush() {
	if m.Pending != nil && m.Pending.Kind == actionPush {
		m.Pending = nil
	}
}

// startSwitch begins the git work for a picked branch.
//
// The picker stays open while it runs, so the work happens as a command and
// the result comes back as a message.
func (m *Model) startSwitch(branch Branch, newName string) (tea.Model, tea.Cmd) {
	m.Busy = true
	m.Status = "switching to " + branch.Name + "..."
	m.StatusErr = false
	m.switchStarted = time.Now()
	m.clearOutput()
	root := m.Root
	action := SwitchAction{Branch: branch, NewName: newName}
	return *m, tea.Batch(SwitchCmd(root, action), spinnerTick())
}

// startCommit commits the selected files.
func (m *Model) startCommit(message string, paths, oldPaths []string) (tea.Model, tea.Cmd) {
	m.Busy = true
	m.Status = "committing..."
	m.StatusErr = false
	m.clearOutput()
	root := m.Root
	return *m, tea.Batch(commitCmd(root, message, paths, oldPaths), spinnerTick())
}

// startPush pushes the current branch.
func (m *Model) startPush() (tea.Model, tea.Cmd) {
	m.Busy = true
	m.Status = "pushing " + m.Current + "..."
	m.StatusErr = false
	m.clearOutput()
	root := m.Root
	return *m, tea.Batch(pushCmd(root), spinnerTick())
}

// startPull pulls the branch that is checked out from its upstream.
//
// It is the same pull the picker makes after a switch, so it goes to the
// same place and the same message says how it went. A branch with no
// upstream has nothing to pull, so the picker says that instead of running
// a command that would fail.
func (m *Model) startPull() (tea.Model, tea.Cmd) {
	if !m.hasUpstream(m.Current) {
		m.Status = m.Current + " has no upstream to pull from"
		m.StatusErr = true
		return *m, nil
	}
	m.Pulling = true
	m.pullStarted = time.Now()
	m.Status = "pulling " + m.Current + "..."
	m.StatusErr = false
	m.clearOutput()
	root := m.Root
	return *m, tea.Batch(PullCmd(root, m.Current), spinnerTick())
}

// startSubmodules brings the submodules of the repository up to date.
//
// The submodules are fetched from their remotes, so it can take a while. The
// picker stays on screen while it runs.
func (m *Model) startSubmodules() (tea.Model, tea.Cmd) {
	m.Busy = true
	m.submoduleStarted = time.Now()
	m.Status = "updating the submodules..."
	m.StatusErr = false
	m.clearOutput()
	root := m.Root
	return *m, tea.Batch(submoduleCmd(root), spinnerTick())
}

// startClone clones a repository into the current directory.
func (m *Model) startClone(address string) (tea.Model, tea.Cmd) {
	m.Busy = true
	m.Status = "cloning " + address + "..."
	m.StatusErr = false
	m.clearOutput()
	dir := m.CloneDir
	return *m, tea.Batch(cloneCmd(address, dir), spinnerTick())
}

// clearOutput empties the output on screen, so that each thing that was
// asked for starts with a clean sheet.
func (m *Model) clearOutput() {
	m.Output = ""
	m.OutputTitle = ""
	m.OutputScroll = 0
	m.AfterOutput = AfterNothing
}

// gitBusy reports whether a git command is running.
func (m Model) gitBusy() bool {
	return m.Busy || m.Pulling
}

// spinnerTick moves the spinner on and asks for the next tick.
//
// The tick goes on for as long as git is working, and stops by itself when
// the work is done.
func spinnerTick() tea.Cmd {
	return tea.Tick(100*time.Millisecond, func(time.Time) tea.Msg {
		return SpinnerTickMsg{}
	})
}

// switchCmd runs the switch, and the new branch when there is one.
//
// The pull is not here: it is the slow part, and it runs afterwards in the
// background so that the picker is usable while it waits.
func SwitchCmd(root string, action SwitchAction) tea.Cmd {
	return func() tea.Msg {
		output, err := switchBranch(action.Branch, root)
		if err != nil {
			return SwitchDoneMsg{Err: err, output: output}
		}
		if action.NewName != "" {
			created, err := createBranch(action.NewName, root)
			if err != nil {
				return SwitchDoneMsg{Branch: action.Branch.Name, Err: err, output: output + created}
			}
			return SwitchDoneMsg{Branch: action.NewName, NewName: action.NewName, output: output + created}
		}
		return SwitchDoneMsg{Branch: action.Branch.Name, output: output}
	}
}

// pullCmd pulls the branch that was just switched to.
func PullCmd(root, branch string) tea.Cmd {
	return func() tea.Msg {
		output, err := pull(root)
		if err != nil {
			return PullDoneMsg{Branch: branch, Err: err, output: output}
		}
		return PullDoneMsg{Branch: branch, output: output}
	}
}

// submoduleCmd updates the submodules.
func submoduleCmd(root string) tea.Cmd {
	return func() tea.Msg {
		output, err := SubmoduleUpdate(root)
		if err != nil {
			return SubmoduleDoneMsg{Err: err, output: output}
		}
		return SubmoduleDoneMsg{output: output}
	}
}

// commitCmd commits the selected files with the message.
func commitCmd(root, message string, paths, oldPaths []string) tea.Cmd {
	return func() tea.Msg {
		output, err := CommitFiles(root, message, paths, oldPaths...)
		if err != nil {
			return CommitDoneMsg{Message: message, Err: err, output: output}
		}
		return CommitDoneMsg{Message: message, Files: len(paths), output: output}
	}
}

// pushCmd pushes the current branch to its upstream.
func pushCmd(root string) tea.Cmd {
	return func() tea.Msg {
		output, err := Push(root)
		if err != nil {
			return PushDoneMsg{Err: err, output: output}
		}
		return PushDoneMsg{output: output, PrURL: PullRequestURL(root, output)}
	}
}

// cloneCmd clones a repository into a directory.
func cloneCmd(address, dir string) tea.Cmd {
	return func() tea.Msg {
		output, err := cloneRepo(address, dir)
		if err != nil {
			return CloneDoneMsg{Err: err, output: output}
		}
		target, _ := CloneTarget(address, dir)
		return CloneDoneMsg{target: target, output: output}
	}
}

// statusFilesCmd lists the files git has changes in.
//
// It runs as a command because git status walks the whole working tree and
// can take a moment on a big repository.
func statusFilesCmd(root string) tea.Cmd {
	return func() tea.Msg {
		files, _, err := StatusFiles(root)
		if err != nil {
			return FilesLoadedMsg{Err: err}
		}
		return FilesLoadedMsg{files: files}
	}
}

// selectedName is the branch the pointer is on.
func (m Model) selectedName() string {
	if len(m.Matches) == 0 {
		return ""
	}
	return m.BranchAt(m.Matches[m.Cursor]).Name
}

// movePage shifts the pointer by a page, stopping at either end.
//
// Paging clamps rather than wrapping even when the list cycles: single-step
// arrows wrapping is handy, but wrapping a screenful at a time throws you
// back to the top of the list for no reason.
func (m *Model) MovePage(direction int) {
	if len(m.Matches) == 0 {
		return
	}
	target := m.Cursor + direction*m.PageRows()
	if target < 0 {
		target = 0
	}
	if target > len(m.Matches)-1 {
		target = len(m.Matches) - 1
	}
	m.Cursor = target
	m.ScrollIntoView()
}

// toggleSort flips between newest first and alphabetical, keeping the pins
// on top and the pointer where it was.
func (m *Model) ToggleSort() {
	selected := m.selectedName()
	if m.SortMode == SortTime {
		m.SortMode = SortName
	} else {
		m.SortMode = SortTime
	}
	SortBranches(m.Branches, m.SortMode)
	m.RebuildLabels()
	m.Refilter()
	m.selectByName(selected)
}

// selectByName puts the pointer back on a named branch.
func (m *Model) selectByName(name string) {
	if name == "" {
		return
	}
	for i := range m.Matches {
		if m.BranchAt(m.Matches[i]).Name == name {
			m.Cursor = i
			m.ScrollIntoView()
			return
		}
	}
}

// controlKeyName maps a control character to the key it stands for.
//
// A console with virtual terminal input enabled hands over the raw control
// byte with no modifier flag attached, so ctrl+n arrives as an ordinary rune
// holding 0x0e. Bubbletea only turns that into the ctrl+n key when the
// console reports the ctrl modifier, so without this the byte lands in the
// search box and quietly filters the list instead of doing anything. That
// also empties the list, which is why the new branch prompt then refuses to
// open: there is nothing left to branch from.
func ControlKeyName(r rune) (string, bool) {
	switch r {
	case 0x00:
		return "ctrl+@", true
	case 0x08:
		return "backspace", true
	case 0x09:
		return "tab", true
	case 0x0a, 0x0d:
		return "enter", true
	case 0x1b:
		return "esc", true
	case 0x1c:
		return "ctrl+\\", true
	case 0x1d:
		return "ctrl+]", true
	case 0x1e:
		return "ctrl+^", true
	case 0x1f:
		return "ctrl+_", true
	case 0x7f:
		return "backspace", true
	}
	if r >= 0x01 && r <= 0x1a {
		// The control characters that stand for a letter, skipping the
		// ones already handled above.
		switch r {
		case 0x09, 0x0a, 0x0d:
			return "", false
		}
		return "ctrl+" + string(rune('a'+r-1)), true
	}
	return "", false
}

// stripControl removes the control characters from text, so that a stray
// byte can never end up in the search box, a branch name or a commit
// message.
func StripControl(text string) string {
	return strings.Map(func(r rune) rune {
		if r < 0x20 || r == 0x7f {
			return -1
		}
		return r
	}, text)
}

// keyName is the name of a key press, with a control character standing in
// for the combination it represents.
//
// Bubbletea reports ctrl+n as the key ctrl+n when the console tells it the
// ctrl modifier is held, and as an ordinary rune holding 0x0e when it does
// not. The second case is what a terminal in virtual terminal input mode
// does, so the combination is worked out here rather than trusted.
func keyName(msg tea.KeyMsg) string {
	if msg.Type == tea.KeyRunes && len(msg.Runes) == 1 {
		if name, ok := ControlKeyName(msg.Runes[0]); ok {
			return name
		}
	}
	return msg.String()
}

// isSpaceKey reports whether the key press was the space bar.
func isSpaceKey(msg tea.KeyMsg) bool {
	if msg.Type == tea.KeyRunes && len(msg.Runes) == 1 && msg.Runes[0] == ' ' {
		return true
	}
	name := msg.String()
	return name == " " || name == "space"
}

// handleKey acts on a key press.
func (m Model) HandleKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch m.Phase {
	case PhaseName:
		return m.HandleNameKey(msg)
	case PhaseNameFix:
		return m.handleNameFixKey(msg)
	case PhaseFiles:
		return m.handleFilesKey(msg)
	case PhaseMessage:
		return m.handleMessageKey(msg)
	case PhasePushConfirm:
		return m.handlePushConfirmKey(msg)
	case PhasePRConfirm:
		return m.handlePRConfirmKey(msg)
	case PhaseError:
		return m.handleErrorKey(msg)
	case PhaseOutput:
		return m.handleOutputKey(msg)
	case PhaseClone:
		return m.handleCloneKey(msg)
	case PhaseClipboard:
		return m.handleClipboardKey(msg)
	case PhaseRemove:
		return m.handleRemoveKey(msg)
	case PhaseHelp:
		return m.handleHelpKey(msg)
	case PhaseUpdateConfirm:
		return m.handleUpdateConfirmKey(msg)
	}
	return m.handleListKey(msg)
}

// handleErrorKey acts on a key press on the error panel.
//
// The error is on screen to be read, so the arrows and the page keys scroll
// it. Only escape and enter leave the panel. The console pastes the
// clipboard when the mouse is clicked in the window, and a stray click
// should not close the panel while the error is being read.
func (m Model) handleErrorKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch keyName(msg) {
	case "esc", "enter":
		return m, tea.Quit
	case "up":
		m.scrollError(-1)
		return m, nil
	case "down":
		m.scrollError(1)
		return m, nil
	case "pgup":
		m.scrollError(-m.ErrorRows())
		return m, nil
	case "pgdown":
		m.scrollError(m.ErrorRows())
		return m, nil
	}
	return m, nil
}

// scrollError moves the error panel by a number of lines.
//
// The position is kept inside the text, so scrolling cannot leave the panel
// empty.
func (m *Model) scrollError(delta int) {
	lines := m.ErrorLines(m.PanelWidth() - 2)
	m.ErrorScroll = ClampScroll(m.ErrorScroll+delta, len(lines), m.ErrorRows())
}

// handleListKey acts on a key press in the branch list.
func (m Model) handleListKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	key := keyName(msg)

	// Escape is the exit key, and it leaves even while git is working.
	// Waiting for a slow command with no way out is the one thing that must
	// never happen.
	if key == "esc" {
		return m, tea.Quit
	}

	switch key {
	case "ctrl+c":
		// Ctrl+C starts a commit: the changed files are listed next. Git
		// will not let two commands touch the index at once, so it waits
		// for the one that is running.
		if m.gitBusy() {
			m.Status = "waiting for the current git command to finish..."
			m.StatusErr = false
			return m, nil
		}
		m.Phase = PhaseFiles
		m.Status = "looking for changes..."
		m.StatusErr = false
		return m, statusFilesCmd(m.Root)
	case "ctrl+p":
		return m.startOrDefer(pendingAction{Kind: actionPush})
	case "ctrl+l":
		// Ctrl+L pulls the branch that is checked out, which is what
		// git pull does in a shell.
		return m.startOrDefer(pendingAction{Kind: ActionPull})
	case "ctrl+s":
		// Ctrl+S brings the submodules up to date, which is what git
		// submodule update does in a shell.
		return m.startOrDefer(pendingAction{Kind: actionSubmodules})
	case "ctrl+r":
		m.ToggleSort()
		return m, nil
	case "ctrl+n":
		if len(m.Matches) > 0 {
			m.Phase = PhaseName
			m.NameBuf = ""
			m.namePos = 0
			m.NameErr = ""
		}
		return m, nil
	case "ctrl+g":
		// Ctrl+G clones a repository into the current directory.
		m.Phase = PhaseClone
		m.CloneBuf = ""
		m.clonePos = 0
		m.Status = ""
		m.StatusErr = false
		return m, nil
	case "?":
		// The question mark opens the help, which lists every key.
		m.Phase = PhaseHelp
		m.HelpScroll = 0
		m.Status = ""
		m.StatusErr = false
		return m, nil
	case "ctrl+o":
		// Ctrl+O shows what git last said, or hides it if it is on
		// screen already.
		return m.toggleOutput()
	case "ctrl+u":
		// Ctrl+U fetches the newest build and puts it in place of the
		// one that is running.
		if m.Updating {
			return m, nil
		}
		// It waits for git to finish, because the new build takes the
		// console over and a command that is still running would be cut
		// short.
		if m.gitBusy() {
			m.Status = "git is still working: the update can wait"
			m.StatusErr = false
			return m, nil
		}
		m.Updating = true
		m.Status = "checking for a newer build..."
		m.StatusErr = false
		return m, updateCmd(Version)
	case "enter":
		if len(m.Matches) > 0 {
			return m.startOrDefer(pendingAction{
				Kind:   actionSwitch,
				Branch: *m.BranchAt(m.Matches[m.Cursor]),
			})
		}
		return m, nil
	case "up":
		if m.Cursor > 0 {
			m.Cursor--
		}
		m.ScrollIntoView()
		return m, nil
	case "down":
		if m.Cursor < len(m.Matches)-1 {
			m.Cursor++
		}
		m.ScrollIntoView()
		return m, nil
	case "pgup":
		m.MovePage(-1)
		return m, nil
	case "pgdown":
		m.MovePage(1)
		return m, nil
	case "backspace":
		if m.Query != "" {
			runes := []rune(m.Query)
			m.Query = string(runes[:len(runes)-1])
			m.Refilter()
			m.ScrollIntoView()
		}
		return m, nil
	}

	// Anything else that is a printable character goes into the search
	// buffer. A control character never does: it is a key press, not text.
	if msg.Type == tea.KeyRunes {
		text := StripControl(string(msg.Runes))
		if text != "" {
			m.Query += text
			m.Refilter()
			m.ScrollIntoView()
		}
	}
	return m, nil
}

// handleNameKey acts on a key press while the new branch name is being typed.
func (m Model) HandleNameKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	key := keyName(msg)

	switch key {
	case "esc":
		// Escape goes back to the list. A second escape leaves.
		m.Phase = PhaseList
		m.NameBuf = ""
		m.namePos = 0
		m.NameErr = ""
		return m, nil
	case "ctrl+c":
		m.Phase = PhaseList
		m.NameBuf = ""
		m.namePos = 0
		m.NameErr = ""
		return m, nil
	case "enter":
		name := strings.TrimSpace(m.NameBuf)
		if name == "" {
			m.NameErr = "a branch name is needed"
			return m, nil
		}
		if err := ValidBranchName(name); err != nil {
			m.NameErr = err.Error()
			// A name git would take is offered rather than the reader
			// being left to work one out, but nothing is created until
			// the offer is accepted.
			if fixed := FixBranchName(name); fixed != "" && fixed != name && ValidBranchName(fixed) == nil {
				m.NameFix = fixed
				m.NameFixChoice = 0
				m.Phase = PhaseNameFix
			}
			return m, nil
		}
		return m.startNewBranch(name)
	case "backspace":
		if m.namePos > 0 {
			runes := []rune(m.NameBuf)
			m.NameBuf = string(runes[:m.namePos-1]) + string(runes[m.namePos:])
			m.namePos--
			m.NameErr = ""
		}
		return m, nil
	case "delete":
		runes := []rune(m.NameBuf)
		if m.namePos < len(runes) {
			m.NameBuf = string(runes[:m.namePos]) + string(runes[m.namePos+1:])
			m.NameErr = ""
		}
		return m, nil
	case "left":
		if m.namePos > 0 {
			m.namePos--
		}
		return m, nil
	case "right":
		if m.namePos < len([]rune(m.NameBuf)) {
			m.namePos++
		}
		return m, nil
	case "home":
		m.namePos = 0
		return m, nil
	case "end":
		m.namePos = len([]rune(m.NameBuf))
		return m, nil
	}

	if msg.Type == tea.KeyRunes || isSpaceKey(msg) {
		// The space bar arrives as its own key rather than as a rune, so
		// it has to be picked out separately or every space in a commit
		// message would be dropped.
		text := " "
		if msg.Type == tea.KeyRunes {
			text = StripControl(string(msg.Runes))
		}
		if text != "" {
			runes := []rune(m.NameBuf)
			m.NameBuf = string(runes[:m.namePos]) + text + string(runes[m.namePos:])
			m.namePos += len([]rune(text))
			m.NameErr = ""
		}
	}
	return m, nil
}

// startNewBranch makes a new branch from the highlighted one.
func (m Model) startNewBranch(name string) (tea.Model, tea.Cmd) {
	m.Phase = PhaseList
	m.NameBuf = ""
	m.namePos = 0
	m.NameErr = ""
	m.NameFix = ""
	m.NameFixChoice = 0
	return m.startOrDefer(pendingAction{
		Kind:    actionSwitch,
		Branch:  *m.BranchAt(m.Matches[m.Cursor]),
		newName: name,
	})
}

// handleNameFixKey acts on a key press while the fixed name is offered.
//
// Yes makes the branch with the fixed name. No, and escape, go back to the
// name box with what was typed still in it, so it can be edited by hand.
func (m Model) handleNameFixKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	back := func() (tea.Model, tea.Cmd) {
		m.Phase = PhaseName
		m.NameFix = ""
		m.NameFixChoice = 0
		return m, nil
	}

	switch keyName(msg) {
	case "esc", "n":
		return back()
	case "y":
		return m.startNewBranch(m.NameFix)
	case "up":
		if m.NameFixChoice > 0 {
			m.NameFixChoice--
		}
		return m, nil
	case "down":
		if m.NameFixChoice < 1 {
			m.NameFixChoice++
		}
		return m, nil
	case "enter":
		if m.NameFixChoice == 0 {
			return m.startNewBranch(m.NameFix)
		}
		return back()
	}
	return m, nil
}

// handleFilesKey acts on a key press while the files for a commit are being
// chosen.
func (m Model) handleFilesKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	key := keyName(msg)

	switch key {
	case "esc", "ctrl+c":
		m.Phase = PhaseList
		m.Files = nil
		m.FileSelected = map[string]bool{}
		return m, nil
	case "enter":
		paths := m.SelectedPaths()
		if len(paths) == 0 {
			m.Status = "select at least one file"
			m.StatusErr = true
			return m, nil
		}
		m.Phase = PhaseMessage
		m.MessageBuf = ""
		m.MessagePos = 0
		m.HistoryIndex = -1
		m.Status = ""
		m.StatusErr = false
		return m, nil
	case "up":
		if m.fileCursor > 0 {
			m.fileCursor--
		}
		m.scrollFilesIntoView()
		return m, nil
	case "down":
		if m.fileCursor < len(m.Files)-1 {
			m.fileCursor++
		}
		m.scrollFilesIntoView()
		return m, nil
	case "pgup":
		m.moveFilePage(-1)
		return m, nil
	case "pgdown":
		m.moveFilePage(1)
		return m, nil
	case "ctrl+a":
		m.selectAllFiles()
		return m, nil
	case "ctrl+t":
		m.invertFileSelection()
		return m, nil
	case "ctrl+e", "ctrl+i":
		return m.toggleExcludeFile()
	}

	if isSpaceKey(msg) && len(m.Files) > 0 {
		path := m.Files[m.fileCursor].Path
		if _, excluded := m.excludedFile(path); excluded {
			// An excluded file is not going in the commit, so it
			// cannot be ticked. Ctrl+E brings it back.
			m.Status = path + " is excluded: ctrl+e brings it back"
			m.StatusErr = false
			return m, nil
		}
		if m.FileSelected[path] {
			delete(m.FileSelected, path)
		} else {
			m.FileSelected[path] = true
		}
		return m, nil
	}
	return m, nil
}

// toggleExcludeFile puts the file the pointer is on into the .gitignore of
// the repository, or takes it out again.
//
// The file stays on the list either way. An excluded file is drawn in red
// and is never ticked, so that it is clear it is not going in the commit.
//
// Ctrl+I does the same thing. A terminal sends it as the tab character, so
// it only arrives under its own name on Windows, where the console reader
// can tell the two apart.
func (m Model) toggleExcludeFile() (tea.Model, tea.Cmd) {
	if len(m.Files) == 0 {
		return m, nil
	}
	file := m.Files[m.fileCursor]
	path := file.Path

	if _, excluded := m.excludedFile(path); excluded {
		// Bring it back into the commit.
		if err := RemoveFromGitignore(m.Root, path); err != nil {
			m.Status = "could not bring it back: " + firstLine(err.Error())
			m.StatusErr = true
			return m, nil
		}
		m.FileExcluded = removeFile(m.FileExcluded, path)
		delete(m.FileSelected, path)
		m.Status = path + " is back in the commit"
		m.StatusErr = false
		return m, nil
	}

	if err := AddToGitignore(m.Root, path); err != nil {
		m.Status = "could not exclude it: " + firstLine(err.Error())
		m.StatusErr = true
		return m, nil
	}
	m.FileExcluded = append(m.FileExcluded, file)
	delete(m.FileSelected, path)
	if file.Code == "??" {
		m.Status = path + " is now excluded"
	} else {
		// Git only ignores the files it is not tracking, so a file that
		// is in the repository stays in it.
		m.Status = path + " is tracked: it stays in git"
	}
	m.StatusErr = false
	return m, nil
}

// excludedFile tells whether the path has been set aside.
func (m Model) excludedFile(path string) (FileStatus, bool) {
	for _, file := range m.FileExcluded {
		if file.Path == path {
			return file, true
		}
	}
	return FileStatus{}, false
}

// removeFile takes a path out of a list of files.
func removeFile(files []FileStatus, path string) []FileStatus {
	kept := files[:0]
	for _, file := range files {
		if file.Path != path {
			kept = append(kept, file)
		}
	}
	return kept
}

// WithExcluded puts the files that were set aside back on the list.
//
// Git does not report a file it is ignoring, so a file that was excluded
// is not in the list git gave. It is put back, so that it can be seen and
// brought back with ctrl+e.
func WithExcluded(files, excluded []FileStatus) []FileStatus {
	if len(excluded) == 0 {
		return files
	}
	known := make(map[string]bool, len(files))
	for _, file := range files {
		known[file.Path] = true
	}
	for _, file := range excluded {
		if !known[file.Path] {
			files = append(files, file)
		}
	}
	return files
}

// handleMessageKey acts on a key press while the commit message is being
// typed.
func (m Model) handleMessageKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	key := keyName(msg)

	switch key {
	case "esc":
		m.Phase = PhaseFiles
		m.MessageBuf = ""
		m.MessagePos = 0
		return m, nil
	case "ctrl+c":
		m.Phase = PhaseList
		m.MessageBuf = ""
		m.MessagePos = 0
		m.Files = nil
		m.FileSelected = map[string]bool{}
		return m, nil
	case "ctrl+j":
		// Ctrl+Enter finishes the message. A terminal sends it as
		// ctrl+j, because it is the same byte, and the console reader
		// maps it onto the same key, so one name covers both.
		return m.commitMessage()
	case "enter":
		// Enter adds a line to the message, so a message of more than
		// one line can be written.
		m.MessageBuf, m.MessagePos = InsertText(m.MessageBuf, m.MessagePos, "\n")
		m.HistoryIndex = -1
		return m, nil
	case "backspace":
		m.MessageBuf, m.MessagePos = DeleteBack(m.MessageBuf, m.MessagePos)
		m.HistoryIndex = -1
		return m, nil
	case "delete":
		m.MessageBuf, m.MessagePos = DeleteForward(m.MessageBuf, m.MessagePos)
		m.HistoryIndex = -1
		return m, nil
	case "left":
		if m.MessagePos > 0 {
			m.MessagePos--
		}
		return m, nil
	case "right":
		if m.MessagePos < len([]rune(m.MessageBuf)) {
			m.MessagePos++
		}
		return m, nil
	case "home":
		m.MessagePos = CaretLineStart(m.MessageBuf, m.MessagePos)
		return m, nil
	case "end":
		m.MessagePos = CaretLineEnd(m.MessageBuf, m.MessagePos)
		return m, nil
	case "up":
		// The caret moves a line up, so a message of more than one line
		// can be worked through.
		m.MessagePos = MoveCaretLine(m.MessageBuf, m.MessagePos, -1)
		return m, nil
	case "down":
		m.MessagePos = MoveCaretLine(m.MessageBuf, m.MessagePos, 1)
		return m, nil
	case "ctrl+p":
		// The saved messages are walked with ctrl+p and ctrl+n, because
		// the up and down keys move the caret.
		m.recallHistory(1)
		return m, nil
	case "ctrl+n":
		m.recallHistory(-1)
		return m, nil
	}

	if msg.Type == tea.KeyRunes || isSpaceKey(msg) {
		// The space bar arrives as its own key rather than as a rune, so
		// it has to be picked out separately or every space in a commit
		// message would be dropped.
		text := " "
		if msg.Type == tea.KeyRunes {
			text = StripControl(string(msg.Runes))
		}
		if text != "" {
			m.MessageBuf, m.MessagePos = InsertText(m.MessageBuf, m.MessagePos, text)
			// Typing means the history is no longer being browsed.
			m.HistoryIndex = -1
		}
	}
	return m, nil
}

// commitMessage commits the selected files with the message that was typed.
//
// The message is remembered before the commit runs, so a commit that fails
// does not lose it.
func (m Model) commitMessage() (tea.Model, tea.Cmd) {
	message := strings.TrimSpace(m.MessageBuf)
	if message == "" {
		m.Status = "a commit message is needed"
		m.StatusErr = true
		return m, nil
	}
	paths := m.SelectedPaths()
	if len(paths) == 0 {
		m.Phase = PhaseFiles
		m.Status = "select at least one file"
		m.StatusErr = true
		return m, nil
	}
	m.History = RememberMessage(m.History, message)
	_ = SaveHistory(m.History)
	m.Phase = PhaseList
	m.MessageBuf = ""
	m.MessagePos = 0
	m.Files = nil
	m.FileSelected = map[string]bool{}
	return m.startOrDefer(pendingAction{
		Kind:     actionCommit,
		message:  message,
		paths:    paths,
		oldPaths: m.SelectedOldPaths(),
	})
}

// handleOutputKey acts on a key press while the git output is on screen.
//
// The output scrolls, and escape closes it. What happens after that depends
// on what was being done, so it is kept for the closing.
func (m Model) handleOutputKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	key := keyName(msg)

	switch key {
	case "esc", "ctrl+o":
		return m.closeOutput()
	case "up":
		m.scrollOutput(-1)
		return m, nil
	case "down":
		m.scrollOutput(1)
		return m, nil
	case "pgup":
		m.scrollOutput(-m.OutputRows())
		return m, nil
	case "pgdown":
		m.scrollOutput(m.OutputRows())
		return m, nil
	}
	return m, nil
}

// scrollOutput moves the output panel by a number of lines.
//
// The position is kept inside the text, so scrolling cannot leave the panel
// empty.
func (m *Model) scrollOutput(delta int) {
	lines := m.OutputLines(m.PanelWidth() - 2)
	m.OutputScroll = ClampScroll(m.OutputScroll+delta, len(lines), m.OutputRows())
}

// closeOutput puts the output panel away.
//
// What happens after that depends on what was being done, so it is kept for
// the closing.
func (m Model) closeOutput() (tea.Model, tea.Cmd) {
	m.Phase = PhaseList
	step := m.AfterOutput
	m.AfterOutput = AfterNothing
	m.Output = ""
	m.OutputTitle = ""
	switch step {
	case AfterPushConfirm:
		m.Phase = PhasePushConfirm
		m.PushChoice = 0
		return m, nil
	case AfterPRConfirm:
		m.Phase = PhasePRConfirm
		m.PrChoice = 0
		return m, nil
	}
	return m.resumePending()
}

// toggleOutput shows what git last said, or puts it away when it is on
// screen already.
//
// The text is kept after the panel is closed, so it can be read again
// without running the command once more.
func (m Model) toggleOutput() (tea.Model, tea.Cmd) {
	if m.Phase == PhaseOutput {
		return m.closeOutput()
	}
	if m.LastOutput == "" {
		m.Status = "nothing from git yet"
		m.StatusErr = false
		return m, nil
	}
	m.Output = m.LastOutput
	m.OutputTitle = m.lastOutputTitle
	m.ShowOutput()
	return m, nil
}

// handleCloneKey acts on a key press while the clone address is being
// typed.
func (m Model) handleCloneKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	key := keyName(msg)

	switch key {
	case "esc":
		m.Phase = PhaseList
		m.CloneBuf = ""
		m.clonePos = 0
		return m, nil
	case "enter":
		address := strings.TrimSpace(m.CloneBuf)
		if address == "" {
			m.Status = "a repository address is needed"
			m.StatusErr = true
			return m, nil
		}
		// A folder that is already there has to go before a fresh clone,
		// and that is worth asking about.
		target, ok := CloneTarget(address, m.CloneDir)
		if ok && PathExists(target) {
			m.CloneAddress = address
			m.RemoveTarget = target
			m.Phase = PhaseRemove
			return m, nil
		}
		if m.gitBusy() {
			m.Status = "waiting for the current git command to finish..."
			m.StatusErr = false
			return m, nil
		}
		m.CloneBuf = ""
		m.clonePos = 0
		// The clone runs in the background, so the picker goes back to the
		// list. The address box would show nothing happening, and a second
		// enter would start a second clone.
		m.Phase = PhaseList
		return m.startClone(address)
	case "backspace":
		runes := []rune(m.CloneBuf)
		if m.clonePos > 0 {
			m.CloneBuf = string(runes[:m.clonePos-1]) + string(runes[m.clonePos:])
			m.clonePos--
		}
		return m, nil
	}

	if msg.Type == tea.KeyRunes || isSpaceKey(msg) {
		text := " "
		if msg.Type == tea.KeyRunes {
			text = StripControl(string(msg.Runes))
		}
		if text != "" {
			runes := []rune(m.CloneBuf)
			m.CloneBuf = string(runes[:m.clonePos]) + text + string(runes[m.clonePos:])
			m.clonePos += len([]rune(text))
		}
	}
	return m, nil
}

// handleClipboardKey acts on a key press while the clone found on the
// clipboard is being offered.
//
// The pointer starts on yes, because the address on the clipboard is
// usually there to be used.
func (m Model) handleClipboardKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	key := keyName(msg)

	switch key {
	case "esc", "n":
		m.Phase = PhaseList
		m.ClipAddress = ""
		return m, nil
	case "y", "enter":
		address := m.ClipAddress
		m.ClipAddress = ""
		m.Phase = PhaseList
		target, ok := CloneTarget(address, m.CloneDir)
		if ok && PathExists(target) {
			m.CloneAddress = address
			m.RemoveTarget = target
			m.Phase = PhaseRemove
			return m, nil
		}
		return m.startClone(address)
	}
	return m, nil
}

// handleRemoveKey acts on a key press while the question about an existing
// folder is on screen.
//
// The pointer starts on yes, because a fresh clone is what was asked for.
// Saying no goes back to the address, which is still there.
func (m Model) handleRemoveKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	key := keyName(msg)

	switch key {
	case "esc", "n":
		m.Phase = PhaseClone
		m.CloneBuf = m.CloneAddress
		m.clonePos = len([]rune(m.CloneBuf))
		m.RemoveTarget = ""
		return m, nil
	case "y", "enter":
		target := m.RemoveTarget
		m.RemoveTarget = ""
		m.Phase = PhaseList
		if err := os.RemoveAll(target); err != nil {
			return m.Fail(err)
		}
		return m.startClone(m.CloneAddress)
	}
	return m, nil
}

// recallHistory walks the saved messages.
//
// The history is newest first, so a step of +1 moves towards the older
// messages and a step of -1 moves back towards the newer ones and finally
// to an empty message.
func (m *Model) recallHistory(step int) {
	if len(m.History) == 0 {
		return
	}
	index := m.HistoryIndex + step
	if index < -1 {
		index = -1
	}
	if index >= len(m.History) {
		index = len(m.History) - 1
	}
	m.HistoryIndex = index
	if index < 0 {
		m.MessageBuf = ""
		m.MessagePos = 0
		return
	}
	m.MessageBuf = m.History[index]
	m.MessagePos = len([]rune(m.MessageBuf))
}

// handlePushConfirmKey acts on a key press while the push question is on
// screen.
//
// The pointer starts on yes, because the usual reason for asking is that the
// commit should go out. Escape and n leave it alone.
func (m Model) handlePushConfirmKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	key := keyName(msg)

	switch key {
	case "esc", "n":
		m.Phase = PhaseList
		m.PushChoice = 0
		return m.resumePending()
	case "y":
		m.Phase = PhaseList
		m.PushChoice = 0
		return m.startOrDefer(pendingAction{Kind: actionPush})
	case "up":
		if m.PushChoice > 0 {
			m.PushChoice--
		}
		return m, nil
	case "down":
		if m.PushChoice < 1 {
			m.PushChoice++
		}
		return m, nil
	case "enter":
		push := m.PushChoice == 0
		m.Phase = PhaseList
		m.PushChoice = 0
		if push {
			return m.startOrDefer(pendingAction{Kind: actionPush})
		}
		return m.resumePending()
	}
	return m, nil
}

// handlePRConfirmKey acts on a key press while the pull request question is
// on screen.
//
// The pointer starts on yes, because the page is the point of the push.
// Escape and n leave it alone.
func (m Model) handlePRConfirmKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	key := keyName(msg)

	switch key {
	case "esc", "n":
		m.Phase = PhaseList
		m.PrURL = ""
		m.PrChoice = 0
		return m.resumePending()
	case "y":
		return m.openPullRequest()
	case "up":
		if m.PrChoice > 0 {
			m.PrChoice--
		}
		return m, nil
	case "down":
		if m.PrChoice < 1 {
			m.PrChoice++
		}
		return m, nil
	case "enter":
		if m.PrChoice == 0 {
			return m.openPullRequest()
		}
		m.Phase = PhaseList
		m.PrURL = ""
		m.PrChoice = 0
		return m.resumePending()
	}
	return m, nil
}

// openPullRequest opens the page and leaves the picker.
//
// The page is what the push was for, so once it is open there is nothing
// left to do in the picker and it leaves. If the browser could not be
// started the reason is shown and the picker stays, because the page was
// not opened and leaving would lose the address.
func (m Model) openPullRequest() (tea.Model, tea.Cmd) {
	address := m.PrURL
	m.Phase = PhaseList
	m.PrURL = ""
	m.PrChoice = 0
	m.Status = "opening the pull request page..."
	m.StatusErr = false
	m.QuitAfterBrowser = true
	return m, openURLCmd(address)
}

// openURLCmd opens an address in the default browser.
//
// It runs as a command so the picker does not freeze while the browser
// starts.
func openURLCmd(address string) tea.Cmd {
	return func() tea.Msg {
		if err := OpenBrowser(address); err != nil {
			return BrowserDoneMsg{URL: address, Err: err}
		}
		return BrowserDoneMsg{URL: address}
	}
}

// outputRows is how many lines of output fit on the screen.
//
// The panel has a heading, a blank line under it, a rule at the bottom and
// the hint below that.
func (m Model) OutputRows() int {
	rows := m.Height - 4
	if rows < 1 {
		rows = 1
	}
	return rows
}

// outputLines is the git output, wrapped to the width.
func (m Model) OutputLines(width int) []string {
	var lines []string
	for _, line := range strings.Split(m.Output, "\n") {
		lines = append(lines, wrapText(line, width)...)
	}
	return lines
}

// selectedPaths are the files that are ticked.
func (m Model) SelectedPaths() []string {
	var paths []string
	for _, file := range m.Files {
		if _, excluded := m.excludedFile(file.Path); excluded {
			continue
		}
		if m.FileSelected[file.Path] {
			paths = append(paths, file.Path)
		}
	}
	return paths
}

// SelectedOldPaths are the paths that the ticked files had before they were
// renamed or copied.
//
// They are named in the commit as well, so that the deletion of the old file
// goes in with the new one.
func (m Model) SelectedOldPaths() []string {
	var paths []string
	for _, file := range m.Files {
		if _, excluded := m.excludedFile(file.Path); excluded {
			continue
		}
		if m.FileSelected[file.Path] && file.OldPath != "" {
			paths = append(paths, file.OldPath)
		}
	}
	return paths
}

// selectAllFiles ticks every file, so the whole lot can be committed in
// one go.
func (m *Model) selectAllFiles() {
	if len(m.Files) == 0 {
		return
	}
	if m.FileSelected == nil {
		m.FileSelected = map[string]bool{}
	}
	for _, file := range m.Files {
		if _, excluded := m.excludedFile(file.Path); excluded {
			// An excluded file is not going in the commit.
			continue
		}
		m.FileSelected[file.Path] = true
	}
}

// invertFileSelection turns the ticks off and the unticks on, so a file
// that was picked by mistake can be left out of the commit.
func (m *Model) invertFileSelection() {
	if len(m.Files) == 0 {
		return
	}
	if m.FileSelected == nil {
		m.FileSelected = map[string]bool{}
	}
	for _, file := range m.Files {
		if _, excluded := m.excludedFile(file.Path); excluded {
			// An excluded file is not going in the commit.
			continue
		}
		if m.FileSelected[file.Path] {
			delete(m.FileSelected, file.Path)
		} else {
			m.FileSelected[file.Path] = true
		}
	}
}

// fileColumnWidth is the width of the path column, so the file names line
// up down the list.
func (m Model) FileColumnWidth() int {
	width := 0
	for _, file := range m.Files {
		if w := DisplayWidth(file.Path); w > width {
			width = w
		}
	}
	limit := m.Width - 12
	if limit < 8 {
		limit = 8
	}
	if width > limit {
		width = limit
	}
	return width
}

// fileRows is how many rows the file list may occupy.
// fileRows is the number of file rows that fit on the screen.
//
// The header and the count take a row each, and the hint takes one row or
// two, so the number of rows depends on how wide the window is.
func (m Model) fileRows() int {
	rows := m.Height - 2 - len(FilesInstructionLines(m.Width))
	if rows < 1 {
		rows = 1
	}
	return rows
}

// scrollFilesIntoView moves the file window so the pointer is visible.
func (m *Model) scrollFilesIntoView() {
	rows := m.fileRows()
	if m.fileCursor < m.fileOffset {
		m.fileOffset = m.fileCursor
	}
	if m.fileCursor >= m.fileOffset+rows {
		m.fileOffset = m.fileCursor - rows + 1
	}
	if m.fileOffset < 0 {
		m.fileOffset = 0
	}
}

// moveFilePage shifts the file pointer by a page, stopping at either end.
func (m *Model) moveFilePage(direction int) {
	if len(m.Files) == 0 {
		return
	}
	rows := m.fileRows() - 1
	if rows < 1 {
		rows = 1
	}
	target := m.fileCursor + direction*rows
	if target < 0 {
		target = 0
	}
	if target > len(m.Files)-1 {
		target = len(m.Files) - 1
	}
	m.fileCursor = target
	m.scrollFilesIntoView()
}

// View draws the picker.
func (m Model) View() string {
	switch m.Phase {
	case PhaseName:
		return m.viewName()
	case PhaseNameFix:
		return m.viewNameFix()
	case PhaseFiles:
		return m.viewFiles()
	case PhaseMessage:
		return m.viewMessage()
	case PhasePushConfirm:
		return m.viewPushConfirm()
	case PhasePRConfirm:
		return m.ViewPRConfirm()
	case PhaseError:
		return m.ViewError()
	case PhaseOutput:
		return m.ViewOutput()
	case PhaseHelp:
		return m.viewHelp()
	case PhaseUpdateConfirm:
		return m.viewUpdateConfirm()
	case PhaseClone:
		return m.viewClone()
	case PhaseClipboard:
		return m.viewClipboard()
	case PhaseRemove:
		return m.viewRemove()
	}
	return m.viewList()
}

// questionLine draws the question the picker is waiting for an answer to.
//
// The picker has stopped and is waiting, so the question is drawn in a
// colour that nothing else on the screen is drawn in.
func questionLine(repoName, question string) string {
	line := "  "
	if repoName != "" {
		line += repoName + "  "
	}
	return line + styleQuestion.Render(question) + "\n"
}

// viewPushConfirm asks whether the commit should be pushed.
func (m Model) viewPushConfirm() string {
	var b strings.Builder

	question := "Push " + m.Current + "?"
	if upstream := m.upstreamFor(m.Current); upstream != "" {
		question = "Push " + m.Current + " to " + upstream + "?"
	}
	b.WriteString(questionLine(m.RepoName, question))

	yes := "  yes"
	no := "  no"
	if m.PushChoice == 0 {
		yes = Pointer + " yes"
	} else {
		no = Pointer + " no"
	}
	b.WriteString(yes + "\n")
	b.WriteString(no + "\n")
	b.WriteString(styleInfo.Render("y or n, enter to choose, esc to skip"))
	return b.String()
}

// viewPRConfirm asks whether the pull request page should be opened.
func (m Model) ViewPRConfirm() string {
	var b strings.Builder

	b.WriteString(questionLine(m.RepoName, "Open the pull request page?"))

	yes := "  yes"
	no := "  no"
	if m.PrChoice == 0 {
		yes = Pointer + " yes"
	} else {
		no = Pointer + " no"
	}
	b.WriteString(yes + "\n")
	b.WriteString(no + "\n")

	// The address is shown so it is clear where the browser is going.
	width := m.Width
	if width < 20 {
		width = 20
	}
	b.WriteString(FitWidth(m.PrURL, width) + "\n")

	b.WriteString(styleInfo.Render("y or n, enter to choose, esc to skip"))
	return b.String()
}

// viewOutput draws what git said.
//
// The output is usually longer than the screen, so it scrolls, and the
// position is shown at the bottom.
func (m Model) ViewOutput() string {
	var b strings.Builder

	header := m.OutputTitle
	if header == "" {
		header = "git output"
	}
	if m.RepoName != "" {
		header = m.RepoName + "  " + header
	}
	b.WriteString("  " + FitWidth(header, m.PanelWidth()) + "\n\n")

	width := m.PanelWidth()
	lines := m.OutputLines(width - 2)
	rows := m.OutputRows()

	start := ClampScroll(m.OutputScroll, len(lines), rows)
	end := start + rows
	if end > len(lines) {
		end = len(lines)
	}
	for _, line := range lines[start:end] {
		b.WriteString(styleBorder.Render(Vertical+" ") + padToWidth(line, width-2) + "\n")
	}
	b.WriteString(panelBottom(width) + "\n")

	position := ScrollPosition(start, len(lines), rows)
	b.WriteString(styleInfo.Render("esc closes the output, arrows scroll (" + position + ")"))
	return b.String()
}

// viewClone draws the prompt for the address of a repository to clone.
func (m Model) viewClone() string {
	var b strings.Builder

	message := "Clone:"
	if m.RepoName != "" {
		message = m.RepoName + "  " + message
	}
	b.WriteString("  " + message + "\n")
	b.WriteString(Pointer + " " + withCursor(m.CloneBuf, m.clonePos) + "\n")

	// The command that will run is shown, so there is no doubt about
	// what is about to happen.
	width := m.PanelWidth()
	b.WriteString(panelRule(width, "will run") + "\n")

	command := "git clone " + strings.TrimSpace(m.CloneBuf)
	if strings.TrimSpace(m.CloneBuf) == "" {
		command = "git clone <address>"
	}
	b.WriteString(styleBorder.Render(Vertical+" ") + styleCmd.Render(padToWidth(FitWidth(command, width-2), width-2)) + "\n")

	b.WriteString(styleInfo.Render("enter to clone, esc to cancel"))
	return b.String()
}

// viewClipboard asks whether the repository on the clipboard should be
// cloned.
func (m Model) viewClipboard() string {
	var b strings.Builder

	b.WriteString(questionLine(m.RepoName, "Clone "+RepoFolder(m.ClipAddress)+"?"))
	b.WriteString(Pointer + " yes\n")
	b.WriteString("  no\n")

	width := m.PanelWidth()
	b.WriteString(FitWidth("git clone "+m.ClipAddress, width) + "\n")

	b.WriteString(styleInfo.Render("y or enter for yes, n or esc for no"))
	return b.String()
}

// viewRemove asks whether a folder that is in the way should be removed.
func (m Model) viewRemove() string {
	var b strings.Builder

	b.WriteString(questionLine(m.RepoName, "Remove "+m.RemoveTarget+" and clone again?"))
	b.WriteString(Pointer + " yes\n")
	b.WriteString("  no\n")

	width := m.PanelWidth()
	b.WriteString(FitWidth("the folder is removed and the clone is made again", width) + "\n")

	b.WriteString(styleInfo.Render("y or enter for yes, n or esc for no"))
	return b.String()
}

// panelWidth is the width the panels are drawn at.
func (m Model) PanelWidth() int {
	width := m.Width
	if width < MinPanelWidth {
		width = MinPanelWidth
	}
	return width
}

// upstreamFor is the remote branch a local branch tracks, or "" when it has
// none.
func (m Model) upstreamFor(name string) string {
	for _, branch := range m.Branches {
		if branch.Name == name {
			return branch.Upstream
		}
	}
	return ""
}

// viewError draws a fatal error.
//
// The same text is written to stderr when the program exits, so this is for
// reading rather than for catching. The error is usually longer than the
// screen, so it scrolls.
func (m Model) ViewError() string {
	var b strings.Builder

	head := "git failed"
	if m.Fatal != nil {
		head = m.Fatal.Message
	}
	if m.RepoName != "" {
		head = m.RepoName + "  " + head
	}
	b.WriteString(styleError.Render("! "+head) + "\n\n")

	width := m.Width
	if width < MinPanelWidth {
		width = MinPanelWidth
	}

	b.WriteString(panelRule(width, "error") + "\n")

	lines := m.ErrorLines(width - 2)
	rows := m.ErrorRows()
	start := ClampScroll(m.ErrorScroll, len(lines), rows)
	end := start + rows
	if end > len(lines) {
		end = len(lines)
	}
	for _, line := range lines[start:end] {
		b.WriteString(styleBorder.Render(Vertical+" ") + padToWidth(line, width-2) + "\n")
	}
	b.WriteString(panelBottom(width) + "\n")

	position := ScrollPosition(start, len(lines), rows)
	b.WriteString(styleInfo.Render("esc exits, arrows scroll (" + position + ")"))
	return b.String()
}

// errorRows is how many lines of the error fit on the screen.
//
// The panel has a heading, a blank line, a rule above and below the text
// and the hint under it.
func (m Model) ErrorRows() int {
	rows := m.Height - 5
	if rows < 1 {
		rows = 1
	}
	return rows
}

// errorLines are the lines of the error.
//
// A long line is wrapped rather than cut, so the whole error is on screen.
// The panel scrolls through them, so nothing is left out.
func (m Model) ErrorLines(width int) []string {
	if width < 8 {
		width = 8
	}

	detail := ""
	if m.Fatal != nil {
		detail = m.Fatal.Detail
	}
	if detail == "" {
		detail = "no further detail"
	}

	var lines []string
	for _, line := range strings.Split(detail, "\n") {
		lines = append(lines, wrapText(line, width)...)
	}
	return lines
}

// wrapText breaks a line into pieces that fit the width.
//
// The cut is on cell boundaries rather than on word boundaries, so the
// indented output git writes keeps its shape.
func wrapText(text string, width int) []string {
	if DisplayWidth(text) <= width {
		return []string{text}
	}

	var lines []string
	var current strings.Builder
	used := 0
	for _, r := range text {
		size := runeWidth(r)
		if used+size > width {
			lines = append(lines, current.String())
			current.Reset()
			used = 0
		}
		current.WriteRune(r)
		used += size
	}
	if current.Len() > 0 {
		lines = append(lines, current.String())
	}
	return lines
}

// viewList draws the branch list.
func (m Model) viewList() string {
	var b strings.Builder

	// The message line carries the repository folder name.
	message := "Switch to branch:"
	if m.Root == "" {
		// There is no repository, so there is no branch to switch to.
		message = "No repository here:"
	}
	if m.RepoName != "" {
		message = m.RepoName + "  " + message
	}
	b.WriteString("  " + message + "\n")

	// The search line: whatever has been typed, and the live readout of
	// where the pointer sits.
	b.WriteString("  " + m.Query)
	b.WriteString(styleInfo.Render("  ["))
	b.WriteString(styleInfo.Render(fmt.Sprintf("%d/%d", m.Cursor+1, len(m.Matches))))
	b.WriteString(styleInfo.Render("]  sort: " + m.SortMode))
	if len(m.Matches) != len(m.Branches) {
		b.WriteString(styleInfo.Render(fmt.Sprintf("  (%d of %d match)", len(m.Matches), len(m.Branches))))
	}
	if m.fetchMsg != "" {
		b.WriteString(styleInfo.Render("  " + m.fetchMsg))
	}
	if m.Status != "" {
		style := styleGood
		if m.StatusErr {
			style = styleError
		}
		text := m.Status
		if m.gitBusy() {
			// The spinner shows that git is still working, so the wait
			// does not look like a hang.
			text = spinnerFrames[m.SpinnerFrame] + " " + text
		}
		b.WriteString(style.Render("  " + text))
	}
	b.WriteString("\n")

	// The list.
	//
	// Empty rows are written for the branches that do not fit, so the list
	// always takes the full height and the panel below it stays anchored to
	// the bottom of the screen.
	rows := m.listRows()
	for i := 0; i < rows; i++ {
		index := m.Offset + i
		if index >= len(m.Matches) {
			// With no repository there is nothing to list, so the way
			// to get one is said instead.
			if i == 0 && m.Root == "" {
				b.WriteString("  " + styleInfo.Render("ctrl+g clones a repository into this folder") + "\n")
				continue
			}
			b.WriteString("\n")
			continue
		}
		entry := m.Matches[index]
		prefix := "  "
		if index == m.Cursor {
			prefix = Pointer + " "
		}
		b.WriteString(prefix + StyleLabel(m.BranchAt(entry).Name, m.Labels[entry.Index], entry.indices, index == m.Cursor))
		b.WriteString("\n")
	}

	// The command panel.
	for _, line := range m.PanelLines() {
		b.WriteString(line + "\n")
	}

	// The instructions.
	//
	// The hint is wrapped onto two or three lines rather than being cut
	// short, so the list gives up the rows it needs.
	hints := InstructionLines(m.Width)
	for i, hint := range hints {
		if i == len(hints)-1 {
			b.WriteString(styleInfo.Render(hint))
			break
		}
		b.WriteString(styleInfo.Render(hint) + "\n")
	}
	return b.String()
}

// viewFiles draws the file selection for a commit.
func (m Model) viewFiles() string {
	var b strings.Builder

	message := "Select files to commit:"
	if m.RepoName != "" {
		message = m.RepoName + "  " + message
	}
	b.WriteString("  " + message + "\n")

	b.WriteString("  ")
	b.WriteString(styleInfo.Render("["))
	b.WriteString(styleInfo.Render(fmt.Sprintf("%d/%d", m.fileCursor+1, len(m.Files))))
	b.WriteString(styleInfo.Render(fmt.Sprintf("]  %d selected", len(m.SelectedPaths()))))
	if m.Status != "" {
		style := styleGood
		if m.StatusErr {
			style = styleError
		}
		b.WriteString(style.Render("  " + m.Status))
	}
	b.WriteString("\n")

	rows := m.fileRows()
	for i := 0; i < rows; i++ {
		index := m.fileOffset + i
		if index >= len(m.Files) {
			b.WriteString("\n")
			continue
		}
		file := m.Files[index]
		prefix := "  "
		if index == m.fileCursor {
			prefix = Pointer + " "
		}
		b.WriteString(prefix + m.fileLabel(file) + "\n")
	}

	hints := FilesInstructionLines(m.Width)
	for i, hint := range hints {
		if i == len(hints)-1 {
			b.WriteString(styleInfo.Render(hint))
			break
		}
		b.WriteString(styleInfo.Render(hint) + "\n")
	}
	return b.String()
}

// fileLabel renders one row of the file list.
func (m Model) fileLabel(file FileStatus) string {
	if _, excluded := m.excludedFile(file.Path); excluded {
		// An excluded file is drawn in red, so that it stands out from
		// the ones going in the commit.
		return styleExcluded.Render("[-] " + file.Code + " " + padToWidth(file.Path, m.FileWidth))
	}
	mark := "[ ]"
	if m.FileSelected[file.Path] {
		mark = styleChecked.Render("[x]")
	}
	return mark + " " + file.Code + " " + padToWidth(file.Path, m.FileWidth)
}

// viewMessage draws the commit message box.
//
// The message can be more than one line, so the box holds as many lines as
// there is room for and scrolls to keep the caret on screen.
func (m Model) viewMessage() string {
	var b strings.Builder

	message := "Commit message:"
	if m.RepoName != "" {
		message = m.RepoName + "  " + message
	}
	b.WriteString("  " + message + "\n")

	hints := messageInstructionLines(m.Width)
	if m.HistoryIndex >= 0 {
		hints = []string{fmt.Sprintf("ctrl+enter to commit, %d of %d saved messages", m.HistoryIndex+1, len(m.History))}
	}

	lines := messageLines(m.MessageBuf)
	place := CaretPlace(m.MessageBuf, m.MessagePos)
	rows := m.messageRows(len(hints))
	start := MessageScroll(lines, place.Line, rows)

	for i := start; i < start+rows && i < len(lines); i++ {
		text := lines[i]
		if i == place.Line {
			text = withCursor(text, place.Column)
		}
		b.WriteString(Pointer + " " + text + "\n")
	}

	for i, hint := range hints {
		if i == len(hints)-1 {
			b.WriteString(styleInfo.Render(hint))
			break
		}
		b.WriteString(styleInfo.Render(hint) + "\n")
	}
	return b.String()
}

// messageRows is how many lines the message box may show.
//
// The box shares the screen with the heading and the hint, so the message
// gets what is left of it. The hint takes a row or two.
func (m Model) messageRows(hintRows int) int {
	rows := m.Height - 1 - hintRows
	if rows < 1 {
		rows = 1
	}
	return rows
}

// withCursor renders text with a block cursor over the character at the
// given position.
//
// The terminal's own cursor is hidden for the lifetime of a bubbletea
// program, so a text field has to draw its own or the user types blind.
func withCursor(text string, pos int) string {
	runes := []rune(text)
	if pos < 0 {
		pos = 0
	}
	if pos > len(runes) {
		pos = len(runes)
	}
	if pos == len(runes) {
		// The caret is past the end, so it sits on a space.
		return string(runes) + styleCursor.Render(" ")
	}
	return string(runes[:pos]) + styleCursor.Render(string(runes[pos])) + string(runes[pos+1:])
}

// panelLines draws the command panel: a title rule and the commands that
// will run.
//
// The panel is open on the right and bottom: it is a preview, not a modal,
// and an edge sitting at the terminal margin wraps on some consoles.
func (m Model) PanelLines() []string {
	width := m.Width
	if width < MinPanelWidth {
		width = MinPanelWidth
	}
	lines := []string{panelRule(width, "will run")}

	commands := m.previewCommands()
	for _, command := range commands {
		text := FitWidth(command.text, width-2)
		lines = append(lines, styleBorder.Render(Vertical+" ")+command.style.Render(padToWidth(text, width-2)))
	}
	return lines
}

// panelRule draws the top rule of a panel, with the title in it.
func panelRule(width int, title string) string {
	head := CornerTop + Horizontal + " "
	tail := width - DisplayWidth(head) - DisplayWidth(title) - 1
	if tail < 0 {
		tail = 0
	}
	return styleBorder.Render(head) + styleTitle.Render(title) +
		styleBorder.Render(" "+strings.Repeat(Horizontal, tail))
}

// panelRuleRight draws the rule at the top of a panel, with a label at the
// right end of it.
//
// The label is left out when the panel is too narrow to hold it, because a
// rule that runs past the edge of the panel looks broken. The empty string
// is returned in that case, so the caller can fall back to a plain rule.
func panelRuleRight(width int, title string, right string) string {
	head := CornerTop + Horizontal + " "
	tail := " " + right + " " + Horizontal
	fill := width - DisplayWidth(head) - DisplayWidth(title) - 1 - DisplayWidth(tail)
	if fill < 1 {
		return ""
	}
	return styleBorder.Render(head) + styleTitle.Render(title) +
		styleBorder.Render(" "+strings.Repeat(Horizontal, fill)+tail)
}

// panelBottom draws the rule under a panel.
func panelBottom(width int) string {
	return styleBorder.Render(cornerBottom + strings.Repeat(Horizontal, width-1))
}

// previewCommand is one line of the command panel.
type previewCommand struct {
	text  string
	style lipgloss.Style
}

// previewCommands are the commands the picker will run for the highlighted
// branch.
func (m Model) previewCommands() []previewCommand {
	if len(m.Matches) == 0 {
		return []previewCommand{{text: "nothing selected", style: styleBorder}}
	}
	branch := *m.BranchAt(m.Matches[m.Cursor])
	commands := []previewCommand{{text: SwitchCommand(branch), style: styleCmd}}
	if branch.Remote || branch.Upstream != "" {
		commands = append(commands, previewCommand{text: "git pull", style: styleCmd})
	} else {
		commands = append(commands, previewCommand{
			text:  "git pull  (no upstream, will fail)",
			style: styleWarn,
		})
	}
	return commands
}

// viewName draws the new branch name prompt.
func (m Model) viewName() string {
	var b strings.Builder

	base := m.BranchAt(m.Matches[m.Cursor]).Name
	message := "New branch from " + base + ":"
	if m.RepoName != "" {
		message = m.RepoName + "  " + message
	}
	b.WriteString("  " + message + "\n")
	b.WriteString(Pointer + " " + withCursor(m.NameBuf, m.namePos) + "\n")

	width := m.Width
	if width < MinPanelWidth {
		width = MinPanelWidth
	}
	b.WriteString(panelRule(width, "will run") + "\n")

	name := strings.TrimSpace(m.NameBuf)
	if name == "" {
		name = "<name>"
	}
	b.WriteString(styleBorder.Render(Vertical+" ") + styleCmd.Render(padToWidth("git switch "+base, width-2)) + "\n")
	b.WriteString(styleBorder.Render(Vertical+" ") + styleCmd.Render(padToWidth("git switch -c "+name, width-2)) + "\n")

	if m.NameErr != "" {
		b.WriteString(styleError.Render(m.NameErr))
	} else {
		b.WriteString(styleInfo.Render("enter to create the branch, esc to go back"))
	}
	return b.String()
}

// viewNameFix asks whether the fixed name should be used.
func (m Model) viewNameFix() string {
	var b strings.Builder

	base := m.BranchAt(m.Matches[m.Cursor]).Name
	message := "New branch from " + base + ":"
	if m.RepoName != "" {
		message = m.RepoName + "  " + message
	}
	b.WriteString("  " + message + "\n")

	// What was typed, and why git would not take it.
	b.WriteString("  " + m.NameBuf + "\n")
	if m.NameErr != "" {
		b.WriteString("  " + styleError.Render(m.NameErr) + "\n")
	}

	// The name that is offered is left in the colour of the terminal, so
	// that the question is the only thing drawn in the question colour.
	b.WriteString("\n  " + styleQuestion.Render("use ") + m.NameFix + styleQuestion.Render(" instead?") + "\n")

	yes := "  yes"
	no := "  no"
	if m.NameFixChoice == 0 {
		yes = Pointer + " yes"
	} else {
		no = Pointer + " no"
	}
	b.WriteString(yes + "\n")
	b.WriteString(no + "\n")

	b.WriteString(styleInfo.Render("y or n, enter to choose, esc to edit the name"))
	return b.String()
}

// styleLabel draws one row of the list.
//
// The first two cells are the current-branch marker, which is coloured on its
// own. The rest is the branch name and the columns, with the characters the
// query matched picked out.
func StyleLabel(branchName, label string, indices []int, hovered bool) string {
	runes := []rune(label)
	if len(runes) < 2 {
		return label
	}

	marker := string(runes[:2])
	body := runes[2:]

	matched := make(map[int]bool, len(indices))
	for _, i := range indices {
		if i >= 2 && i < len(runes) {
			matched[i-2] = true
		}
	}

	var b strings.Builder
	if strings.HasPrefix(marker, "*") {
		b.WriteString(styleCurrent.Render(marker))
	} else {
		b.WriteString(marker)
	}

	var run strings.Builder
	runMatched := false
	flush := func() {
		if run.Len() == 0 {
			return
		}
		text := run.String()
		switch {
		case runMatched:
			b.WriteString(styleMatch.Render(text))
		case hovered:
			b.WriteString(stylePointer.Render(text))
		default:
			b.WriteString(text)
		}
		run.Reset()
	}
	for i, r := range body {
		isMatch := matched[i]
		if i > 0 && isMatch != runMatched {
			flush()
		}
		runMatched = isMatch
		run.WriteRune(r)
	}
	flush()
	return b.String()
}

// firstLine is the first line of a message, for the one line status.
func firstLine(text string) string {
	if i := strings.IndexByte(text, '\n'); i >= 0 {
		return text[:i]
	}
	return text
}
