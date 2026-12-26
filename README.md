# soundline

**Your build is green. But is what your project says about itself still true?** soundline fails the build when a claim, a limit or a number in your docs stops being true. For anyone who lets coding agents change their code and still has to vouch for it.

<p align="center"><a href="docs/film.mp4"><img src="docs/film.gif" alt="A robot in a boat asks what a green build proves. The project's claims are written down: a claim, a limit and a count. soundline drops a sounding line and every mark comes up ok. Then an agent changes the code, and two marks turn red: a limit that no longer holds, and a README that says 4 tests when there are 6. Last, one page, GREEN.md, tells people what green means." width="800"></a></p>

<p align="center"><sub>34 seconds, no sound. <a href="docs/film.mp4">Sharper video</a>. The checks are real, from the demo; their lines are shortened to fit.</sub></p>

## Start

Watch it catch a change first. This takes under a minute and needs Go 1.25 or later, on macOS or Linux:

```sh
git clone https://github.com/ravistakumar/soundline
cd soundline
make demo
```

Then, in your project folder, with Node.js installed, give your coding agent the skills:

```sh
npx skills add ravistakumar/soundline
```

Then ask it: *write a CLAIMS file for this repository.*

The skills do not include the program. To run the checks, yourself or in CI, install it too:

```sh
go install github.com/ravistakumar/soundline/cmd/soundline@latest
soundline init
soundline page
soundline check
```

`init` writes a first `CLAIMS` file with one claim: that the tests pass. `page` writes GREEN.md, the page for people.
`check` runs every check, and exits 0 only when all of them held.

Read the `CLAIMS` file `init` wrote before you run `check`. If `init` could not find your test command, it wrote
`exit 1`: put the real one there. A skipped test fails the check until you give a reason for it. If the shell can't find `soundline`, add
`$(go env GOPATH)/bin` to your `PATH`. Other ways: [docs/install.md](docs/install.md).

## How it works

```mermaid
flowchart TD
    A[CLAIMS<br/>what the project says is true] --> B[soundline check<br/>runs every check]
    B -->|all held| C[Green]
    B -->|one stopped being true| D[Red, with what to do]
    A --> E[soundline page<br/>writes GREEN.md for people]
```

`CLAIMS` is a text file at the top of your repository. It can hold:

- **claims**, each with the command that checks it, and how strong the evidence is;
- **limits**, the things it does not do, each with a case that must keep failing;
- **counts**, the numbers in your docs, each with the command that prints it;
- **skips**, the tests you skip, each with a real reason.

When any of it stops being true, the build fails and says which part.
[docs/how-it-works.md](docs/how-it-works.md) has each check and the levels of evidence.

## A CLAIMS file, and what check prints

```text
# What wordcount claims, and how each claim is checked.
format: 1
title: wordcount
page: GREEN.md
trusted: CLAIMS wordcount.go

== claim counts-spaces
says: Words separated by spaces are counted.
level: tested
run: go test -run 'TestSpaces$' -v .
passes-with: --- PASS: TestSpaces

== limit tabs
says: A tab does not separate words.
run: go test -tags limits -run 'TestTabs$' .
fails-with: tabs are not separators

== count tests
says: The tests in the package.
run: go test -list . . | grep -c '^Test'
in: README.md: {} tests

== suite go
run: go test -json .
format: go-test-json

== skip TestLargeFile
because: It needs a 1 GB text file, named by WORDCOUNT_LARGE.
optional: yes
```

On a copy of [the Go example](examples/go-module/README.md) with this file, after `soundline page`:

