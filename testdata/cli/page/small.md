# What a green build means in wordcount

<!-- Written by soundline page from CLAIMS. Do not edit: change CLAIMS, then run soundline page. -->

When `soundline check` passes, every check on this page held on that run: 1 claim, of which 1 is
checked by a command, 1 limit, 0 numbers in the documents and 0 skipped tests. Anything not on this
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

## What a green build does not show

- How good the tests are. `soundline check` runs each command and reads its exit status and output.
  It cannot tell a proof from a test, or a good test from a poor one: the level of a claim is the
  author's word.
- That there are no other limits. Only the limits written in CLAIMS are checked.
- That the numbers in the documents are right. CLAIMS ties no number to a command.
- Whether any test was skipped. CLAIMS names no suite, so soundline reads no test run.
- That the checks hold on another machine, or on a later run. A green build shows what held on one
  run, on one machine.

## To trust a green build, read

- [CLAIMS](CLAIMS): what each check runs or reads.
