package gitpicker_test

// Tests for the screens that stop and wait for a yes or a no.
//
// The picker is not doing anything on these screens, it is waiting for the
// user, so the question is drawn in a colour that nothing else is drawn in.

import (
	"strings"
	"testing"

	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"

	"github.com/ScottYates/GitPicker/gitpicker"
)

// TestTheQuestionStandsOut checks that every screen that waits for an
// answer draws its question in the question colour.
//
// The colour is turned on for the test, because a terminal that has no
// colour cannot show it, and the test would pass either way.
func TestTheQuestionStandsOut(t *testing.T) {
	old := lipgloss.ColorProfile()
	lipgloss.SetColorProfile(termenv.TrueColor)
	defer lipgloss.SetColorProfile(old)

	question := lipgloss.NewStyle().
		Foreground(lipgloss.Color(gitpicker.QuestionColor)).
		Bold(true)

	cases := []struct {
		name string
		view func() string
		want []string
	}{
		{
			name: "push",
			view: func() string {
				m := testModel("main")
				m.Phase = gitpicker.PhasePushConfirm
				m.Current = "main"
				m.RepoName = "myproject"
				return m.View()
			},
			want: []string{question.Render("Push main?")},
		},
		{
			name: "push to an upstream",
			view: func() string {
				m := testModel("main")
				m.Phase = gitpicker.PhasePushConfirm
				m.Current = "main"
				m.SetBranches([]gitpicker.Branch{
					{Name: "main", Upstream: "origin/main"},
				})
				return m.View()
			},
			want: []string{question.Render("Push main to origin/main?")},
		},
		{
			name: "pull request",
			view: func() string {
				m := testModel("main")
				m.Phase = gitpicker.PhasePRConfirm
				m.PrURL = "https://example.test/pr/1"
				return m.View()
			},
			want: []string{question.Render("Open the pull request page?")},
		},
		{
			name: "clipboard",
			view: func() string {
				m := testModel("main")
				m.Phase = gitpicker.PhaseClipboard
				m.ClipAddress = "https://github.com/example/demo.git"
				return m.View()
			},
			want: []string{question.Render("Clone demo?")},
		},
		{
			name: "remove",
			view: func() string {
				m := testModel("main")
				m.Phase = gitpicker.PhaseRemove
				m.RemoveTarget = `C:\repos\demo`
				return m.View()
			},
			want: []string{question.Render(`Remove C:\repos\demo and clone again?`)},
		},
		{
			name: "branch name fix",
			view: func() string {
				m := testModel("main")
				m.Phase = gitpicker.PhaseNameFix
				m.NameBuf = "my branch"
				m.NameFix = "my-branch"
				return m.View()
			},
			// The name that is offered is not coloured, so the question
			// is drawn in two parts around it, with the name as it is.
			want: []string{question.Render("use ") + "my-branch" + question.Render(" instead?")},
		},
		{
			name: "update",
			view: func() string {
				m := testModel("main")
				m.Phase = gitpicker.PhaseUpdateConfirm
				m.UpdatedTo = "v1.22"
				return m.View()
			},
			want: []string{question.Render("Start the new build?")},
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			view := c.view()
			for _, want := range c.want {
				if !strings.Contains(view, want) {
					t.Fatalf("the question should be drawn in the question colour:\n%q", view)
				}
			}
		})
	}
}

// TestTheQuestionIsTheOnlyThingInThatColour checks that the colour is kept
// for the question, so that it still means one thing. The choices under it
// and the hint at the bottom are not drawn in it.
func TestTheQuestionIsTheOnlyThingInThatColour(t *testing.T) {
	old := lipgloss.ColorProfile()
	lipgloss.SetColorProfile(termenv.TrueColor)
	defer lipgloss.SetColorProfile(old)

	question := lipgloss.NewStyle().
		Foreground(lipgloss.Color(gitpicker.QuestionColor)).
		Bold(true)

	m := testModel("main")
	m.Phase = gitpicker.PhasePushConfirm
	m.Current = "main"
	view := m.View()

	if strings.Contains(view, question.Render("yes")) {
		t.Fatalf("the choices should not be drawn in the question colour:\n%q", view)
	}
	if strings.Contains(view, question.Render("y or n")) {
		t.Fatalf("the hint should not be drawn in the question colour:\n%q", view)
	}
}
