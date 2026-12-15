package gitpicker

// Updating the submodules of the repository.
//
// The flags are the whole of it: --init fetches the submodules that were
// never fetched, --recursive does the ones inside those as well, and
// --remote moves each one to the newest commit on the branch it tracks,
// rather than to the commit the repository recorded.

import "strings"

// SubmoduleCommand is the git command the picker runs for the submodules.
//
// The arguments are taken from it, so what is run and what is shown to the
// user cannot drift apart.
const SubmoduleCommand = "git submodule update --init --recursive --remote"

// submoduleArgs is that command as the arguments to git.
func submoduleArgs() []string {
	return strings.Fields(strings.TrimPrefix(SubmoduleCommand, "git "))
}

// SubmoduleUpdate brings the submodules of the repository up to date.
//
// It is run in the root of the repository, so every submodule in it is
// reached. What git said comes back with the error, so a failure can be
// read in full.
func SubmoduleUpdate(cwd string) (string, error) {
	args := submoduleArgs()
	stdout, stderr, code := runGit(args, cwd)
	if _, err := CheckGit(stdout, stderr, code, strings.Join(args, " ")); err != nil {
		return gitOutput(stdout, stderr), err
	}
	return gitOutput(stdout, stderr), nil
}
