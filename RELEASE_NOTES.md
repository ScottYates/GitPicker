## git-picker v1.26

Ten things a review of v1.25 turned up, all fixed. Two of them could do
something that was not asked for.

### A push that was said no to could still go out

A push asked for while a commit was running stayed in the queue. The commit
finished, the question about pushing came up, and answering no started the
queued push anyway. The question is that push now: it does not run a second
time, and it does not run at all when the answer is no. The same holds for
the question about the pull request page.

### A .gitignore is read as patterns, not as names

Ctrl+E wrote the path as git reported it. Git reads a line of the .gitignore
as a pattern, so a name with a `*` in it ignored every file that matched, a
name with a `[` in it ignored a different file, a name that starts with a
`#` was read as a comment and ignored nothing at all, and a name with a
line break in it wrote two patterns that ignored other files and could never
be taken out.

The characters a pattern is made of are escaped now, so the file that was
excluded is the only one that is ignored. A name with a line break in it
cannot be written as a pattern at all, so it is refused with a message
rather than written as two.

### The self-update could cut a git command short

Ctrl+U did not check whether git was working, so a new build could be put in
place while a submodule update was still writing, and answering yes left the
picker with that command still running. Ctrl+U waits for git to finish now.

### A command that finishes no longer takes the screen away

A command that finished while you were reading the help, or typing a commit
message, put its output in front of you. It stays where it is now: the
status line says what happened, and ctrl+o shows the output.

A queued action used to start the moment the output panel opened, which
emptied the panel and left an empty box with no sign that git was working.
It waits for the panel to be closed.

### The clone screen no longer stays up while the clone runs

The address box was left on screen during a clone, with no status and no
spinner, and a second enter started a second clone that failed and ended the
picker. The picker goes back to the list while the clone runs, and a second
clone is refused.

### A second queued action is refused, not dropped

The queue holds one action, so a second one pushed the first out without a
word. It now says what is already waiting.

### A rename commits the old file as well

A staged rename was committed as the new file alone, and the deletion of the
old one was left behind to turn up in the next file list. Both paths go in
the commit now.

### Files set aside in one repository do not come into the next

After a clone, the files excluded in the repository you were in were still
marked as excluded in the one you had just cloned, and ctrl+e on one of them
would have written that name into the new repository's .gitignore.

### The update question can be answered with the arrows

The pointer could not move, and enter always meant "not now", although the
hint says enter chooses the line the pointer is on. The arrows move the
pointer and enter chooses the line it is on.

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
