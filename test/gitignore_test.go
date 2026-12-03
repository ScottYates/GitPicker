package gitpicker_test

// Tests for putting a file in the .gitignore of the repository.

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ScottYates/GitPicker/gitpicker"
)

func TestAddToGitignoreCreatesTheFile(t *testing.T) {
	dir := t.TempDir()

	if err := gitpicker.AddToGitignore(dir, "src/brand_new.go"); err != nil {
		t.Fatalf("the .gitignore should be written: %v", err)
	}

	data, err := os.ReadFile(filepath.Join(dir, ".gitignore"))
	if err != nil {
		t.Fatalf("the .gitignore should be there: %v", err)
	}
	if string(data) != "src/brand_new.go\n" {
		t.Fatalf("the .gitignore holds %q", string(data))
	}
}

func TestAddToGitignoreKeepsWhatIsThere(t *testing.T) {
	dir := t.TempDir()
	name := filepath.Join(dir, ".gitignore")
	if err := os.WriteFile(name, []byte("*.log\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	if err := gitpicker.AddToGitignore(dir, "build/"); err != nil {
		t.Fatalf("the .gitignore should be written: %v", err)
	}

	data, err := os.ReadFile(name)
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != "*.log\nbuild/\n" {
		t.Fatalf("the .gitignore holds %q", string(data))
	}
}

func TestAddToGitignoreEndsTheLastLine(t *testing.T) {
	dir := t.TempDir()
	name := filepath.Join(dir, ".gitignore")
	if err := os.WriteFile(name, []byte("*.log"), 0o644); err != nil {
		t.Fatal(err)
	}

	if err := gitpicker.AddToGitignore(dir, "build/"); err != nil {
		t.Fatalf("the .gitignore should be written: %v", err)
	}

	data, err := os.ReadFile(name)
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != "*.log\nbuild/\n" {
		t.Fatalf("the .gitignore holds %q", string(data))
	}
}

func TestAddToGitignoreDoesNotRepeatAPath(t *testing.T) {
	dir := t.TempDir()

	for i := 0; i < 3; i++ {
		if err := gitpicker.AddToGitignore(dir, "build/"); err != nil {
			t.Fatalf("the .gitignore should be written: %v", err)
		}
	}

	data, err := os.ReadFile(filepath.Join(dir, ".gitignore"))
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != "build/\n" {
		t.Fatalf("the .gitignore holds %q", string(data))
	}
}

func TestAddToGitignoreLeavesACommentAlone(t *testing.T) {
	dir := t.TempDir()
	name := filepath.Join(dir, ".gitignore")
	// The path is in a comment, so it is not in the file.
	if err := os.WriteFile(name, []byte("# build/\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	if err := gitpicker.AddToGitignore(dir, "build/"); err != nil {
		t.Fatalf("the .gitignore should be written: %v", err)
	}

	data, err := os.ReadFile(name)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), "# build/\n") || !strings.Contains(string(data), "\nbuild/\n") {
		t.Fatalf("the .gitignore holds %q", string(data))
	}
}

// TestRemoveFromGitignoreTakesThePathOut checks that the line naming the
// path is taken out of the .gitignore.
func TestRemoveFromGitignoreTakesThePathOut(t *testing.T) {
	dir := t.TempDir()
	name := filepath.Join(dir, ".gitignore")
	if err := os.WriteFile(name, []byte("*.log\nbuild/\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	if err := gitpicker.RemoveFromGitignore(dir, "build/"); err != nil {
		t.Fatalf("the path should be taken out: %v", err)
	}

	data, err := os.ReadFile(name)
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != "*.log\n" {
		t.Fatalf("the .gitignore holds %q", string(data))
	}
}

// TestRemoveFromGitignoreKeepsTheRest checks that the other lines and the
// comments are left as they were.
func TestRemoveFromGitignoreKeepsTheRest(t *testing.T) {
	dir := t.TempDir()
	name := filepath.Join(dir, ".gitignore")
	if err := os.WriteFile(name, []byte("# a comment\n*.log\n\nbuild/\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	if err := gitpicker.RemoveFromGitignore(dir, "build/"); err != nil {
		t.Fatalf("the path should be taken out: %v", err)
	}

	data, err := os.ReadFile(name)
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != "# a comment\n*.log\n\n" {
		t.Fatalf("the .gitignore holds %q", string(data))
	}
}

// TestRemoveFromGitignoreWithNoFileThere checks that taking a path out of
// a .gitignore that is not there goes wrong in no way.
func TestRemoveFromGitignoreWithNoFileThere(t *testing.T) {
	dir := t.TempDir()

	if err := gitpicker.RemoveFromGitignore(dir, "build/"); err != nil {
		t.Fatalf("nothing should have gone wrong: %v", err)
	}

	if _, err := os.Stat(filepath.Join(dir, ".gitignore")); !os.IsNotExist(err) {
		t.Fatal("there should be no .gitignore")
	}
}

// TestRemoveFromGitignoreTakesAnEmptyFileAway checks that a .gitignore
// with nothing left in it is removed, because a repository without one is
// the same as one with an empty one.
func TestRemoveFromGitignoreTakesAnEmptyFileAway(t *testing.T) {
	dir := t.TempDir()

	if err := gitpicker.AddToGitignore(dir, "build/"); err != nil {
		t.Fatal(err)
	}
	if err := gitpicker.RemoveFromGitignore(dir, "build/"); err != nil {
		t.Fatalf("the path should be taken out: %v", err)
	}

	if _, err := os.Stat(filepath.Join(dir, ".gitignore")); !os.IsNotExist(err) {
		t.Fatal("the empty .gitignore should have been removed")
	}
}

// TestTheRoundTripWithGit checks the whole way round with git itself: git
// stops reporting a file that is in the .gitignore, and starts again when
// the line is taken out.
func TestTheRoundTripWithGit(t *testing.T) {
	dir := t.TempDir()
	runGitIn(t, dir, "init")
	if err := os.WriteFile(filepath.Join(dir, "notes.txt"), []byte("hello"), 0o644); err != nil {
		t.Fatal(err)
	}

	if !strings.Contains(runGitIn(t, dir, "status", "--porcelain"), "notes.txt") {
		t.Fatal("git should report the file to start with")
	}

	if err := gitpicker.AddToGitignore(dir, "notes.txt"); err != nil {
		t.Fatalf("the .gitignore should be written: %v", err)
	}
	if strings.Contains(runGitIn(t, dir, "status", "--porcelain"), "notes.txt") {
		t.Fatal("git should not report a file it is ignoring")
	}

	if err := gitpicker.RemoveFromGitignore(dir, "notes.txt"); err != nil {
		t.Fatalf("the path should be taken out: %v", err)
	}
	if !strings.Contains(runGitIn(t, dir, "status", "--porcelain"), "notes.txt") {
		t.Fatal("git should report the file again")
	}
}
