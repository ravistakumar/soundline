# The soundline GitHub Action

The Action runs `soundline check` on a repository's `CLAIMS` file in a GitHub Actions job and adds
the result to the job summary. It is defined in [action.yml](../action.yml), at the root of this
repository.

> There is no release yet, so there is no release commit to pin in the workflows below. The Action
> has not been used from another repository. soundline's own CI is set up to run it from its own
> checkout, as `uses: ./` ([.github/workflows/ci.yml](../.github/workflows/ci.yml)).

## What it does

1. It checks that `go` is on PATH. When it is not, the step fails with an error that says to add
   `actions/setup-go` before it.
2. It builds soundline from its own checkout, at the commit you pinned, into a folder under
   `RUNNER_TEMP`. The build runs with `GOTOOLCHAIN=auto`, so a Go older than the one soundline's
   `go.mod` names fetches that Go for this build; with `GOFLAGS`, `GOOS` and `GOARCH` set empty
   and `GOWORK` set to `off` in its environment, so that those variables, if your job sets them for
   its own code, do not change it (settings saved with `go env -w` still apply); and with CGO off,
   so no C compiler is needed. It prints the Go version and the soundline version. The Action's own
   files come without git history, so that version reads `soundline dev`: the commit SHA you pinned
   is the version that runs.
3. In `working-directory`, it runs `soundline check --file FILE`, adding
   `--summary "$GITHUB_STEP_SUMMARY"` when `summary` is `true`, and then the flags in `args`. The
   step fails when check exits 1 (a check failed) or 2 (`CLAIMS` has problems and nothing was run,
   or a flag is wrong).

It changes nothing else in the job: not PATH, not the Go setup, not the environment of later steps.
Its inputs reach its scripts only through environment variables, never pasted into a script, so no
input can change what a script does. It runs on Linux and macOS runners; Windows is not supported.

## Inputs

| Input | Default | What it does |
| --- | --- | --- |
| `file` | `CLAIMS` | The `CLAIMS` file, relative to `working-directory`. Its commands run in the folder that holds it. |
| `working-directory` | `.` | The folder to run check in, relative to the workspace. |
| `args` | empty | More flags for check, separated by spaces, such as `--only tests-pass`. They are split on spaces and passed as they are: quotes are not read, and no shell expands them. |
| `summary` | `true` | `true` appends a short report to the job summary; `false` leaves the summary alone. Any other value fails the step. |

## What the job needs

- **Go on PATH**, to build soundline. Add `actions/setup-go` before the Action. Go 1.25 or later
  builds it as it is; with Go 1.21 to 1.24 the build first downloads the Go that soundline's
  `go.mod` names, which needs the network. A Go older than 1.21 is not supported. A runner image may
  already have a Go on PATH, but not one you chose.
- **Every tool the commands in `CLAIMS` run**: the project's language and its dependencies, and
  anything else a command calls. The Action installs none of them.
- **A checkout** with `persist-credentials: false`, so that the commands cannot read the job's token
  from `.git/config`, and `permissions: contents: read`.

## A workflow for a Go repository

Save it as `.github/workflows/claims.yml`:

```yaml
name: Claims

on:
  push:
    branches: [main]
  pull_request:

permissions:
  contents: read

jobs:
  claims:
    runs-on: ubuntu-latest
    timeout-minutes: 30
    steps:
      - uses: actions/checkout@3d3c42e5aac5ba805825da76410c181273ba90b1 # v7.0.1
        with:
          persist-credentials: false
      # The repository's own Go; the Action builds soundline with it too.
      - uses: actions/setup-go@d8cbb8045d7f43706b9177cceb36c1f91a6644d5 # v7.1.0
        with:
          go-version-file: go.mod
      - uses: ravistakumar/soundline@COMMIT_SHA # v0.1.0
```

