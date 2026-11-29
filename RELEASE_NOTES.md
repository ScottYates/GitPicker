## git-picker v1.15

The list of keys at the bottom of the screen is written in columns now, so
the keys line up and can be found without reading along a line.

### The keys line up

Before, the hint was a sentence with the keys mixed in with what they do,
so every key started in a different place and the eye had to hunt for the
one it wanted. Now each column has a key column of its own, and the keys of
a column line up with each other:

```
type   filter  arrows/pgup/pgdn move    ctrl+s sort  ctrl+n new
ctrl+c commit  ctrl+p           push    ctrl+l pull  ctrl+g clone
ctrl+o output  ctrl+u           update  ?      help  esc    exits
```

The keys are still in the order they were in, filled from the left and going
down, so the list reads the same way it always did. What has changed is that
the descriptions of a column start at the same place as well, so the eye can
go down a column and see the keys, or go across the descriptions.

### The file list and the message box too

The same layout is used for the hint under the file list and under the
commit message box:

```
arrows move    space select    ctrl+a all
ctrl+t toggle  enter continue  esc    cancel
```

```
ctrl+enter commit   enter new line  up/down lines
ctrl+p/n   history  esc   back
```

### A window that is too narrow

The columns that fit the window are worked out, and the layout with the
fewest rows is used, so the hint never takes more room at the bottom of the
screen than it has to. A window too narrow for the columns gets the shorter
one line hint, as before.

The hint is never more than four rows, so the list of branches keeps the
room it needs.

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
