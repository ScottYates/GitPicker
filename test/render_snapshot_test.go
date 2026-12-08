package gitpicker_test

import (
	"strings"
	"testing"

	"github.com/ScottYates/GitPicker/gitpicker"
)

// TestRenderSnapshot prints the picker as it is drawn, so the layout can be
// inspected by eye.
//
//	go test -run TestRenderSnapshot -v
func TestRenderSnapshot(t *testing.T) {
	m := testModel("master", "feature/login-flow", "hotfix/urgent", "release/1.2.3")
	m.Width = 78
	m.Height = 18
	m.Branches[0].Upstream = "origin/master"
	m.SetBranches(m.Branches)
	m.Status = "Created and switched to feature/login-flow"
	t.Log("\n" + m.View())

	m.Phase = gitpicker.PhaseName
	m.NameBuf = "my-new-branch"
	t.Log("\n" + m.View())

	// The offer of a name git would take, for a name it would not.
	m.Phase = gitpicker.PhaseNameFix
	m.NameBuf = "MATT 15508 harmonize PROD into UAT"
	m.NameErr = "a branch name cannot contain spaces"
	m.NameFix = "MATT-15508-harmonize-PROD-into-UAT"
	t.Log("\n" + m.View())

	m.Phase = gitpicker.PhaseFiles
	m.Files = []gitpicker.FileStatus{
		{Code: " M", Path: "src/ui.go"},
		{Code: "??", Path: "src/brand_new.go"},
		{Code: " D", Path: "src/old.go"},
	}
	m.FileSelected = map[string]bool{"src/ui.go": true}
	m.FileWidth = m.FileColumnWidth()
	t.Log("\n" + m.View())

	m.Phase = gitpicker.PhaseMessage
	m.MessageBuf = "fix the thing that was broken"
	m.MessagePos = len(m.MessageBuf)
	m.History = []string{"fix the thing that was broken", "an older message"}
	m.HistoryIndex = 0
	t.Log("\n" + m.View())

	// A message of more than one line, with the caret on the second line.
	m.MessageBuf = "fix the thing that was broken\nand the other thing as well"
	m.MessagePos = len([]rune(m.MessageBuf))
	m.HistoryIndex = -1
	t.Log("\n" + m.View())

	// The spinner, while git is working.
	m.Phase = gitpicker.PhaseList
	m.Status = "switching to master..."
	m.Busy = true
	t.Log("\n" + m.View())

	// The help panel, with every key in it.
	m.Phase = gitpicker.PhaseHelp
	m.Status = ""
	m.Busy = false
	t.Log("\n" + m.View())

	// The question about the build that was just put in place.
	m.Phase = gitpicker.PhaseUpdateConfirm
	m.UpdatedTo = "v1.11"
	t.Log("\n" + m.View())

	// The git output, with the text scrolled down.
	m.Phase = gitpicker.PhaseOutput
	m.OutputTitle = "git switch master"
	m.Output = "stdout:\nswitched to branch 'master'\n" +
		strings.Repeat("a line of the output\n", 20)
	m.OutputScroll = 6
	t.Log("\n" + m.View())

	// The error panel, with the error scrolled down.
	m.Phase = gitpicker.PhaseError
	m.Fatal = &gitpicker.GitError{
		Code:    1,
		Message: "git pull failed",
		Detail:  "stderr:\nfatal: the merge stopped here\n" + strings.Repeat("a line of the error\n", 20),
	}
	m.ErrorScroll = 4
	t.Log("\n" + m.View())
}
