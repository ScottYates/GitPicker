package gitpicker_test

// Tests for the pull request page: the address that is opened, the branch
// the request goes back to, and the question about opening it.

import (
	"errors"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/ScottYates/GitPicker/gitpicker"
)

// githubPushOutput is what git prints at the end of a push to GitHub when
// the branch has no pull request yet.
const githubPushOutput = `To github.com:owner/repo.git
   8f4c1a2..9b7d3e4  feature/pr -> feature/pr

remote:
remote: Create a pull request for 'feature/pr' on GitHub by visiting:
remote:      https://github.com/owner/repo/pull/new/feature/pr
remote:
`

// githubExistingPushOutput is what git prints when the branch already has a
// pull request.
const githubExistingPushOutput = `To github.com:owner/repo.git
   8f4c1a2..9b7d3e4  feature/pr -> feature/pr

remote:
remote: View the pull request for 'feature/pr' on GitHub by visiting:
remote:      https://github.com/owner/repo/pull/42
remote:
`

// githubPushOutputFor is the output git prints at the end of a push to
// GitHub for a branch.
func githubPushOutputFor(branch string) string {
	return strings.ReplaceAll(githubPushOutput, "feature/pr", branch)
}

// makeTestRepoWithDevelop is a repository with a remote that has a develop
// branch on it, and a feature branch that was branched from develop.
func makeTestRepoWithDevelop(t *testing.T) string {
	t.Helper()
	repo, _ := makeTestRepoWithRemote(t)

	runGitIn(t, repo, "branch", "develop")
	runGitIn(t, repo, "push", "-q", "origin", "develop")
	runGitIn(t, repo, "switch", "-q", "-c", "feature/pr", "develop")

	return repo
}

// stashPushOutput is what Bitbucket Server prints at the end of a push when
// the branch has no pull request yet. The remote is addressed over ssh.
const stashPushOutput = `To ssh://stash.wrberkley.com:7999/matt/jenkins-pipelines.git
   84167724..a88966ba  MATT-15508-harmonize-PROD-into-UAT -> MATT-15508-harmonize-PROD-into-UAT
remote: Create pull request for MATT-15508-harmonize-PROD-into-UAT:
remote:   https://stash.wrberkley.com/projects/MATT/repos/jenkins-pipelines/pull-requests?create&sourceBranch=refs%2Fheads%2FMATT-15508-harmonize-PROD-into-UAT
remote:
`

// gitlabPushOutput is what GitLab prints at the end of a push.
const gitlabPushOutput = `To gitlab.com:owner/repo.git
   8f4c1a2..9b7d3e4  feature/pr -> feature/pr
remote: To create a merge request for feature/pr, visit:
remote:   https://gitlab.com/owner/repo/-/merge_requests/new?merge_request%5Bsource_branch%5D=feature%2Fpr
remote:
`

func TestTheAddressIsTakenFromWhatGitPrinted(t *testing.T) {
	repo := makeTestRepoWithDevelop(t)

	got := gitpicker.PullRequestURL(repo, githubPushOutput)

	want := "https://github.com/owner/repo/compare/develop...feature/pr?quick_pull=1"
	if got != want {
		t.Fatalf("the address: got %q, want %q", got, want)
	}
}

func TestAnExistingPullRequestIsOpenedAsItIs(t *testing.T) {
	// The pull request already exists, so its own address is the one to
	// open, base branch and all.
	repo := makeTestRepoWithDevelop(t)

	got := gitpicker.PullRequestURL(repo, githubExistingPushOutput)

	want := "https://github.com/owner/repo/pull/42"
	if got != want {
		t.Fatalf("the address: got %q, want %q", got, want)
	}
}

func TestThePageBitbucketServerPrintedIsOpenedAsItIs(t *testing.T) {
	// The remote is addressed over ssh and the page is on a host that is
	// not GitHub, so the address git printed is the one to open.
	repo := makeTestRepoWithDevelop(t)

	got := gitpicker.PullRequestURL(repo, stashPushOutput)

	want := "https://stash.wrberkley.com/projects/MATT/repos/jenkins-pipelines/pull-requests?create&sourceBranch=refs%2Fheads%2FMATT-15508-harmonize-PROD-into-UAT"
	if got != want {
		t.Fatalf("the address: got %q, want %q", got, want)
	}
}

