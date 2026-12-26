# soundline

[![CI](https://github.com/ravistakumar/soundline/actions/workflows/ci.yml/badge.svg)](https://github.com/ravistakumar/soundline/actions/workflows/ci.yml)
[![License: Apache-2.0](https://img.shields.io/badge/license-Apache--2.0-blue.svg)](LICENSE)
[![Go](https://img.shields.io/badge/go-1.25%2B-00ADD8.svg)](go.mod)
![Dependencies: none](https://img.shields.io/badge/dependencies-none-brightgreen.svg)

**soundline checks that a repository's claims still hold, and writes one page on what passing CI proves there.**

<p align="center"><img src="docs/demo.gif" alt="The soundline demo: a green check; a coding agent's change makes a limit's case pass, a count go stale and a test skip without a reason, a read claim stamped after a person read its file goes stale when the file changes, and check fails on each; then the fixes, and green again" width="800"></p>

A `CLAIMS` file at the root of a repository lists what the repository claims and how each claim is
checked, the limits it admits, the numbers its documents state, and the tests it skips.
`soundline check` fails the build when a claim's command fails, when a stated limit stops failing
for its stated reason, when a number in the docs differs from what its command prints, or when a
test is skipped without a reason. `soundline page` writes `GREEN.md` from the same file: what a
green build means here, limits first.

Add its Agent Skills to your coding agent with one command. It needs Node.js, and no soundline
binary:

```sh
npx skills add ravistakumar/soundline
```

Then ask the agent for a `CLAIMS` file: the
[write-claims-file](skills/write-claims-file/SKILL.md) skill drafts one from what the repository
really does. [Skills](#skills) says what each skill needs, and [Install](#install) gives the other
ways.

soundline itself is one Go binary, standard library only:

```sh
go install github.com/ravistakumar/soundline/cmd/soundline@latest
soundline init     # a first CLAIMS file, with one claim: that the tests pass
soundline page     # GREEN.md, written from CLAIMS
soundline check    # every check; exit 0 only when all of them held
```

> Status: v0.1, not released yet. The format, the checks, the page and the command line work and
> are tested on macOS by hand and, since 2026-12-21, in CI on macOS and Linux on every push to
> `main` and every pull request ([first run](https://github.com/ravistakumar/soundline/actions/runs/50916036907)).
> The GitHub Action has not been used from another repository, and the skills' trigger tests have not been run with a real agent. See
> [Measured](#measured).

## Why

When a coding agent writes the code, a person still has to be told what was checked: the reviewer,
the customer, the auditor. An agent gets its working rules from `AGENTS.md`; a person gets no
account of what passing CI actually proves.

`CLAIMS` says it, in a form a program can check. Each claim states its level of evidence, so a claim
that only an argument supports cannot pass for a tested one. Every limit comes with a case that
keeps failing, for the reason the file names, so a limit cannot disappear without the build saying
so. Each number in the docs is tied to the command that prints it, and each skipped test to its
reason. `soundline check` fails as soon as any of it stops being true, and the page tells a person
what a pass means.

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

Run on a copy of [examples/go-module](examples/go-module/README.md) with this `CLAIMS` file, after
`soundline page`, check prints the lines below. Their numbers are that example's, not soundline's
own counts.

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
code. Either way, the page and the code agree again. The format is in
[docs/format.md](docs/format.md), on one page.

## Demo

`make demo` tells a short story with the Go example, in a temporary folder, in under a minute: a
green check; a coding agent's change that makes the limit's case pass, a count go stale and a test
skip without a reason; a read claim, stamped after a person read its file, going stale when that
file changes; then the fixes, and green again. It needs Go and bash, and changes nothing outside
that folder:

```sh
git clone https://github.com/ravistakumar/soundline
cd soundline
make demo
```

See [examples/demo](examples/demo/README.md) and the whole
[transcript](examples/demo/transcript.txt). `make demo-check` fails when the output differs from
the transcript by one byte, and CI runs it on macOS and Linux.

## What check checks, and the page

`soundline check` runs the commands one at a time, in file order, with `/bin/sh -c` in the folder
that holds `CLAIMS`, and prints one line per check:

- **Claims.** A claim at level `proved` or `tested` runs its command, which must exit 0 and print
  every `passes-with` text; a claim that names such texts therefore does not pass on a run that
  tested nothing. A `read` claim checks that its files still have the digest that `soundline stamp`
  recorded after a person read them; an `argued` claim, that the file and heading of its argument
  exist. An `assumed` claim is not checked, and the last line says how many there are.
- **Limits.** A limit's case must still fail, with every `fails-with` text in its output, and with
  its `exit` status when the file sets one. When the case passes, the build fails until the limit
  and its case are deleted. A case that fails for another reason, such as a missing tool or a
  timeout, fails too.
- **Numbers in the docs.** A count's `in` text must still occur in its document, and wherever it
  occurs, its number must equal what the count's command prints.
- **Skipped tests.** A suite runs the tests and reports which were skipped, from `go test -json`,
  JUnit XML, or one name per line. Every skipped test needs a skip with a reason of three words or
  more ("flaky" and "TODO" are refused), and a skip whose test ran fails unless it is optional.

It also checks that each `trusted` file exists, that the list under `limits-doc` names every limit
and nothing else, and that the page is current.

`soundline page` writes the page, usually `GREEN.md`, from `CLAIMS` alone. It runs nothing and reads
no other file, so the same `CLAIMS` gives the same bytes on every machine. The page leads with the
limits, then lists the claims by level with the command that checks each, the numbers, the skipped
tests and why, what a green build does not show, and the files to read to trust one.
soundline's own page is [GREEN.md](GREEN.md).

## Levels of evidence

Each claim says how strong its evidence is. From strongest to weakest:

| Level | It means | What `check` does |
| --- | --- | --- |
| `proved` | A machine-checked proof shows it. | Runs `run`, which must exit 0 and print each `passes-with` text. |
| `tested` | Tests show it. | Runs `run`, which must exit 0 and print each `passes-with` text. |
| `read` | A person read the files and judged it true. | Checks that the files are as they were when `soundline stamp` recorded their digest. |
| `argued` | An argument in prose supports it, and no test does. | Checks that the file and the heading of the argument exist. |
| `assumed` | It is taken as given. | Nothing; the page lists it as an assumption. |

The level is the author's word. `check` cannot tell a proof from a test, or a good test from a
poor one; the page shows each command beside its claim, so that a reader can judge. Stamp a `read`
claim only after a person has read the files: an agent's reading is not level `read`.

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
(see [Levels of evidence](#levels-of-evidence)). A `read` claim shows that its files have not
changed since they were stamped, not how well they were read. The page says what `CLAIMS` states,
not what a run found, so it means something only when `check` passes on the same commit. soundline
runs on macOS and Linux only.

## Install

### The skills

| Way | Command | Where the skills go |
| --- | --- | --- |
| [skills CLI](https://skills.sh/) (Node.js) | `npx skills add ravistakumar/soundline` | `.agents/skills/` in the project, linked into `.claude/skills/`; with `-g`, `~/.agents/skills/` and `~/.claude/skills/` |
| GitHub CLI (`gh skill` is in preview) | `gh skill install ravistakumar/soundline --all` | `.agents/skills/` in the project; `--agent claude-code` for `.claude/skills/`, `--scope user` for your home folder |
| By hand | `git clone --depth 1 https://github.com/ravistakumar/soundline`, then `mkdir -p .agents/skills && cp -R soundline/skills/* .agents/skills/` | wherever you copy them |

To take one skill, add `--skill write-claims-file` to `npx skills add`, or give `gh skill install`
the name instead of `--all`. Codex, Copilot, OpenCode, Antigravity and other agents read skills from
`.agents/skills/`; Claude Code reads `.claude/skills/`. Any agent that reads `SKILL.md` folders
takes the folders under [skills/](skills/) as they are. None of these ways has been run against
this repository yet: each line is the form its tool documents.

### The program

soundline runs on macOS and Linux. It needs Go 1.25 or later to build.

```sh
go install github.com/ravistakumar/soundline/cmd/soundline@latest
soundline version
```

`go install` puts the program in `$(go env GOPATH)/bin`, or in `$GOBIN` when that is set; that
folder must be on your `PATH`. Before the first release, `soundline version` prints a
pseudo-version such as `soundline v0.0.0-<date>-<commit>`.
From a clone, `make build` writes `bin/soundline`. Release archives with `SHA256SUMS` will come
with the first release ([docs/releasing.md](docs/releasing.md)); the macOS binaries in them are
not signed.

soundline itself needs only `/bin/sh` to run the commands in `CLAIMS`; the commands need their own
tools, such as Go, Node.js or Python.

### Agent plugins

The repository is also a Claude Code plugin and an Agent Plugins package. A plugin carries the
skills only: no hook, and not the program. Install the plugin or the loose skills, not both, or
every skill is loaded twice. None of these lines has been run: each is the form its tool
documents.

| Agent | Install line | Source |
| --- | --- | --- |
| Claude Code | `/plugin install ravistakumar/soundline` | Claude Code docs: v2.1.337 or later |
| Claude Code, from the shell | `claude plugin install soundline --marketplace ravistakumar/soundline` | Claude Code docs: v2.1.292 or later |
| Copilot CLI | `copilot plugin marketplace add ravistakumar/soundline`, then `copilot plugin install soundline@soundline` | Copilot CLI plugin reference: it also reads `.claude-plugin/marketplace.json` |
| Antigravity CLI | `agy plugin install https://github.com/ravistakumar/soundline` | Antigravity CLI docs: a `plugin.json` at the root |
| Codex | no plugin line yet: use the skills above | |

## Using soundline from a coding agent

- `soundline check` prints one line per check as soon as it is known: `ok    KIND ID: MESSAGE`, or
  `FAIL  KIND ID: MESSAGE [CODE]` with the last lines of the command's output indented below it. The
  last line, `soundline: ok: ...` or `soundline: FAILED: ...`, always agrees with the exit status.
- `check --json` prints one JSON object and nothing else: `file`, `ok`, `partial` (true with
  `--only`), the numbers `checks`, `failed` and `assumed`, one entry in `results` per check with
  its `kind`, `id`, `status` (`ok` or `failed`), `code`, `message`, `detail`, `where`
  (`FILE:LINE`) and `duration_ms`, and the file's `problems`, each with its `line`, `code` and
  `message`. Every key is always present; empty lists are `[]`.
- `--only ID,ID` runs only those entries, and the last line says so. `--summary FILE` also appends
  a short Markdown report to FILE.
- `soundline lint` checks the file and runs nothing. `lint --json` prints one JSON object: `file`,
  `ok`, the file's `problems`, and how many `claims`, `limits`, `counts`, `suites` and `skips` it
  holds.
- `soundline list --json` prints the entries as one JSON array, each entry with its `kind`, `id`,
  `line` and its keys from the file. When `CLAIMS` has problems, it prints them as text on stderr
  and no JSON, and exits 2: run `lint --json` for the problems.
- `soundline page --check` exits 1 when the page is stale.
- Every code, such as `E-LIMIT-PASSED` or `E-COUNT-MISMATCH`, is in [docs/checks.md](docs/checks.md)
  with what it means and what to do.
- `lint`, `page`, `list`, `stamp`, `init` and `version` run no command, and soundline itself opens
  no network connection.

| Command | Exit 0 | Exit 1 | Exit 2 |
| --- | --- | --- | --- |
| `check` | every check held | a check failed, no check ran, or `--only` names an unknown ID | `CLAIMS` has problems or cannot be read (each problem is printed with its line; nothing was run), check was interrupted (`E-INTERRUPTED`), the `--summary` file could not be written, or the command line is wrong |
| `lint` | no problems | problems, or the file cannot be read | the command line is wrong |
| `page` | the page was written; with `--check`, it is current | with `--check`: the page is stale or missing | `CLAIMS` has problems or cannot be read; the page is a symbolic link, is in a folder outside the folder of `CLAIMS`, or could not be written; or the command line is wrong |
| `list` | the entries were listed | | `CLAIMS` has problems or cannot be read, or the command line is wrong |
| `stamp ID...` | the claims were stamped | a file is missing | `CLAIMS` has problems or could not be written, the command line is wrong, or an ID is unknown or not a read claim |
| `init` | `CLAIMS` was written | | the file exists or could not be written, or the command line is wrong |

`version` and `help` exit 0. An unknown command or flag exits 2 with one line on stderr.

When `check` fails, fix the code or the claim, never the check. Decide which one is wrong: if the
change was meant, change the claim, and say so where a person will read it; if not, fix the code.
Never weaken a command, delete a limit whose case still fails, add a skip without a real reason,
change a count without the change that moved it, or stamp files nobody read. The
[keep-claims-true](skills/keep-claims-true/SKILL.md) skill walks an agent through it.

## Skills

| Skill | Used when | Started by | Needs |
| --- | --- | --- | --- |
| [write-claims-file](skills/write-claims-file/SKILL.md) | a repository has no `CLAIMS` file yet, or its docs claim more than its checks show | you, by asking | the program, to run `lint` and `check`; without it, the agent runs each command by hand |
| [keep-claims-true](skills/keep-claims-true/SKILL.md) | `soundline check` failed, or a change alters what the repository claims | the agent, or you | the program, or the commands run by hand |
| [check-claims-in-ci](skills/check-claims-in-ci/SKILL.md) | you want `soundline check` in CI | you, by asking | a CI job with Go for the Action, or the program for another CI |

Each skill is a folder under [skills/](skills/) with a `SKILL.md` in the open Agent Skills format.
Each says what it needs and checks it first, and says what to do by hand when the program is
missing. No skill installs a program, saves settings or pushes without the user's yes, and none
stamps a read claim unless the user says that a person read the files. Whether an agent picks a
skill on its own depends on the agent; the skills' trigger tests ([evals/](evals/README.md)) have
not been run with a real agent yet.

## The GitHub Action

```yaml
      - uses: actions/setup-go@d8cbb8045d7f43706b9177cceb36c1f91a6644d5 # v7.1.0
        with:
          go-version: "1.25.x"
      - uses: ravistakumar/soundline@COMMIT_SHA # v0.1.0
        with:
          file: CLAIMS
```

The Action builds soundline from its own checkout with the job's Go, runs `soundline check`, and
adds the result to the job summary. It does not change the job's PATH or Go. Pin it to the full SHA
of a release's commit, in place of `COMMIT_SHA` above: a tag can be moved, a commit cannot. Give
the job every tool the commands in `CLAIMS` need. [docs/action.md](docs/action.md) has whole
workflows for a repository with Go and for one without, the inputs, and what to do about pull
requests from forks.

There is no release yet, so there is no release commit to pin. The Action has not been used from
another repository; soundline's own CI runs it from its own checkout, as `uses: ./`.

## Examples

Each example is a small, real project with its own `README.md`, code, tests, `CLAIMS` and
`GREEN.md`. soundline's own `CLAIMS` checks each of them, so CI fails when one stops being green.

- [examples/go-module](examples/go-module/README.md): a Go module that counts words. Claims at the
  levels `tested` and `assumed`; a limit whose case is a test behind a build tag; a count of
  its tests in its README; a `go-test-json` suite and an optional skip.
- [examples/python-package](examples/python-package/README.md): a Python package, standard library
  only, tested with `unittest`. Claims at the levels `tested` and `argued`, with the argument in its
  own `DESIGN.md`; a limit; a count; a `lines` suite fed by a small script; a skip that happens on
  every macOS and Linux run.
- [examples/node-package](examples/node-package/README.md): a Node.js package with no dependencies,
  tested with `node:test`. Claims at the level `tested`; limits, which `limits-doc` ties to the
  list in its README; a count; a `junit-xml` suite with a report file; and a skip.

The [demo](#demo) runs on a copy of the Go example.

## Measured

What was run for v0.1, and what was not. The counts below (error codes, kinds of entry, levels,
test functions, examples and skills) are tied to commands in soundline's own [CLAIMS](CLAIMS), so
`soundline check` fails if one goes out of date. The versions and the date are those of the runs
made by hand.

- soundline has 34 error codes, every one described in [docs/checks.md](docs/checks.md). A `CLAIMS`
  file has 5 kinds of entry and a claim has one of 5 levels of evidence, as
  [docs/format.md](docs/format.md) describes.
- The tests: 203 Go test functions, with fixtures for every malformed-file error, run with `-race`.
  A fuzz test of the parser ran for 30 seconds without a failure.
- Run by hand on 2026-12-21, on macOS 27.2.1 (Apple silicon) with Go 1.27.0 and again with Go
  1.26.5: `make check`, the tests with `-race`, the end-to-end script
  [scripts/e2e.sh](scripts/e2e.sh) under sh, bash 3.2 and dash, `make demo-check`, the link check,
  and the cross build for Linux and macOS.
- 3 example repositories under [examples/](examples/), in Go, Python and Node.js, each check green;
  the Python one with Python 3.9, 3.11 and 3.14, the Node.js one with Node.js 22.
- 3 Agent Skills under [skills/](skills/), whose example output was copied from real runs.
- The steps of the GitHub Action, run by hand on macOS under sh and dash, with the variables a
  runner sets: on soundline's own `CLAIMS`, and on the Go example as a repository of its own.

In CI on every push to `main` and every pull request, first green on 2026-12-21
([run](https://github.com/ravistakumar/soundline/actions/runs/50916036907)): `make check`,
the end-to-end script, the demo and the link check on Linux and macOS; Go 1.25.0, the oldest
version `go.mod` allows; the Action on a GitHub runner, as `uses: ./`; and `govulncheck`.

Not run anywhere yet: the Action from another repository; the skills' trigger tests with a real
agent ([evals/](evals/README.md) says what was run in their place); the install lines for the
skills and the plugins; and the tests as root, where two of them skip themselves.

## What soundline never does

1. **It never reports green when a check failed, or when nothing was checked.** `check` exits 0
   only when at least one check ran and none failed, and its last line always agrees with its exit
   status.
2. **It never lets a limit disappear quietly.** A limit whose case passes fails the build with
   `E-LIMIT-PASSED` until the limit and its case are deleted, and a case that fails for another
   reason fails too.
3. **It does not count a run that tested nothing as a pass, where the file lets it tell.** A file
   with no claim is refused; a `go-test-json` or `junit-xml` suite in which no test passed or failed
   fails; a claim that names `passes-with` texts fails unless the output holds them, which is how a
   claim demands proof that the right test ran (a claim without them passes on exit 0 alone); and a
   JUnit report not written by this run is refused.
4. **It never accepts a skip without a reason, or a reason without a skip.** A skipped test that no
   skip names fails; a skip whose test ran fails unless it is optional; and lint refuses a reason
   of fewer than three words, such as "flaky" or "TODO", and a few stock phrases, such as "does
   not work". It cannot judge a longer text: the page prints every reason, so that a reader can.
5. **The page never depends on the machine.** `soundline page` reads `CLAIMS` and nothing else, and
   runs nothing: the same `CLAIMS` gives the same bytes everywhere, with no date, version, absolute
   path, user name or folder name in it.
6. **It never runs a command outside `check`, and never writes a file it was not asked to write.**
   `lint`, `page`, `list`, `stamp`, `init` and `version` run nothing. The files it writes are the
   page, the digest lines of read claims (`stamp`), a new `CLAIMS` (`init`, never over an existing
   file) and the file named by `--summary`. soundline itself opens no network connection.
7. **It never depends on anything outside Go's standard library.**

Each promise is backed by a test, or by a claim in soundline's own [CLAIMS](CLAIMS), which
`make check` checks here and CI checks on every push to `main` and every pull request.
[GREEN.md](GREEN.md), written from it, lists each claim with the command that checks it.

## Documentation

- [docs/format.md](docs/format.md): the `CLAIMS` format, on one page
- [docs/checks.md](docs/checks.md): every check and every error code, with what to do
- [docs/action.md](docs/action.md): the GitHub Action
- [docs/releasing.md](docs/releasing.md): how a release is made
- [examples/demo](examples/demo/README.md): the demo, its transcript, and how both are kept true
- [CLAIMS](CLAIMS) and [GREEN.md](GREEN.md): what soundline claims about itself, and what its green
  build means
- [CONTRIBUTING.md](CONTRIBUTING.md#finding-your-way-around): the packages, and where each part of
  the program lives

## Contributing

Contributions are welcome, from people and from people working with coding agents. Start with
[CONTRIBUTING.md](CONTRIBUTING.md); agents should also read [AGENTS.md](AGENTS.md). Please follow
the [code of conduct](CODE_OF_CONDUCT.md), and report security problems privately as
[SECURITY.md](SECURITY.md) describes. Changes are listed in [CHANGELOG.md](CHANGELOG.md).

## License

Apache-2.0. See [LICENSE](LICENSE).
