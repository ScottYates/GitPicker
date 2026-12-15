## git-picker v1.23

The questions the picker stops to ask are drawn in a colour of their own, and
the branch name that is offered is left in the colour of the terminal.

### A question stands out from the screen

When the picker asks something it has stopped, and it is waiting. The question
was drawn like any other line, the same as the choices under it, so there was
nothing to say that the picker was not doing anything.

Every question is now drawn in bold orange, a colour nothing else in the
picker is drawn in:

```
  myproject  Push main to origin/main?
► yes
  no
y or n, enter to choose, esc to skip
```

The choices and the hint under them are left as they are, so the colour means
one thing only: this is the question, and the picker is waiting for an answer.

The screens that ask are:

| Screen | The question |
| --- | --- |
| after a commit | `Push main?`, or `Push main to origin/main?` |
| after a push | `Open the pull request page?` |
| a repository on the clipboard | `Clone demo?` |
| a folder in the way of a clone | `Remove C:\repos\demo and clone again?` |
| a branch name git will not take | `use TICKET-4821 instead?` |
| after an update | `Start the new build?` |

### The name that is offered is not coloured

When a branch name is mended, the name the picker offers was drawn in green
in the middle of the question. It is now left in the colour of the terminal,
so the question is the only coloured thing on the line:

```
  use TICKET-4821 instead?
```

Only the words around it are drawn in the question colour.

### The update screen asks as well

The screen that comes up after an update said what had happened and then
offered the choices, with no question of its own. It now asks `Start the new
build?` in the same colour as the others, so it reads the same way.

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
