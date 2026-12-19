# What a green build means in durations

<!-- Written by soundline page from CLAIMS. Do not edit: change CLAIMS, then run soundline page. -->

When `soundline check` passes, every check on this page held on that run: 3 claims, of which 3 are
checked by a command, 2 limits, 1 number in the documents and 1 skipped test. Anything not on this
page is not claimed. `soundline check` also fails when this page is out of date.

## Limits

Each of these has a case that must still fail, for the reason given. When a case passes, the build
fails until its limit is deleted.

- **no-fractions**: A fraction such as 1.5h is refused: write 1h30m. The case `node --input-type=module -e 'import { parse } from "./index.js"; parse("1.5h");'` fails with "RangeError: fractions are not supported".
- **no-negative**: A negative duration such as -5m is refused. The case `node --input-type=module -e 'import { parse } from "./index.js"; parse("-5m");'` fails with "RangeError: a duration cannot be negative".

[README.md#limits](README.md#limits) lists the same limits, and `soundline check` fails when the two lists differ.

## Claims

### Tested

Tests show each of these: `soundline check` runs its command, which must exit 0 and print any text
shown.

| ID | Claim | Checked by |
| --- | --- | --- |
| reads-units | Each unit, d, h, m, s and ms, is read at its length in milliseconds. | `node --test --test-reporter=spec --test-name-pattern='^reads each unit$' test/parse.test.js`, which must print `✔ reads each unit` |
| adds-parts | A duration of several parts, such as 1h30m, is the sum of its parts. | `node --test --test-reporter=spec --test-name-pattern='^adds up the parts$' test/parse.test.js`, which must print `✔ adds up the parts` |
| refuses | Text that is not a duration, or is too long to count exactly, throws a RangeError; a value that is not a string throws a TypeError. | `node --test --test-reporter=spec --test-name-pattern='^refuses' test/parse.test.js`, which must print `✔ refuses text that is not a duration`, `✔ refuses a duration too long to count exactly` and `✔ refuses what is not a string` |

## Numbers in the documents

Each of these numbers is written in a document, and a command prints it. `soundline check` runs the
command and fails when the document says another number.

| ID | What is counted | Command | Written in |
| --- | --- | --- | --- |
| units | The units that parse reads. | `node --input-type=module -e 'import { UNITS } from "./index.js"; console.log(String(Object.keys(UNITS).length));'` | `It knows {} units` in [README.md](README.md) |

## Skipped tests

Each of these tests is skipped, for the reason given. `soundline check` fails when a suite skips a
test that is not listed here, or does not skip one listed for every run.

| Test | Why it is skipped | Skipped on |
| --- | --- | --- |
| `agrees with Temporal.Duration` | It compares parse with Temporal.Duration, which Node 22 has only behind an experimental flag; remove its test.skip once the example needs a Node with Temporal. | every run |

Read from: suite node (`mkdir -p build`, 2 lines, CLAIMS line 52), whose command must exit 0.

## What a green build does not show

- How good the tests are. `soundline check` runs each command and reads its exit status and output.
  It cannot tell a proof from a test, or a good test from a poor one: the level of a claim is the
  author's word.
- That there are no other limits. Only the limits written in CLAIMS are checked.
- That other numbers in the documents are right. Only the places listed under
  [Numbers in the documents](#numbers-in-the-documents) are checked.
- That the checks hold on another machine, or on a later run. A green build shows what held on one
  run, on one machine.

## To trust a green build, read

- [CLAIMS](CLAIMS): what each check runs or reads.
- [test/parse.test.js](test/parse.test.js)
