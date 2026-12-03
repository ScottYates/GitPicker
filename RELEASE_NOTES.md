## git-picker v1.18

The file list has a key that puts the file the pointer is on in the
.gitignore, so it is not committed.

### Ctrl+E ignores the file

In the commit file list, ctrl+e puts the file the pointer is on in the
.gitignore of the repository:

```
src/brand_new.go
```

The file is unticked, so it is not in the commit, and it comes off the
list, because git does not report a file it is ignoring.

The .gitignore is made if it is not there, and the path is not written
twice if it is in there already. A comment is left alone, and the last
line is ended before the new one starts.

### A file git is tracking is not ignored

.gitignore only applies to the files git is not tracking. A file that is in
the repository already stays in it, so the picker says so:

```
src/ui.go is tracked: it stays in git
```

The file is still left out of the commit, because it is unticked.

### Ctrl+I does the same thing

Ctrl+I is the same key as the tab character, so a terminal sends it as tab
and the picker cannot tell the two apart. The console reader on Windows can,
so ctrl+I does the same thing there.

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
| ctrl+e | add the file to .gitignore, and leave it out of the commit |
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

Download `git-picker.exe` from the releases page and put it in `bin` in
this folder, or run it from wherever it is. Put the folder on your PATH if
you want to start it by name.

Ctrl+U in the picker gets the newest build and puts it in place of the one
that is running.
