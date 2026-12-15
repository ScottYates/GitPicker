## git-picker v1.24

A key that brings the submodules of the repository up to date.

### Ctrl+S updates the submodules

In the branch list, ctrl+s runs:

```
git submodule update --init --recursive --remote
```

--init fetches the submodules that were never fetched, --recursive does the
ones inside those as well, and --remote moves each one to the newest commit
on the branch it tracks, rather than to the commit the repository recorded.

It is run in the root of the repository, so every submodule in it is
reached. The picker stays on screen while it runs, because fetching
submodules can take a while, and what git said is put on screen when it is
done, the same as a push or a pull.

A repository with nothing to update, or one with no submodules at all, has
nothing to show, so the picker says so on the status line and opens no
panel:

```
the submodules are up to date
```

### The sort key moved to Ctrl+R

Ctrl+S used to change the sort, and it is the submodules now. The sort is on
ctrl+r, so the habit of reaching for ctrl+s has to change.

### The hint has a column for it

The hint at the bottom of the branch list has a column for the new key, so
it stays two rows in a window wide enough for six columns. A narrower window
gets fewer columns and one more row, rather than a hint that runs off the
edge.

### Keys

| Key | What it does |
| --- | --- |
| up / down | move the pointer |
| pgup / pgdn | move a screenful, in the list and in the text panels |
| ctrl+r | sort by time or by name, pinned branches first |
| ctrl+n | switch to the highlighted branch and make a new one from it |
| ctrl+c | commit: pick the files, then write the message |
| ctrl+p | push the current branch |
| ctrl+l | pull the current branch |
| ctrl+s | update the submodules |
| ctrl+g | clone a repository into the current directory |
| ctrl+o | show or hide what git last said |
| ctrl+u | update to the newest build |
| ? | the panel with every key in it, and the version |
| enter | switch to the highlighted branch and pull |
| y / n | answer the push question, the pull request question, and the name question |
| esc | leave, or close the git output |

In the file list that comes up when you commit:

| Key | What it does |
| --- | --- |
| space | tick the file the pointer is on, or untick it |
| ctrl+a | tick every file |
| ctrl+t | turn the ticks off and on again |
| ctrl+e | exclude the file, or bring it back |
| enter | go on to the commit message |
| esc | go back |

In the commit message box:

| Key | What it does |
| --- | --- |
| ctrl+enter | finish the message and commit |
| enter | add a line to the message |
| left / right | move the caret along the line |
| home / end | move the caret to the start or the end of the line |
| backspace | take out the character before the caret |
| delete | take out the character the caret is on |
| up / down | move the caret between the lines |
| ctrl+p / ctrl+n | walk the saved messages |
| esc | go back to the file list |

In the new branch name box:

| Key | What it does |
| --- | --- |
| left / right | move the caret along the name |
| home / end | move the caret to the start or the end of the name |
| backspace | take out the character before the caret |
| delete | take out the character the caret is on |
| enter | create the branch, or ask about the mended name |
| esc | go back to the list |

On the questions about cloning:

| Key | What it does |
| --- | --- |
| enter | yes |
| esc | no |

Escape is the way out. Escape always leaves, even while git is working.

### Install

Download `git-picker.exe` from the releases page and put it in `bin` in
this folder, or run it from wherever it is. Put the folder on your PATH if
you want to start it by name.

Ctrl+U in the picker gets the newest build and puts it in place of the one
that is running.
