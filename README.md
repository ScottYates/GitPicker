# git-picker

An interactive git branch picker for Windows. It finds the repository you
start it in, lists the local and remote branches in a fuzzy searchable menu
with the branch you are on at the top, and switches to the one you pick and
pulls it. It also makes branches, commits, pushes, pulls and clones, and it
can update itself.

It is one file with no runtime to install, so it starts in tens of
milliseconds.

## Install

Download `git-picker.exe` from the
[releases page](https://github.com/ScottYates/GitPicker/releases/latest) and
put it in `bin` in this folder, or run it from wherever it is. Put the folder
on your PATH if you want to start it by name.

Ctrl+U in the picker fetches the newest build and puts it in place of the one
that is running.

It is built for Windows and needs git on the PATH.

## Using it

Start it inside a repository:

```
git-picker
```

Or point the launcher at a folder and it starts there:

```
git-picker.cmd C:\work\my-repo
```

The list is on screen straight away, because the fetch runs in the
background and the list refreshes when it lands. Type to filter, and the
pointer moves with the arrows.

Switching does not close the picker. The branch is switched, the list is
rebuilt and the picker carries on, so branches can be worked through one
after another. Escape leaves.

The question mark opens a panel with every key there is, and the version of
the build is at the right of its title.

## Keys

In the branch list:

| Key | What it does |
| --- | --- |
| type | filter the branches |
| backspace | take the last character off the filter |
| up / down | move the pointer |
| pgup / pgdn | move a screenful, in the list and in the text panels |
| enter | switch to the highlighted branch and pull |
| ctrl+r | sort by time or by name, pinned branches first |
| ctrl+n | switch to the highlighted branch and make a new one from it |
| ctrl+c | commit: pick the files, then write the message |
| ctrl+p | push the current branch |
| ctrl+l | pull the current branch |
| ctrl+s | update the submodules |
| ctrl+g | clone a repository into the current folder |
| ctrl+o | show or hide what git last said |
| ctrl+u | update to the newest build |
| ? | the panel with every key in it, and the version |
| esc | leave, or close the git output |

In the file list that comes up when you commit:

| Key | What it does |
| --- | --- |
| up / down | move the pointer |
| pgup / pgdn | move a screenful |
| space | tick the file the pointer is on, or untick it |
| ctrl+a | tick every file |
| ctrl+t | turn the ticks off and on again |
| ctrl+e or ctrl+i | put the file in the .gitignore, or bring it back |
| enter | go on to the commit message |
| esc or ctrl+c | cancel and go back to the branch list |

In the commit message box:

| Key | What it does |
| --- | --- |
| ctrl+enter | finish the message and commit |
| enter | add a line to the message |
| ctrl+p / ctrl+n | walk the saved messages |
| esc | go back to the file list |
| ctrl+c | give up the commit and go back to the branch list |

In any text box:

| Key | What it does |
| --- | --- |
| left / right | move the caret along the line |
| home / end | move the caret to the start or the end of the line |
| backspace | take out the character before the caret |
| delete | take out the character the caret is on |
| up / down | the line above or below, in a message |

On the questions:

| Key | What it does |
| --- | --- |
| y / n | answer the push question, the pull request question and the name question |
| up / down | move the pointer on those questions |
| enter | choose the answer the pointer is on |
| y or enter | yes, on the questions about cloning |
| esc or n | no, on the questions about cloning |

After ctrl+u has put a newer build in place, the picker asks whether to
start it:

| Key | What it does |
| --- | --- |
| y | start the new build now |
| n, esc or enter | not now, the new build waits for the next time |

Escape is the way out. Escape always leaves, even while git is working.

## Branch names

Git refuses more names than most people expect. When the name typed for a
new branch is one git would refuse, the picker says what is wrong and offers
a name git will take:

```
  TICKET 4821
  a branch name cannot contain spaces

  use TICKET-4821 instead?
```

Answering yes makes the branch with the name that was offered. Answering no,
or pressing escape, goes back to the name box with what you typed still
there. Nothing is created until the offer is accepted.

The mending covers everything git refuses, not only spaces: the refused
characters become dashes, and two dots in a row, an `@{`, a part that starts
with a dot, a `.lock` ending, doubled slashes and a leading or trailing dash
or slash are all dealt with. A name that cannot be mended into anything is
not offered.

## Pull requests

After a push the picker looks for the address of a pull request page in what
git printed, and asks whether to open it. Any host is recognised, by the
shape of the address rather than by its name:

| Host | What the page looks like |
| --- | --- |
| GitHub | `/pull/` |
| Gitea, Gogs | `/pulls/` |
| Bitbucket Server, Bitbucket Cloud | `/pull-requests` |
| Azure DevOps | `/pullrequest` |
| GitLab | `/merge_requests` |

Answering yes opens the page and the picker leaves, because the page was
what the push was for. If the browser cannot be started the picker stays,
says why, and asks again with the address on screen.

Only GitHub's page is rebuilt with the base branch, so the request goes back
to the branch the work was branched from. Every other host is given the
address exactly as git printed it.

## On the command line

| Flag | What it does |
| --- | --- |
| `-version` | print the version and exit |
| `-dump-labels` | print the branch list as the picker draws it, and exit |
| `-query <text>` | filter the dumped list with this search |
| `-now <unix time>` | override the clock used for the age column |

The exit code is git's when a git command the user asked for fails, so a
script can tell a failed pull from a failed push. Leaving with escape is a
normal ending and exits 0.

## Building it from source

It is written in Go with [bubbletea](https://github.com/charmbracelet/bubbletea)
for the terminal interface and [lipgloss](https://github.com/charmbracelet/lipgloss)
for the drawing.

```
.\build.ps1
```

That leaves `bin\git-picker.exe`, which is the file the launcher looks for.
The binary is not in the repository; it comes from the releases page or from
Ctrl+U in the picker.

The tests:

```
go test ./...
```

## Where things are

| File | What is in it |
| --- | --- |
| `main.go` | the program itself, and nothing else |
| `gitpicker/` | the picker: the model, the drawing, the git commands |
| `test/` | the tests, run against the `gitpicker` package |
| `build.ps1` | builds `bin\git-picker.exe` |
| `git-picker.cmd` | starts the picker in the folder it is given |
| `HANDOFF.md` | what you need to work on it without reading the whole source |
| `RELEASE_NOTES.md` | the notes of the newest release |
