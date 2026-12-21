# Whole CI files that run soundline check

Open this at step 5 or 6 of the skill. Each file below is whole: copy it, then change what the
comments name. Words in capitals are placeholders: `COMMIT_SHA` is the full 40-character commit
SHA of a soundline release, and `VERSION` its version, such as `v0.1.0`.

Step 4 of the skill finds both. When soundline has no release yet, say so and leave them for the
user to fill in: a job that still holds a placeholder fails at that step.

Save a GitHub Actions workflow from this page as `.github/workflows/claims.yml`, the name that step
9 of the skill uses.

The pins for `actions/checkout`, `actions/setup-go` and `actions/setup-node` are the ones
soundline's own CI uses. When the repository's other workflows pin newer releases, use those.

## GitHub Actions, a Go repository

```yaml
name: claims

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
      # The repository's own Go, which also builds soundline.
      - uses: actions/setup-go@d8cbb8045d7f43706b9177cceb36c1f91a6644d5 # v7.1.0
        with:
          go-version-file: go.mod
      - uses: ravistakumar/soundline@COMMIT_SHA # VERSION
        with:
          file: CLAIMS
```

Go 1.25 or later builds soundline as it is. With Go 1.21 to 1.24, the Action first downloads the
Go that soundline's go.mod names, which needs the network; a Go older than 1.21 is not supported.
The job's own Go is not changed. Each
command in CLAIMS has its own timeout (10 minutes unless the file sets another);
`timeout-minutes` bounds the whole job.

## GitHub Actions, a repository without Go

A Node.js package. The CLAIMS commands need Node.js and the package's dependencies; the Action
needs Go only to build soundline.

```yaml
name: claims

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
      # Every program the CLAIMS commands call, at the versions the repository uses.
      - uses: actions/setup-node@8fccf151e3ba8038c300f83b40c8fd1e94f9c5ce # v7.2.0
        with:
          node-version: "22"
      - run: npm ci
      # Go, only to build soundline. Without it, the Action stops with an error that says so.
      # The repository has no go.sum, so there is nothing to cache.
      - uses: actions/setup-go@d8cbb8045d7f43706b9177cceb36c1f91a6644d5 # v7.1.0
        with:
          go-version: "1.25.x"
          cache: false
      - uses: ravistakumar/soundline@COMMIT_SHA # VERSION
```

Leave out `npm ci` when package.json has no dependencies. For Python, use
`actions/setup-python`, pinned to the full SHA of its release, and install what the tests need.

## GitHub Actions, on Linux and macOS, with CLAIMS in a subfolder

Run the check on both systems when a claim, a limit's case or a skip depends on the system. Here
the CLAIMS file is `services/api/CLAIMS`; its commands run in `services/api`.

```yaml
name: claims

on:
  push:
    branches: [main]
  pull_request:

permissions:
  contents: read

jobs:
  claims:
    strategy:
      fail-fast: false
      matrix:
        os: [ubuntu-latest, macos-latest]
    runs-on: ${{ matrix.os }}
    timeout-minutes: 30
    steps:
      - uses: actions/checkout@3d3c42e5aac5ba805825da76410c181273ba90b1 # v7.0.1
        with:
          persist-credentials: false
      - uses: actions/setup-go@d8cbb8045d7f43706b9177cceb36c1f91a6644d5 # v7.1.0
        with:
          go-version-file: services/api/go.mod
      - uses: ravistakumar/soundline@COMMIT_SHA # VERSION
        with:
          working-directory: services/api
```

## The Action's inputs

| Input | Default | What it does |
| --- | --- | --- |
| `file` | `CLAIMS` | The CLAIMS file, relative to `working-directory`. |
| `working-directory` | `.` | The folder that soundline check runs in, relative to the workspace. |
| `args` | empty | More flags for `soundline check`, separated by spaces. |
| `summary` | `true` | `true` appends a short report to the job summary; `false` leaves the summary alone. |

The Action checks that `go` is on PATH, builds soundline into the runner's temporary folder, and
runs `soundline check --file FILE` in the working directory, with
`--summary "$GITHUB_STEP_SUMMARY"` when `summary` is true. It changes nothing in the job's PATH or
Go. The step fails when check exits 1 or 2.

## GitHub Actions, without the Action

The same check with a pinned `go install`, for a job that already sets Go up:

```yaml
      - run: go install github.com/ravistakumar/soundline/cmd/soundline@VERSION
      - run: |
          bin="$(go env GOBIN)"; bin="${bin:-$(go env GOPATH)/bin}"
          "$bin/soundline" check --summary "$GITHUB_STEP_SUMMARY"
```

## A make target, for any CI and for people

A target gives CI and people one command. In the Makefile (the recipe line starts with a tab):

```make
# Check every entry in CLAIMS. Needs soundline on PATH.
.PHONY: claims
claims:
	soundline check
```

Then any CI that runs shell steps, on a machine with Go and the tools the CLAIMS commands need:

```sh
go install github.com/ravistakumar/soundline/cmd/soundline@VERSION
bin="$(go env GOBIN)"; export PATH="${bin:-$(go env GOPATH)/bin}:$PATH"
make claims
```

`go install` puts the program in `$(go env GOPATH)/bin`, or in `$GOBIN` when that is set.

## GitLab CI

```yaml
claims:
  image: golang:1.25@sha256:DIGEST   # pin the image by its digest, as the Action is pinned by SHA
  script:
    - go install github.com/ravistakumar/soundline/cmd/soundline@VERSION
    - soundline check
```

The `golang` images have `$(go env GOPATH)/bin` on PATH. When the CLAIMS commands need more than
Go, such as python3 or Node.js, use an image that has them and install Go in it, or install them
in `before_script`.

## Other CI systems

CircleCI, Jenkins, Buildkite, Azure Pipelines and the rest all run shell steps: run the three
lines under "A make target" in a step of a job that has Go and the tools the CLAIMS commands need.
The step's exit status is check's, so the job fails when a check fails. Pull requests from forks
must not run it with secrets or a token that can write.
