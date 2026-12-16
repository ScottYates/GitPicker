package gitpicker_test

// Tests for the ten things the review of v1.25 turned up.
//
// Each one was reproduced against the real model and real git before it was
// fixed, so each test here fails against the build that had it.

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/ScottYates/GitPicker/gitpicker"
)

// TestAQueuedPushDoesNotRunWhenTheAnswerIsNo checks that a push asked for
// while a commit was running does not run when the question about pushing
// is answered with no.
func TestAQueuedPushDoesNotRunWhenTheAnswerIsNo(t *testing.T) {
	m := testModel("main")
	m.Busy = true

	// The push is asked for while the commit is running.
	next, _ := m.HandleKey(keyMsg("ctrl+p"))
	m = next.(gitpicker.Model)

	// The commit finishes, and the question about pushing comes next.
	next, _ = m.Update(gitpicker.CommitDoneMsg{Message: "a message", Files: 1})
	m = next.(gitpicker.Model)
	if m.Phase != gitpicker.PhaseOutput {
		t.Fatalf("the output should be on screen, got phase %d", m.Phase)
	}
	next, _ = m.HandleKey(keyMsg("esc"))
	m = next.(gitpicker.Model)
	if m.Phase != gitpicker.PhasePushConfirm {
		t.Fatalf("the push question should be asked, got phase %d", m.Phase)
	}

	// The answer is no, and nothing may run.
	next, cmd := m.HandleKey(keyMsg("n"))
	m = next.(gitpicker.Model)
	if cmd != nil {
		t.Fatal("answering no must not run a push")
	}
	if m.Busy {
		t.Fatal("nothing should be running")
	}
}

// TestThePatternIsEscaped checks what a path is written as, because git
// reads a line of the .gitignore as a pattern and not as a name.
func TestThePatternIsEscaped(t *testing.T) {
	cases := []struct {
		path string
		want string
	}{
		{"plain.txt", "plain.txt"},
		{" leading.txt", " leading.txt"},
		{"#notes.txt", `\#notes.txt`},
		{"!bang.txt", `\!bang.txt`},
		{"a*b.txt", `a\*b.txt`},
		{"q?mark.txt", `q\?mark.txt`},
		{"report[1].txt", `report\[1\].txt`},
		{"back\\slash.txt", `back\\slash.txt`},
		{"trailing ", `trailing\ `},
		{"two trailing  ", `two trailing\ \ `},
	}

	for _, c := range cases {
		dir := t.TempDir()
		if err := gitpicker.AddToGitignore(dir, c.path); err != nil {
			t.Fatalf("%q: %v", c.path, err)
		}
		data, err := os.ReadFile(filepath.Join(dir, ".gitignore"))
		if err != nil {
			t.Fatal(err)
		}
		if string(data) != c.want+"\n" {
			t.Fatalf("%q: the .gitignore holds %q, want %q", c.path, string(data), c.want+"\n")
		}
	}
}

// TestANameWithALineBreakIsRefused checks that a name that cannot be
// written as a pattern is not written as two patterns that ignore other
// files.
func TestANameWithALineBreakIsRefused(t *testing.T) {
	dir := t.TempDir()

	if err := gitpicker.AddToGitignore(dir, "new\nline.txt"); err == nil {
		t.Fatal("a name with a line break in it should be refused")
	}
	if _, err := os.Stat(filepath.Join(dir, ".gitignore")); !os.IsNotExist(err) {
		t.Fatal("nothing should have been written")
	}
}

// TestAnAwkwardNameIsIgnoredAndNothingElseIs checks the whole of it
// against git: the file is left alone, nothing else is, and bringing it
// back takes the line out.
func TestAnAwkwardNameIsIgnoredAndNothingElseIs(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("these names cannot be made on Windows")
	}

	cases := []struct{ name, decoy string }{
		{"#notes.txt", "notes.txt"},
		{"a*b.txt", "aXb.txt"},
		{"report[1].txt", "report1.txt"},
		{"q?mark.txt", "qXmark.txt"},
		{"back\\slash.txt", "backslash.txt"},
		{"trailing ", "trailing"},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			repo := makeTestRepo(t)
			writeFile(t, repo, c.name, "hello")
			writeFile(t, repo, c.decoy, "hello")

			if err := gitpicker.AddToGitignore(repo, c.name); err != nil {
				t.Fatal(err)
			}
			if !gitIgnores(t, repo, c.name) {
				read, _ := os.ReadFile(filepath.Join(repo, ".gitignore"))
				t.Fatalf("git should leave %q alone, the .gitignore says:\n%s", c.name, read)
			}
			if gitIgnores(t, repo, c.decoy) {
				read, _ := os.ReadFile(filepath.Join(repo, ".gitignore"))
				t.Fatalf("%q should not be ignored, the .gitignore says:\n%s", c.decoy, read)
			}

			if err := gitpicker.RemoveFromGitignore(repo, c.name); err != nil {
				t.Fatal(err)
			}
			if gitIgnores(t, repo, c.name) {
				t.Fatal("bringing it back should take the line out")
			}
		})
	}
}

