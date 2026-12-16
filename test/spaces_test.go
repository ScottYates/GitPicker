package gitpicker_test

// Tests for names with spaces in them: the path of the repository itself,
// and the names of the files in it.
//
// Git quotes a path that holds a space when it prints it in the short
// status format, so a picker that takes what git printed at face value ends
// up holding a name that is not the name of the file.

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/ScottYates/GitPicker/gitpicker"
)

// makeRepoInFolder makes a repository inside a folder of the given name, so
// that the path of the repository itself holds whatever the name holds.
func makeRepoInFolder(t *testing.T, folder string) string {
	t.Helper()
	repo := filepath.Join(t.TempDir(), folder)
	if err := os.MkdirAll(repo, 0o755); err != nil {
		t.Fatal(err)
	}
	run := func(args ...string) {
		cmd := exec.Command("git", args...)
		cmd.Dir = repo
		cmd.Env = append(os.Environ(),
			"GIT_AUTHOR_NAME=test", "GIT_AUTHOR_EMAIL=test@test",
			"GIT_COMMITTER_NAME=test", "GIT_COMMITTER_EMAIL=test@test",
		)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	run("init", "-q", "-b", "main")
	run("config", "user.email", "test@test")
	run("config", "user.name", "test")
	run("commit", "-q", "--allow-empty", "-m", "first")
	return repo
}

// writeFile puts a file in the repository.
func writeFile(t *testing.T, repo, name, content string) {
	t.Helper()
	path := filepath.Join(repo, name)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

// pathsOf is the list of paths git reported, in the order it reported them.
func pathsOf(files []gitpicker.FileStatus) []string {
	paths := make([]string, 0, len(files))
	for _, file := range files {
		paths = append(paths, file.Path)
	}
	return paths
}

// gitIgnores tells whether git would leave the path alone.
func gitIgnores(t *testing.T, repo, path string) bool {
	t.Helper()
	cmd := exec.Command("git", "check-ignore", "-q", "--", path)
	cmd.Dir = repo
	return cmd.Run() == nil
}

func TestStatusFilesReportsANameWithSpacesAsItIs(t *testing.T) {
	repo := makeTestRepo(t)
	writeFile(t, repo, "my file.txt", "hello")

	files, _, err := gitpicker.StatusFiles(repo)
	if err != nil {
		t.Fatal(err)
	}

	if got := pathsOf(files); len(got) != 1 || got[0] != "my file.txt" {
		t.Fatalf("the name of the file: got %q, want [my file.txt]", got)
	}
}

func TestStatusFilesReportsAFolderWithSpacesAsItIs(t *testing.T) {
	repo := makeTestRepo(t)
	writeFile(t, repo, filepath.Join("dir with space", "inner file.txt"), "hello")

	files, _, err := gitpicker.StatusFiles(repo)
	if err != nil {
		t.Fatal(err)
	}

	// Git reports the folder that is not tracked rather than the file in
	// it, and the folder is the thing that gets committed.
	if got := pathsOf(files); len(got) != 1 || got[0] != "dir with space/" {
		t.Fatalf("the name of the folder: got %q, want [dir with space/]", got)
	}
}

func TestStatusFilesReportsARenameWithSpacesAsTheNewName(t *testing.T) {
	repo := makeTestRepo(t)
	writeFile(t, repo, "old name.txt", "hello")
	runGitIn(t, repo, "add", "old name.txt")
	runGitIn(t, repo, "commit", "-q", "-m", "add the old name")
	runGitIn(t, repo, "mv", "old name.txt", "new name.txt")

	files, _, err := gitpicker.StatusFiles(repo)
	if err != nil {
		t.Fatal(err)
	}

	if got := pathsOf(files); len(got) != 1 || got[0] != "new name.txt" {
		t.Fatalf("the name after the rename: got %q, want [new name.txt]", got)
	}
}

func TestStatusFilesKeepsANameThatLooksLikeARename(t *testing.T) {
	// The arrow is how git shows a rename, so a file named after one must
	// not be cut in half. Windows will not make a file with a > in its
	// name, so this one only runs where such a file can exist.
	if runtime.GOOS == "windows" {
		t.Skip("a file name cannot hold a > on Windows")
	}
	repo := makeTestRepo(t)
	writeFile(t, repo, "a -> b.txt", "hello")

	files, _, err := gitpicker.StatusFiles(repo)
	if err != nil {
		t.Fatal(err)
	}

	if got := pathsOf(files); len(got) != 1 || got[0] != "a -> b.txt" {
		t.Fatalf("the name of the file: got %q, want [a -> b.txt]", got)
	}
}

func TestStatusFilesReportsANameOutsideAsciiAsItIs(t *testing.T) {
	// Git writes a name outside ASCII as escaped bytes in the short
	// format, so the picker has to be given the name itself.
	repo := makeTestRepo(t)
	name := "caf\u00e9 menu.txt"
	writeFile(t, repo, name, "hello")

	files, _, err := gitpicker.StatusFiles(repo)
	if err != nil {
		t.Fatal(err)
	}

	if got := pathsOf(files); len(got) != 1 || got[0] != name {
		t.Fatalf("the name of the file: got %q, want [%s]", got, name)
	}
}

func TestExcludingAFileWithSpacesLeavesTheRealFileAlone(t *testing.T) {
	repo := makeTestRepo(t)
	writeFile(t, repo, "my file.txt", "hello")

	files, _, err := gitpicker.StatusFiles(repo)
	if err != nil {
		t.Fatal(err)
	}
	if len(files) != 1 {
		t.Fatalf("expected one file, got %v", pathsOf(files))
	}
	if err := gitpicker.AddToGitignore(repo, files[0].Path); err != nil {
		t.Fatal(err)
	}

	if !gitIgnores(t, repo, "my file.txt") {
		read, _ := os.ReadFile(filepath.Join(repo, ".gitignore"))
		t.Fatalf("git should leave my file.txt alone, the .gitignore says:\n%s", read)
	}
}

func TestExcludingAFileWhoseNameStartsWithASpaceCanBeUndone(t *testing.T) {
	// A line in the .gitignore is compared with the spaces taken off, so a
	// name that starts with a space would never be found again and could
	// not be brought back.
	repo := makeTestRepo(t)
	writeFile(t, repo, " leading.txt", "hello")

	files, _, err := gitpicker.StatusFiles(repo)
	if err != nil {
		t.Fatal(err)
	}
	if len(files) != 1 || files[0].Path != " leading.txt" {
		t.Fatalf("the name of the file: got %q, want [ leading.txt]", pathsOf(files))
	}

	if err := gitpicker.AddToGitignore(repo, files[0].Path); err != nil {
		t.Fatal(err)
	}
	if !gitIgnores(t, repo, " leading.txt") {
		read, _ := os.ReadFile(filepath.Join(repo, ".gitignore"))
		t.Fatalf("git should leave the file alone, the .gitignore says:\n%s", read)
	}

	if err := gitpicker.RemoveFromGitignore(repo, files[0].Path); err != nil {
		t.Fatal(err)
	}
	if gitIgnores(t, repo, " leading.txt") {
		read, _ := os.ReadFile(filepath.Join(repo, ".gitignore"))
		t.Fatalf("bringing it back should take the line out, the .gitignore says:\n%s", read)
	}
}

func TestCommittingWhatGitReportedCommitsTheFilesWithSpaces(t *testing.T) {
	repo := makeTestRepo(t)
	writeFile(t, repo, "my file.txt", "hello")
	writeFile(t, repo, filepath.Join("dir with space", "inner file.txt"), "hello")

	files, _, err := gitpicker.StatusFiles(repo)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := gitpicker.CommitFiles(repo, "add the files", pathsOf(files)); err != nil {
		t.Fatal(err)
	}

	remaining, _, err := gitpicker.StatusFiles(repo)
	if err != nil {
		t.Fatal(err)
	}
	if len(remaining) != 0 {
		t.Fatalf("nothing should be left to commit, got %v", pathsOf(remaining))
	}

	// The files are in the commit under their own names.
	committed := runGitIn(t, repo, "show", "--name-only", "--pretty=format:", "HEAD")
	for _, name := range []string{"my file.txt", "dir with space/inner file.txt"} {
		if !strings.Contains(committed, name) {
			t.Fatalf("%q should be in the commit, it has:\n%s", name, committed)
		}
	}
}

func TestTheRepositoryPathMayHoldSpaces(t *testing.T) {
	repo := makeRepoInFolder(t, "my repo")
	writeFile(t, repo, "my file.txt", "hello")

	if got := gitpicker.CurrentBranch(repo); got != "main" {
		t.Fatalf("the current branch: got %q, want main", got)
	}
	branches, err := gitpicker.ListBranches(repo)
	if err != nil {
		t.Fatal(err)
	}
	if len(branches) != 1 || branches[0].Name != "main" {
		t.Fatalf("the branches: got %v", branches)
	}

	files, _, err := gitpicker.StatusFiles(repo)
	if err != nil {
		t.Fatal(err)
	}
	if got := pathsOf(files); len(got) != 1 || got[0] != "my file.txt" {
		t.Fatalf("the name of the file: got %q, want [my file.txt]", got)
	}
	if _, err := gitpicker.CommitFiles(repo, "add it", pathsOf(files)); err != nil {
		t.Fatal(err)
	}
	if got := gitpicker.CurrentBranch(repo); got != "main" {
		t.Fatalf("the current branch after the commit: got %q, want main", got)
	}
}
