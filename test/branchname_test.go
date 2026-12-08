package gitpicker_test

// Tests for the name of a branch: what git refuses, what the picker offers
// in its place, and the question about using it.

import (
	"os/exec"
	"strings"
	"testing"

	"github.com/ScottYates/GitPicker/gitpicker"
)

// gitTakesTheName asks git itself whether it would take a branch name.
func gitTakesTheName(t *testing.T, name string) bool {
	t.Helper()
	cmd := exec.Command("git", "check-ref-format", "refs/heads/"+name)
	return cmd.Run() == nil
}

func TestValidBranchNameRefusesWhatGitRefuses(t *testing.T) {
	cases := []struct {
		name string
		want string
	}{
		{"feature/x", ""},
		{"MATT-15508", ""},
		{"release/1.2.3", ""},
		{"a.b", ""},
		{"a-b", ""},
		{"", "a branch name is needed"},
		{"@", "just @"},
		{"-dash", "start with a dash"},
		{"/lead", "slash"},
		{"trail/", "slash"},
		{"two//slashes", "slash"},
		{"has space", "spaces"},
		{"tab\there", "spaces"},
		{"wave~", "~ ^ : ? *"},
		{"caret^", "~ ^ : ? *"},
		{"colon:", "~ ^ : ? *"},
		{"question?", "~ ^ : ? *"},
		{"star*", "~ ^ : ? *"},
		{"bracket[", "~ ^ : ? *"},
		{"back\\slash", "~ ^ : ? *"},
		{"two..dots", "two dots"},
		{"at@{brace", "@{"},
		{"ends.", "end with a dot"},
		{"ends.lock", ".lock"},
		{".hidden", "starts with a dot"},
		{"a/.hidden", "starts with a dot"},
	}
	for _, c := range cases {
		err := gitpicker.ValidBranchName(c.name)
		if c.want == "" {
			if err != nil {
				t.Errorf("%q should be taken: %v", c.name, err)
			}
			continue
		}
		if err == nil {
			t.Errorf("%q should be refused", c.name)
			continue
		}
		if !strings.Contains(err.Error(), c.want) {
			t.Errorf("%q: the reason should mention %q, got %q", c.name, c.want, err)
		}
	}
}

func TestFixBranchNameMendsTheName(t *testing.T) {
	cases := []struct {
		name string
		want string
	}{
		{"MATT 15508 harmonize PROD into UAT", "MATT-15508-harmonize-PROD-into-UAT"},
		{"has space", "has-space"},
		{"two  spaces", "two-spaces"},
		{"a   b", "a-b"},
		{"feature/new thing", "feature/new-thing"},
		{"what? why* how[", "what-why-how"},
		{"wave~caret^colon:", "wave-caret-colon"},
		{"back\\slash", "back-slash"},
		{"-leading dash", "leading-dash"},
		{"  leading spaces", "leading-spaces"},
		{"trailing dot.", "trailing-dot"},
		{"two..dots", "two.dots"},
		{"a...b", "a.b"},
		{"ends.lock", "ends"},
		{"a.lock/b", "a/b"},
		{".hidden", "hidden"},
		{"a/.hidden", "a/hidden"},
		{"at@{brace", "at-brace"},
		{"two//slashes", "two/slashes"},
		{"a/./b", "a/b"},
	}
	for _, c := range cases {
		got := gitpicker.FixBranchName(c.name)
		if got != c.want {
			t.Errorf("FixBranchName(%q): got %q, want %q", c.name, got, c.want)
		}
	}
}

func TestEveryFixedNameIsOneGitTakes(t *testing.T) {
	// The promise is that the name offered is one git will accept, so git
	// itself is asked rather than the picker's own rules being trusted.
	names := []string{
		"MATT 15508 harmonize PROD into UAT",
		"has space",
		"two  spaces",
		"feature/new thing",
		"what? why* how[",
		"wave~caret^colon:",
		"back\\slash",
		"-leading dash",
		"trailing dot.",
		"two..dots",
		"ends.lock",
		".hidden",
		"a/.hidden",
		"at@{brace",
		"two//slashes",
		"a/./b",
		"@",
		"...",
		"   ",
		"a.lock.lock",
	}
	for _, name := range names {
		fixed := gitpicker.FixBranchName(name)
		if fixed == "" {
			// Nothing was left that could be a name, so there is nothing
			// to offer.
			continue
		}
		if err := gitpicker.ValidBranchName(fixed); err != nil {
			t.Errorf("FixBranchName(%q) = %q, which the picker refuses: %v", name, fixed, err)
		}
		if !gitTakesTheName(t, fixed) {
			t.Errorf("FixBranchName(%q) = %q, which git refuses", name, fixed)
		}
	}
}

func TestFixBranchNameLeavesAGoodNameAlone(t *testing.T) {
	// The fix is only offered when the name is not valid, so a name that
	// is already good must come back as it was.
	for _, name := range []string{"feature/x", "MATT-15508", "release/1.2.3", "a.b", "a-b", "a/b/c"} {
		if got := gitpicker.FixBranchName(name); got != name {
			t.Errorf("FixBranchName(%q): got %q, want it unchanged", name, got)
		}
	}
}

