---
name: check-claims-in-ci
description: Adds soundline check to a repository's CI, so that every push and pull request checks the CLAIMS file - the soundline GitHub Action pinned to a full commit SHA, with actions/setup-go before it when the job has no Go, and every tool the CLAIMS commands need; or a make target and a plain step for GitLab CI, CircleCI, Jenkins and others. It shows the change and pushes nothing without the user's yes. Use when someone asks to run soundline or the claims check in CI, to add the soundline Action to a workflow, to make a pull request fail when a claim stops holding, or why check passes locally but fails in CI. Skip it for writing the CLAIMS file (use write-claims-file), for a check that fails everywhere (use keep-claims-true), and for CI work that has nothing to do with soundline.
license: Apache-2.0
compatibility: Needs a CLAIMS file that checks green, and a CI system that runs shell steps; the Action needs GitHub Actions and Go in the job (actions/setup-go). The soundline program on this machine lets you try the check before you push. The Action is pinned to a release's commit; the skill says so when soundline has no release yet.
metadata:
  project: soundline
  version: "0.1.0"
---

# Check claims in CI

`soundline check` in CI turns a pull request red when a claim stops holding: a claim's test fails,
a limit's case passes, a number in the docs goes stale, a test is skipped without a reason, or
GREEN.md is out of date. On GitHub the soundline Action builds soundline with the job's Go and
runs check; on any other CI, a make target and a plain step do the same.

The `uses: ravistakumar/soundline@COMMIT_SHA` line and the
`go install github.com/ravistakumar/soundline/cmd/soundline@VERSION` command below each name a
release of soundline. Step 4 finds out whether there is one. When there is none yet, tell the user
so before you add either, and leave `COMMIT_SHA` and `VERSION` for them to fill in: a CI job that
still holds a placeholder fails at that step.

`references/workflows.md`, next to this file, has whole files to copy: GitHub Actions for a Go
repository and for one without Go, on Linux and macOS, GitLab CI, and a make target. The lines of
soundline output on this page are from real runs of soundline on its Go example module; the CI
steps and files themselves have not been run as they stand here.

## What this skill needs

- A CLAIMS file that checks green here. Check for the program, then run it:

  ```sh
  command -v soundline && soundline version
  soundline check; echo "exit $?"
  ```

  When check fails, fix that first with the keep-claims-true skill: CI cannot make a red file
  green. When there is no CLAIMS file, write one with the write-claims-file skill. When
  `command -v soundline` prints nothing, install the program only with the user's yes. It needs
  Go 1.25 or later: `go install github.com/ravistakumar/soundline/cmd/soundline@latest`, or
  `go install ./cmd/soundline` in a copy of the soundline source.
  Without it, tell the user that the first CI run will be the first real check.
- Read the CLAIMS file before you put it in CI: check runs its commands, as make runs a Makefile,
  in every job that runs it.
- The user's yes before you commit, push, or change a repository setting such as a required
  check. Writing the CI file in the working tree needs no yes; anything that leaves the machine
  does.

## The steps

1. Find the CI system and the jobs it has:

   ```sh
   ls .github/workflows .gitlab-ci.yml .circleci Jenkinsfile azure-pipelines.yml bitbucket-pipelines.yml
   ```

   Read the workflows there. Note each job's runner (`runs-on`), the setup steps it has
   (`actions/setup-go`, `actions/setup-node`, `actions/setup-python`), how its actions are pinned,
   and its triggers.
2. List the tools every CLAIMS command needs. Read each `run` in CLAIMS (a one-line value, or the
   block below `run:`) and write down each program it calls: the first word of each command, each
   word after `|`, `&&`, `||` or `;`, and the programs the scripts it runs call in turn. Add what
   the tests need before they can run, such as `npm ci` or `pip install`. Take the versions from
   the repository: `go.mod`'s `go` line, `.nvmrc` or `package.json`'s `engines`,
   `.python-version`, `rust-toolchain.toml`. A program that is missing in CI makes its entry fail
   with `E-CANNOT-RUN`.
3. Choose where check runs. A job that already sets up those tools is the cheapest place: add one
   step at its end. Otherwise add a job of its own, as in `references/workflows.md`. Run it on
   every system where a claim, a limit's case or a skip depends on the system, for example
   ubuntu-latest and macos-latest.