func TestThePageGitLabPrintedIsOpenedAsItIs(t *testing.T) {
	repo := makeTestRepoWithDevelop(t)

	got := gitpicker.PullRequestURL(repo, gitlabPushOutput)

	want := "https://gitlab.com/owner/repo/-/merge_requests/new?merge_request%5Bsource_branch%5D=feature%2Fpr"
	if got != want {
		t.Fatalf("the address: got %q, want %q", got, want)
	}
}

func TestAnAddressOnAnotherHostIsNotRebuiltWithTheBase(t *testing.T) {
	// Only GitHub has a page the picker knows how to rebuild, so a page
	// on any other host keeps what git printed.
	repo := makeTestRepoWithDevelop(t)

	got := gitpicker.PullRequestURL(repo, stashPushOutput)

	if strings.Contains(got, "develop") {
		t.Fatalf("the base branch should not have been added, got %q", got)
	}
}

func TestARemoteAddressOverSshIsNotAPage(t *testing.T) {
	// The line that says where the push went is not a page to open, and
	// an ssh address is not one either.
	repo := makeTestRepoWithDevelop(t)

	output := "To ssh://stash.wrberkley.com:7999/matt/jenkins-pipelines.git\n" +
		"   84167724..a88966ba  feature/pr -> feature/pr\n"

	if got := gitpicker.PullRequestURL(repo, output); got != "" {
		t.Fatalf("there should be nothing to open, got %q", got)
	}
}

func TestTheAddressOfTheRepositoryIsNotAPage(t *testing.T) {
	// A repository can be named after anything, so the address the push
	// went to is never taken for a page even when its name looks like one.
	repo := makeTestRepoWithDevelop(t)

	output := "To https://github.com/owner/pull-requests.git\n" +
		"   8f4c1a2..9b7d3e4  feature/pr -> feature/pr\n"

	if got := gitpicker.PullRequestURL(repo, output); got != "" {
		t.Fatalf("there should be nothing to open, got %q", got)
	}
}

func TestAPushWithNothingToOpenIsNotOffered(t *testing.T) {
	repo := makeTestRepoWithDevelop(t)

	// A push to a plain folder on disk says nothing about a pull request.
	output := "To /tmp/repo\n   8f4c1a2..9b7d3e4  feature/pr -> feature/pr\n"

	if got := gitpicker.PullRequestURL(repo, output); got != "" {
		t.Fatalf("there should be nothing to open, got %q", got)
	}
}

func TestTheBaseIsTheBranchTheWorkWasBranchedFrom(t *testing.T) {
	// The branch was made from develop, so the pull request goes back to
	// develop and not to the default branch.
	repo := makeTestRepoWithDevelop(t)

	base := gitpicker.PullRequestBase(repo, "feature/pr")

	if base != "develop" {
		t.Fatalf("the base: got %q, want %q", base, "develop")
	}
}

func TestTheBaseIsFoundWhenTheBranchWasCreatedFromHead(t *testing.T) {
	// A branch created with no starting point is recorded as "Created from
	// HEAD", and the HEAD reflog says which branch it was made from.
	repo := makeTestRepoWithDevelop(t)
	runGitIn(t, repo, "switch", "-q", "develop")
	runGitIn(t, repo, "switch", "-q", "-c", "feature/y")

	base := gitpicker.PullRequestBase(repo, "feature/y")

	if base != "develop" {
		t.Fatalf("the base: got %q, want %q", base, "develop")
	}
}

func TestTheBaseIsLeftOutWhenItIsNotOnTheRemote(t *testing.T) {
	// A pull request can only be made against a branch that is in the
	// repository, so a branch that is only local is no use.
	repo := makeTestRepoWithDevelop(t)
	runGitIn(t, repo, "switch", "-q", "-c", "feature/z", "develop")
	runGitIn(t, repo, "branch", "local-only")

	base := gitpicker.PullRequestBase(repo, "feature/z")
	if base != "develop" {
		t.Fatalf("the base: got %q, want %q", base, "develop")
	}

	// A branch made from one that never went to the remote has no base to
	// offer.
	runGitIn(t, repo, "switch", "-q", "-c", "feature/w", "local-only")
	if got := gitpicker.PullRequestBase(repo, "feature/w"); got != "" {
		t.Fatalf("a base that is not on the remote should be left out, got %q", got)
	}
}

