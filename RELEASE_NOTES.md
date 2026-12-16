## git-picker v1.25

Repositories and files with spaces in their names now work.

### A file whose name has a space in it

Git wraps a path in double quotes when it prints it in the short status
format, and escapes the bytes inside, so the picker was holding a name that
was not the name of the file. The list of files to commit showed the quotes:

```
[ ]  M "my file.txt"
[ ] ?? "second file.txt"
```

Three things went wrong because of it. The .gitignore got the quoted name
written into it, so excluding a file did nothing at all. Committing a folder
whose name had a space failed outright, with git saying the path did not
match any files. And a name outside ASCII came back as escaped bytes rather
than as the name.

The list is now read in the form git documents as safe to parse, where no
path is quoted, so the name in the list is the name of the file whatever is
in it:

```
[ ]  M my file.txt
[ ] ?? second file.txt
```

Excluding a file with ctrl+e now writes the real name into the .gitignore and
git leaves the file alone, a rename with spaces in it shows the new name, and
a name that starts with a space can be brought back with ctrl+e as well.

### The launcher takes a path with spaces in it

`git-picker.cmd` takes a folder to start the picker in. A path with a space
in it can be typed with or without quotes, and the launcher now joins the
words back together, so both of these open the same folder:

```
git-picker.cmd "C:\work\my repo"
git-picker.cmd C:\work\my repo
```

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
| ctrl+e | put the file in the .gitignore, or bring it back |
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
