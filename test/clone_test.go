package gitpicker_test

// Tests for cloning: finding an address, the folder it goes into, the
// question about a folder that is in the way, and the picker moving into
// the repository that was cloned.

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/ScottYates/GitPicker/gitpicker"
)

// runesMsg is a key press that carries a whole piece of text.
func runesMsg(text string) tea.KeyMsg {
	return tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(text)}
}

func TestAGitAddressIsFoundInText(t *testing.T) {
	addresses := []string{
		"git@github.com:owner/repo.git",
		"git@github.com:owner/repo",
		"ssh://git@github.com/owner/repo.git",
		"https://github.com/owner/repo.git",
		"https://github.com/owner/repo",
		"http://gitlab.com/owner/repo.git",
		"https://bitbucket.org/owner/repo",
		"https://codeberg.org/owner/repo",
	}
	for _, address := range addresses {
		if got := gitpicker.GitAddress(address); got != address {
			t.Errorf("gitAddress(%q): got %q", address, got)
		}
	}
}

func TestAGitAddressIsFoundInTheMiddleOfSomeText(t *testing.T) {
	text := "here is the repository\nhttps://github.com/owner/repo.git\nthanks"

	got := gitpicker.GitAddress(text)

	if got != "https://github.com/owner/repo.git" {
		t.Fatalf("the address: got %q", got)
	}
}

func TestOrdinaryTextIsNotAGitAddress(t *testing.T) {
	texts := []string{
		"",
		"just some text I copied",
		"https://example.com/some/page",
		"https://github.com",
		"mailto:someone@example.com",
		"git@github.com",
	}
	for _, text := range texts {
		if got := gitpicker.GitAddress(text); got != "" {
			t.Errorf("gitAddress(%q): got %q, want nothing", text, got)
		}
	}
}

func TestTheFolderNameComesFromTheAddress(t *testing.T) {
	cases := map[string]string{
		"https://github.com/owner/repo.git":    "repo",
		"https://github.com/owner/repo":        "repo",
		"git@github.com:owner/repo.git":        "repo",
		"https://github.com/owner/repo/":       "repo",
		"https://github.com/owner/my-repo.git": "my-repo",
	}
	for address, want := range cases {
		if got := gitpicker.RepoFolder(address); got != want {
			t.Errorf("repoFolder(%q): got %q, want %q", address, got, want)
		}
	}
}

func TestTheCloneGoesIntoTheCurrentDirectory(t *testing.T) {
	dir := filepath.Join("C:", "work")

	target, ok := gitpicker.CloneTarget("https://github.com/owner/repo.git", dir)

	if !ok {
		t.Fatal("the target should have been worked out")
	}
	if target != filepath.Join(dir, "repo") {
		t.Fatalf("the target: got %q", target)
	}
}

func TestTheCloneRunsAndThePickerMovesIntoIt(t *testing.T) {
	_, remote := makeTestRepoWithRemote(t)
	target := t.TempDir()

	m := testModel("master")
	m.CloneDir = target
	m.Phase = gitpicker.PhaseClone

	// The address is typed and confirmed.
	next, _ := m.HandleKey(runesMsg(remote))
	m = next.(gitpicker.Model)
	if m.CloneBuf != remote {
		t.Fatalf("the address: got %q", m.CloneBuf)
	}

	next, cmd := m.HandleKey(keyMsg("enter"))
	m = next.(gitpicker.Model)
	if cmd == nil {
		t.Fatal("enter should have started the clone")
	}

	done, ok := runCmd(t, cmd).(gitpicker.CloneDoneMsg)
	if !ok {
		t.Fatal("the clone should have reported back")
	}
	if done.Err != nil {
		t.Fatalf("the clone failed: %v", done.Err)
	}

	// The folder is there, with the branches in it.
	folder := filepath.Join(target, gitpicker.RepoFolder(remote))
	if !gitpicker.PathExists(folder) {
		t.Fatalf("the clone should have made %q", folder)
	}
	branches, err := gitpicker.ListBranches(folder)
	if err != nil {
		t.Fatal(err)
	}
	if len(branches) == 0 {
		t.Fatal("the clone should have the branches in it")
	}

	// And the picker moves into it.
	next, _ = m.Update(done)
	m = next.(gitpicker.Model)
	if m.Root != folder {
		t.Fatalf("the picker should be in %q, got %q", folder, m.Root)
	}
	if m.Current == "" {
		t.Fatal("the picker should know the branch it is on")
	}
}

