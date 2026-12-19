# Security policy

soundline runs the commands in a `CLAIMS` file, and its exit status decides whether a build is
green. A flaw in either can matter more than its size suggests: a command can do anything you can,
and a build that is green when it should be red lets a change through review. Thank you for
reporting one privately.

## Reporting a vulnerability

Please do not open a public issue. Report it through GitHub's private vulnerability reporting:
open the repository's **Security** tab and choose **Report a vulnerability**, or go to
<https://github.com/ravistakumar/soundline/security/advisories/new>.

Say what an attacker can do, give the steps or a test that shows it, and name the commit or version
you tested. You should get a reply within a week. When a fix is ready it is released and the
advisory is published, crediting you unless you ask otherwise.

## Supported versions

The latest release; there is none yet. Fixes go to `main` and into the next release.

## The threats that are specific to soundline

**`soundline check` runs the commands in `CLAIMS`, as `make` runs a Makefile.** Each `run` goes to
`/bin/sh -c`, as you, in the folder that holds the file, with your environment. Nothing is
sandboxed. So:

- Read a `CLAIMS` file before you check code you did not write, as you would read a Makefile or a
  test script before you run it. That includes a pull request that changes `CLAIMS`, or any script
  or test that one of its commands runs.
- In GitHub Actions the same holds for pull requests from forks. Run soundline in a workflow
  triggered by `pull_request`, where GitHub gives a fork's run no secrets and a read-only token.
  Never use `pull_request_target` for it: that trigger runs with your secrets and a token that can
  write, so a pull request that changes `CLAIMS` could run anything with them.
- Check out with `persist-credentials: false`, so that the commands cannot read the job's token from
  `.git/config`, and give the job no more than `permissions: contents: read`.
  [docs/action.md](docs/action.md) shows a whole workflow.

**Only `check` runs anything.** `lint`, `page`, `list`, `stamp`, `init` and `version` run no
command. soundline writes only what it is asked to write: the page (`page`), the digest lines of
read claims in `CLAIMS` (`stamp`), a new `CLAIMS` (`init`, which never writes over a file), and the
file named by `--summary`.

**soundline opens no network connection.** It has no network code and no telemetry. The commands in
`CLAIMS` are another matter: they can do whatever you can.

**Paths in `CLAIMS` stay inside its folder.** Every path in the file must be relative and use `/`,
and none may climb out of the folder with `..`; lint refuses any other path with `E-FILE-PATH`, and
then `check` runs nothing. The paths you give on the command line (`--file`, `--out`, `--summary`)
are yours to choose.

**Output is capped.** soundline keeps at most 1 MiB of a command's output: past that, the first and
the last 512 KiB, with a line saying how much was cut. For a failure it prints at most the last 40
lines, and at most 4 KiB, of that output. A command that prints without end cannot fill memory.

**Timeouts stop the whole process group.** Each command runs in a process group of its own. At its
timeout (10 minutes unless `CLAIMS` sets another) the group gets SIGTERM, and SIGKILL two seconds
later; when the shell exits, whatever is left of its group is killed. A process that leaves the
group on purpose, such as a daemon that starts a session of its own, is not stopped.

## What counts as a vulnerability

Examples: a way to make `lint`, `page`, `list`, `stamp`, `init` or `version` run a program; a way to
make soundline itself open a network connection; a path in a `CLAIMS` file that makes soundline
write outside the folder that holds it; a command's output, or a file a command writes, that makes
`check` print `ok` or exit 0 for a check that failed; a process of a command's group that keeps
running after its timeout or after `check` exits; input that makes soundline use memory or time far
beyond the limits above.

A wrong result that needs no attacker, such as a count that matches a number it should not, is a
bug: report it with the "Wrong result" issue form. If the code being checked can cause it on
purpose, to turn a red build green, report it privately. What a command in `CLAIMS` does is not a
vulnerability in soundline: running it is what `check` is for.
