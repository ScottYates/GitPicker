## git-picker v1.20

The pull request page is offered for any host, not only GitHub.

### The page the remote printed is opened, whatever the host

After a push, the picker looks for the address of a pull request page in
what git printed, and asks whether to open it. Until now it only did that
when the host had github in its name, so a push to Bitbucket Server, GitLab
or anything else was ignored.

Bitbucket Server prints this at the end of a push, and the picker now
offers it:

```
remote: Create pull request for MATT-15508-harmonize-PROD-into-UAT:
remote:   https://stash.wrberkley.com/projects/MATT/repos/jenkins-pipelines/pull-requests?create&sourceBranch=refs%2Fheads%2FMATT-15508-harmonize-PROD-into-UAT
```

The address is taken from the output of the push, so it is the address the
remote itself gave. The remote can be addressed over https or over ssh; the
line that says where the push went is never mistaken for a page, and an ssh
address is not a page to open.

The page is recognised by its shape rather than by the host, because every
host spells it differently:

| Host | What the page looks like |
| --- | --- |
| GitHub | `/pull/` |
| Gitea, Gogs | `/pulls/` |
| Bitbucket Server, Bitbucket Cloud | `/pull-requests` |
| Azure DevOps | `/pullrequest` |
| GitLab | `/merge_requests` |

The address of the repository itself is never taken for a page, even when
the repository is named after one.

### Only GitHub is rebuilt with the base branch

For GitHub the picker rebuilds the page that creates a pull request, so
that the request goes back to the branch the work was branched from rather
than to the default branch. That still happens, and only there: the picker
does not know how another host writes its page, so every other host is
given the address exactly as git printed it and the target branch is chosen
on the page.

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
that is running.
