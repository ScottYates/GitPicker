package gitpicker_test

// Tests for the self update: the version comparison, the release page and
// the swap of the running build for the new one.

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/ScottYates/GitPicker/gitpicker"
)

func TestParseVersion(t *testing.T) {
	cases := []struct {
		tag   string
		major int
		minor int
		ok    bool
	}{
		{"v1.9", 1, 9, true},
		{"v1.10", 1, 10, true},
		{"1.10", 1, 10, true},
		{"v2.0", 2, 0, true},
		{"v1", 1, 0, true},
		{"v1.9.3", 1, 9, true},
		{"", 0, 0, false},
		{"vX.Y", 0, 0, false},
	}
	for _, c := range cases {
		major, minor, ok := gitpicker.ParseVersion(c.tag)
		if ok != c.ok {
			t.Fatalf("%q: got ok %v, want %v", c.tag, ok, c.ok)
		}
		if ok && (major != c.major || minor != c.minor) {
			t.Fatalf("%q: got %d.%d, want %d.%d", c.tag, major, minor, c.major, c.minor)
		}
	}
}

func TestNewerVersion(t *testing.T) {
	cases := []struct {
		tag     string
		current string
		newer   bool
	}{
		{"v1.10", "v1.9", true},
		{"v1.9", "v1.9", false},
		{"v1.8", "v1.9", false},
		{"v2.0", "v1.9", true},
		{"v1.10", "v1.10", false},
		{"nonsense", "v1.9", false},
	}
	for _, c := range cases {
		if got := gitpicker.NewerVersion(c.tag, c.current); got != c.newer {
			t.Fatalf("%q against %q: got %v, want %v", c.tag, c.current, got, c.newer)
		}
	}
}