func TestTheAddressIsLeftAloneWhenThereIsNoBase(t *testing.T) {
	// Without a base the address git printed is used, which leaves GitHub
	// to pick its default.
	repo := makeTestRepoWithDevelop(t)
	runGitIn(t, repo, "branch", "local-only")
	runGitIn(t, repo, "switch", "-q", "-c", "feature/w", "local-only")

	got := gitpicker.PullRequestURL(repo, githubPushOutputFor("feature/w"))

	if !strings.HasPrefix(got, "https://github.com/owner/repo/pull/new/") {
		t.Fatalf("the address should be the one git printed, got %q", got)
	}
}

func TestAPushWithAPullRequestAsksAboutOpeningIt(t *testing.T) {
	m := testModel("master")
	m.Phase = gitpicker.PhaseList

	next, _ := m.Update(gitpicker.PushDoneMsg{PrURL: "https://github.com/owner/repo/pull/42"})
	m = next.(gitpicker.Model)

	// The output comes first, and the question about the page comes
	// after it has been read.
	if m.Phase != gitpicker.PhaseOutput {
		t.Fatalf("the output should be on screen, got phase %d", m.Phase)
	}
	if m.AfterOutput != gitpicker.AfterPRConfirm {
		t.Fatalf("the page should be offered after the output, got %q", m.AfterOutput)
	}

	// Closing the output leads to the question.
	next, _ = m.HandleKey(keyMsg("esc"))
	m = next.(gitpicker.Model)

	if m.Phase != gitpicker.PhasePRConfirm {
		t.Fatalf("the picker should ask about the page, got phase %d", m.Phase)
	}
	if m.PrURL != "https://github.com/owner/repo/pull/42" {
		t.Fatalf("the address should be kept, got %q", m.PrURL)
	}
	if m.PrChoice != 0 {
		t.Fatal("yes should be the starting answer")
	}
}

func TestAPushWithNothingToOpenAsksNothing(t *testing.T) {
	m := testModel("master")
	m.Phase = gitpicker.PhaseList

	next, _ := m.Update(gitpicker.PushDoneMsg{})
	m = next.(gitpicker.Model)

	// The output is still shown, but there is no page to ask about.
	if m.Phase != gitpicker.PhaseOutput {
		t.Fatalf("the output should be on screen, got phase %d", m.Phase)
	}
	if m.AfterOutput != gitpicker.AfterNothing {
		t.Fatalf("there is nothing to ask about, got %q", m.AfterOutput)
	}
}

func TestTheBrowserIsOpenedWithTheAddress(t *testing.T) {
	var opened []string
	old := gitpicker.OpenBrowser
	gitpicker.OpenBrowser = func(address string) error {
		opened = append(opened, address)
		return nil
	}
	t.Cleanup(func() { gitpicker.OpenBrowser = old })

	m := testModel("master")
	m.Phase = gitpicker.PhasePRConfirm
	m.PrURL = "https://github.com/owner/repo/pull/42"

	next, cmd := m.HandleKey(keyMsg("y"))
	m = next.(gitpicker.Model)

	if cmd == nil {
		t.Fatal("yes should have started opening the page")
	}
	if _, ok := cmd().(gitpicker.BrowserDoneMsg); !ok {
		t.Fatal("opening the page should report back")
	}

	if len(opened) != 1 {
		t.Fatalf("the browser should have been asked once, got %d", len(opened))
	}
	if opened[0] != "https://github.com/owner/repo/pull/42" {
		t.Fatalf("the address: got %q", opened[0])
	}
	if m.Phase != gitpicker.PhaseList {
		t.Fatalf("the picker should be back on the list, got phase %d", m.Phase)
	}
}

func TestThePickerLeavesOnceThePageIsOpen(t *testing.T) {
	// The page is what the push was for, so once it is open the picker
	// has nothing left to do and leaves.
	m := testModel("master")
	m.Phase = gitpicker.PhasePRConfirm
	m.PrURL = "https://github.com/owner/repo/pull/42"

	next, _ := m.HandleKey(keyMsg("y"))
	m = next.(gitpicker.Model)
	if !m.QuitAfterBrowser {
		t.Fatal("yes should mean the picker leaves once the page is open")
	}

	next, cmd := m.Update(gitpicker.BrowserDoneMsg{URL: "https://github.com/owner/repo/pull/42"})
	m = next.(gitpicker.Model)
	if cmd == nil {
		t.Fatal("the picker should leave")
	}
	if _, ok := cmd().(tea.QuitMsg); !ok {
		t.Fatalf("the command should be the one that leaves, got %T", cmd())
	}
}