`COMMIT_SHA` stands for the full commit SHA of the release you choose; see
[Pin the Action to a commit](#pin-the-action-to-a-commit). Each command in `CLAIMS` has its own
timeout (10 minutes unless the file sets another); `timeout-minutes` bounds the whole job.

## A workflow for a repository without Go

Here a Node.js package; for a Python project, use `actions/setup-python` and its install step
instead of the Node.js ones. Save it as `.github/workflows/claims.yml`. `npm ci` needs a lock file:
leave that step out when the package has no dependencies.

```yaml
name: Claims

on:
  push:
    branches: [main]
  pull_request:

permissions:
  contents: read

jobs:
  claims:
    runs-on: ubuntu-latest
    timeout-minutes: 30
    steps:
      - uses: actions/checkout@3d3c42e5aac5ba805825da76410c181273ba90b1 # v7.0.1
        with:
          persist-credentials: false
      # What the commands in CLAIMS run.
      - uses: actions/setup-node@8fccf151e3ba8038c300f83b40c8fd1e94f9c5ce # v7.2.0
        with:
          node-version: "22"
      - run: npm ci
      # Go only to build soundline; nothing else in this job uses it. The repository has no
      # go.sum, so setup-go has nothing to cache.
      - uses: actions/setup-go@d8cbb8045d7f43706b9177cceb36c1f91a6644d5 # v7.1.0
        with:
          go-version: "1.25.x"
          cache: false
      - uses: ravistakumar/soundline@COMMIT_SHA # v0.1.0
```

With the `CLAIMS` file in a subfolder, say `packages/app`, add:

```yaml
        with:
          working-directory: packages/app
```

The earlier steps must point at that folder too: set `working-directory: packages/app` on the
install step, or `go-version-file: packages/app/go.mod` on `actions/setup-go`.

## Pin the Action to a commit

Pin the Action to the full 40-character SHA of a release's commit, not to a tag or a branch: a tag
or a branch can be moved to other code, a commit cannot. Write the version in a comment after it,
as above, so that people can read it. The soundline that runs is the one at that commit, built in
the job.

There is no release yet. Once there is, a clone prints the SHA of a release's commit with
`git rev-parse 'v0.1.0^{commit}'`. Dependabot's `github-actions` updates move a pinned SHA and the
version in its comment together; soundline's own [.github/dependabot.yml](../.github/dependabot.yml)
has such an entry.

## The job summary

With `summary: true`, the default, check appends a short report to the job summary: a
`### soundline: ...` heading with the same words as the last line of its output, such as
`soundline: ok: all N checks held` or `soundline: FAILED: F of N checks failed`, and, when checks
failed, a table of them with their kind, ID, code and message. When `CLAIMS` has problems (exit 2,
nothing run), the heading says so, as in
`soundline: FAILED: CLAIMS has 2 problems; nothing was run`, and the table lists each problem with
its line, code and message. The step's log holds the whole output, with the last lines of each
failing command. [checks.md](checks.md) says what each code means and what to do.

## Pull requests from forks

`soundline check` runs the commands in `CLAIMS`, as `make` runs a Makefile, so a pull request that
changes `CLAIMS`, or a script that one of its commands runs, decides what runs in the job. Run the
Action in a workflow triggered by `pull_request`, as above: for a pull request from a fork, GitHub
gives that run no secrets and a read-only token. Never run it on a pull request's code from a
`pull_request_target` workflow, which runs with your secrets and a token that can write. Keep
`permissions: contents: read` and `persist-credentials: false`. [SECURITY.md](../SECURITY.md) says
more.

## Other CI systems

Without GitHub Actions, install the program and run check, with the tools the commands need on
PATH:

```sh
go install github.com/ravistakumar/soundline/cmd/soundline@VERSION   # into $(go env GOPATH)/bin
soundline check
```

`VERSION` is a release's tag, such as `v0.1.0`. Until there is a release, `latest` installs the
newest commit.

`soundline check` exits 0 when every check held, 1 when one failed or none ran, and 2 when `CLAIMS`
has problems or the command line is wrong, so any CI system can go by its exit status.
`--summary FILE` appends the same short Markdown report as the job summary to a file of your choice.
The [check-claims-in-ci](../skills/check-claims-in-ci/SKILL.md) skill walks an agent through either
way.