// TestCtrlUWaitsForGit checks that the self-update does not start while a
// git command is running, because the new build takes the console over.
func TestCtrlUWaitsForGit(t *testing.T) {
	m := testModel("main")
	m.Busy = true

	next, cmd := m.HandleKey(keyMsg("ctrl+u"))
	m = next.(gitpicker.Model)

	if m.Updating {
		t.Fatal("the update should not start while git is working")
	}
	if cmd != nil {
		t.Fatal("no command should run")
	}
	if !strings.Contains(m.Status, "git is still working") {
		t.Fatalf("the status should say why: %q", m.Status)
	}
}

// TestCtrlCWaitsForGit checks that the file list does not start a second
// git command while one is running.
func TestCtrlCWaitsForGit(t *testing.T) {
	m := testModel("main")
	m.Busy = true

	next, cmd := m.HandleKey(keyMsg("ctrl+c"))
	m = next.(gitpicker.Model)

	if cmd != nil {
		t.Fatal("nothing should start while git is working")
	}
	if m.Phase != gitpicker.PhaseList {
		t.Fatalf("the file list should not open, got phase %d", m.Phase)
	}
	if !strings.Contains(m.Status, "waiting") {
		t.Fatalf("the status should say it is waiting: %q", m.Status)
	}
}

// TestAQueuedActionWaitsForTheOutputToBeRead checks that a queued action
// does not empty the output panel the moment it opens.
func TestAQueuedActionWaitsForTheOutputToBeRead(t *testing.T) {
	m := testModel("main")
	// A pull is running, because that is the command that finishes below.
	m.Pulling = true

	// Something is asked for while the first command runs.
	next, _ := m.HandleKey(keyMsg("ctrl+s"))
	m = next.(gitpicker.Model)

	// The first command finishes and puts its output on screen.
	next, _ = m.Update(gitpicker.PullDoneMsg{Branch: "main"})
	m = next.(gitpicker.Model)

	if m.Phase != gitpicker.PhaseOutput {
		t.Fatalf("the output should be on screen, got phase %d", m.Phase)
	}
	if m.Busy {
		t.Fatal("the queued action should wait for the output to be read")
	}

	// Closing the panel starts it.
	next, cmd := m.HandleKey(keyMsg("esc"))
	m = next.(gitpicker.Model)
	if cmd == nil {
		t.Fatal("the queued action should start once the output is closed")
	}
}

// TestASecondQueuedActionIsRefused checks that a second action does not
// push the first one out of the queue without a word.
func TestASecondQueuedActionIsRefused(t *testing.T) {
	m := testModel("main")
	m.Busy = true

	next, _ := m.HandleKey(keyMsg("ctrl+p"))
	m = next.(gitpicker.Model)

	next, cmd := m.HandleKey(keyMsg("ctrl+l"))
	m = next.(gitpicker.Model)

	if cmd != nil {
		t.Fatal("a second action should not start")
	}
	if !strings.Contains(m.Status, "already waiting") {
		t.Fatalf("the status should say one is already waiting: %q", m.Status)
	}
}

// TestTheCloneGoesBackToTheListWhileItRuns checks that the address box is
// not left on screen while the clone runs, where it shows nothing happening
// and a second enter starts a second clone.
func TestTheCloneGoesBackToTheListWhileItRuns(t *testing.T) {
	m := testModel("main")
	m.CloneDir = t.TempDir()
	m.Phase = gitpicker.PhaseClone
	m.CloneBuf = "https://example.test/repo.git"

	next, cmd := m.HandleKey(keyMsg("enter"))
	m = next.(gitpicker.Model)

	if m.Phase != gitpicker.PhaseList {
		t.Fatalf("the picker should go back to the list, got phase %d", m.Phase)
	}
	if !m.Busy {
		t.Fatal("the clone should be running")
	}
	if cmd == nil {
		t.Fatal("the clone should have started")
	}
}

// TestASecondCloneIsRefusedWhileOneRuns checks that a second clone cannot
// be started while one is running.
func TestASecondCloneIsRefusedWhileOneRuns(t *testing.T) {
	m := testModel("main")
	m.CloneDir = t.TempDir()
	m.Phase = gitpicker.PhaseClone
	m.CloneBuf = "https://example.test/repo.git"
	m.Busy = true

	next, cmd := m.HandleKey(keyMsg("enter"))
	m = next.(gitpicker.Model)

	if cmd != nil {
		t.Fatal("a second clone should not start")
	}
	if !strings.Contains(m.Status, "waiting") {
		t.Fatalf("the status should say it is waiting: %q", m.Status)
	}
}

