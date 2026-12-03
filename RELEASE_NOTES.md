## git-picker v1.19

The key that puts a file in the .gitignore is a toggle now, and the files
that are excluded are shown in red.

### Ctrl+E excludes a file, and brings it back

In the commit file list, ctrl+e puts the file the pointer is on in the
.gitignore of the repository:

```
src/brand_new.go
```

The file stays on the list and is drawn in red, with a `[-]` where the
tick would be, so that it is clear it is not going in the commit. It is
never ticked, not by ctrl+a and not by ctrl+t, because a file git is
ignoring cannot be put in a commit.

Pressing ctrl+e on it again takes it out of the .gitignore, and the file
goes back to being an ordinary one:

```
src/brand_new.go
```

The line naming the path is taken out and nothing else is touched. A
comment is left alone, and a .gitignore with nothing left in it is removed,
because a repository without one is the same as one with an empty one.

### A file that is excluded comes back with the list

Git does not report a file it is ignoring, so a file that was excluded is
not in the list git gives. It is put back on the list, so that it can be
seen and brought back with ctrl+e.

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
| ctrl+e | exclude the file, or bring it back |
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