func TestAnExistingFolderIsOnlyRemovedAfterTheQuestion(t *testing.T) {
	_, remote := makeTestRepoWithRemote(t)
	target := t.TempDir()

	folder := filepath.Join(target, gitpicker.RepoFolder(remote))
	if err := os.MkdirAll(folder, 0o755); err != nil {
		t.Fatal(err)
	}
	marker := filepath.Join(folder, "marker.txt")
	if err := os.WriteFile(marker, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}

	m := testModel("master")
	m.CloneDir = target
	m.Phase = gitpicker.PhaseClone

	next, _ := m.HandleKey(runesMsg(remote))
	m = next.(gitpicker.Model)

	// Enter asks about the folder that is in the way, and touches
	// nothing.
	next, cmd := m.HandleKey(keyMsg("enter"))
	m = next.(gitpicker.Model)
	if m.Phase != gitpicker.PhaseRemove {
		t.Fatalf("the picker should ask about the folder, got phase %d", m.Phase)
	}
	if cmd != nil {
		t.Fatal("nothing should have started yet")
	}
	if !gitpicker.PathExists(marker) {
		t.Fatal("the folder should not have been touched yet")
	}

	// Saying no leaves it alone and goes back to the address.
	next, cmd = m.HandleKey(keyMsg("n"))
	m = next.(gitpicker.Model)
	if cmd != nil {
		t.Fatal("no should not have started anything")
	}
	if !gitpicker.PathExists(marker) {
		t.Fatal("the folder should still be there")
	}
	if m.Phase != gitpicker.PhaseClone {
		t.Fatalf("the picker should be back at the address, got phase %d", m.Phase)
	}
	if m.CloneBuf != remote {
		t.Fatalf("the address should still be there, got %q", m.CloneBuf)
	}

	// Confirming it again asks about the folder once more, and saying
	// yes removes it and clones again.
	next, _ = m.HandleKey(keyMsg("enter"))
	m = next.(gitpicker.Model)
	if m.Phase != gitpicker.PhaseRemove {
		t.Fatalf("the picker should ask about the folder, got phase %d", m.Phase)
	}
	next, cmd = m.HandleKey(keyMsg("y"))
	m = next.(gitpicker.Model)
	if cmd == nil {
		t.Fatal("yes should have started the clone")
	}
	done, ok := runCmd(t, cmd).(gitpicker.CloneDoneMsg)
	if !ok {
		t.Fatal("the clone should have reported back")
	}
	if done.Err != nil {
		t.Fatalf("the clone failed: %v", done.Err)
	}
	if gitpicker.PathExists(marker) {
		t.Fatal("the folder should have been removed")
	}
}

func TestTheCloneOnTheClipboardIsOfferedWhenThereIsNoRepository(t *testing.T) {
	m := testModel("master")
	m.Root = ""
	m.RepoName = "folder"

	next, _ := m.Update(gitpicker.ClipboardMsg{Address: "https://github.com/owner/repo.git"})
	m = next.(gitpicker.Model)

	if m.Phase != gitpicker.PhaseClipboard {
		t.Fatalf("the clone should be offered, got phase %d", m.Phase)
	}
	if m.ClipAddress != "https://github.com/owner/repo.git" {
		t.Fatalf("the address: got %q", m.ClipAddress)
	}
}

func TestTheClipboardIsIgnoredInsideARepository(t *testing.T) {
	// Inside a repository there is nothing to clone, so the clipboard is
	// not looked at.
	m := testModel("master")

	next, _ := m.Update(gitpicker.ClipboardMsg{Address: "https://github.com/owner/repo.git"})
	m = next.(gitpicker.Model)

	if m.Phase != gitpicker.PhaseList {
		t.Fatalf("there should be no offer inside a repository, got phase %d", m.Phase)
	}
}

func TestOrdinaryTextOnTheClipboardIsNotOffered(t *testing.T) {
	m := testModel("master")
	m.Root = ""

	next, _ := m.Update(gitpicker.ClipboardMsg{Address: "the recipe for lasagne"})
	m = next.(gitpicker.Model)

	if m.Phase != gitpicker.PhaseList {
		t.Fatalf("ordinary text is not a repository, got phase %d", m.Phase)
	}
}

