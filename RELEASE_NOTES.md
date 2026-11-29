## git-picker v1.12

Every file can be ticked at once, the ticks can be turned off again, and the
clone question is answered with the enter key.

### Ctrl+A ticks every file

In the file list that comes up when you commit, ctrl+a now ticks every file
there is. Before, the only way to tick them all was to walk the list and
press the space bar on each one.

### Ctrl+T turns the ticks off and on again

Ctrl+t inverts the selection: the files that were ticked are unticked, and
the files that were not are ticked. It is the way to take a file back out of
a commit that was picked by mistake, without going through the whole list
again to find the one that was wrong.

Pressing it twice gives back the selection you started with.

### Enter says yes to the clone question

When the picker finds a repository address on the clipboard, it asks whether
to clone it. Enter now says yes, and escape says no. Before, the question
only took y or n, even though the hint on the screen said enter would
choose.

The pointer on that question was already on yes, and there were no arrow
keys to move it, so enter takes the answer that was marked.

The question about a folder that is in the way of the clone answers the same
way: enter removes the folder and clones again, and escape leaves the folder
alone.

### The repository root is found on Linux and macOS

The picker looked for the repository root with a backslash in it, which is
the Windows separator, so on Linux and macOS it never found the root. The
path is now joined with the separator the platform uses.

This matters for anyone running the picker on a Mac or under WSL.

### The parity check runs on any machine

`parity_check.py` compared the Go picker against the Python one by running
`git-picker.exe`, so it could only be run on Windows. The name of the
binary can now be pointed somewhere else:

```
GITPICKER_GO_EXE=./git-picker python parity_check.py
```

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
| ? | the panel with every key in it |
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
