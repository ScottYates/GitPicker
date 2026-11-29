package main

// git-picker: an interactive git branch picker that switches and pulls.
//
// This is the program itself. The picker is in the gitpicker package, which
// the tests reach through an import, so the tests can live in a folder of
// their own.

import (
	"os"

	"github.com/ScottYates/GitPicker/gitpicker"
)

func main() {
	os.Exit(gitpicker.MainExitCode(os.Args[1:], os.Stdout, os.Stderr))
}
