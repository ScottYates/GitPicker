# git-picker, a handoff

This is what you need to work on git-picker without reading the whole source from the top.

## What it is

A single file Windows program that picks a git branch. It finds the
repository, lists the local and remote branches in a fuzzy searchable menu
with the branch you are on at the top, and switches to the one you pick and
pulls it. It also commits, pushes, and clones. It can update itself from
the release page, with ctrl+u.

It is written in Go with [bubbletea](https://github.com/charmbracelet/bubbletea)
for the terminal interface and [lipgloss](https://github.com/charmbracelet/lipgloss)
for the drawing.

## The shape of the source

The program is at the root, in `main.go`, and it is a thin one: it hands
over to the picker and passes on the exit code. The picker itself is in the
`gitpicker` package, so the tests can reach it through an import. The tests
are in the `test` folder, in the `gitpicker_test` package.

| File | What is in it |
| --- | --- |
| `main.go` | the program itself, and nothing else |
| `gitpicker/main.go` | the flags, the start up, and the version |
| `gitpicker/ui.go` | the model, the key handling and every view |
| `gitpicker/git.go` | every git command, and the error they give |
| `gitpicker/branch.go` | the branch list, and how it is labelled |
| `gitpicker/fuzzy.go` | the fuzzy matching and its ranking |
| `gitpicker/message.go` | the commit message as text, and where the caret is |
| `gitpicker/branchname.go` | what git refuses in a branch name, and the name that is offered instead |
| `gitpicker/gitignore.go` | putting a file in the .gitignore of the repository, and taking it out |
| `gitpicker/help.go` | the panel with every key in it, and the help it shows |
| `gitpicker/scroll.go` | the scrolling the text panels share, and the clamp on it |
| `gitpicker/update.go` | the self update: the release page, the download, the swap |
| `gitpicker/input.go` | the seam between the picker and the keyboard |
| `gitpicker/input_windows.go` | the console reader, and the key map it uses |
| `gitpicker/input_other.go` | the same, for the builds that let bubbletea read |
| `gitpicker/codepage_windows.go` | the code page the console reads the output with |
| `gitpicker/codepage_other.go` | the same, for the builds that need no code page |
| `gitpicker/history.go` | the saved commit messages |
| `gitpicker/submodule.go` | the command that brings the submodules up to date |
| `gitpicker/clone.go`, `pullrequest.go`, `browser.go` | the other jobs the picker does |
| `gitpicker/clipboard_windows.go`, `clipboard_other.go` | the clipboard, per platform |
| `gitpicker/paths.go`, `longpath_windows.go`, `longpath_other.go` | where things live on disk |

Everything in the `gitpicker` package that the tests reach for is exported,
because a test package can only use the names of the package it imports that
are exported. The names that are not used by the tests are still unexported.

## Building and running it

```
.\build.ps1
```

That leaves `bin\git-picker.exe`: one file with no runtime to install, which
is why it starts in tens of milliseconds. `git-picker.cmd` is a launcher for
it, so the folder can be put on the PATH and the picker can be started by
name.

The binary is not in the repository. It comes from the releases page, or
from Ctrl+U in the picker, which puts the newest build in place of the one
that is running.

The program has to be started inside a repository, or in a folder where
something can be cloned into.

## The tests

```
go test ./...
```

The Go tests cover the model, the drawing and the git commands. They are in
the `test` folder, and they are run against the `gitpicker` package.

Two of the tests are worth knowing about:

- `test/input_console_test.go` reads the real console. It writes a key into
  the console of whoever is running it, so it only runs when it is asked for:

  ```
  $env:GITPICKER_CONSOLE_TEST='1'
  go test -run TestTheConsoleReader -v ./test/
  ```

  It skips itself where there is no console, which is every CI runner.

- `test/render_snapshot_test.go` prints the picker as it is drawn, so the
  layout can be looked at:

  ```
  go test -run TestRenderSnapshot -v ./test/
  ```

## Releasing

1. Put the new version in two places: the `// Version:` line at the top of
   `gitpicker/main.go` and the `Version` constant below it. They have to
   agree.
2. Write `RELEASE_NOTES.md`. The release workflow uses it as the body of the
   release, so it has to describe that release and not the last one.
3. Commit, push, tag and push the tag:

   ```
   git commit -am "the change"
   git push origin main
   git tag -a v1.8 -m "git-picker v1.8"
   git push origin v1.8
   ```

4. The tag pushes the workflow, which builds, tests and publishes the release
   with `git-picker.exe` and `HANDOFF.md` attached.
5. Check it:

   ```
   gh release view v1.8 --json assets
   gh release download v1.8 --dir <somewhere> --pattern "git-picker.exe" --clobber
   ```

   Run the downloaded file. A release that was not run is not a release.

A failed release workflow publishes nothing, so a tag can be moved and pushed
again if the tests fail.

## The things that are easy to get wrong

These are the traps in this program. Each one cost time to find.

**Bubbletea cannot tell ctrl+enter from enter on Windows.** Its key table
maps the return key to enter whatever else is held down, so the ctrl bit is
gone before the model ever sees the key. The console record still carries
it, which is why `input_windows.go` reads the records itself and hands the
keys over with `program.Send`. The console reader maps ctrl+enter onto the
ctrl+j key, because a terminal sends the same byte for the two and that is
the name both arrive under.

**The console reader owns the input.** Bubbletea is told there is no input at
all (`tea.WithInput(nil)`), so the picker is the only thing reading the
console. Two readers on one console would each steal the other's keys.

**The console handle has to be a copy.** The reader opens the standard input
of the process and closes it again when it is done. That handle belongs to
the process, so closing it takes the process's own input with it, and
anything started afterwards cannot inherit it. `openConsole` copies the
handle with `DuplicateHandle` first, and it is the copy that is closed.

**The virtual terminal input has to stay off.** With
`ENABLE_VIRTUAL_TERMINAL_INPUT` the console throws the modifier keys away
and with them the difference between enter and ctrl+enter. The mode is set
in `prepareConsole` and the mode that was there before is put back when the
picker is done.

**The quick edit mode is on, and that has a price.** It is what lets the
mouse select the text in the window, so what the picker shows can be
copied. The classic console pastes the clipboard when the window is
clicked, so a stray click types the clipboard into the picker. The error
panel leaves on escape only, for that reason, and not on any key.

**The console reads the output with its code page.** A console is normally
on a DOS code page, where 437 is the common one, and the bytes of a
character outside ASCII are then read as two or three characters of that
page. The picker puts the console on UTF-8 while it runs and puts it back
when it is done, so the line drawing characters are drawn as they are.

**The console is the only source of window resizes on Windows.** Bubbletea's
own resize listener does nothing there, so the reader has to forward the
window size records or the picker stops reflowing.

**`tea.KeyCtrlM` and `tea.KeyEnter` are the same value.** They cannot both be
listed in one switch, and a key type that is not in bubbletea's table prints
as an empty string.

**The space bar is not a rune.** Bubbletea turns a single space into its own
key type, so a handler that only looks at `msg.Runes` drops every space in a
commit message. That is what `isSpaceKey` is for.

**The terminal cursor is hidden.** Bubbletea hides it for the whole run of the
program, so a text field has to draw its own caret, which is what
`withCursor` does.

**Git words the same failure differently on different machines.** A test that
asserts on the text git printed will pass on one machine and fail on another.
Assert on the exit code, and on your own summary line.

**One git command at a time.** Git will not let two commands touch the index
at once, so an action that arrives while another one is running waits its
turn in `pendingAction` rather than racing it.

**The exit code is git's.** A git failure the user asked for ends the picker
with the code git gave, so a script can tell a failed pull from a failed
push. A background fetch never does.

**The console belongs to one program at a time.** The picker draws on the
alternate screen, and the new build that takes over after an update needs
that screen. So the picker quits, which puts the console back as it found
it, and only then is the new build started, which waits for it in turn. The
handover is done in `showPicker`, after `program.Run` has returned, not
inside the model.

**The pointer means one thing.** The arrow is only ever in front of the row
that is picked, and in front of the choice that is pointed at when there is a
question to answer. The header and the search line are indented by two
spaces instead, so that they line up with the branches below them.

**Git quotes the paths it prints.** In the short status format git wraps a
path that holds a space, a quote or anything outside ASCII in double quotes
and escapes the bytes inside, so a path read from `git status --porcelain` is
not the name of the file: it is the name with the quotes on it. Written into
the .gitignore it is a pattern git does not understand, and passed back as a
pathspec it does not match. `StatusFiles` asks for `-z` instead, which is the
form git documents as safe to parse: nothing is quoted and each entry ends
with a NUL. A rename is two entries in that form, the new path and then the
old one, so the old one has to be stepped over.

**A .gitignore line is compared as it was written.** `lineNames` takes only
the end of the line off, because git reads a pattern that way: a name that
starts with a space is a different name from one that does not. Trimming both
ends would make the two the same path, so bringing one back would take the
other one's line out, and a file whose name starts with a space could never
be brought back at all.

**`shift` moves `%0` as well.** The launcher joins its arguments so that a
path with a space in it works whether or not it was typed in quotes, and
that means shifting through them. After a shift `%~dp0` is the folder that
was asked for rather than the one the launcher is in, so the launcher takes
its own folder into a variable before the loop. A test that swaps the line
that starts the picker for an echo will not catch this, because that line is
the only one that uses it.

**The key names are not what you would guess.** Bubbletea calls the page
down key "pgdown", not "pgdn", and the page up key "pgup". A handler that
matches the wrong name never fires, and a test that sends the text "pgdn"
as runes will happily test a branch that the console never takes. The test
helper in `test/ui_test.go` sends the real key types for this reason. The
same goes for "delete", "home" and "end", which are the names the three new
editing keys arrive under.

**Git refuses more branch names than you would think.** The rules are in
`ValidBranchName`, and they are git's rules for a reference name plus the one
that keeps a name from being read as an option by the command it is passed
to, which is why a leading dash is refused. `FixBranchName` mends a name, but
what it returns is checked with `ValidBranchName` again before it is offered,
so a name that cannot be mended is never suggested. The mending is offered as
a question and nothing is created until the offer is accepted, because a
branch made under a name the reader did not type is worse than a refusal.

**The picker leaves after the pull request page opens.** `openPullRequest`
sets `QuitAfterBrowser`, and the `BrowserDoneMsg` handler quits when the
browser really was started. When it was not, the picker stays, shows the
reason and asks again with the address on screen, because leaving would lose
the address and the push would have been for nothing.

**Git does not report a file it is ignoring.** A file that was put in the
.gitignore is gone from the list git gives, so the excluded files are put
back on the list by hand in `WithExcluded`. Without that they would vanish
the moment the list was loaded again, and there would be no way to take them
out of the .gitignore from the picker.

**A .gitignore is read as patterns, not as names.** Writing a path as git
reports it is wrong for a name with a `*`, a `?`, a `[`, a `#` or a `!`
at the start, a backslash, or a space at the end: git reads the line as a
pattern, so it ignores other files, or a different file, or nothing at all.
`gitignorePattern` escapes them, and a name with a line break in it is
refused because no pattern can hold one.

**A queued action has to wait for the output panel.** `resumePending` runs
the action that was held back, and the action clears the output when it
starts. Running it while the panel of the command that just finished is on
screen empties the panel, and the screen is an empty box with no sign that
git is working. It waits for the panel to be closed instead.

**A scroll position is clamped to the text.** The position is the line at
the top of the panel, so the last page that has anything on it starts at
`total-rows`. Without the clamp, scrolling past the end leaves the panel
empty, which looks like the picker has hung.

**The branch you are on is at the top of the list.** `hoistCurrent` moves it
there after the filter has run, so it leads the list whatever the sort or
the query says. It is only there while the query matches it.

**A pull request page is recognised by its shape, not by its host.** Every
host spells the page differently (`/pull/`, `/pulls/`, `/pull-requests`,
`/pullrequest`, `/merge_requests`), so `isPullPage` looks for those rather
than for a name. Only GitHub's `/pull/new/` page is rebuilt with the base
branch, because that is the only shape the picker knows how to rebuild;
every other host is given the address exactly as git printed it. The
address the push went to ends in `.git` and is never taken for a page, and
an ssh remote address is not a page either, so neither is ever opened in a
browser.

## Where it could go next

- The list shows one line per branch. A branch with a lot of history could do
  with more.
- There is no search across the commit history. The saved messages are the
  only memory of what has been written.
- The picker only reads the clipboard when there is no repository. Reading it
  in a repository as well would need a way to say what it is for.
- The console reader is Windows only. On the other platforms ctrl+enter
  arrives as ctrl+j and works, but the resize handling is bubbletea's.
