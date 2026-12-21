---
name: keep-claims-true
description: Fixes a failing soundline check the right way - for each failed check it decides whether the code or the claim is wrong and fixes that one, and changes a claim only with the user's agreement, said in the pull request. Comes with a table of every soundline code, with the right fix and the fixes that are not allowed. Use when soundline check or soundline lint fails or prints a code such as E-LIMIT-PASSED, E-COUNT-MISMATCH, E-SKIP-NO-ENTRY, E-READ-STALE or E-PAGE-STALE, and when a change adds, removes or renames a feature, a test, a limit or a number that a CLAIMS file names, before it goes into a pull request. Skip it for writing a first CLAIMS file (use write-claims-file), for running the check in CI or a check that fails only in CI (use check-claims-in-ci), and for a failing test in a repository without a CLAIMS file.
license: Apache-2.0
compatibility: Needs the soundline program (built with Go 1.25 or later; the skill asks before installing it) to rerun check and write the page. Without it, the skill reads the failing lines from a CI log and runs each command by hand. Needs the tools the CLAIMS commands use. macOS and Linux.
metadata:
  project: soundline
  version: "0.1.0"
---

# Keep claims true

A CLAIMS file lists what a repository says is true, each with the check that shows it. When
`soundline check` fails, a claim and the code disagree, so one of them is wrong. The work is to
find out which one and to fix that one: the code, when the claim still says what the project
should do; the claim, when the project changed on purpose, and then only with the user's
agreement, said in the pull request. The check itself is never the thing to fix.
`references/codes.md`, next to this file, lists every code with its right fix and the fixes that
are not allowed. The output on this page is from real runs on a copy of the Go module in
`examples/go-module` of the soundline repository, after a change that makes a tab separate words
and adds a test.

## What this skill needs

- The failing output: from `soundline check` run here, or from the CI job's log, which prints the
  same lines.
- The soundline program, to run check again and write the page. Check for it:

  ```sh
  command -v soundline && soundline version
  ```

  Without it, ask the user before you install anything. It is built with Go 1.25 or later
  (`go version`). With their yes:

  ```sh
  go install github.com/ravistakumar/soundline/cmd/soundline@latest
  ```

  In a copy of the soundline source, `go install ./cmd/soundline` installs the code at hand.
- Without the program, work from the log: run each failing entry's command by hand as check does
  ("Without the program" below), fix, and let CI run check again. You cannot write the page or see
  the whole check green here: say so in your report.
- A CLAIMS file you trust: check runs its commands, as make runs a Makefile, so read the file
  before you run check on code you did not write.
- Someone who can agree to a changed claim: the user. When no one can answer, as in a subagent or
  a scheduled run, change no claim: fix the code, or stop and report.

## The steps

1. Get the whole failure:

   ```sh
   soundline check; echo "exit $?"
   ```

   Exit 2: the file has problems and nothing ran; go to step 2. Exit 1: at least one check
   failed; go to step 3. A run with two failures:

   ```text
   ok    claim counts-spaces: tested: exited 0, printed "--- PASS: TestSpaces"
   ok    claim counts-line-breaks: tested: exited 0, printed "--- PASS: TestLineBreaks"
   ok    claim counts-letters: tested: exited 0, printed "--- PASS: TestLetters"
   FAIL  limit tabs: the case passed: the limit no longer holds; make sure the change that made it pass is wanted, then delete the limit and its case [E-LIMIT-PASSED]
   FAIL  count tests: README.md:30 says 4, but the command prints 5; if the command is right, write its number in the document; if not, fix the command [E-COUNT-MISMATCH]
       README.md:30: says 4, but the command prints 5
   ok    suite go: 4 tests ran, 1 skipped
   ok    skip TestLargeFile: skipped (suite go)
   ok    trusted wordcount_test.go: exists
   ok    trusted limits_test.go: exists
   ok    page GREEN.md: current
   soundline: FAILED: 2 of 10 checks failed; 1 assumed claim is not checked
   ```

   `soundline check --json` prints one JSON object instead, whose `results` give each check's
   `kind`, `id`, `status`, `code`, `message`, `detail` and `where` (a FILE:LINE), for a program to
   read.
2. When check exited 2, fix the file first. `soundline lint` lists every problem as
   `CLAIMS:LINE: MESSAGE [CODE]`; the `E-FILE-` rows of `references/codes.md` give each fix. Lint
   until it exits 0, then go back to step 1. A file with two problems:

   ```text
   CLAIMS:55: level read does not take run; remove it, or use level proved or tested [E-FILE-KEY]
   CLAIMS:59: "flaky" is not a reason; say why the test cannot run here and what would let it run, in three words or more [E-FILE-REASON]
   soundline: lint: CLAIMS: 2 problems
   ```
