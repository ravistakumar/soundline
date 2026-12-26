# What a green build means in soundline

<!-- Written by soundline page from CLAIMS. Do not edit: change CLAIMS, then run soundline page. -->

When `soundline check` passes, every check on this page held on that run: 14 claims, of which 13 are
checked by a command, 4 limits, 6 numbers in the documents and 2 skipped tests. Anything not on this
page is not claimed. `soundline check` also fails when this page is out of date.

## Limits

Each of these has a case that must still fail, for the reason given. When a case passes, the build
fails until its limit is deleted.

- **whole-numbers**: A count must be a whole number: a decimal such as 83.4 is refused. The case `go run ./cmd/soundline check --file testdata/limits/decimal/CLAIMS` fails with "E-COUNT-OUTPUT".
- **no-yaml**: A CLAIMS file in YAML or JSON is not read. The case `go run ./cmd/soundline lint --file testdata/limits/other-formats/CLAIMS.yaml` (5 lines, CLAIMS line 104) fails with "E-FILE-KEY" and "E-FILE-LINE".
- **no-globs**: A read claim names its files one by one: patterns such as \*.go are not expanded. The case `go run ./cmd/soundline check --file testdata/limits/glob/CLAIMS` fails with "E-READ-MISSING".
- **report-from-this-run**: Skipped tests are read only from a run that soundline starts: a report left by an earlier step is refused. The case `dir=$(mktemp -d "${TMPDIR:-/tmp}/soundline-limit.XXXXXX") || exit 2` (8 lines, CLAIMS line 120) fails with "E-SUITE-OUTPUT".