4. Find the full commit SHA to pin the Action to. Use a released version, never a branch or a
   bare tag, since a tag can be moved to other code:

   ```sh
   GIT_TERMINAL_PROMPT=0 git ls-remote --tags https://github.com/ravistakumar/soundline
   ```

   `GIT_TERMINAL_PROMPT=0` makes git fail at once instead of waiting for a password when the
   repository cannot be read. Each line is a SHA and a tag. When a tag has a second line ending
   `^{}`, use that line's SHA, which is the commit's. Write it as
   `uses: ravistakumar/soundline@COMMIT_SHA # VERSION`, with the version in the comment for
   people. When the command prints no tag, soundline has no release yet; when it fails, you could
   not find out. Either way, say so, and leave `COMMIT_SHA` (and `VERSION`, here and in step 6) for
   the user to fill in.
5. On GitHub, add the Action after the steps that set up the tools. When the check gets a workflow
   of its own, save it as `.github/workflows/claims.yml`, the name that step 9 uses:

   ```yaml
         - uses: actions/setup-go@d8cbb8045d7f43706b9177cceb36c1f91a6644d5 # v7.1.0
           with:
             go-version-file: go.mod
         - uses: ravistakumar/soundline@COMMIT_SHA # VERSION
           with:
             file: CLAIMS
   ```

   The Action builds soundline with the job's Go, so `actions/setup-go` must come before it when
   no earlier step sets Go up; without Go, the Action stops with an error that says so. In a job
   whose project has no Go, use `go-version: "1.25.x"` and `cache: false` instead of
   `go-version-file`. The Action's inputs are `file` (default `CLAIMS`), `working-directory`
   (default `.`), `args` (more flags for check, separated by spaces) and `summary` (default
   `true`, which adds a short report to the job summary). Trigger on `push` and `pull_request`,
   give the job `permissions: contents: read` and a `timeout-minutes`, and check out with
   `persist-credentials: false`, so that the CLAIMS commands cannot read the job's token from
   `.git/config`. Dependabot's `github-actions` updates move a pinned SHA and the version in its
   comment together; add that only when the user wants it.
6. On any other CI, add a make target and call it from a plain step. In the Makefile:

   ```make
   .PHONY: claims
   claims:
   	soundline check
   ```

   In the CI step, on a machine with Go and the tools from step 2:

   ```sh
   go install github.com/ravistakumar/soundline/cmd/soundline@VERSION
   bin="$(go env GOBIN)"; export PATH="${bin:-$(go env GOPATH)/bin}:$PATH"
   make claims
   ```

   `VERSION` is a released version such as `v0.1.0`, never `latest`, so that every run builds
   the same soundline. The step's exit status is check's: 0 when every check held, 1 when one
   failed, 2 when CLAIMS has problems and nothing ran.
7. Try it here before anything leaves the machine: `make claims` or `soundline check` exits 0 and
   its last line starts `soundline: ok:`, such as
   `soundline: ok: all 10 checks held; 1 assumed claim is not checked`. A GitHub workflow cannot run
   here; read it again against `references/workflows.md`, and check that it parses
   (`ruby -ryaml -e 'YAML.load_file(ARGV[0])' FILE` where ruby is installed).
8. Show the user the change (`git diff`, and the new files whole) and wait for a clear yes before
   you commit or push. Without a yes, leave the change in the working tree and say so.