3. Read each `FAIL` line. Its kind and ID name the entry (`grep -n '^== limit tabs$' CLAIMS` finds
   it), the message says what is wrong, the code stands in brackets, and the lines indented by
   four spaces below it hold the end of the command's output or the places in the documents. Look
   the code up in `references/codes.md`. To run one entry again, use `soundline check --only ID`
   (several: `--only tabs,tests`), which leaves out the trusted, limits-doc and page checks.
4. Decide which is wrong: the code or the claim. First find what changed: `git status`,
   `git diff`, `git log --oneline -5`, the task you were given, the pull request. Then:

   - The change was not meant to alter what the entry states: a refactor, a fix elsewhere, an
     accident. The code is wrong. Fix it, or undo the change, until the entry holds again, and
     leave CLAIMS as it is.
   - The change was meant to alter it: a feature added, a test added, a sentence reworded, a limit
     lifted. The claim is out of date. Change the entry only with the user's agreement: ask them
     first, and name the change in the pull request, so that they can confirm it there (step 7).
   - Neither: the command could not run (`E-CANNOT-RUN`): the environment is wrong. Fix it, for
     example by installing a missing program after the user's yes; do not change the entry.
     `E-TIMEOUT` can be the environment (a slow machine, a command waiting for input) or a hang in
     the code, such as a loop that never ends or a lock: find which before you fix anything.
   - You cannot tell: ask the user. When no one can answer, change no claim. Leave check red, and
     report the entry, its code, the output and your question.
5. Fix that one, run the entry again, then the whole file:

   ```sh
   soundline check --only ID; echo "exit $?"
   soundline check; echo "exit $?"
   ```

   Repeat steps 3 to 5 until check exits 0.
6. When CLAIMS changed, write the page again: `soundline page` prints
   `soundline: page: wrote GREEN.md` (or that it is current, and writes nothing). Put GREEN.md in
   the same change as CLAIMS, since check fails a page that is not current with `E-PAGE-STALE`;
   `soundline page --check` exits 1 and says `soundline: page: GREEN.md is out of date; run
   soundline page` until you do.
7. Say it in the pull request. For each entry you changed: its kind and ID, what it said before
   and what it says now, the change that moved it, and that the user agreed. For example:

   ```markdown
   ## Claims changed

   - limit `tabs` deleted, with its case in limits_test.go: this change makes a tab separate
     words, so the case passed. New claim `counts-tabs`, checked by the new TestTabsSeparate in
     wordcount_test.go. Agreed by the user.
   - count `tests`: README.md now says 5 tests, for the new TestTabsSeparate.
   ```

   A fix to the code alone, which made the entries hold again, needs no such list.

Done when `soundline check` exits 0 and its last line starts `soundline: ok:`, every entry you
changed is in the pull request with the user's agreement, GREEN.md is in the same change as
CLAIMS, and nothing in "Shortcuts that are not allowed" was done. Without the program: when each
failing entry's command behaves by hand as check requires, and your report says what still has to
run.

## Before you finish a change

A change can make a claim untrue before check notices, for example when a claim's test still
passes but the sentence it backs now says something else. In a repository with a CLAIMS file,
look at these before you call a change done:

| When the change | Look at |
| --- | --- |
| adds, renames or deletes a test | counts of tests, `passes-with` lines that name it, skips that name it |
| does something a limit says the project does not do | that limit: its case will pass (`E-LIMIT-PASSED`) |
| removes or changes what a claim says | that claim, its test, and the sentences in the docs |
| adds a feature the docs now describe | a new claim with its test, with the user's agreement |
| rewords a document | the `in` texts of counts, the limits-doc list, headings an `argument` points at |
| edits a file a read claim names | that claim: a person must read the file again (`E-READ-STALE`) |
| skips a test | a skip with its real reason |
| changes CLAIMS | GREEN.md: `soundline page` |

Then run `soundline check`: it must exit 0 before the change is done.

## The failures you will meet most

`E-LIMIT-PASSED`: a limit's case passed.

```text
FAIL  limit tabs: the case passed: the limit no longer holds; make sure the change that made it pass is wanted, then delete the limit and its case [E-LIMIT-PASSED]
```

First run the case by hand and make sure it still tests the limit: a case that runs nothing, such
as a test filter that matches no test, exits 0 too, and then it is the case that needs the fix, not
the limit. When it does test the limit, the project now does what the limit says it does not. When
that was the point of the change, delete the limit and its case, remove its item from the limits
list in the docs if there is one, and add a claim with a test for the new behaviour, all with the
user's agreement. When it was not, the code changed behaviour by accident: fix the code.