[README.md#limits](README.md#limits) lists the same limits, and `soundline check` fails when the two lists differ.

## Claims

### Tested

Tests show each of these: `soundline check` runs its command, which must exit 0 and print any text
shown.

| ID | Claim | Checked by |
| --- | --- | --- |
| standard-library-only | soundline uses the Go standard library and no other module. | `test "$(go list -m all)" = github.com/ravistakumar/soundline && echo "the module graph holds soundline alone"`, which must print `the module graph holds soundline alone` |
| no-network | The soundline program contains none of Go's network packages, so it opens no connection of its own. | `deps=$(go list -deps ./cmd/soundline) \|\| exit 1` (3 lines, CLAIMS line 20), which must print `no network package in the soundline program` |
| last-line-agrees | The last line of soundline check always agrees with its exit status. | `go test -run '^TestCheckLastLineAgrees$' -v ./internal/cli`, which must print `--- PASS: TestCheckLastLineAgrees` |
| limit-cannot-disappear | A limit whose case passes fails the build, and so does a case that fails for another reason. | `go test -run '^TestLimitCannotDisappear$' -v ./internal/check`, which must print `--- PASS: TestLimitCannotDisappear` |
| empty-run-fails | A suite in which no test passed or failed fails the build, and so does a report the run did not write. | `go test -run '^TestEmptyRunFails$' -v ./internal/check`, which must print `--- PASS: TestEmptyRunFails` |
| skips-both-ways | A skipped test that no skip names fails the build, and so does a skip whose test ran. | `go test -run '^TestSkipsBothWays$' -v ./internal/check`, which must print `--- PASS: TestSkipsBothWays` |
| page-from-claims | The page comes from CLAIMS alone, the same bytes on every machine. | `go test -run '^TestRenderIsTheSameInEveryFolder$' -v ./internal/page`, which must print `--- PASS: TestRenderIsTheSameInEveryFolder` |
| only-check-runs | Only check runs the commands in a CLAIMS file; lint, page, list, stamp, init and version run none. | `go test -run '^TestRunsNothing$' -v ./internal/cli`, which must print `--- PASS: TestRunsNothing` |
| lint-refuses-fixtures | lint refuses each malformed file in testdata/format/must-fail with the code and line it names. | `go test -run '^TestMustFailFiles$' -v ./internal/claims`, which must print `--- PASS: TestMustFailFiles` |
| codes-documented | Every error code is described in docs/checks.md, and every code described there exists. | `go test -run '^TestCodesDocumented$' -v ./internal/check`, which must print `--- PASS: TestCodesDocumented` |
| example-go-module | The Go example's CLAIMS checks green. | `go run ./cmd/soundline check --file examples/go-module/CLAIMS`, which must print `soundline: ok: all` |
| example-python-package | The Python example's CLAIMS checks green. | `go run ./cmd/soundline check --file examples/python-package/CLAIMS`, which must print `soundline: ok: all` |
| example-node-package | The Node.js example's CLAIMS checks green. | `go run ./cmd/soundline check --file examples/node-package/CLAIMS`, which must print `soundline: ok: all` |

### Argued

An argument in prose supports each of these, and no test does: `soundline check` checks only that
the argument's file and heading exist.

| ID | Claim | Argument |
| --- | --- | --- |
| action-inputs | The GitHub Action hands its inputs to its scripts only through environment variables, and leaves the job's PATH and Go as they were. | [docs/action.md#what-it-does](docs/action.md#what-it-does) |

## Numbers in the documents

Each of these numbers is written in a document, and a command prints it. `soundline check` runs the
command and fails when the document says another number.

| ID | What is counted | Command | Written in |
| --- | --- | --- | --- |
| error-codes | The error codes. | `cat internal/claims/codes.go internal/check/codes.go \| grep -c '= "E-'` | `soundline has {} error codes` in [docs/measured.md](docs/measured.md) |
| kinds | The kinds of entry in a CLAIMS file. | `grep -c 'Kind = "' internal/claims/model.go` | `{} kinds of entry` in [docs/measured.md](docs/measured.md) |
| levels | The levels of evidence a claim can have. | `grep -c 'Level = "' internal/claims/model.go` | `{} levels of evidence,` in [docs/measured.md](docs/measured.md) |
| examples | The example repositories with a CLAIMS file. | `ls examples/*/CLAIMS \| wc -l` | `{} example repositories under` in [docs/measured.md](docs/measured.md) |
| skills | The Agent Skills. | `ls skills/*/SKILL.md \| wc -l` | `{} Agent Skills` in [docs/measured.md](docs/measured.md) |
| test-functions | The Go test functions in soundline. | `go test -list '.*' ./... \| grep -c -E '^(Test\|Fuzz\|Example)'` | `{} Go test functions` in [docs/measured.md](docs/measured.md) |

## Skipped tests

Each of these tests is skipped, for the reason given. `soundline check` fails when a suite skips a
test that is not listed here, or does not skip one listed for every run.

| Test | Why it is skipped | Skipped on |
| --- | --- | --- |
| `TestUnreadableFile` | It needs a file that it cannot read, and root can read every file, so it skips itself when it runs as root. | some runs |
| `TestWriteReplacingReadOnlyFolder` | It needs a folder that it cannot write into, and root can write into every folder, so it skips itself when it runs as root. | some runs |

Read from: suite go (`go test -json ./...`), whose command must exit 0.

## What a green build does not show

- How good the tests are. `soundline check` runs each command and reads its exit status and output.
  It cannot tell a proof from a test, or a good test from a poor one: the level of a claim is the
  author's word.
- That an argument is sound. For an argued claim, `soundline check` checks only that its file and
  heading exist.
- That there are no other limits. Only the limits written in CLAIMS are checked.
- That other numbers in the documents are right. Only the places listed under
  [Numbers in the documents](#numbers-in-the-documents) are checked.
- That the checks hold on another machine, or on a later run. A green build shows what held on one
  run, on one machine.

## To trust a green build, read

- [CLAIMS](CLAIMS): what each check runs or reads.
- [cmd/soundline](cmd/soundline)
- [internal/cli](internal/cli)
- [internal/check](internal/check)
- [internal/run](internal/run)
- [internal/claims](internal/claims)
- [internal/suite](internal/suite)
- [internal/markdown](internal/markdown)
- [internal/digest](internal/digest)
- [internal/page](internal/page)
- [.github/workflows/ci.yml](.github/workflows/ci.yml)
