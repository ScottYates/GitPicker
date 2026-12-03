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
