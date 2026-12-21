# The CLAIMS format, in short

Open this while you write or fix a CLAIMS file. It covers every key that `soundline lint` accepts
and the codes lint gives. `docs/format.md` in the soundline repository is the binding description
of format 1: where this page and that one differ, that one is right.

## A skeleton

```text
# What PROJECT claims, and how each claim is checked.
format: 1
title: PROJECT
page: GREEN.md
trusted: CLAIMS

== claim ID
says: One sentence: what the project does.
level: tested
run: THE COMMAND THAT RUNS ONE TEST
passes-with: THE LINE THAT SHOWS THE TEST RAN
```

Words in capitals are yours to fill in. A file needs at least one claim.

## Layout

- Plain UTF-8 text with LF line ends. A line that ends with a carriage return is refused; a byte
  order mark at the start is ignored. A line may not hold a character that cannot be seen: a
  control character other than a tab, a line or paragraph separator, or a character that changes
  the direction of text, since a reader would see another file than the one soundline reads.
- Blank lines, and lines that start with `#`, are ignored, except inside a block.
- The file keys come first. Then the entries: each starts with a heading line, `== KIND NAME`, and
  runs to the next heading. A file key after the first heading is refused.
- `key: value` sets a key. The value is everything after the first `: `, as written, with spaces
  at its end removed. There is no quoting and no escaping, so a shell command needs no
  backslashes for the format's sake. An empty value is refused.
- `key:` alone on its line starts a block: the lines below it indented by exactly four spaces,
  with those four spaces removed. Blank lines inside a block are kept; the block ends at the first
  line that is neither blank nor indented. A tab where a block line should be is refused. Any key
  can take a block. A block `run` keeps its lines; a block `says`, `because` or `note` is joined
  into one line. A `run` whose every line is blank or a shell comment runs nothing, and is
  refused. In a block of paths (`files`, `trusted`) a line may not start with `#`: it would be read
  as a path, not a comment.
- Paths are relative to the folder that holds CLAIMS, written with `/`, and must stay inside that
  folder: no absolute path, no backslash and no `..` that leaves it. The page may not be the CLAIMS
  file itself, or anything in `.git`.
- Each key may be given once, except `passes-with`, `fails-with` and `in`, which may repeat.

A block `run`, from a Node.js package whose test runner does not make the report's folder itself:

```text
== suite node
run:
    mkdir -p build
    node --test --test-reporter=junit --test-reporter-destination=build/junit.xml
format: junit-xml
report: build/junit.xml
```

## File keys

| Key | | What it holds |
| --- | --- | --- |
| `format` | required | `1`. Any other value is refused. |
| `title` | optional | The project's name, for the page's heading. |
| `page` | optional | Where `soundline page` writes the page, usually `GREEN.md`. When set, check also fails a page that is missing or not current. |
| `timeout` | optional | How long each command may run: a whole number and `s`, `m` or `h`, such as `90s`. Default `10m`. |
| `trusted` | optional | The files a sceptic must read to trust a green build, separated by spaces. Each must exist. |
| `limits-doc` | optional | `FILE#ANCHOR`: a Markdown section whose list must name every limit, and only the limits. |

## Entries

The kinds are `claim`, `limit`, `count`, `suite` and `skip`. A claim, limit, count or suite has an
ID: lower-case letters and digits, in words joined by single hyphens, at most 48 bytes, such as
`counts-spaces`. A skip's name is the skipped test's name. IDs and skip names are unique in the
file. Any entry may have a `note`, one sentence that the page shows; `timeout` may be set on any
entry that runs a command, for that command alone.

### claim

| Key | Levels | What it holds |
| --- | --- | --- |
| `says` | all | The claim, in one sentence. Required. |
| `level` | all | `proved`, `tested`, `read`, `argued` or `assumed`. Required. |
| `run` | proved, tested | The command that checks it; it must exit 0. Required. |
| `passes-with` | proved, tested | A text the command's output must hold, so that a run which tested nothing fails. Optional; may repeat. |
| `files` | read | The files and folders a person read, separated by spaces. Required. A folder counts every file below it, except `.git`. |
| `digest` | read | Written by `soundline stamp`, never by hand. |
| `by` | read | Who read the files: a name or a role. Optional. |
| `argument` | argued | `FILE` or `FILE#ANCHOR`: where the argument is written. Required. |

A key the level does not take is refused: a read claim has no `run`, a tested claim no `files`.

| Level | It means | check |
| --- | --- | --- |
| `proved` | A machine-checked proof shows it. | runs `run`, which must exit 0 |
| `tested` | Tests show it. | runs `run`, which must exit 0 |
| `read` | A person read `files` and judged it true. | checks that `files` still have their `digest` |
| `argued` | An argument in prose supports it, and no test does. | checks that the file and its heading exist |
| `assumed` | It is taken as given. | nothing; the page lists it as an assumption |

### limit

Something that does not work, or is not claimed, with a case that shows it.

| Key | What it holds |
| --- | --- |
| `says` | The limit, in one sentence. Required. |
| `run` | The case: a command that must fail. Required. |
| `fails-with` | A text the case's output must hold: the reason it fails. Required; may repeat, and every one must be there. |
| `exit` | The status the case must end with, from 1 to 255 but not 126 or 127, which mean the command could not run. Optional; without it, any status from 1 to 125 is right. |

`soundline check` fails a limit whose case exits 0 (the limit no longer holds: delete the limit
and its case; or the case ran nothing, such as a test filter that matches no test: fix the case),
and a case that fails for another reason: a `fails-with` text is missing, the status is not `exit`,
it could not run (status 126 or 127), or it was stopped by a signal or its timeout.