`E-COUNT-MISMATCH`: a number in the docs is out of date.

```text
FAIL  count tests: README.md:30 says 4, but the command prints 5; if the command is right, write its number in the document; if not, fix the command [E-COUNT-MISMATCH]
    README.md:30: says 4, but the command prints 5
```

When this change moved the number, for example by adding a test, write the new number into the
document in the same change. When nothing should have moved it, find what did (`git diff --stat`,
a test deleted by mistake) and fix that.

`E-SKIP-NO-ENTRY`: a test is skipped, and no skip names it.

```text
FAIL  skip TestUnicodeSpaces: skipped by suite go, but no skip names it; make it run, or add a skip that says why it cannot [E-SKIP-NO-ENTRY]
    example.com/wordcount.TestUnicodeSpaces
```

When the test can run, make it run. When it truly cannot run here, add a skip with the real
reason, why it cannot run and what would let it run, with the user's agreement, since the page
will list it.

`E-READ-STALE`: files that a person read have changed.

```text
FAIL  claim no-state: the files changed since they were read; read them again, then run soundline stamp no-state [E-READ-STALE]
```

A person read those files and judged the claim true; the change made that reading out of date, and
you cannot read on their behalf. Tell the user which files changed (`git diff -- FILES`) and ask
that the person read them again and run `soundline stamp ID` themselves: never run it yourself.
Until then, check stays red, which is right. When the change was not meant to touch those files,
undo that part.

`E-PAGE-STALE`: the page is out of date. Run `soundline page` and put GREEN.md in the change.

```text
FAIL  page GREEN.md: differs from what soundline page writes from CLAIMS; run soundline page, and change CLAIMS rather than the page [E-PAGE-STALE]
```

## Without the program

`soundline check` runs each command with `/bin/sh -c`, in the folder that holds CLAIMS, with
nothing on standard input. To run a failing entry the same way, write its `run` value to a file
(a block's lines without their four spaces), then, in that folder:

```sh
T=$(mktemp -d "${TMPDIR:-/tmp}/claims.XXXXXX")   # a new folder; put the run value in $T/cmd.txt
/bin/sh -c "$(cat "${T:?}/cmd.txt")" < /dev/null > "${T:?}/out.txt" 2>&1; echo "exit $?"
grep -n -F -e 'TEXT' "${T:?}/out.txt"
```

A claim holds when it exits 0 and the output has every `passes-with` text; a limit when it exits 1
to 125 (exactly `exit`, when set) and the output has every `fails-with` text; a count when it exits
0 and its standard output alone (`2> /dev/null`) is one whole number that every `in` place shows; a
suite when it exits 0 and, with `go-test-json` or `junit-xml`, its results record no failed test
and at least one test passed or failed. `-e` keeps a text that starts with `-` from being read as
an option. Writing the page needs the program.

## Shortcuts that are not allowed

Each of these makes check pass while CLAIMS stops telling the truth, and the next reader trusts a
green build that means less than it says. If you cannot fix a failure honestly, stop and report
the entry, its code, its output and what you tried.

- Never weaken a command: no `|| true`, `; exit 0`, `set +e`, `2>/dev/null` over an error, a test
  filter that leaves the failing test out, or a `run` that checks less than before. Never shorten
  a `passes-with` or `fails-with` to a text that any run prints.
- Never delete a limit whose case still fails, and never make a passing case fail again by other
  means.
- Never add a skip without a real reason, and never mark a skip optional unless the test does run
  on some systems or runs.
- Never change a count's number without the change that moved it, and never make its command
  print the old number.
- Never run `soundline stamp`. It records a person's reading, so the person who read the files
  runs it; your reading, or another agent's, is not one.
- Never change what an entry claims or checks without the user's agreement, and never leave that
  change out of the pull request. A fix to the file's syntax that changes no meaning is not such a
  change.
- Never edit GREEN.md by hand, and never pass `--only` in CI to leave a failing entry out.

## What to copy

The `docs/` and `examples/` paths below are in the soundline repository,
https://github.com/ravistakumar/soundline.

| To | Open |
| --- | --- |
| Look up a code: what it means, the fix, the fixes not allowed, exit statuses | `references/codes.md` |
| See every check, in the order check runs them | `docs/checks.md` |
| Look up a key | `docs/format.md` |
| Compare with a whole, green example | `examples/go-module/CLAIMS` and its `GREEN.md` |
| See a command's flags | `soundline help check` |
| Write a new CLAIMS file | the write-claims-file skill |
| Fix a check that fails only in CI | the check-claims-in-ci skill |
