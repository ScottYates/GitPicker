## git-picker v1.13

The help panel now says which build is running.

### The version is on the help screen

Press the question mark and the version is at the right of the title of the
panel:

```
┌─ keys ─────────────────────────────────────────────────── git-picker v1.13 ─
```

Knowing which build is running matters when something is not behaving the
way it should. Before, the only way to find out was to ask the shell for it,
which means leaving the picker and coming back.

The version is on the title of the panel rather than in the text, so it is
there whatever the panel is scrolled to.

When the window is too narrow for the whole of the name, the short form of
it is used instead, and on a very narrow window the version is left out
rather than the title running past the edge.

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
