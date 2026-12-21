# The CLAIMS file, format 1

A `CLAIMS` file sits at the root of a repository. It says what the repository claims and how each
claim is checked, which limits it admits, which numbers its documents state, and which tests it
skips and why. `soundline check` runs every check and exits 0 only when all of them hold.
`soundline page` writes one page, usually `GREEN.md`, that says what a green build means in the
repository.

## An example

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

## Layout

- UTF-8 text with LF line ends. A leading byte order mark is ignored. A line may not hold a
  control character other than a tab, a line or paragraph separator, or a character that changes
  the direction of text, because a reader might see a different file from the one soundline reads.
- Blank lines, and lines that start with `#`, are ignored, except inside a block.
- The file starts with file keys. Then come entries: each starts with a heading line,
  `== KIND NAME`, and runs to the next heading.
- `key: value` sets a key. The value is everything after the first `: ` to the end of the line,
  taken as written: there is no quoting and no escaping. Spaces and tabs at the end of a line are
  dropped, and a value of nothing but white space is no value. A `run` whose every line is blank
  or a shell comment runs nothing, and lint refuses it.
- `key:` alone on its line starts a block: the lines below it that are indented by four spaces,
  with those four spaces removed. Blank lines inside a block are kept. The block ends at the
  first line that is neither blank nor indented. Any key can take a block; `run` needs it most.
  In a block of paths (`files`, `trusted`) a line may not start with `#`: it would be read as a
  path, not a comment.
- Paths are relative to the folder that holds `CLAIMS`, use `/`, and must stay inside it. The
  page may not be the `CLAIMS` file itself or anything in `.git`.
- An unknown key, a key given twice that may appear once, a missing key that is required, a bad
  value, or a line that is none of the above, is an error. `soundline lint` lists each with its
  line, and `soundline check` then runs nothing.

## File keys

