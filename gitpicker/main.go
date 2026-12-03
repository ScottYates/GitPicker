package gitpicker

// git-picker: an interactive git branch picker that switches and pulls.
//
// Version: v1.18
//
// Finds the repository root, lists local and remote branches in a
// fuzzy-selectable menu, switches to the chosen branch and pulls.
//
// The fetch runs in the background, so the list is on screen without waiting
// for the network, and it refreshes when the fetch lands.
//
// The picker fills the whole screen, reflows when the window is resized,
// pages with PageUp/PageDown, shows its position in the list, shows the
// repository folder name at the top, and displays a panel with the exact
// commands it will run. Ctrl+N asks for a name and makes a new branch from
// the highlighted one.
//
// Ctrl+L pulls the branch that is checked out from its upstream, which is
// what git pull does in a shell.
//
// Ctrl+C commits. The message can be more than one line, and ctrl+enter is
// what finishes it, because enter is what adds a line.
//
// In the file list ctrl+a ticks every file and ctrl+t turns the ticks off
// and on again, so a file that was picked by mistake can be left out of the
// commit. Ctrl+E puts the file the pointer is on in the .gitignore, so it
// is not committed at all.
//
// The question about a clone found on the clipboard is answered with enter
// for yes, and escape for no.
//
// The keyboard is read straight from the console on Windows, because
// bubbletea cannot tell ctrl+enter from enter there. The console is put on
// UTF-8 while the picker runs, so the line drawing characters are drawn
// properly, and the mouse is left free to select the text on screen.
//
// A spinner in the status line shows that git is working.
//
// The question mark opens a panel with every key there is, and the version
// of the build is at the right of its title. Ctrl+O shows or hides what git
// last said. Ctrl+U fetches the newest build from the release page and puts
// it in place of the one that is running, then asks whether it should be
// started.
//
// The list of keys at the bottom of the screen is written in columns, so the
// keys of a column line up with each other. The question mark is the one
// thing in it that is not a hotkey, so it is written as a phrase.
//
// Switching does not close the picker: the branch is switched, the list is
// rebuilt and the picker carries on, so branches can be worked through one
// after another. Escape leaves.

import (
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"

	tea "github.com/charmbracelet/bubbletea"
)

const Version = "v1.18"

// mainExitCode runs the picker and returns the exit code.
//
// A git failure exits with the exit code git gave, so a script can tell a
// failed pull from a failed push instead of seeing a plain success.
// Anything else that goes wrong exits 1. Leaving the picker with escape is a
// normal ending, so it exits 0.
func MainExitCode(args []string, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("git-picker", flag.ContinueOnError)
	flags.SetOutput(stderr)
	showVersion := flags.Bool("version", false, "print the version and exit")
	dump := flags.Bool("dump-labels", false, "print the branch list as the picker draws it and exit")
	query := flags.String("query", "", "filter the dumped list with this search")
	now := flags.Int64("now", 0, "override the clock used for the age column")

	if err := flags.Parse(args); err != nil {
		if err == flag.ErrHelp {
			return 0
		}
		return 2
	}

	if *showVersion {
		fmt.Fprintln(stdout, "git-picker "+Version)
		return 0
	}

	if err := run(*dump, *now, *query, stdout); err != nil {
		return ReportError(err, stderr)
	}
	return 0
}

// reportError writes the error out in full and returns the exit code.
//
// A git failure carries the exit code git gave, and that is what the process
// ends with. The detail is written out as well, because the summary is only
// the first line of what git said.
func ReportError(err error, stderr io.Writer) int {
	if code, ok := err.(*exitError); ok {
		return code.code
	}

	gitErr, ok := err.(*GitError)
	if !ok {
		fmt.Fprintf(stderr, "Error: %s\n", err)
		return 1
	}

	fmt.Fprintf(stderr, "Error: %s\n", gitErr.Message)
	if gitErr.Detail != "" {
		fmt.Fprintln(stderr, gitErr.Detail)
	}

	code := gitErr.Code
	if code == 0 {
		code = 1
	}
	return code
}