func TestTheFixedNameIsOffered(t *testing.T) {
	m := testModel("master")
	m.Phase = gitpicker.PhaseName
	m.NameBuf = "MATT 15508 harmonize PROD into UAT"

	next, cmd := m.HandleNameKey(keyMsg("enter"))
	m = next.(gitpicker.Model)

	if cmd != nil {
		t.Fatal("nothing should be created until the offer is answered")
	}
	if m.Phase != gitpicker.PhaseNameFix {
		t.Fatalf("the fixed name should be offered, got phase %d", m.Phase)
	}
	if m.NameFix != "MATT-15508-harmonize-PROD-into-UAT" {
		t.Fatalf("the name offered: got %q", m.NameFix)
	}
	if m.NameErr == "" {
		t.Fatal("the reason the name was refused should still be shown")
	}

	view := visible(m.View())
	if !strings.Contains(view, "MATT-15508-harmonize-PROD-into-UAT") {
		t.Fatalf("the fixed name should be on screen:\n%s", view)
	}
	if !strings.Contains(view, "instead?") {
		t.Fatalf("the question should be on screen:\n%s", view)
	}
}

func TestSayingYesMakesTheBranchWithTheFixedName(t *testing.T) {
	m := testModel("master")
	m.Phase = gitpicker.PhaseName
	m.NameBuf = "has space"

	next, _ := m.HandleNameKey(keyMsg("enter"))
	m = next.(gitpicker.Model)

	next, cmd := m.HandleKey(keyMsg("y"))
	m = next.(gitpicker.Model)

	if m.Phase != gitpicker.PhaseList {
		t.Fatalf("the prompt should close, got phase %d", m.Phase)
	}
	if cmd == nil {
		t.Fatal("the branch should be made")
	}
	if m.Busy != true {
		t.Fatal("the picker should be busy while git works")
	}
}

func TestSayingNoGoesBackToTheNameWithTheText(t *testing.T) {
	m := testModel("master")
	m.Phase = gitpicker.PhaseName
	m.NameBuf = "has space"

	next, _ := m.HandleNameKey(keyMsg("enter"))
	m = next.(gitpicker.Model)
	next, cmd := m.HandleKey(keyMsg("n"))
	m = next.(gitpicker.Model)

	if cmd != nil {
		t.Fatal("no should not make a branch")
	}
	if m.Phase != gitpicker.PhaseName {
		t.Fatalf("the name box should come back, got phase %d", m.Phase)
	}
	if m.NameBuf != "has space" {
		t.Fatalf("what was typed should still be there, got %q", m.NameBuf)
	}
}

func TestEscapeOnTheOfferGoesBackToTheName(t *testing.T) {
	m := testModel("master")
	m.Phase = gitpicker.PhaseName
	m.NameBuf = "has space"

	next, _ := m.HandleNameKey(keyMsg("enter"))
	m = next.(gitpicker.Model)
	next, _ = m.HandleKey(keyMsg("esc"))
	m = next.(gitpicker.Model)

	if m.Phase != gitpicker.PhaseName {
		t.Fatalf("the name box should come back, got phase %d", m.Phase)
	}
	if m.NameBuf != "has space" {
		t.Fatalf("what was typed should still be there, got %q", m.NameBuf)
	}
}

func TestTheOfferCanBeAnsweredWithTheArrowKeys(t *testing.T) {
	m := testModel("master")
	m.Phase = gitpicker.PhaseName
	m.NameBuf = "has space"

	next, _ := m.HandleNameKey(keyMsg("enter"))
	m = next.(gitpicker.Model)

	next, _ = m.HandleKey(keyMsg("down"))
	m = next.(gitpicker.Model)
	if m.NameFixChoice != 1 {
		t.Fatalf("down should move to no, got %d", m.NameFixChoice)
	}

	next, cmd := m.HandleKey(keyMsg("enter"))
	m = next.(gitpicker.Model)
	if cmd != nil {
		t.Fatal("no should not make a branch")
	}
	if m.Phase != gitpicker.PhaseName {
		t.Fatalf("the name box should come back, got phase %d", m.Phase)
	}
}

func TestANameThatCannotBeMendedIsOnlyRefused(t *testing.T) {
	// Nothing is left of the name once the characters git refuses are
	// taken out, so there is nothing to offer.
	m := testModel("master")
	m.Phase = gitpicker.PhaseName
	m.NameBuf = "..."

	next, cmd := m.HandleNameKey(keyMsg("enter"))
	m = next.(gitpicker.Model)

	if cmd != nil {
		t.Fatal("nothing should be created")
	}
	if m.Phase != gitpicker.PhaseName {
		t.Fatalf("the name box should stay, got phase %d", m.Phase)
	}
	if m.NameErr == "" {
		t.Fatal("the reason should be shown")
	}
}