func TestLeavingWithoutARepositoryIsAFailure(t *testing.T) {
	// The picker starts outside a repository now, but leaving it there is
	// still a failure, because there was nothing to work on.
	var out bytes.Buffer

	code := gitpicker.ReportError(gitpicker.NoRepositoryError(), &out)

	if code != 1 {
		t.Fatalf("the exit code: got %d, want 1", code)
	}
	if !strings.Contains(out.String(), "not inside a git repository") {
		t.Fatalf("the error should be reported:\n%s", out.String())
	}
}

func TestTheOutputPanelShowsWhatGitSaid(t *testing.T) {
	m := testModel("master")
	m.Width = 70
	m.Height = 20
	m.Phase = gitpicker.PhaseOutput
	m.OutputTitle = "git push"
	m.Output = "stdout:\nFrom github.com:owner/repo\n  * [new branch]  feature/x -> feature/x"

	panel := visible(m.ViewOutput())

	if !strings.Contains(panel, "git push") {
		t.Fatalf("the command should be named:\n%s", panel)
	}
	if !strings.Contains(panel, "[new branch]") {
		t.Fatalf("the output should be on screen:\n%s", panel)
	}
	if !strings.Contains(panel, "esc closes the output") {
		t.Fatalf("the panel should say how to close it:\n%s", panel)
	}
}

func TestTheOutputScrolls(t *testing.T) {
	m := testModel("master")
	m.Width = 70
	m.Height = 10
	m.Phase = gitpicker.PhaseOutput
	m.Output = strings.Repeat("a line of output\n", 40)

	// The first page is what is on screen to start with.
	if m.OutputScroll != 0 {
		t.Fatalf("the output should start at the top, got %d", m.OutputScroll)
	}

	next, _ := m.HandleKey(keyMsg("down"))
	m = next.(gitpicker.Model)
	if m.OutputScroll != 1 {
		t.Fatalf("down should have moved a line, got %d", m.OutputScroll)
	}

	next, _ = m.HandleKey(keyMsg("pgdn"))
	m = next.(gitpicker.Model)
	if m.OutputScroll != 1+m.OutputRows() {
		t.Fatalf("a page down should have moved a screenful, got %d", m.OutputScroll)
	}

	// The top cannot be scrolled past.
	for i := 0; i < 100; i++ {
		next, _ = m.HandleKey(keyMsg("up"))
		m = next.(gitpicker.Model)
	}
	if m.OutputScroll != 0 {
		t.Fatalf("the output should not scroll past the top, got %d", m.OutputScroll)
	}
}

func TestClosingTheOutputGoesBackToTheList(t *testing.T) {
	m := testModel("master")
	m.Phase = gitpicker.PhaseOutput
	m.Output = "stdout:\nsomething"

	next, _ := m.HandleKey(keyMsg("esc"))
	m = next.(gitpicker.Model)

	if m.Phase != gitpicker.PhaseList {
		t.Fatalf("the picker should be back on the list, got phase %d", m.Phase)
	}
	if m.Output != "" {
		t.Fatal("the output should be cleared")
	}
}

// TestTheClipboardPromptTakesEnterAsYes checks that enter says yes to the
// clone that was found on the clipboard.
//
// The pointer on the question is on yes, and there are no arrows to move
// it, so enter takes the answer that is marked.
func TestEnterIsYesOnTheClipboardQuestion(t *testing.T) {
	m := testModel("master")
	m.Root = ""
	m.RepoName = "folder"
	m.CloneDir = t.TempDir()
	m.Phase = gitpicker.PhaseClipboard
	m.ClipAddress = "https://github.com/owner/repo.git"

	next, cmd := m.HandleKey(keyMsg("enter"))
	m = next.(gitpicker.Model)

	if cmd == nil {
		t.Fatal("enter should have started the clone")
	}
	if !m.Busy {
		t.Fatal("the picker should be busy while it clones")
	}
	if m.Status != "cloning https://github.com/owner/repo.git..." {
		t.Fatalf("the status should say it is cloning, got %q", m.Status)
	}
}

