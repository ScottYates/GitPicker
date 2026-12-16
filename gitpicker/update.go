package gitpicker

// Updating the picker itself.
//
// The builds are published on the GitHub releases page, so the picker can ask
// which one is the newest and put it in place of the one that is running.
//
// Windows will not let a running program be overwritten, but it will let it
// be renamed, so the old build is moved aside and the new one takes its
// name. The old build is cleared away the next time the picker starts, when
// nothing is holding it open any more.

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	tea "github.com/charmbracelet/bubbletea"
)

const (
	// updateOwner and updateRepo are where the builds are published.
	updateOwner = "ScottYates"
	updateRepo  = "GitPicker"

	// updateAPI is where the newest release is described.
	updateAPI = "https://api.github.com/repos/" + updateOwner + "/" + updateRepo + "/releases/latest"

	// updateAsset is the name of the build in a release.
	UpdateAsset = "git-picker.exe"

	// updateOld is the name the build that was replaced is kept under
	// until the picker can clear it away.
	UpdateOld = ".old"
)

// release is what the GitHub API says about the newest release.
type release struct {
	TagName string         `json:"tag_name"`
	Assets  []releaseAsset `json:"assets"`
}

// releaseAsset is one file in a release.
type releaseAsset struct {
	Name               string `json:"name"`
	BrowserDownloadURL string `json:"browser_download_url"`
}

// asset finds a file in the release.
func (r *release) Asset(name string) (releaseAsset, bool) {
	for _, asset := range r.Assets {
		if asset.Name == name {
			return asset, true
		}
	}
	return releaseAsset{}, false
}

// updateDoneMsg reports what the update did.
type UpdateDoneMsg struct {
	// version is the version that is now in place.
	Version string

	// updated is true when the build was put in place.
	Updated bool

	Err error
}

// updateCmd fetches the newest build and puts it in place.
//
// The work is done away from the keyboard, so the picker keeps drawing while
// the download runs.
func updateCmd(current string) tea.Cmd {
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
		defer cancel()

		client := &http.Client{Timeout: 60 * time.Second}

		rel, err := LatestRelease(ctx, client, updateAPI)
		if err != nil {
			return UpdateDoneMsg{Err: err}
		}
		if !NewerVersion(rel.TagName, current) {
			return UpdateDoneMsg{Version: rel.TagName}
		}

		asset, ok := rel.Asset(UpdateAsset)
		if !ok {
			return UpdateDoneMsg{Err: fmt.Errorf("the release %s has no %s in it", rel.TagName, UpdateAsset)}
		}

		data, err := download(ctx, client, asset.BrowserDownloadURL)
		if err != nil {
			return UpdateDoneMsg{Err: err}
		}

		path, err := RunningPath()
		if err != nil {
			return UpdateDoneMsg{Err: err}
		}
		if err := InstallUpdate(path, data); err != nil {
			return UpdateDoneMsg{Err: err}
		}
		return UpdateDoneMsg{Version: rel.TagName, Updated: true}
	}
}

// RunningPath is where the build that is running is.
//
// It is worked out once, when the picker starts, and then kept, because the
// build is renamed aside while it is being updated. The path of a running
// program can follow that rename, and then the new build would be looked for
// under the name of the old one.
var RunningPath = sync.OnceValues(func() (string, error) {
	return os.Executable()
})

// latestRelease asks GitHub which release is the newest.
func LatestRelease(ctx context.Context, client *http.Client, apiURL string) (*release, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, apiURL, nil)
	if err != nil {
		return nil, err
	}
	// GitHub turns away a request that does not say who it is.
	req.Header.Set("User-Agent", "git-picker/"+Version)
	req.Header.Set("Accept", "application/vnd.github+json")

	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("the release page answered %s", resp.Status)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	var rel release
	if err := json.Unmarshal(body, &rel); err != nil {
		return nil, err
	}
	if rel.TagName == "" {
		return nil, fmt.Errorf("the release page did not name a release")
	}
	return &rel, nil
}

// download fetches a file.
func download(ctx context.Context, client *http.Client, url string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "git-picker/"+Version)

	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("the download answered %s", resp.Status)
	}
	return io.ReadAll(resp.Body)
}

// parseVersion reads a tag like v1.10 as the two numbers it is made of.
//
// The tag is the version with a v in front of it, and the numbers are the
// major and the minor one.
func ParseVersion(tag string) (int, int, bool) {
	text := strings.TrimPrefix(strings.TrimSpace(tag), "v")
	if text == "" {
		return 0, 0, false
	}
	parts := strings.SplitN(text, ".", 3)
	major, err := strconv.Atoi(parts[0])
	if err != nil {
		return 0, 0, false
	}
	minor := 0
	if len(parts) > 1 {
		minor, err = strconv.Atoi(parts[1])
		if err != nil {
			return 0, 0, false
		}
	}
	return major, minor, true
}

// newerVersion reports whether the tag is a newer build than the version
// that is running.
func NewerVersion(tag string, current string) bool {
	tagMajor, tagMinor, ok := ParseVersion(tag)
	if !ok {
		return false
	}
	curMajor, curMinor, ok := ParseVersion(current)
	if !ok {
		return false
	}
	if tagMajor != curMajor {
		return tagMajor > curMajor
	}
	return tagMinor > curMinor
}

