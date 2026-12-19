# What a green build means in wordcount

<!-- Written by soundline page from CLAIMS. Do not edit: change CLAIMS, then run soundline page. -->

When `soundline check` passes, every check on this page held on that run: 4 claims, of which 3 are
checked by a command, 1 limit, 1 number in the documents and 1 skipped test. Anything not on this
page is not claimed. `soundline check` also fails when this page is out of date.

## Limits

Each of these has a case that must still fail, for the reason given. When a case passes, the build
fails until its limit is deleted.

- **tabs**: A tab does not separate words. The case `go test -tags limits -run 'TestTabs$' .` fails with "tabs are not separators".

## Claims

### Tested

Tests show each of these: `soundline check` runs its command, which must exit 0 and print any text
shown.

| ID | Claim | Checked by |
| --- | --- | --- |
| counts-spaces | Words separated by spaces are counted. | `go test -run 'TestSpaces$' -v .`, which must print `--- PASS: TestSpaces` |
| counts-line-breaks | Words separated by line breaks are counted, whether a line ends with LF or with CRLF. | `go test -run 'TestLineBreaks$' -v .`, which must print `--- PASS: TestLineBreaks` |
| counts-letters | Letters outside ASCII, such as é or 日, are part of words. | `go test -run 'TestLetters$' -v .`, which must print `--- PASS: TestLetters` |

### Assumed

Each of these is taken as given: `soundline check` does not check it.

| ID | Claim |
| --- | --- |
| utf8-input | The text given to Count is UTF-8. Count does not check the encoding. In UTF-16, for one, a space is two bytes, and the counts can be wrong. |

## Numbers in the documents

Each of these numbers is written in a document, and a command prints it. `soundline check` runs the
command and fails when the document says another number.

| ID | What is counted | Command | Written in |
| --- | --- | --- | --- |
| tests | The package's tests, not counting the limit's case. | `go test -list . . \| grep -c '^Test'` | `The package has {} tests` in [README.md](README.md) |

## Skipped tests

Each of these tests is skipped, for the reason given. `soundline check` fails when a suite skips a
test that is not listed here, or does not skip one listed for every run.

| Test | Why it is skipped | Skipped on |
| --- | --- | --- |
| `TestLargeFile` | It needs a large text file, which this repository does not keep; set WORDCOUNT_LARGE to the path of one to run it. | some runs |

Read from: suite go (`go test -json .`), whose command must exit 0.

## What a green build does not show

- How good the tests are. `soundline check` runs each command and reads its exit status and output.
  It cannot tell a proof from a test, or a good test from a poor one: the level of a claim is the
  author's word.
- That the assumptions hold. Assumed claims are listed here, but nothing checks them.
- That there are no other limits. Only the limits written in CLAIMS are checked.
- That other numbers in the documents are right. Only the places listed under
  [Numbers in the documents](#numbers-in-the-documents) are checked.
- That the checks hold on another machine, or on a later run. A green build shows what held on one
  run, on one machine.

## To trust a green build, read

- [CLAIMS](CLAIMS): what each check runs or reads.
- [wordcount_test.go](wordcount_test.go)
- [limits_test.go](limits_test.go)
