# Contributing to soundline

Thank you for helping. This guide is for people and for coding agents alike; agents should also
read [AGENTS.md](AGENTS.md), which holds the rules in short form. Everyone taking part follows the
[code of conduct](CODE_OF_CONDUCT.md). Security problems go through private reporting, not
issues: see [SECURITY.md](SECURITY.md).

The most useful contribution is a report of a wrong result: a check that passed when it should
have failed, or failed when it should have passed. The second most useful is an account of writing
a `CLAIMS` file for a real repository: what the format could not say, and what was hard to check.

## Getting set up

You need Go 1.25 or later, on macOS or Linux. The examples also need python3 (3.9 or later) and
Node.js 22 or later, because `make check` runs their checks. There are no modules to download and
no services to start.

```sh
git clone https://github.com/ravistakumar/soundline
cd soundline
make check
```

`make check` checks formatting, vets the code, runs the tests, builds `bin/soundline`, lints
soundline's own `CLAIMS` and each example's, checks that every `GREEN.md` is current, and then runs
`bin/soundline check` on soundline's own [CLAIMS](CLAIMS): every claim, limit, count, suite and
skip in it, the examples' checks among them.

## Finding your way around

| Path | What it is |
| --- | --- |
| `CLAIMS`, `GREEN.md` | soundline's own claims, and the page `soundline page` writes from them |
| `docs/format.md` | The `CLAIMS` format, on one page. Binding: where the code disagrees, the code is wrong |
| `docs/checks.md` | Every check and every code, with what it means and what to do |
| `cmd/soundline` | The program's entry point |
| `internal/claims` | Reading a `CLAIMS` file: parsing, lint problems and their codes, and the digest line `stamp` writes |
| `internal/check` | Every check, the order of the results, and the codes of failed checks |
| `internal/run` | Running one command: `/bin/sh -c`, a process group, the timeout, the capped output |
| `internal/suite` | Reading which tests a suite skipped: `go-test-json`, `junit-xml` and `lines` |
| `internal/digest` | The digest of a read claim's files |
| `internal/markdown` | Headings, anchors, list items and numbers in Markdown documents |
| `internal/page` | The page, written from `CLAIMS` alone |
| `internal/cli` | The commands, their flags, what they print and their exit statuses |
| `testdata/` | Fixtures: `CLAIMS` files that must fail with a named code, check and command-line cases, and the cases of soundline's own limits |
| `examples/` | Small projects, each with its own `CLAIMS` and `GREEN.md`, checked in CI |
| `skills/`, `evals/` | The Agent Skills and their trigger tests |
| `action.yml` | The GitHub Action ([docs/action.md](docs/action.md)) |
| `scripts/e2e.sh` | The program end to end, in a temporary folder |
| `scripts/dist.sh`, `scripts/links.sh` | The release archives; the links in the Markdown files |

## Reporting a wrong result

Use the "Wrong result" issue form. Include the line soundline printed, the entry from `CLAIMS`, the
output and exit status of its command when you run it yourself in the folder that holds `CLAIMS`,
your system, the version of the tool the command runs, and `soundline version`. A check that passed
when it should have failed comes first: a green build would then mean more than was checked.

## Changing the program

1. For anything larger than a small fix, open an issue first and describe the problem. soundline is
   small on purpose; agreeing on the approach first saves work.
2. Write the test first and watch it fail.
3. Keep the promises in the [README](README.md#what-soundline-never-does). Each has a test or a
   check in CI; a change that needs one of them weakened will not be merged.
4. Run `make check`, and `sh scripts/e2e.sh` and `make demo-check` when a command's output or exit
   status changes.
5. Update the docs and `CHANGELOG.md` (under `## [Unreleased]`) in the same pull request.

soundline uses the Go standard library only. Do not add a module; `go.sum` must not exist.

## Changing the format

The format is a promise to every repository that has a `CLAIMS` file, so it changes slowly.

1. Open an issue first, with the `CLAIMS` lines you want to write and what check should do with
   them. A change that makes a file that passes lint today fail, or mean something else, needs a
   very good reason.
2. Change [docs/format.md](docs/format.md) and the parser in `internal/claims` in the same pull
   request, with fixtures under `testdata/format/`: a file the change must accept, and a file it
   must refuse with its code.
3. A new code needs a row in [docs/checks.md](docs/checks.md) with its remedy: what it means and
   the right fix, never a way around the check. A test fails until the code lists and the table
   agree. Codes are never renamed or reused.
4. Update the page, the skills that teach the format, and the examples where the change shows.

## Changing soundline's own CLAIMS

soundline's [CLAIMS](CLAIMS) is checked like any other, and its rules are the ones soundline asks of
everyone:

- Fix the code or the claim, never the check. Do not weaken a command to get a pass.
- Delete a limit only when its case passes, with the change that made it pass; the list under
  [Limits in the README](README.md#limits) changes with it, since `limits-doc` ties the two.
- Change a count's number only with the change that moved it.
- Write `GREEN.md` with `make page`, never by hand.

## Commits

One change per commit, and each commit builds. The subject is `area: lower-case sentence`, where
the area is a folder or a part of the program:

```text
suite: read skipped tests from nested junit testsuites
docs: say how to pin the Action to a commit
```

The body says why, when that is not plain from the subject.

## Using coding agents

You are welcome to use coding agents. You answer for what you submit: read it, run it, and be ready
to explain it. Commits carry no assistant attribution lines (no trailer that names an agent as
co-author, no line saying that a tool wrote the change). Pull requests that are plainly unread
agent output may be closed.

## License

By contributing you agree that your contribution is licensed under the Apache License 2.0, the
project's license.
