package gitpicker_test

// Tests for updating the submodules of the repository.

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ScottYates/GitPicker/gitpicker"
)

// allowFileSubmodules lets git fetch a submodule that lives on disk.
//
// Git refuses the file protocol for a submodule unless it is told to allow
// it, so the test says so for the git commands that run under it.
func allowFileSubmodules(t *testing.T) {
	t.Helper()
	t.Setenv("GIT_CONFIG_COUNT", "1")
	t.Setenv("GIT_CONFIG_KEY_0", "protocol.file.allow")
	t.Setenv("GIT_CONFIG_VALUE_0", "always")
}

// repoWithSubmodule builds a repository with one submodule in it, and
// returns the two roots: the repository and the one the submodule points
// at.
//
// The submodule is taken out again, so that --init has something to do.
func repoWithSubmodule(t *testing.T) (string, string) {
	t.Helper()
	allowFileSubmodules(t)

	origin := t.TempDir()
	runGitIn(t, origin, "init")
	if err := os.WriteFile(filepath.Join(origin, "file.txt"), []byte("one"), 0o644); err != nil {
		t.Fatal(err)
	}
	runGitIn(t, origin, "add", ".")
	runGitIn(t, origin, "commit", "-m", "one")

	repo := t.TempDir()
	runGitIn(t, repo, "init")
	runGitIn(t, repo, "submodule", "add", origin, "lib")
	runGitIn(t, repo, "commit", "-m", "add the submodule")
	runGitIn(t, repo, "submodule", "deinit", "-f", "--", "lib")

	return repo, origin
}

// moveTheOriginOn adds a commit to the repository the submodule points at,
// so that --remote has something to do.
func moveTheOriginOn(t *testing.T, origin string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(origin, "file.txt"), []byte("two"), 0o644); err != nil {
		t.Fatal(err)
	}
	runGitIn(t, origin, "commit", "-am", "two")
}

// TestTheSubmoduleCommandIsTheOneAskedFor checks the command, because the
// arguments that are run are taken from it.
func TestTheSubmoduleCommandIsTheOneAskedFor(t *testing.T) {
	const want = "git submodule update --init --recursive --remote"
	if gitpicker.SubmoduleCommand != want {
		t.Fatalf("the command is %q, and it should be %q", gitpicker.SubmoduleCommand, want)
	}
}

// TestSubmoduleUpdateInitialisesAndMovesToTheRemote checks the whole of it
// against git itself: a submodule that was never fetched is fetched, and it
// is moved to the newest commit on the branch it tracks.
func TestSubmoduleUpdateInitialisesAndMovesToTheRemote(t *testing.T) {
	repo, origin := repoWithSubmodule(t)
	moveTheOriginOn(t, origin)

	output, err := gitpicker.SubmoduleUpdate(repo)
	if err != nil {
		t.Fatalf("the submodules should update: %v\n%s", err, output)
	}

	data, err := os.ReadFile(filepath.Join(repo, "lib", "file.txt"))
	if err != nil {
		t.Fatalf("the submodule should have been fetched: %v", err)
	}
	if strings.TrimSpace(string(data)) != "two" {
		t.Fatalf("the submodule should be at the newest commit, got %q", string(data))
	}
}

// TestCtrlSStartsTheSubmoduleUpdate checks that ctrl+s starts the work and
// says what it is doing.
func TestCtrlSStartsTheSubmoduleUpdate(t *testing.T) {
	m := testModel("main")

	next, cmd := m.HandleKey(keyMsg("ctrl+s"))
	m = next.(gitpicker.Model)

	if cmd == nil {
		t.Fatal("the update should have started")
	}
	if !m.Busy {
		t.Fatal("git should be working")
	}
	if !strings.Contains(m.Status, "submodules") {
		t.Fatalf("the status should say what is happening: %q", m.Status)
	}
}

// TestCtrlSWaitsForGit checks that the update is held back while another git
// command is running, because git will not let two of them touch the index
// at once.
func TestCtrlSWaitsForGit(t *testing.T) {
	m := testModel("main")
	m.Busy = true

	next, cmd := m.HandleKey(keyMsg("ctrl+s"))
	m = next.(gitpicker.Model)

	if cmd != nil {
		t.Fatal("the update should have waited")
	}
	if !strings.Contains(m.Status, "waiting") {
		t.Fatalf("the status should say it is waiting: %q", m.Status)
	}
}

// TestCtrlSShowsWhatGitSaid checks the whole way through: the key runs the
// command, and what git said is put on screen.
func TestCtrlSShowsWhatGitSaid(t *testing.T) {
	repo, origin := repoWithSubmodule(t)
	moveTheOriginOn(t, origin)

	m := testModel("main")
	m.Root = repo

	next, cmd := m.HandleKey(keyMsg("ctrl+s"))
	m = next.(gitpicker.Model)

	next, _ = m.Update(runCmd(t, cmd))
	m = next.(gitpicker.Model)

	if m.Busy {
		t.Fatal("git should have finished")
	}
	if !strings.Contains(m.Status, "Submodules updated") {
		t.Fatalf("the status should say what happened: %q", m.Status)
	}
	if m.Phase != gitpicker.PhaseOutput {
		t.Fatalf("what git said should be on screen, got phase %d", m.Phase)
	}
}

// TestCtrlSWithNothingToDoSaysSo checks that a repository with nothing to
// update does not open an empty panel, because there is nothing to read.
func TestCtrlSWithNothingToDoSaysSo(t *testing.T) {
	dir := t.TempDir()
	runGitIn(t, dir, "init")

	m := testModel("main")
	m.Root = dir

	next, cmd := m.HandleKey(keyMsg("ctrl+s"))
	m = next.(gitpicker.Model)

	next, _ = m.Update(runCmd(t, cmd))
	m = next.(gitpicker.Model)

	if m.Phase == gitpicker.PhaseOutput {
		t.Fatal("there is nothing to read, so no panel should open")
	}
	if !strings.Contains(m.Status, "up to date") {
		t.Fatalf("the status should say there was nothing to do: %q", m.Status)
	}
}