// TestAStagedRenameCommitsTheOldFileToo checks that the deletion of the old
// file goes in with the new one, rather than being left behind.
func TestAStagedRenameCommitsTheOldFileToo(t *testing.T) {
	repo := makeTestRepo(t)
	writeFile(t, repo, "old.txt", "hello")
	runGitIn(t, repo, "add", ".")
	runGitIn(t, repo, "commit", "-m", "add old.txt")
	runGitIn(t, repo, "mv", "old.txt", "new.txt")

	files, _, err := gitpicker.StatusFiles(repo)
	if err != nil {
		t.Fatal(err)
	}
	if len(files) != 1 {
		t.Fatalf("one file should be reported, got %v", pathsOf(files))
	}
	if files[0].Path != "new.txt" || files[0].OldPath != "old.txt" {
		t.Fatalf("the rename should carry both paths: %+v", files[0])
	}

	var paths, oldPaths []string
	for _, file := range files {
		paths = append(paths, file.Path)
		if file.OldPath != "" {
			oldPaths = append(oldPaths, file.OldPath)
		}
	}
	if _, err := gitpicker.CommitFiles(repo, "rename", paths, oldPaths...); err != nil {
		t.Fatal(err)
	}

	remaining, _, err := gitpicker.StatusFiles(repo)
	if err != nil {
		t.Fatal(err)
	}
	if len(remaining) != 0 {
		t.Fatalf("nothing should be left to commit, got %v", pathsOf(remaining))
	}
}

// TestAFinishingCommandLeavesTheScreenAlone checks that a command that
// finishes while the user is on another screen does not pull them out of
// it.
func TestAFinishingCommandLeavesTheScreenAlone(t *testing.T) {
	m := testModel("main")
	m.Phase = gitpicker.PhaseHelp

	next, _ := m.Update(gitpicker.PullDoneMsg{Branch: "main"})
	m = next.(gitpicker.Model)

	if m.Phase != gitpicker.PhaseHelp {
		t.Fatalf("the help should stay on screen, got phase %d", m.Phase)
	}
	if !strings.Contains(m.Status, "Pulled") {
		t.Fatalf("the status should say what happened: %q", m.Status)
	}
}

// TestACloneLeavesTheExcludedFilesBehind checks that the files set aside in
// one repository do not come into the one that was cloned after it.
func TestACloneLeavesTheExcludedFilesBehind(t *testing.T) {
	origin := makeTestRepo(t)
	writeFile(t, origin, "file.txt", "hello")
	runGitIn(t, origin, "add", ".")
	runGitIn(t, origin, "commit", "-m", "one")

	m := testModel("main")
	m.FileExcluded = []gitpicker.FileStatus{{Code: "??", Path: "old-repo-secret.txt"}}
	m.CloneDir = t.TempDir()
	m.Phase = gitpicker.PhaseClone
	m.CloneBuf = origin

	next, cmd := m.HandleKey(keyMsg("enter"))
	m = next.(gitpicker.Model)

	next, _ = m.Update(runCmd(t, cmd))
	m = next.(gitpicker.Model)

	if len(m.FileExcluded) != 0 {
		t.Fatalf("the excluded files of the old repository should be gone, got %v", m.FileExcluded)
	}
}

// TestTheUpdateQuestionCanBeAnsweredWithTheArrows checks that the pointer
// moves, and that enter chooses the line it is on.
func TestTheUpdateQuestionCanBeAnsweredWithTheArrows(t *testing.T) {
	m := testModel("main")
	m.Phase = gitpicker.PhaseUpdateConfirm
	m.UpdatedTo = "v1.99"

	next, _ := m.HandleKey(keyMsg("down"))
	m = next.(gitpicker.Model)

	view := visible(m.View())
	if !strings.Contains(view, gitpicker.Pointer+" not now") {
		t.Fatalf("the pointer should move to not now: %q", view)
	}

	// Enter chooses the line the pointer is on, so it declines.
	next, cmd := m.HandleKey(keyMsg("enter"))
	m = next.(gitpicker.Model)
	if cmd != nil {
		t.Fatal("declining should not leave the picker")
	}
	if m.Phase != gitpicker.PhaseList {
		t.Fatalf("the picker should stay open, got phase %d", m.Phase)
	}
}

// TestEnterOnTheUpdateQuestionStartsTheNewBuild checks that enter on the
// line the pointer starts on says yes, which is what the hint says it does.
func TestEnterOnTheUpdateQuestionStartsTheNewBuild(t *testing.T) {
	m := testModel("main")
	m.Phase = gitpicker.PhaseUpdateConfirm
	m.UpdatedTo = "v1.99"

	next, cmd := m.HandleKey(keyMsg("enter"))
	m = next.(gitpicker.Model)

	if cmd == nil {
		t.Fatal("enter on the line the pointer is on should leave the picker")
	}
	if m.Relaunch == "" {
		t.Fatal("the new build should be named")
	}
}
