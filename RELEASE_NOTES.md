## git-picker v1.17

The tests are in a folder of their own now, and the update puts the new
build in place of the one that is running more surely than it did.

### The tests are in a test folder

The code is in the `gitpicker` package and the tests are in the `test`
folder, in the `gitpicker_test` package:

```
main.go              the program itself
gitpicker/           the picker
test/                the tests
```

Go will not let a test package reach the names of the package it imports
unless they are exported, so everything the tests use is exported now. That
is a lot of names, but the code reads the same as it did, and the tests are
the same tests.

The program at the root is a thin one: it starts the picker and passes on
the exit code. The build is the same as it was.

### The update replaces the build that is running

The update was already swapping the running build for the new one, but it
fell over when it was done twice without the picker being started again in
between. The build that was replaced by the first update was still there,
under the name the old build is kept under, and Windows will not rename a
file onto a file that is already there. So the second update failed and said
so.

The old build is now moved aside under a name that is not taken, so an
update works every time. The builds that were replaced are cleared away when
the picker starts, except the ones that are still running, which cannot be
deleted and are left for the next time.

### The path of the running build is kept

The path of the program that is running was worked out again each time it
was needed. After an update the program has been renamed aside, and the
path of a running program can follow that rename, so the new build could be
looked for under the name of the old one. The path is now worked out once,
when the picker starts, and kept.

### The binary is in bin

`git-picker.cmd` looks for the binary in `bin`, and `build.ps1` puts it
there:

```
bin\git-picker.exe
```

Ctrl+U puts the newest build there in place of the one that is running, so
the program stays where it is.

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

Download `git-picker.exe` from the releases page and put it in `bin` in
this folder, or run it from wherever it is. Put the folder on your PATH if
you want to start it by name.

Ctrl+U in the picker gets the newest build and puts it in place of the one
that is running.

### Building it yourself

```
git clone https://github.com/ScottYates/GitPicker
cd GitPicker
.\build.ps1
```

That leaves `bin\git-picker.exe`.

The tests are run with `go test ./...`.
