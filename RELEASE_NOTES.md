## git-picker v1.16

The list of keys at the bottom of the screen is two lines now, and the
question mark is the first thing in it.

### The keys on two lines

```
? for help       ctrl+s sort   ctrl+n new     ctrl+c commit  ctrl+p push
ctrl+l pull      ctrl+g clone  ctrl+o output  ctrl+u update  esc    exits
```

The keys are still written in columns, so the keys of a column line up with
each other and can be found by going down one rather than by reading along a
line. What changed is that the grid is allowed to be five columns wide, so
all ten keys fit on two rows instead of three.

That needs 73 columns of screen. A window with that much room gets the two
line hint; a narrower one falls back to the three and four line layouts, and
a very narrow one gets the short sentence as before.

### The question mark comes first

The question mark is the one thing in the list that is not a hotkey. It is a
character to type rather than a key to hold down with another one, so it is
written as a phrase, "? for help", and it is first in the list where it can
be read at a glance.

It used to sit between ctrl+u and esc, where it looked like a key with a
missing word next to it.

### Only the keys that are held down

The hint lists the hotkeys now, and nothing else. Typing to filter and
moving the pointer with the arrow keys still work, but they are not hotkeys,
so they are not in the list. The panel behind the question mark still has
every key in it.

### The file list and the message box

The same layout is used for the hint under the file list and under the
commit message box:

```
arrows move    space select    ctrl+a all
ctrl+t toggle  enter continue  esc    cancel
```

```
ctrl+enter commit  enter new line  up/down lines  ctrl+p/n history  esc back
```

### The Python reference is gone

The repository held `git_picker.py`, the Python program this was ported from,
and `parity_check.py`, which compared the two row for row so the port could
not quietly drift. Both are gone, along with the parity job in the build
workflow.

The Go picker is the implementation now. There is nothing to hold it to but
its own tests, so they are the gate.

### Keys

| Key | What it does |
| --- | --- |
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