9. Watch the first run, when the repository has a remote you can see:

   ```sh
   gh run list --workflow claims.yml --limit 3
   gh run watch RUN_ID --exit-status
   ```

   The log of the soundline step ends with the same last line as a run here, and the job summary
   starts with a heading with the same words; when checks failed, a table of them follows it.
   From `--summary` on the example module, green and then red:

   ```text
   ### soundline: ok: all 10 checks held; 1 assumed claim is not checked
   ```

   ```text
   ### soundline: FAILED: 3 of 11 checks failed; 1 assumed claim is not checked

   | Kind | ID | Code | Message |
   | --- | --- | --- | --- |
   | limit | tabs | E-LIMIT-PASSED | the case passed: the limit no longer holds; make sure the change that made it pass is wanted, then delete the limit and its case |
   ```

   (the table's other two rows are left out here).

   When it fails, `gh run view RUN_ID --log-failed` prints the failing lines; "When check passes
   here and fails in CI" below lists the usual causes.
10. To make a red check block merging, the job must be a required check in the repository's
    branch rules. That is a setting of the repository: tell the user how (Settings, then Rules or
    Branches, then require the `claims` job), and change it only on their yes.

Done when the CI file is in the change, check passed here (or, without the program, the user knows
the first CI run is the first check), the user saw the change and said yes before anything was
pushed, and the first CI run's soundline step ended with a last line that starts `soundline: ok:`,
in its log and its job summary. When soundline has no release yet, or you cannot see the run, say
"not run in CI yet" and why, rather than calling it done.

## When check passes here and fails in CI

| Code or message | Usual cause in CI | Fix |
| --- | --- | --- |
| `go is not on PATH. The soundline Action builds soundline with the job's Go: add actions/setup-go before this step.` (from the Action) | the job sets up no Go | `actions/setup-go` before the soundline step |
| `E-CANNOT-RUN` | a program the commands call is not on the runner | a setup step for it, before the soundline step |
| `E-CLAIM-FAILED`, `E-SUITE-FAILED` | dependencies not installed, or another version of a tool | install them in an earlier step, at the versions the repository uses |
| `E-SUITE-OUTPUT` | a report's folder is missing in a fresh checkout, or the report came from an earlier step | make the folder inside the suite's own `run`, so CI and people run the same thing |
| `E-SKIP-NO-ENTRY`, `E-SKIP-STALE` | a test is skipped in CI because a tool or a variable it needs is missing there, or it runs on one system and not another | first make the test run in CI: install the tool, set the variable. Add a skip, or mark one `optional: yes`, only when the test truly cannot run on some systems, and only with the user's agreement, named in the pull request (keep-claims-true, step 4) |
| `E-COUNT-OUTPUT`, `E-COUNT-MISMATCH` | a command whose tool differs between macOS and Linux | a command that prints the same on both, run on both; changing a count's command needs the user's agreement, named in the pull request (keep-claims-true, step 4) |
| `E-TIMEOUT` | the runner is slower, or a command waits for input | find what is slow; raise that entry's `timeout` only when the work takes longer |
| `E-PAGE-STALE` | GREEN.md was not committed with CLAIMS | `soundline page`, then commit both |

Every other code: the keep-claims-true skill, whose `references/codes.md` lists them all.

## Shortcuts that are not allowed

Each of these turns the CI job green while the claims go unchecked, and a required check that
cannot fail is worse than none, since people stop looking.

- Never let the step's failure pass: no `continue-on-error: true` on the step or the job, no
  `|| true` after `soundline check`, no step that runs check and ignores its status.
- Never pass `--only` in `args` or in the command to leave out entries that fail in CI. A run with
  `--only` says so in its last line, and it checks less.
- Never pin to a branch or a tag: `uses:` takes a full commit SHA, with the version in a comment.
- Never run check on `pull_request_target`, or in any job that gives a fork's pull request
  secrets or a token that can write: check runs the commands that the pull request's CLAIMS
  names.
- Never delete or weaken an entry that fails only in CI, and never set `optional: yes` on a skip
  that is not optional. Fix the job: install the program, the dependencies, the right version.
- Never push, and never change a repository setting such as a required check, without the user's
  yes.

## What to copy

`docs/action.md`, `.github/workflows/ci.yml` and `action.yml` below are in the soundline
repository, https://github.com/ravistakumar/soundline.

| To | Copy |
| --- | --- |
| A whole workflow, for a Go repository or one without Go, or for GitLab CI | `references/workflows.md` |
| The Action's inputs, and what its job summary shows | `docs/action.md` |
| A CI file that runs the Action as `uses: ./` on Linux and macOS | `.github/workflows/ci.yml` |
| What the Action runs, step by step | `action.yml` |
| Fix a check that fails everywhere | the keep-claims-true skill |
| Write the CLAIMS file first | the write-claims-file skill |