// TestTheClipboardPromptTakesEnterAsYesTheSameWayYDoes checks that enter
// and y do the same thing on the question about the clipboard.
func TestEnterIsYesOnTheClipboardQuestionTheSameWayYIs(t *testing.T) {
	newModel := func() gitpicker.Model {
		m := testModel("master")
		m.Root = ""
		m.RepoName = "folder"
		m.CloneDir = t.TempDir()
		m.Phase = gitpicker.PhaseClipboard
		m.ClipAddress = "https://github.com/owner/repo.git"
		return m
	}

	yes, _ := newModel().HandleKey(keyMsg("y"))
	enter, _ := newModel().HandleKey(keyMsg("enter"))

	if yes.(gitpicker.Model).Status != enter.(gitpicker.Model).Status {
		t.Fatalf("enter should do what y does: got %q and %q",
			enter.(gitpicker.Model).Status, yes.(gitpicker.Model).Status)
	}
	if yes.(gitpicker.Model).Phase != enter.(gitpicker.Model).Phase {
		t.Fatalf("enter should do what y does: got phase %d and %d",
			enter.(gitpicker.Model).Phase, yes.(gitpicker.Model).Phase)
	}
}

// TestTheClipboardPromptTakesEscapeAsNo checks that escape says no to the
// clone that was found on the clipboard.
func TestEscapeIsNoOnTheClipboardQuestion(t *testing.T) {
	m := testModel("master")
	m.Root = ""
	m.RepoName = "folder"
	m.CloneDir = t.TempDir()
	m.Phase = gitpicker.PhaseClipboard
	m.ClipAddress = "https://github.com/owner/repo.git"

	next, cmd := m.HandleKey(keyMsg("esc"))
	m = next.(gitpicker.Model)

	if cmd != nil {
		t.Fatal("escape should not have started anything")
	}
	if m.Phase != gitpicker.PhaseList {
		t.Fatalf("the picker should be back on the list, got phase %d", m.Phase)
	}
	if m.ClipAddress != "" {
		t.Fatalf("the address should have been let go of, got %q", m.ClipAddress)
	}
}

// TestTheRemovePromptTakesEnterAsYes checks that enter says yes to the
// question about the folder that is in the way.
//
// This one removes a folder, so it is checked against a real folder with
// something in it.
func TestEnterIsYesOnTheRemoveQuestion(t *testing.T) {
	_, remote := makeTestRepoWithRemote(t)
	target := t.TempDir()

	folder := filepath.Join(target, gitpicker.RepoFolder(remote))
	if err := os.MkdirAll(folder, 0o755); err != nil {
		t.Fatal(err)
	}
	marker := filepath.Join(folder, "marker.txt")
	if err := os.WriteFile(marker, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}

	m := testModel("master")
	m.CloneDir = target
	m.Phase = gitpicker.PhaseRemove
	m.CloneAddress = remote
	m.RemoveTarget = folder

	next, cmd := m.HandleKey(keyMsg("enter"))
	m = next.(gitpicker.Model)

	if cmd == nil {
		t.Fatal("enter should have started the clone")
	}
	done, ok := runCmd(t, cmd).(gitpicker.CloneDoneMsg)
	if !ok {
		t.Fatal("the clone should have reported back")
	}
	if done.Err != nil {
		t.Fatalf("the clone failed: %v", done.Err)
	}
	if gitpicker.PathExists(marker) {
		t.Fatal("the folder should have been removed")
	}
}

// TestTheRemovePromptTakesEscapeAsNo checks that escape leaves the folder
// that is in the way alone.
func TestEscapeIsNoOnTheRemoveQuestion(t *testing.T) {
	_, remote := makeTestRepoWithRemote(t)
	target := t.TempDir()

	folder := filepath.Join(target, gitpicker.RepoFolder(remote))
	if err := os.MkdirAll(folder, 0o755); err != nil {
		t.Fatal(err)
	}
	marker := filepath.Join(folder, "marker.txt")
	if err := os.WriteFile(marker, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}

	m := testModel("master")
	m.CloneDir = target
	m.Phase = gitpicker.PhaseRemove
	m.CloneAddress = remote
	m.RemoveTarget = folder

	next, cmd := m.HandleKey(keyMsg("esc"))
	m = next.(gitpicker.Model)

	if cmd != nil {
		t.Fatal("escape should not have started anything")
	}
	if !gitpicker.PathExists(marker) {
		t.Fatal("the folder should still be there")
	}
	if m.Phase != gitpicker.PhaseClone {
		t.Fatalf("the picker should be back at the address, got phase %d", m.Phase)
	}
}