// run does the work and returns an error, if any.
func run(dump bool, now int64, query string, stdout io.Writer) error {
	root, ok := FindRepoRoot(workingDir())
	if !ok {
		// There is no repository, but there may be one on the clipboard
		// to clone, so the picker starts anyway and waits to hear about
		// it. Leaving without a repository is a failure, because there
		// was nothing to work on.
		return runWithoutRepo()
	}

	if dump {
		return dumpLabels(root, now, query, stdout)
	}

	// The fetch runs in the background from the very start, so it overlaps
	// the listing below and is already part way through by the time the
	// picker opens.
	fetchCh := make(chan FetchResult, 1)
	go func() {
		_, err := Fetch(root)
		var branches []Branch
		if err == nil {
			branches, _ = ListBranches(root)
		}
		fetchCh <- FetchResult{Branches: branches, Err: err}
	}()

	branches, err := ListBranches(root)
	if err != nil {
		return err
	}
	if len(branches) == 0 {
		return fmt.Errorf("no branches found")
	}

	current := CurrentBranch(root)
	picker := NewModel(root, RepoLabel(root), current, branches, fetchCh, LoadHistory())

	return showPicker(picker)
}

// runWithoutRepo runs the picker where there is no repository.
//
// The picker starts empty, with a clone offered if the clipboard holds the
// address of one. If there is nothing to clone, leaving is a failure, so
// the picker says what is wrong and exits with the code for it.
func runWithoutRepo() error {
	dir, err := os.Getwd()
	if err != nil {
		dir = "."
	}
	name := filepath.Base(dir)

	picker := NewModel("", name, "", nil, nil, LoadHistory())
	picker.CloneDir = dir
	picker.Status = "not inside a git repository"
	picker.StatusErr = true

	if err := showPicker(picker); err != nil {
		return err
	}
	return NoRepositoryError()
}

// noRepositoryError is what the picker reports when it is left with no
// repository to work on.
//
// It is a failure rather than a quiet exit, because there was nothing the
// picker could do.
func NoRepositoryError() error {
	return fmt.Errorf("not inside a git repository")
}

// showPicker runs the picker and reports how it ended.
func showPicker(picker Model) error {
	// Where the build that is running is worked out now, before anything
	// can rename it, and the builds that were replaced are cleared away.
	// The build that was replaced cannot be deleted while it is running, so
	// it is left for the next time.
	if path, err := RunningPath(); err == nil {
		RemoveOldBuild(path)
	}

	// The console reads what the picker writes with the code page it is
	// on, and a DOS code page reads the line drawing characters as
	// rubbish. The console is put on UTF-8 for as long as the picker
	// runs, and put back afterwards.
	restoreCodePage := SetOutputCodePage()
	defer restoreCodePage()

	keyboard := OpenKeyboard()
	options := append([]tea.ProgramOption{tea.WithAltScreen()}, keyboard.Options...)
	program := tea.NewProgram(picker, options...)

	// The keyboard is stopped when the picker is done with it, so the
	// console is left the way it was found.
	stop := keyboard.Begin(program)
	defer stop()

	final, err := program.Run()
	if err != nil {
		return err
	}

	m, ok := final.(Model)
	if !ok {
		return fmt.Errorf("the picker ended unexpectedly")
	}
	// A git failure the user asked for ends the picker, and the error
	// carries the exit code git gave.
	if m.Fatal != nil {
		return m.Fatal
	}
	// A new build was put in place and the user asked for it to be
	// started. The picker has put the console back as it found it, so the
	// new build can take it over.
	if m.Relaunch != "" {
		code, err := relaunch(m.Relaunch)
		if err != nil {
			return err
		}
		if code != 0 {
			return &exitError{code: code}
		}
		return nil
	}
	// Escape leaves the picker, which is a normal ending rather than a
	// cancellation, so it exits quietly.
	return nil
}

// exitError is an exit code with nothing more to say about it.
//
// The new build that took over has already said whatever it had to say, so
// nothing is written out again here.
type exitError struct{ code int }

func (e *exitError) Error() string {
	return fmt.Sprintf("exit code %d", e.code)
}

// workingDir is the directory the picker was started in.
func workingDir() string {
	dir, err := os.Getwd()
	if err != nil {
		return "."
	}
	return dir
}

// dumpLabels prints the branch list exactly as the picker would draw it.
//
// It is there so the list can be looked at without a terminal. With a query
// it prints the fuzzy matches in rank order instead, with the branch that is
// checked out at the top either way.
func dumpLabels(root string, now int64, query string, stdout io.Writer) error {
	branches, err := ListBranches(root)
	if err != nil {
		return err
	}
	SortBranches(branches, SortTime)
	current := CurrentBranch(root)
	width := labelNameWidth(branches)
	labels := make([]string, len(branches))
	for i, branch := range branches {
		labels[i] = DisplayLabel(branch, current, now, width)
	}

	matches := hoistCurrent(FilterBranches(query, branches, labels), branches, current)
	for _, entry := range matches {
		fmt.Fprintln(stdout, labels[entry.Index])
	}
	return nil
}
