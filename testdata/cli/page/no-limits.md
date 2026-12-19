# What a green build means

<!-- Written by soundline page from CLAIMS. Do not edit: change CLAIMS, then run soundline page. -->

When `soundline check` passes, every check on this page held on that run: 2 claims, of which 1 is
checked by a command, 0 limits, 1 number in the documents and 0 skipped tests. Anything not on this
page is not claimed.

## Limits

CLAIMS states no limits.

## Claims

### Tested

Tests show each of these: `soundline check` runs its command, which must exit 0 and print any text
shown.

| ID | Claim | Checked by |
| --- | --- | --- |
| builds | The program builds. | `go build ./...` |

### Argued

An argument in prose supports each of these, and no test does: `soundline check` checks only that
the argument's file and heading exist.

| ID | Claim | Argument |
| --- | --- | --- |
| reasons | Every refusal says what to do. | [docs/design.md](docs/design.md) |

## Numbers in the documents

Each of these numbers is written in a document, and a command prints it. `soundline check` runs the
command and fails when the document says another number.

| ID | What is counted | Command | Written in |
| --- | --- | --- | --- |
| kinds | The kinds of entry. | `grep -c '^- kind' docs/kinds.txt` | `{} kinds of entry` in [README.md](README.md) |

## Skipped tests

No test is skipped: `soundline check` fails when a suite skips a test.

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