<!-- To produce this output again, from the root of this repository:
d=$(mktemp -d "${TMPDIR:-/tmp}/sample.XXXXXX") || exit 1
cp examples/go-module/go.mod examples/go-module/*.go examples/go-module/README.md "$d/"
awk '/^## A CLAIMS file, and what check prints/{f=1} f&&/^```text$/{on=1;next} on&&/^```$/{exit} on' README.md >"$d/CLAIMS"
(cd "$d" && soundline page >/dev/null && soundline check)
The second run adds '\t' to the separators in "$d/wordcount.go" first. -->
```console
$ soundline check
ok    claim counts-spaces: tested: exited 0, printed "--- PASS: TestSpaces"
ok    limit tabs: still fails, with "tabs are not separators"
ok    count tests: README.md says 4, as the command prints
ok    suite go: 3 tests ran, 1 skipped
ok    skip TestLargeFile: skipped (suite go)
ok    trusted CLAIMS: exists
ok    trusted wordcount.go: exists
ok    page GREEN.md: current
soundline: ok: all 8 checks held
```

Now a coding agent changes the code so that tabs separate words too. The limit's case passes, so
the limit no longer holds:

```console
$ soundline check
ok    claim counts-spaces: tested: exited 0, printed "--- PASS: TestSpaces"
FAIL  limit tabs: the case passed: the limit no longer holds; make sure the change that made it pass is wanted, then delete the limit and its case [E-LIMIT-PASSED]
ok    count tests: README.md says 4, as the command prints
ok    suite go: 3 tests ran, 1 skipped
ok    skip TestLargeFile: skipped (suite go)
ok    trusted CLAIMS: exists
ok    trusted wordcount.go: exists
ok    page GREEN.md: current
soundline: FAILED: 1 of 8 checks failed
```

If the change was meant, delete the limit and its case, then run `soundline page`; if not, fix the
code. Either way, the page and the code agree again.
The whole format fits on one page: [docs/format.md](docs/format.md).

## In CI

```yaml
      - uses: actions/setup-go@d8cbb8045d7f43706b9177cceb36c1f91a6644d5 # v7.1.0
        with:
          go-version: "1.25.x"
      - uses: ravistakumar/soundline@COMMIT_SHA # put a full commit SHA here
        with:
          file: CLAIMS
```

There is no release to pin yet, and the Action has not been used from another repository.
[docs/action.md](docs/action.md) has whole workflows.

## Limits

These are soundline's own limits. Each has a case under [testdata/limits/](testdata/limits/) that
must still fail for the reason given, and soundline's own `CLAIMS` checks that this list names every
limit and nothing else.

- A count must be a whole number: a decimal such as 83.4 is refused. A count's command must print
  one whole number in digits, or the check fails with `E-COUNT-OUTPUT`.
- A CLAIMS file in YAML or JSON is not read. The format is its own: `key: value` lines under
  `== KIND NAME` headings, so that a shell command needs no quoting.
- A read claim names its files one by one: patterns such as `*.go` are not expanded. A folder in
  `files` stands for every file below it.
- Skipped tests are read only from a run that soundline starts: a report left by an earlier step is refused.
  A `junit-xml` report must be written by the suite's own command during `check`.

Beyond these: `check` shows that a command ran and passed, not that it tested the right thing well
(see [Levels of evidence](docs/how-it-works.md#levels-of-evidence)). A `read` claim shows that its files have not
changed since they were stamped, not how well they were read. The page says what `CLAIMS` states,
not what a run found, so it means something only when `check` passes on the same commit. soundline
runs on macOS and Linux only.

## What soundline never does

- It never reports green when a check failed, or when nothing was checked.
- It never lets a limit disappear quietly.
- It never runs a command outside `check`, and never writes a file it was not asked to write.

Each is backed by a test or by a claim in soundline's own [CLAIMS](CLAIMS). [The promises in full](docs/promises.md).

## Status

v0.1, not released yet. The checks, the page and the command line are tested on macOS and Linux. **The skills'
trigger tests have not been run in a real agent**, and the skill install commands have not been run against this
repository yet. soundline checks itself: read its [CLAIMS](CLAIMS) and its
[GREEN.md](GREEN.md). [What was run, and what was not](docs/measured.md).

## More

[Install](docs/install.md) · [How it works](docs/how-it-works.md) · [Format](docs/format.md) ·
[Every check and error code](docs/checks.md) · [Using it from a coding agent](docs/agents.md) ·
[GitHub Action](docs/action.md) · [Measured](docs/measured.md) · [Demo](examples/demo/README.md) ·
Examples in [Go](examples/go-module/README.md), [Python](examples/python-package/README.md) and
[Node.js](examples/node-package/README.md) · [Releasing](docs/releasing.md)

Contributions are welcome: start with [CONTRIBUTING.md](CONTRIBUTING.md), and agents with
[AGENTS.md](AGENTS.md). [Changes](CHANGELOG.md) · [Security](SECURITY.md) · [Code of conduct](CODE_OF_CONDUCT.md)

[![CI](https://github.com/ravistakumar/soundline/actions/workflows/ci.yml/badge.svg)](https://github.com/ravistakumar/soundline/actions/workflows/ci.yml)
[![License: Apache-2.0](https://img.shields.io/badge/license-Apache--2.0-blue.svg)](LICENSE)
[![Go](https://img.shields.io/badge/go-1.25%2B-00ADD8.svg)](go.mod)
![Dependencies: none](https://img.shields.io/badge/dependencies-none-brightgreen.svg)

Apache-2.0. See [LICENSE](LICENSE).