| Key | | Meaning |
| --- | --- | --- |
| `format` | required | `1`. Any other value is refused. |
| `title` | optional | The project's name, for the page's heading. |
| `page` | optional | Where `soundline page` writes the page. When set, `check` also checks that it is current. |
| `timeout` | optional | How long each command may run: a whole number and `s`, `m` or `h`, such as `90s`. Default `10m`. |
| `trusted` | optional | The files a sceptic must read to trust a green build, separated by spaces. Each must exist. |
| `limits-doc` | optional | `FILE#ANCHOR`: a Markdown section whose list must name every limit. See [Limits in a document](#limits-in-a-document). |

## Entries

The kinds are `claim`, `limit`, `count`, `suite` and `skip`. A claim, limit, count or suite has
an ID: lower-case letters and digits, in words joined by single hyphens, at most 48 bytes, unique
in the file. A skip's name is the skipped test's name. Any entry may have a `note`, a sentence
shown on the page. `timeout` may be set on any entry that runs a command.

### claim

Something the repository claims, at one level of evidence. A file needs at least one claim.

| Key | Levels | Meaning |
| --- | --- | --- |
| `says` | all | The claim, in one sentence. Required. |
| `level` | all | `proved`, `tested`, `read`, `argued` or `assumed`. Required. |
| `run` | proved, tested | The command that checks it. It must exit 0. Required. |
| `passes-with` | proved, tested | Text the command's output must contain, so that a run which tested nothing does not pass. Optional; may repeat. |
| `files` | read | The files and folders that were read, separated by spaces. Required. |
| `digest` | read | The digest of `files` when they were read. Written by `soundline stamp`. |
| `by` | read | Who read them: a name or a role. Optional. |
| `argument` | argued | `FILE` or `FILE#ANCHOR`: where the argument is written. Required. |

The levels, from strongest to weakest:

| Level | It means | `check` |
| --- | --- | --- |
| `proved` | A machine-checked proof shows it. | runs `run`, which must exit 0 |
| `tested` | Tests show it. | runs `run`, which must exit 0 |
| `read` | A person read `files` and judged it true. | checks that `files` still have their `digest` |
| `argued` | An argument in prose supports it, and no test does. | checks that the argument's file and heading exist |
| `assumed` | It is taken as given. | nothing; the page lists it as an assumption |

`check` cannot tell a proof from a test, or a good test from a poor one. It checks that the
command exits 0 and prints each `passes-with` text. The level is the author's word, and the page
shows it beside the command.

Run `soundline stamp ID` only after the files were read. When any of them changes, `check` fails
until a person reads them again and stamps the claim again. A folder in `files` counts every file
below it, except `.git`. A symbolic link is never followed: its digest covers the link itself,
not the file it points to, so a change to that file is seen only if it is also in `files`.

### limit

Something that does not work, or is not claimed, with a case that shows it.

| Key | Meaning |
| --- | --- |
| `says` | The limit, in one sentence. Required. |
| `run` | The case: a command that must fail. Required. |
| `fails-with` | Text that the case's output must contain: the reason it fails. Required; may repeat, and every one must occur. |
| `exit` | The exit status the case must end with, from 1 to 255 but not 126 or 127, which mean the command could not run. Optional; by default any status from 1 to 125. |

`check` fails a limit whose case exits 0: the limit no longer holds, so delete the limit and its
case, but first make sure that the case still runs what it should (a test filter that matches no
test exits 0 too). It also fails a limit whose case fails for another reason: its output lacks a
`fails-with` text, it ends with another status than `exit`, it could not run (status 126 or 127),
or it was stopped by a signal or by its timeout.

### count

A number written in the documents, and the command that prints it.

| Key | Meaning |
| --- | --- |
| `says` | What is counted. Required. |
| `run` | A command that prints one whole number, such as `42`, and exits 0. Spaces and line breaks around the number are allowed. Required. |
| `in` | `FILE: TEXT`, where `TEXT` holds `{}` once, in place of the number. Required; may repeat. |

For each `in`, `check` looks for `TEXT` in `FILE`, with `{}` standing for a whole number written
in digits, with or without commas: `1234` or `1,234`. Each space in `TEXT` matches any run of
spaces and line breaks, so a sentence that wraps still matches. `TEXT` must occur at least once,
and every number found that way must equal the number the command printed.

### suite

A test run that `check` reads to find the skipped tests.

| Key | Meaning |
| --- | --- |
| `run` | The command that runs the tests. It must exit 0. Required. |
| `format` | How to read the results: `go-test-json`, `junit-xml` or `lines`. Required. |
| `report` | For `junit-xml`: the file the command writes. Optional; without it, the XML is read from the command's standard output. The file must be written by this run. |

- `go-test-json` reads the standard output of `go test -json`. A test's name is its `Test`
  field, such as `TestParse/empty`. The package path, a dot and the name match too.
- `junit-xml` reads JUnit XML. A `<testcase>` with a `<skipped>` element was skipped. Its name is
  its `name` attribute; `classname.name` matches too.
- `lines` reads one skipped test's name per line of standard output. Blank lines are ignored.

With `go-test-json` and `junit-xml`, a suite in which no test passed or failed fails: a run that
tested nothing is not green. A suite whose results record a failed test, or a Go package that
failed, fails too, even when its command exits 0.

### skip

A skipped test, and why it is skipped. A file with a skip needs at least one suite.

| Key | Meaning |
| --- | --- |
| `because` | Why the test cannot run, in three words or more. Required; a word must hold a letter or a digit. "flaky", "TODO" and "known issue" are not reasons. Lint can refuse a text that is too short or is one of a few stock phrases, and cannot judge whether a longer text is a real reason; the page prints every reason, so a reader can. |
| `optional` | `yes` when the test is skipped only on some systems or runs. Optional; default `no`. |

`check` fails when a suite skips a test that no skip names. It also fails when no suite skipped
the test a skip names, unless the skip is optional: if the test runs now, delete its skip.

## Limits in a document

With `limits-doc: README.md#limits`, the list under that heading must match the limits both
ways. Each top-level item of the list must begin with the `says` sentence of one limit, and each
limit must have an item. Line breaks, runs of spaces, and Markdown's `*`, `_` and backtick marks
are ignored when they are compared. The section ends at the next heading of the same or a higher
level. An anchor is a heading's text in lower case, with everything but letters, digits, spaces,
hyphens and underscores removed and each space turned into a hyphen, as on GitHub.

## The page

`soundline page` writes the page from `CLAIMS` alone. It runs no command and reads no other
file, so it comes out the same on every machine. The page leads with the limits, then lists the
claims by level, the numbers that are counted, the skipped tests and what a green build does not
show, and ends with the trusted files. When `page` is set, `check` fails if the page on disk
differs from what `soundline page` would write.

## What check runs

`check` runs each command with `/bin/sh -c`, in the folder that holds `CLAIMS`, with the
caller's environment and nothing on standard input, one at a time, in file order. A command that
runs past its timeout is stopped, together with the processes it started that stayed in its
process group ([checks.md](checks.md) has the details). `lint`, `page`, `list`,
`stamp`, `init` and `version` run no command.

A command's standard output and standard error are read together for `passes-with` and
`fails-with`. A count's number and a suite's results are read from standard output alone. The
output is matched as the command printed it, colour codes included. Some tools colour their
output even when it goes to a pipe, if `FORCE_COLOR` is set; when a command's text may be
coloured, set `NO_COLOR=1` in the command, or print the text in a way that is never coloured.

`soundline check` exits 0 when every check holds, 1 when any check fails or none ran, and 2 when
the file has an error, the command line is wrong, check was stopped before every check ran, or the
summary could not be written. Its last line always agrees with its exit status.
[checks.md](checks.md) lists every check and every error code.
