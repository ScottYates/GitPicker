package gitpicker

// The help panel.
//
// The branch list shows a hint at the bottom with the keys that matter most,
// and this panel holds every key there is, with a line of explanation for
// each. The question mark opens it.

import (
	"strings"

	tea "github.com/charmbracelet/bubbletea"
)

// helpKey is a key and what it does.
type helpKey struct {
	key  string
	what string
}

// helpSection is a group of keys with a heading.
type helpSection struct {
	title string
	keys  []helpKey
}

// helpSections are the keys of the picker, grouped by where they are used.
var helpSections = []helpSection{
	{
		title: "the branch list",
		keys: []helpKey{
			{"type", "filter the branches"},
			{"up/down", "move the pointer"},
			{"pgup/pgdn", "move a page"},
			{"enter", "switch to the branch"},
			{"ctrl+r", "change the sort"},
			{"ctrl+n", "make a new branch"},
			{"ctrl+c", "commit"},
			{"ctrl+p", "push"},
			{"ctrl+l", "pull the current branch"},
			{"ctrl+s", "update the submodules"},
			{"ctrl+g", "clone into this folder"},
			{"ctrl+o", "show or hide what git said"},
			{"ctrl+u", "update to the newest build"},
			{"?", "this help"},
			{"esc", "leave"},
		},
	},
	{
		title: "the commit",
		keys: []helpKey{
			{"space", "tick a file"},
			{"ctrl+a", "tick every file"},
			{"ctrl+t", "take the ticks off and on again"},
			{"ctrl+e", "exclude the file, or bring it back"},
			{"enter", "add a line to the message"},
			{"ctrl+enter", "finish the message and commit"},
			{"ctrl+p/ctrl+n", "the messages you wrote before"},
			{"esc", "go back"},
		},
	},
	{
		title: "writing text",
		keys: []helpKey{
			{"left/right", "move the caret"},
			{"home/end", "the start or the end of the line"},
			{"backspace", "remove the character before the caret"},
			{"delete", "remove the character the caret is on"},
			{"up/down", "the line above or below, in a message"},
		},
	},
}

// helpKeyWidth is the width of the key column in the help panel.
const helpKeyWidth = 16

// helpLine is one line of the help panel.
type helpLine struct {
	text string

	// title is true for the heading of a section.
	title bool
}

// helpLines is the whole of the help panel.
func HelpLines() []helpLine {
	var lines []helpLine
	for i, section := range helpSections {
		if i > 0 {
			lines = append(lines, helpLine{})
		}
		lines = append(lines, helpLine{text: section.title, title: true})
		for _, entry := range section.keys {
			text := padToWidth(entry.key, helpKeyWidth) + entry.what
			lines = append(lines, helpLine{text: text})
		}
	}
	return lines
}

// helpRows is how many lines of help fit on the screen.
//
// The panel has a heading, a rule above and below it and a hint under it.
func (m Model) helpRows() int {
	rows := m.Height - 5
	if rows < 1 {
		rows = 1
	}
	return rows
}

// handleHelpKey acts on a key press while the help is on screen.
//
// The help is read and then left, so escape and enter close it. The console
// pastes the clipboard when the mouse is clicked in the window, so a stray
// click should not close it either.
func (m Model) handleHelpKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch keyName(msg) {
	case "esc", "enter":
		m.Phase = PhaseList
		return m, nil
	case "up":
		if m.HelpScroll > 0 {
			m.HelpScroll--
		}
		return m, nil
	case "down":
		m.HelpScroll++
		if max := len(HelpLines()) - m.helpRows(); m.HelpScroll > max {
			m.HelpScroll = max
		}
		if m.HelpScroll < 0 {
			m.HelpScroll = 0
		}
		return m, nil
	case "pgup":
		m.HelpScroll -= m.helpRows()
		if m.HelpScroll < 0 {
			m.HelpScroll = 0
		}
		return m, nil
	case "pgdown":
		m.HelpScroll += m.helpRows()
		if max := len(HelpLines()) - m.helpRows(); m.HelpScroll > max {
			m.HelpScroll = max
		}
		if m.HelpScroll < 0 {
			m.HelpScroll = 0
		}
		return m, nil
	}
	return m, nil
}

// viewHelp draws the panel with every key in it.
func (m Model) viewHelp() string {
	var b strings.Builder

	b.WriteString("  " + "keys" + "\n\n")

	width := m.PanelWidth()
	lines := HelpLines()
	rows := m.helpRows()

	start := ClampScroll(m.HelpScroll, len(lines), rows)
	end := start + rows
	if end > len(lines) {
		end = len(lines)
	}

	b.WriteString(HelpRule(width) + "\n")
	for _, line := range lines[start:end] {
		text := line.text
		if line.title {
			text = styleTitle.Render(text)
		}
		b.WriteString(styleBorder.Render(Vertical+" ") + padToWidth(text, width-2) + "\n")
	}
	b.WriteString(panelBottom(width) + "\n")

	position := ScrollPosition(start, len(lines), rows)
	b.WriteString(styleInfo.Render("esc closes the help, arrows scroll (" + position + ")"))
	return b.String()
}

// helpRule is the rule at the top of the help panel.
//
// The version of the program is at the right end of it, so the build that
// is running can be seen without having to ask the shell. The panel can be
// narrow, so the short form of the name is used when the whole of it will
// not fit, and the version is left out when even that will not.
func HelpRule(width int) string {
	for _, label := range []string{"git-picker " + Version, Version} {
		if rule := panelRuleRight(width, "keys", label); rule != "" {
			return rule
		}
	}
	return panelRule(width, "keys")
}