### count

A number written in the documents, and the command that prints it.

| Key | What it holds |
| --- | --- |
| `says` | What is counted. Required. |
| `run` | A command that prints one whole number, such as `42`, and exits 0. Spaces and line breaks around the number are allowed. Required. |
| `in` | `FILE: TEXT`, where `TEXT` holds `{}` once, in place of the number. Required; may repeat. |

`{}` stands for a whole number in digits, with or without commas (`1234` or `1,234`). Each space
in `TEXT` matches any run of spaces and line breaks. `TEXT` must occur at least once in `FILE`,
and every number found that way must equal the number the command printed. A decimal such as
`83.4` cannot be a count.

### suite

A test run that check reads to find the skipped tests.

| Key | What it holds |
| --- | --- |
| `run` | The command that runs the tests. It must exit 0. Required. |
| `format` | `go-test-json`, `junit-xml` or `lines`. Required. |
| `report` | For `junit-xml` only: the file the command writes. Optional; without it, the XML is read from standard output. The file must be written by this run. |

| Format | Reads | A test's name |
| --- | --- | --- |
| `go-test-json` | the standard output of `go test -json` | its `Test` field, such as `TestParse/empty`; the package path, a dot and the name match too |
| `junit-xml` | JUnit XML; a `<testcase>` with a `<skipped>` element was skipped | its `name` attribute; `classname.name` matches too |
| `lines` | one skipped test's name per line of standard output; blank lines are ignored | the line |

A go-test-json or junit-xml suite fails when its results record a failed test, even when its command
exits 0 (`E-SUITE-FAILED`), and when no test passed or failed (`E-SUITE-EMPTY`). A lines suite is
checked for neither.

### skip

A skipped test, and why it is skipped. A file with a skip needs at least one suite.

| Key | What it holds |
| --- | --- |
| `because` | Why the test cannot run, in three words or more, each word with a letter or a digit. Required. "flaky", "TODO", "known issue" and words that name the test's state, such as "does not work", are refused. |
| `optional` | `yes` when the test is skipped only on some systems or runs. Optional; default `no`. |

`soundline check` fails when a suite skips a test that no skip names, and when no suite skipped
the test a skip names, unless the skip is optional. When a suite fails, no skip is checked on that
run.

## Limits in a document

With `limits-doc: README.md#limits`, each top-level item of the list under that heading must
begin with the `says` sentence of one limit, and each limit must have one item. Line breaks, runs
of spaces, and the Markdown marks `*`, `_` and backticks are ignored when they are compared. The
section ends at the next heading of the same or a higher level. The anchor is the heading's text
in lower case, with everything but letters, digits, spaces, hyphens and underscores removed and
each space turned into a hyphen, as on GitHub: `## Known limits` is `known-limits`.

## What check runs

Each command runs with `/bin/sh -c`, in the folder that holds CLAIMS, with the caller's
environment and nothing on standard input, one at a time, in file order. A command that runs past
its timeout is stopped, with the processes it started that stayed in its process group. Standard
output and standard error are read together for `passes-with` and `fails-with`; a count's number and
a suite's results are read from standard output alone. `lint`, `page`, `list`, `stamp`, `init` and
`version` run no command.

## Lint codes

`soundline lint` prints each problem as `CLAIMS:LINE: MESSAGE [CODE]`, then a count, and exits 1;
`soundline check` prints the same problems, then `soundline: FAILED: CLAIMS has N problems; nothing
was run`, and exits 2. A file with a `run` on a read claim and a one-word reason:

```text
CLAIMS:55: level read does not take run; remove it, or use level proved or tested [E-FILE-KEY]
CLAIMS:59: "flaky" is not a reason; say why the test cannot run here and what would let it run, in three words or more [E-FILE-REASON]
soundline: lint: CLAIMS: 2 problems
```

| Code | What is wrong |
| --- | --- |
| `E-FILE-READ` | The file could not be read: it does not exist, it is a folder, or it cannot be opened. |
| `E-FILE-FORMAT` | The `format` key is missing, or its value is not `1`. |
| `E-FILE-LINE` | A line is none of: blank, a comment, a key, a block line, a heading. Also a line with a carriage return or bytes that are not UTF-8; a line that holds or starts with a character that cannot be seen, a control character other than tab, a line or paragraph separator, or a direction control; and a block line indented with a tab or by fewer than four spaces. |
| `E-FILE-KEY` | An unknown key, a key that this kind or level does not take, a key given twice that may appear once, or a required key that is missing. |
| `E-FILE-ENTRY` | A heading with an unknown kind, or without a name. |
| `E-FILE-ID` | An ID that breaks the rule for IDs, or an ID or skip name used twice. |
| `E-FILE-VALUE` | A value that is not allowed: an unknown level or format; a bad timeout, optional or digest; an exit status outside 1 to 255, or 126 or 127, which mean that a command could not run; an `in` value without exactly one `{}`; an empty value; a `run` of only comments; a comment line in a block of paths. |
| `E-FILE-PATH` | A path that is absolute, that leaves the folder of the `CLAIMS` file, or that holds a backslash; a `page` that is the `CLAIMS` file itself or is in `.git`. |
| `E-FILE-REASON` | A skip whose `because` is not a reason: fewer than three words, words with no letter or digit, or words that name the test's state instead of a reason, such as "does not work" or "to be fixed". |
| `E-FILE-EMPTY` | The file has no claim. |
| `E-FILE-NO-SUITE` | The file has a skip, but no suite. |
