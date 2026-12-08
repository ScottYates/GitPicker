## git-picker v1.21

Line editing that behaves the way a text box should, a branch name that git
will take when the one you typed will not, and the picker leaving once the
pull request page is open.

### Delete, Home and End work in the text boxes

The commit message box and the new branch name box took left, right and
backspace, and nothing else. Delete, Home and End did nothing at all, so
fixing a word in the middle of a message meant deleting everything back to
it and typing it again.

All three now work in both boxes:

| Key | What it does |
| --- | --- |
| delete | take out the character the caret is on |
| home | move the caret to the start of the line |
| end | move the caret to the end of the line |

In the commit message box Home and End move to the start and the end of the
line the caret is on, not of the whole message, so a message of several lines
can be edited a line at a time.

### An invalid branch name is mended and offered

Typing a name git would refuse used to end in a red line saying what was
wrong, and nothing else. The picker now says what is wrong and offers a name
git will take:

```
  TICKET 4821
  a branch name cannot contain spaces

  use TICKET-4821 instead?
  yes
  no
```

Answering yes creates the branch with the name that was offered. Answering no,
or pressing escape, puts you back in the name box with what you typed still
there, so you can change it yourself. Nothing is created until the offer is
accepted.

The mending covers everything git refuses, not only spaces. Spaces, tabs and
the characters `~ ^ : ? * [ \` become dashes. The shapes git refuses are taken
out as well:

| What was typed | What is offered |
| --- | --- |
| `TICKET 4821` | `TICKET-4821` |
| `a   b` | `a-b` |
| `feature//login` | `feature/login` |
| `release..2` | `release.2` |
| `bug@{1}` | `bug-1}` |
| `.hidden` | `hidden` |
| `work.lock` | `work` |
| `-fix` | `fix` |
| `topic/` | `topic` |

A name that cannot be mended into anything, such as `@` on its own, is not
offered and the picker just says what is wrong.

### The picker leaves once the pull request page is open

After a push, the picker asks whether to open the pull request page. Answering
yes used to open the page and leave the picker sitting there behind it. It now
opens the page and leaves, because the page was what the push was for and
there is nothing left to do.

If the browser cannot be started the picker stays, shows why, and asks again
with the address on screen, so the address is not lost.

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
