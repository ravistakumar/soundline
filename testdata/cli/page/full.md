# What a green build means in wordcount

<!-- Written by soundline page from CLAIMS. Do not edit: change CLAIMS, then run soundline page. -->

When `soundline check` passes, every check on this page held on that run: 5 claims, of which 2 are
checked by a command, 2 limits, 1 number in the documents and 2 skipped tests. Anything not on this
page is not claimed. `soundline check` also fails when this page is out of date.

## Limits

Each of these has a case that must still fail, for the reason given. When a case passes, the build
fails until its limit is deleted.

- **tabs**: A tab does not separate words. The case `go test -tags limits -run 'TestTabs$' .` fails with "tabs are not separators".
- **big-input**: Inputs over 2 GiB are refused. The case `./wc --max 2G huge.txt` fails with "too large" and "2 GiB" and exits with status 3. Refusing is safer than reading it all into memory.

[README.md#limits](../README.md#limits) lists the same limits, and `soundline check` fails when the two lists differ.

## Claims

### Proved

A machine-checked proof shows each of these: `soundline check` runs its command, which must exit 0
and print any text shown.

| ID | Claim | Checked by |
| --- | --- | --- |
| total | `Count` never panics. The proof covers inputs up to 1 KiB. | `set -e` (3 lines, CLAIMS line 11), which must print `proof complete` and `0 goals left` |

### Tested

Tests show each of these: `soundline check` runs its command, which must exit 0 and print any text
shown.

| ID | Claim | Checked by |
| --- | --- | --- |
| counts-spaces | Words separated by spaces are counted. | `go test -run 'TestSpaces$' -v . \| tee out.txt`, which must print `--- PASS: TestSpaces` |

### Read

A person read the files and judged each of these true: `soundline check` fails when any of the files
has changed since then.

| ID | Claim | Files read |
| --- | --- | --- |
| no-alloc | Counting allocates nothing per word. | [wordcount.go](../wordcount.go), [internal](../internal); read by the maintainer |

### Argued

An argument in prose supports each of these, and no test does: `soundline check` checks only that
the argument's file and heading exist.

| ID | Claim | Argument |
| --- | --- | --- |
| unicode-words | Words are split as Unicode says. | [DESIGN.md#word-breaks](../DESIGN.md#word-breaks) |

### Assumed

Each of these is taken as given: `soundline check` does not check it.

| ID | Claim |
| --- | --- |
| utf8 | Input is UTF-8. |

## Numbers in the documents

Each of these numbers is written in a document, and a command prints it. `soundline check` runs the
command and fails when the document says another number.

| ID | What is counted | Command | Written in |
| --- | --- | --- | --- |
| tests | The tests in the package. | `go test -list . . \| grep -c '^Test'` | `{} tests` in [README.md](../README.md); `has {} tests` in [docs/about.md](about.md) |

## Skipped tests

Each of these tests is skipped, for the reason given. `soundline check` fails when a suite skips a
test that is not listed here, or does not skip one listed for every run.

| Test | Why it is skipped | Skipped on |
| --- | --- | --- |
| `TestLargeFile` | It needs a 1 GB text file, named by WORDCOUNT_LARGE. | some runs |
| `test_windows (tests.test_paths.PathTests)` | Windows paths are tested only on Windows. | every run |

Read from: suite go (`go test -json ./...`) and suite py (`python3 tools/list_skips.py`), whose commands must exit 0.

## What a green build does not show

- How good the tests are. `soundline check` runs each command and reads its exit status and output.
  It cannot tell a proof from a test, or a good test from a poor one: the level of a claim is the
  author's word.
- That a person really read the files of a read claim, or judged them well. `soundline check` checks
  only that the files have not changed since the claim was stamped.
- That an argument is sound. For an argued claim, `soundline check` checks only that its file and
  heading exist.
- That the assumptions hold. Assumed claims are listed here, but nothing checks them.
- That there are no other limits. Only the limits written in CLAIMS are checked.
- That other numbers in the documents are right. Only the places listed under
  [Numbers in the documents](#numbers-in-the-documents) are checked.
- That a lines suite names every skipped test, or that its tests ran. soundline reads only the names
  it prints.
- That the checks hold on another machine, or on a later run. A green build shows what held on one
  run, on one machine.

## To trust a green build, read

- [CLAIMS](../CLAIMS): what each check runs or reads.
- [wordcount_test.go](../wordcount_test.go)
- [scripts/check.sh](../scripts/check.sh)