func TestThePickerStaysWhenTheBrowserCouldNotBeStarted(t *testing.T) {
	// The page was not opened, so leaving would lose the address. The
	// question comes back with it instead.
	m := testModel("master")
	m.Phase = gitpicker.PhasePRConfirm
	m.PrURL = "https://github.com/owner/repo/pull/42"

	next, _ := m.HandleKey(keyMsg("y"))
	m = next.(gitpicker.Model)

	next, cmd := m.Update(gitpicker.BrowserDoneMsg{
		URL: "https://github.com/owner/repo/pull/42",
		Err: errors.New("no browser here"),
	})
	m = next.(gitpicker.Model)

	if cmd != nil {
		t.Fatal("the picker should stay when the page was not opened")
	}
	if m.QuitAfterBrowser {
		t.Fatal("the picker should not leave after a failure")
	}
	if m.Phase != gitpicker.PhasePRConfirm {
		t.Fatalf("the question should come back, got phase %d", m.Phase)
	}
	if m.PrURL != "https://github.com/owner/repo/pull/42" {
		t.Fatalf("the address should still be there, got %q", m.PrURL)
	}
	if !m.StatusErr {
		t.Fatal("the reason should be shown as an error")
	}
}

func TestAnsweringNoDoesNotLeaveThePicker(t *testing.T) {
	m := testModel("master")
	m.Phase = gitpicker.PhasePRConfirm
	m.PrURL = "https://github.com/owner/repo/pull/42"

	next, _ := m.HandleKey(keyMsg("n"))
	m = next.(gitpicker.Model)

	if m.QuitAfterBrowser {
		t.Fatal("no should not leave the picker")
	}
	if m.Phase != gitpicker.PhaseList {
		t.Fatalf("the picker should be back on the list, got phase %d", m.Phase)
	}
}

func TestAnsweringNoOpensNothing(t *testing.T) {
	var opened []string
	old := gitpicker.OpenBrowser
	gitpicker.OpenBrowser = func(address string) error {
		opened = append(opened, address)
		return nil
	}
	t.Cleanup(func() { gitpicker.OpenBrowser = old })

	m := testModel("master")
	m.Phase = gitpicker.PhasePRConfirm
	m.PrURL = "https://github.com/owner/repo/pull/42"

	next, cmd := m.HandleKey(keyMsg("n"))
	m = next.(gitpicker.Model)

	if cmd != nil {
		t.Fatal("no should not have started anything")
	}
	if len(opened) != 0 {
		t.Fatalf("the browser should not have been asked, got %v", opened)
	}
	if m.Phase != gitpicker.PhaseList {
		t.Fatalf("the picker should be back on the list, got phase %d", m.Phase)
	}
}

func TestTheQuestionCanBeAnsweredWithTheArrowKeys(t *testing.T) {
	m := testModel("master")
	m.Phase = gitpicker.PhasePRConfirm
	m.PrURL = "https://github.com/owner/repo/pull/42"

	next, _ := m.HandleKey(keyMsg("down"))
	m = next.(gitpicker.Model)
	if m.PrChoice != 1 {
		t.Fatalf("down should have moved to no, got %d", m.PrChoice)
	}

	next, cmd := m.HandleKey(keyMsg("enter"))
	m = next.(gitpicker.Model)
	if cmd != nil {
		t.Fatal("no should not have started anything")
	}
	if m.Phase != gitpicker.PhaseList {
		t.Fatalf("the picker should be back on the list, got phase %d", m.Phase)
	}
}

func TestTheQuestionShowsTheAddress(t *testing.T) {
	m := testModel("master")
	m.Width = 60
	m.Phase = gitpicker.PhasePRConfirm
	m.PrURL = "https://github.com/owner/repo/pull/42"

	panel := visible(m.ViewPRConfirm())
	t.Logf("the question:\n%s", panel)

	if !strings.Contains(panel, "Open the pull request page?") {
		t.Fatalf("the question should be on screen:\n%s", panel)
	}
	if !strings.Contains(panel, "https://github.com/owner/repo/pull/42") {
		t.Fatalf("the address should be on screen:\n%s", panel)
	}
}
