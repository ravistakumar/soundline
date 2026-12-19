# What a green build means in blocks

<!-- Written by soundline page from CLAIMS. Do not edit: change CLAIMS, then run soundline page. -->

When `soundline check` passes, every check on this page held on that run: 2 claims, of which 2 are
checked by a command, 1 limit, 0 numbers in the documents and 0 skipped tests. Anything not on this
page is not claimed.

## Limits

Each of these has a case that must still fail, for the reason given. When a case passes, the build
fails until its limit is deleted.

- **refuses**: Inputs over 2 GiB are refused. The case `./wc --max 2G huge.txt` fails with the 2 lines "too large:" then "the limit is 2 GiB" and exits with status 3.

## Claims

### Proved

A machine-checked proof shows each of these: `soundline check` runs its command, which must exit 0
and print any text shown.

| ID | Claim | Checked by |
| --- | --- | --- |
| two-lines | The proof prints two lines, one after the other. | `make proof`, which must print the 2 lines `proof complete` then `0 goals left` |

### Tested

Tests show each of these: `soundline check` runs its command, which must exit 0 and print any text
shown.

| ID | Claim | Checked by |
| --- | --- | --- |
| with-gap | A block may hold a blank line, and a \| or a \` in a line. | `./report.sh`, which must print `summary` and the 3 lines `total \| 3` then a blank line then `` end of `report` `` |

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
