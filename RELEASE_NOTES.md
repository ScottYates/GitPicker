## git-picker v1.14

Ctrl+L pulls the branch you are on.

### Ctrl+L pulls

Ctrl+L pulls the branch that is checked out from its upstream, which is
what `git pull` does in a shell. The pull runs in the background, so the
picker stays open and the list keeps working while git works, and what git
said about it is on screen when it is done.

A branch with no upstream has nothing to pull, so the picker says that
instead of running a command that would fail.

The pull is the same one the picker makes after it switches to a branch, so
the two behave the same way. A pull that arrives while git is already
working waits its turn, because git will not let two commands touch the
index at once.

### The hint is on three lines now

The list of keys is one longer, and it no longer fits on two lines in a
window of eighty columns. Rather than cut the hint short, it is written on
three:

```
type to filter, arrows/pgup/pgdn, ctrl+s sort, ctrl+n new,
ctrl+c commit, ctrl+p push, ctrl+l pull, ctrl+g clone,
ctrl+o output, ctrl+u update, ? help, esc exits
```

The list gives up the row the extra line needs. A window too narrow for
the whole of it gets a shorter hint, as before.

### Keys

| Key | What it does |
| --- | --- |
| type | filter the list |
| up / down | move the pointer |
| pgup / pgdn | move a screenful, in the list and in the text panels |
| ctrl+s | sort by time or by name, pinned branches first |
| ctrl+n | switch to the highlighted branch and make a new one from it |
| ctrl+c | commit: pick the files, then write the message |
| ctrl+p | push the current branch |
| ctrl+l | pull the current branch |
| ctrl+g | clone a repository into the current directory |
| ctrl+o | show or hide what git last said |
| ctrl+u | update to the newest build |
| ? | the panel with every key in it, and the version |
| enter | switch to the highlighted branch and pull |
| y / n | answer the push question, and the pull request question |
| esc | leave, or close the git output |

In the file list that comes up when you commit:

| Key | What it does |
| --- | --- |
| space | tick the file the pointer is on, or untick it |
| ctrl+a | tick every file |
| ctrl+t | turn the ticks off and on again |
| enter | go on to the commit message |
| esc | go back |

In the commit message box:

| Key | What it does |
| --- | --- |
| ctrl+enter | finish the message and commit |
| enter | add a line to the message |
| up / down | move the caret between the lines |
| ctrl+p / ctrl+n | walk the saved messages |
| esc | go back to the file list |

On the questions about cloning:

| Key | What it does |
| --- | --- |
| enter | yes |
| esc | no |

Escape is the way out. Escape always leaves, even while git is working.

### Install

Download `git-picker.exe` and run it from inside a repository. Put it
somewhere on your PATH if you want to start it by name.

The repository also keeps `git-picker.exe` in it, so a `git pull` brings
the newest build along with the rest of the files.

### Building it yourself

```
git clone https://github.com/ScottYates/GitPicker
cd GitPicker
go build -ldflags "-s -w" -o git-picker.exe .
```

The repository also holds `git_picker.py`, the Python implementation this was
ported from. `parity_check.py` compares the two row for row, including the
fuzzy ranking, and it runs in CI on every push.