// installUpdate puts the new build in place of the running one.
//
// The new build is written beside the running one first, so the two are on
// the same disk and the swap is a rename. The running one is moved aside
// rather than removed, because Windows will not remove a program that is
// running.
//
// The name the old build is moved to is one that is not taken, so an update
// works even when the build it replaces was itself put there by an update.
// Windows will not rename a file onto a file that is already there, and the
// build that was replaced may still be running, so it cannot be deleted
// either.
func InstallUpdate(path string, data []byte) error {
	newPath := path + ".new"

	if err := os.WriteFile(newPath, data, 0o755); err != nil {
		return err
	}

	oldPath, err := freeOldPath(path)
	if err != nil {
		os.Remove(newPath)
		return err
	}
	if err := os.Rename(path, oldPath); err != nil {
		os.Remove(newPath)
		return err
	}
	if err := os.Rename(newPath, path); err != nil {
		// The old build goes back, so the picker still runs.
		os.Rename(oldPath, path)
		os.Remove(newPath)
		return err
	}
	return nil
}

// freeOldPath is a name for the build that is about to be replaced.
//
// The name has to be one that is not taken: Windows will not rename a file
// onto a file that is already there, and the build that the last update
// replaced may still be running, so it cannot be deleted to make room.
func freeOldPath(path string) (string, error) {
	oldPath := path + UpdateOld
	for i := 1; ; i++ {
		_, err := os.Stat(oldPath)
		if err == nil {
			oldPath = fmt.Sprintf("%s.%d", path+UpdateOld, i)
			continue
		}
		if os.IsNotExist(err) {
			return oldPath, nil
		}
		return "", err
	}
}

// removeOldBuild clears away the builds that were replaced.
//
// It is called when the picker starts, by which time the build that was
// running has finished with its file. A build that is still running cannot
// be deleted, so it is left for the next time.
func RemoveOldBuild(path string) {
	os.Remove(path + UpdateOld)
	for i := 1; ; i++ {
		oldPath := fmt.Sprintf("%s.%d", path+UpdateOld, i)
		if _, err := os.Stat(oldPath); err != nil {
			return
		}
		os.Remove(oldPath)
	}
}

// relaunch starts the build that was just put in place and waits for it.
//
// The console belongs to one program at a time, so the picker has left it
// before the new build takes it over. The new build is started in the
// folder the picker was working in, and its exit code is the picker's.
func relaunch(path string) (int, error) {
	// A key that is let go of a moment after it was pressed leaves a
	// record behind in the console, and the new build would read it as a
	// key press of its own.
	flushConsoleInput()

	dir, err := os.Getwd()
	if err != nil {
		dir = filepath.Dir(path)
	}

	cmd := exec.Command(path)
	cmd.Dir = dir
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Run(); err != nil {
		if exit, ok := err.(*exec.ExitError); ok {
			return exit.ExitCode(), nil
		}
		return 1, err
	}
	return 0, nil
}

// handleUpdateConfirmKey acts on a key press on the question about starting
// the new build.
//
// Saying yes leaves the picker, which has put the console back as it found
// it, and the new build takes the console over. Saying no leaves the picker
// open with the new build waiting for the next time it is started.
func (m Model) handleUpdateConfirmKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch keyName(msg) {
	case "y":
		return m.startTheNewBuild()
	case "n", "esc":
		return m.keepTheOldBuild()
	case "up":
		if m.updateChoice > 0 {
			m.updateChoice--
		}
		return m, nil
	case "down":
		if m.updateChoice < 1 {
			m.updateChoice++
		}
		return m, nil
	case "enter":
		// Enter chooses the line the pointer is on, which is what the hint
		// under the question says.
		if m.updateChoice == 0 {
			return m.startTheNewBuild()
		}
		return m.keepTheOldBuild()
	}
	return m, nil
}

// startTheNewBuild leaves the picker, which has put the console back as it
// found it, and the new build takes the console over.
func (m Model) startTheNewBuild() (tea.Model, tea.Cmd) {
	// The path is the one the picker was started from, which is where the
	// new build was put, so the build that takes over is the new one and
	// not the old one.
	path, err := RunningPath()
	if err != nil {
		m.Phase = PhaseList
		m.Status = "the update went in, but it could not be started: " + firstLine(err.Error())
		m.StatusErr = true
		return m, nil
	}
	m.Relaunch = path
	return m, tea.Quit
}

// keepTheOldBuild leaves the picker open with the new build waiting for the
// next time it is started.
func (m Model) keepTheOldBuild() (tea.Model, tea.Cmd) {
	m.Phase = PhaseList
	m.Status = "updated to " + m.UpdatedTo + ", start the picker again to use it"
	m.StatusErr = false
	return m, nil
}

// viewUpdateConfirm asks whether the new build should be started.
func (m Model) viewUpdateConfirm() string {
	var b strings.Builder

	b.WriteString("  " + "updated" + "\n\n")

	b.WriteString(fmt.Sprintf("%s is in place.\n", m.UpdatedTo))
	b.WriteString(fmt.Sprintf("the running copy is still %s.\n", Version))
	b.WriteString("\n")
	b.WriteString(questionLine("", "Start the new build?"))
	b.WriteString("\n")

	yes := "  start it now"
	no := "  not now"
	if m.updateChoice == 0 {
		yes = Pointer + " start it now"
	} else {
		no = Pointer + " not now"
	}
	b.WriteString(yes + "\n")
	b.WriteString(no + "\n")

	b.WriteString(styleInfo.Render("y or n, enter to choose, esc to skip"))
	return b.String()
}