func TestLatestReleaseReadsThePage(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("User-Agent") == "" {
			t.Error("the request should say who it is")
		}
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"tag_name":"v1.10","assets":[{"name":"git-picker.exe","browser_download_url":"https://example.invalid/git-picker.exe"}]}`))
	}))
	defer server.Close()

	rel, err := gitpicker.LatestRelease(context.Background(), server.Client(), server.URL)
	if err != nil {
		t.Fatalf("the release page should be read: %v", err)
	}
	if rel.TagName != "v1.10" {
		t.Fatalf("got the tag %q, want v1.10", rel.TagName)
	}
	asset, ok := rel.Asset(gitpicker.UpdateAsset)
	if !ok {
		t.Fatalf("the release should have the %s in it", gitpicker.UpdateAsset)
	}
	if asset.BrowserDownloadURL != "https://example.invalid/git-picker.exe" {
		t.Fatalf("got the address %q", asset.BrowserDownloadURL)
	}
}

func TestLatestReleaseFailsOnABadAnswer(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer server.Close()

	if _, err := gitpicker.LatestRelease(context.Background(), server.Client(), server.URL); err == nil {
		t.Fatal("a failed request should be an error")
	}
}

func TestInstallUpdateSwapsTheBuild(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "git-picker.exe")
	if err := os.WriteFile(path, []byte("the old build"), 0o755); err != nil {
		t.Fatal(err)
	}

	if err := gitpicker.InstallUpdate(path, []byte("the new build")); err != nil {
		t.Fatalf("the build should be swapped: %v", err)
	}

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != "the new build" {
		t.Fatalf("the new build is not in place: %q", string(data))
	}

	// The old one is moved aside rather than removed, because Windows
	// will not remove a program that is running.
	old := path + gitpicker.UpdateOld
	if _, err := os.Stat(old); err != nil {
		t.Fatalf("the old build should have been kept aside: %v", err)
	}
}

// TestTheUpdateReplacesTheFileThatIsRunning checks that the build that is
// running is the one that is replaced.
//
// This is the whole point of the update: the file the user has is the file
// that gets the new build, under the same name, so the program is still
// where it was and still starts the same way.
func TestTheUpdateReplacesTheFileThatIsRunning(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "git-picker.exe")
	if err := os.WriteFile(path, []byte("the old build"), 0o755); err != nil {
		t.Fatal(err)
	}

	if err := gitpicker.InstallUpdate(path, []byte("the new build")); err != nil {
		t.Fatalf("the build should be swapped: %v", err)
	}

	// The file is still there, under the same name.
	info, err := os.Stat(path)
	if err != nil {
		t.Fatalf("the build should still be there: %v", err)
	}
	if info.Size() != int64(len("the new build")) {
		t.Fatalf("the build is the wrong size: %d", info.Size())
	}

	// And nothing is left over but the old build, which is kept aside.
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range entries {
		if entry.Name() == "git-picker.exe" {
			continue
		}
		if entry.Name() != "git-picker.exe"+gitpicker.UpdateOld {
			t.Fatalf("the update left %q behind", entry.Name())
		}
	}
}

// TestASecondUpdateInARowWorks checks that the update works when it is done
// twice without the picker being started again in between.
//
// The build that was replaced by the first update is still there, and
// Windows will not rename a file onto a file that is already there, so the
// second update has to put the old build somewhere else.
func TestASecondUpdateInARowWorks(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "git-picker.exe")
	if err := os.WriteFile(path, []byte("the first build"), 0o755); err != nil {
		t.Fatal(err)
	}

	if err := gitpicker.InstallUpdate(path, []byte("the second build")); err != nil {
		t.Fatalf("the first update should work: %v", err)
	}
	if err := gitpicker.InstallUpdate(path, []byte("the third build")); err != nil {
		t.Fatalf("the second update should work: %v", err)
	}

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != "the third build" {
		t.Fatalf("the newest build is not in place: %q", string(data))
	}

	// Both of the builds that were replaced are kept aside, each under a
	// name of its own.
	for _, want := range []string{"the first build", "the second build"} {
		found := false
		for _, name := range []string{
			path + gitpicker.UpdateOld,
			path + gitpicker.UpdateOld + ".1",
			path + gitpicker.UpdateOld + ".2",
		} {
			data, err := os.ReadFile(name)
			if err != nil {
				continue
			}
			if string(data) == want {
				found = true
			}
		}
		if !found {
			t.Fatalf("the build %q was not kept aside", want)
		}
	}
}

// TestTheOldBuildsAreClearedAway checks that the builds that were replaced
// are cleared away when the picker starts.
func TestTheOldBuildsAreClearedAway(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "git-picker.exe")
	for _, name := range []string{
		path + gitpicker.UpdateOld,
		path + gitpicker.UpdateOld + ".1",
		path + gitpicker.UpdateOld + ".2",
	} {
		if err := os.WriteFile(name, []byte("an old build"), 0o755); err != nil {
			t.Fatal(err)
		}
	}

	gitpicker.RemoveOldBuild(path)

	for _, name := range []string{
		path + gitpicker.UpdateOld,
		path + gitpicker.UpdateOld + ".1",
		path + gitpicker.UpdateOld + ".2",
	} {
		if _, err := os.Stat(name); !os.IsNotExist(err) {
			t.Fatalf("the old build %q should be gone", name)
		}
	}
}

// TestThePathOfTheRunningBuildIsKept checks that the path of the build that
// is running is the path the picker was started from.
//
// The update puts the new build there, and the new build is started from
// there, so the two have to be the same place.
func TestThePathOfTheRunningBuildIsKept(t *testing.T) {
	path, err := gitpicker.RunningPath()
	if err != nil {
		t.Fatalf("the path of the running build should be found: %v", err)
	}
	want, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	if path != want {
		t.Fatalf("the running build is at %q, want %q", path, want)
	}
}

func TestRemoveOldBuildClearsItAway(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "git-picker.exe")
	if err := os.WriteFile(path+gitpicker.UpdateOld, []byte("the old build"), 0o755); err != nil {
		t.Fatal(err)
	}

	gitpicker.RemoveOldBuild(path)

	if _, err := os.Stat(path + gitpicker.UpdateOld); !os.IsNotExist(err) {
		t.Fatal("the old build should be gone")
	}
}
