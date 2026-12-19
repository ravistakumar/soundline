# What a green build means in C\# \& \<friends\>

<!-- Written by soundline page from CLAIMS. Do not edit: change CLAIMS, then run soundline page. -->

When `soundline check` passes, every check on this page held on that run: 3 claims, of which 3 are
checked by a command, 1 limit, 0 numbers in the documents and 1 skipped test. Anything not on this
page is not claimed. `soundline check` also fails when this page is out of date.

## Limits

Each of these has a case that must still fail, for the reason given. When a case passes, the build
fails until its limit is deleted.

- **pipes**: A | in a limit is shown as written. The case `sh -c 'echo "no | here" >&2; exit 4'` fails with "no | here" and exits with status 4.

## Claims

### Tested

Tests show each of these: `soundline check` runs its command, which must exit 0 and print any text
shown.

| ID | Claim | Checked by |
| --- | --- | --- |
| markup | Values like 2\*3, a_b, \_c\_, \[x\](y), \<b\>, \$HOME and \~/x show as written. | `printf '%s\n' "a\|b" \| grep -c '\|'`, which must print `1` |
| backticks | `soundline lint` runs nothing, and a lone \` is shown. A note with a \| in it. | ``` echo `date` >/dev/null && echo ``ok`` ``` |
| block | A block command shows its first line | `# a comment first` (3 lines, CLAIMS line 22) |

## Skipped tests

Each of these tests is skipped, for the reason given. `soundline check` fails when a suite skips a
test that is not listed here, or does not skip one listed for every run.

| Test | Why it is skipped | Skipped on |
| --- | --- | --- |
| `Test\|Pipe` | The name holds a \| on purpose. | every run |

Read from: suite names (`printf 'Test|Pipe\n'`), whose command must exit 0.

## What a green build does not show

- How good the tests are. `soundline check` runs each command and reads its exit status and output.
  It cannot tell a proof from a test, or a good test from a poor one: the level of a claim is the
  author's word.
- That there are no other limits. Only the limits written in CLAIMS are checked.
- That the numbers in the documents are right. CLAIMS ties no number to a command.
- That a lines suite names every skipped test, or that its tests ran. soundline reads only the names
  it prints.
- That the checks hold on another machine, or on a later run. A green build shows what held on one
  run, on one machine.

## To trust a green build, read

- [CLAIMS](CLAIMS): what each check runs or reads.
- [scripts/run_all.sh](scripts/run_all.sh)
