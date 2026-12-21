---
name: write-claims-file
description: Drafts a soundline CLAIMS file for a repository from what it really does - each claim at the level its evidence supports, with the test that shows it and the line that proves the test ran; the stated limits as cases that still fail for a named reason; the numbers in the docs tied to the commands that print them; every skipped test with a real reason - then runs soundline lint and check until green, breaks a check on purpose, and writes GREEN.md. Use when someone asks for a CLAIMS file or a GREEN.md, to set up soundline in a repository, to write down what a project claims and how each claim is checked, or to show reviewers what a green build is worth. Skip it when a CLAIMS file exists and its check fails (use keep-claims-true), for running the check in CI (use check-claims-in-ci), and for legal, insurance or token claims.
license: Apache-2.0
compatibility: Needs the soundline program (built with Go 1.25 or later; the skill asks before installing it) to lint, check and write the page. Without it, the skill drafts the file and runs each command by hand. Needs the tools the repository's own tests use. macOS and Linux.
metadata:
  project: soundline
  version: "0.1.0"
---

# Write a CLAIMS file

A `CLAIMS` file at the root of a repository says what the repository claims and how each claim is
checked: the claims, each at a level of evidence; the limits it admits, each with a case that must
still fail; the numbers its documents state, each with the command that prints it; and the tests
it skips, each with a reason. `soundline check` runs every check and exits 0 only when all of them
hold. `soundline page` writes `GREEN.md`, the page that tells a reviewer what a green build is worth
here.

The file is worth what is true in it, and no more. So the work is: find what the repository says
it does, find the evidence for each sentence, write down no more than the evidence shows, and break
the file on purpose once to see check catch it. Two files sit next to this one:
`references/claims-format.md` lists every key, and `references/test-runners.md` shows how to run
one test and which line to copy, for Go, Python, Node.js and Rust.

## What this skill needs

Check before you start:

```sh
command -v soundline && soundline version
command -v go && go version
```

- With `soundline` on PATH, `soundline version` prints `soundline` and its version, such as
  `soundline v0.1.0`; a build of source that has no release may print a pseudo-version or
  `soundline dev`. The program lints the file, runs the checks and writes the page.
- Without it, ask the user before you install anything. soundline is built with Go 1.25 or later,
  so `go version` must say `go1.25` or later. With their yes:

  ```sh
  go install github.com/ravistakumar/soundline/cmd/soundline@latest
  ```

  In a copy of the soundline source, `go install ./cmd/soundline` installs the code at hand.
  Either puts the program in `$(go env GOPATH)/bin`, or in `$GOBIN` when that is set; when
  `command -v soundline` still prints nothing, that folder is not on PATH: tell the user, and
  change no shell profile without their yes.
- When there is no Go, or the user says no, work by hand: "Running a command as check runs it"
  below says how. You can draft the whole file and run every command, but you cannot lint it for
  sure or write the page. Say so in your report.
- The tools the repository's tests need (go, python3, node, cargo, make), since check runs the
  same commands. Check each with `command -v`.

## The steps

The example is the Go module in `examples/go-module` of the soundline repository,
`example.com/wordcount`, whose `Count` function counts words separated by spaces and line breaks.
All output below is from real runs on a copy of it.

1. Look at what is there:

   ```sh
   ls CLAIMS GREEN.md README.md docs
   ```

   When there is no `CLAIMS` yet, start one with `soundline init`. It writes `format: 1`,
   `page: GREEN.md`, a comment that points to the format, and one claim, `tests-pass`, at level
   tested, whose `run` is `go test ./...` when there is a go.mod, `npm test` when there is a
   package.json, `make test` when a Makefile has a `test:` target, and otherwise a command that
   fails, with a comment that says to replace it. With a go.mod it adds a suite `go`. In a Go
   module it printed:

   ```text
   soundline: init: wrote CLAIMS: the claim tests-pass (go test ./...) and the suite go (go test -json ./...)
   next: soundline page, then soundline check
   ```

   It never writes over an existing file: that is exit 2.

   Without the program, start from the skeleton in `references/claims-format.md`. When `CLAIMS`
   exists already, read it and extend it with these steps; when its check fails on entries you
   did not touch, use the keep-claims-true skill first.
2. List what the repository says it does. Read `README.md`, then every page under `docs/`, the
   program's `--help`, and the package's description (package.json, pyproject.toml, Cargo.toml).
   Write down each sentence that says the project does something, with its file and line, and
   sort the sentences into three lists: what it does (claims), what it does not do (limits, often
   under a heading such as Limits, Limitations, Caveats or Known issues), and numbers that count
   something in the repository ("140 rules", "3 tests"). Two searches find most limits and
   numbers:

   ```sh
   find -H README.md docs -maxdepth 1 -name '*.md' -exec \
     grep -n -i -E 'does not|doesn.t|not supported|unsupported|cannot|only ' /dev/null {} +
   find -H README.md docs -maxdepth 1 -name '*.md' -exec \
     grep -n -E '(^|[^0-9.])[0-9][0-9,]*[[:space:]]+[a-z]' /dev/null {} +
   ```

   Without a `docs` folder, `find` says that it is missing and both still search `README.md`. The
   second prints each line with a number followed by a word, such as `3 tests` or `140 rules`, and
   passes over versions such as `v1.2`. Skipped tests come from running the tests, in step 7.
3. Give each claim a level: the level its evidence supports, never a higher one. The table in
   "Levels" below says what each needs. `soundline check` cannot tell a proof from a test, or a
   good test from a poor one: it runs the command, and the page prints the level beside it. So
   the level is your word to the reader, and when in doubt, take the lower one. A sentence with no
   evidence is not a claim yet: leave it out and list it for the user, or offer to write the test
   that would make it `tested`, which is a change to their code.
4. For each claim at level tested, find the test that would fail if the claim were false. Read its
   assertions: a test that only calls the code, or checks something next to the claim, does not
   show it. When unsure, break the code the claim is about for a moment, see the test fail, and
   undo the change at once. Then run that test alone, as check will (see "Running a command as
   check runs it"):

   ```sh
   go test -run 'TestSpaces$' -v . < /dev/null 2>&1 | cat
   ```

   ```text
   === RUN   TestSpaces
   --- PASS: TestSpaces (0.00s)
   PASS
   ok  	example.com/wordcount	0.232s
   ```

   Copy into `passes-with` the part of a line that names the test and says it passed:
   `--- PASS: TestSpaces`, without the time, which changes from run to run. That text is what
   fails the claim when the test stops running, since a `-run` pattern that matches nothing still
   exits 0. With `-run 'TestNope$'` the same command printed this, exit 0:

   ```text
   testing: warning: no tests to run
   PASS
   ok  	example.com/wordcount	0.100s [no tests to run]
   ```

   The claim:

   ```text
   == claim counts-spaces
   says: Words separated by spaces are counted.
   level: tested
   run: go test -run 'TestSpaces$' -v .
   passes-with: --- PASS: TestSpaces
   ```

   `references/test-runners.md` gives the command and the line to copy for each runner, and what
   each prints when nothing matches. Replace the `tests-pass` claim that `soundline init` wrote
   with claims like this one, or keep it with a `passes-with` of its own.
5. Write the limits. Each limit the docs state becomes a `limit` whose case is a command that
   fails today, for the reason the limit names. Two shapes fit most projects: a test that asserts
   what the project does not do, kept out of the normal run (in Go, a file that starts with
   `//go:build limits`, run with `-tags limits`), whose failure message states the limit; or a
   one-line command that tries the unsupported case and fails with the error the code raises
   (`python3 -c '...'`, `node -e '...'`). Run the case as check will. This one,
   `go test -tags limits -run 'TestTabs$' .`, printed this and exited 1:

   ```text
   --- FAIL: TestTabs (0.00s)
       limits_test.go:14: tabs are not separators: Count("one\ttwo") = 1, want 2
   FAIL
   FAIL	example.com/wordcount	0.091s
   FAIL
   ```

   Copy into `fails-with` the words that name the reason, `tabs are not separators`: not `FAIL`,
   `Error` or `exit status 1`, which any failure prints, and not a path, a time or a line number,
   which change. The status must be from 1 to 125; set `exit` only when one status is the reason.
   A case that exits 126 or 127 could not run (a program or a file is missing), and one that runs
   past its timeout is stopped: check fails both, since neither shows the limit.

   ```text
   == limit tabs
   says: A tab does not separate words.
   run: go test -tags limits -run 'TestTabs$' .
   fails-with: tabs are not separators
   ```

   A case is often a new test file: name it in your report. When a limit has no case that can
   fail for its reason, keep it out of CLAIMS and tell the user. When the README lists the limits
   under a heading, add `limits-doc: README.md#limits` (the heading's anchor) and make each
   top-level item of that list begin with the `says` sentence of one limit; check then fails when
   the list and the limits disagree.
6. Tie the numbers to counts. For each number in the docs that counts something in the
   repository, write a command that prints it, and run it. `go test -list . . | grep -c '^Test'`
   printed `4`: the limit's test is not counted, since it needs the `limits` tag. The pipe hides
   `go test`'s own status, so a compile error shows up as a count error (`E-COUNT-OUTPUT`).

   ```text
   == count tests
   says: The tests in the package.
   run: go test -list . . | grep -c '^Test'
   in: README.md: The package has {} tests
   ```

   `in` is the document, then the words around the number copied word for word, with `{}` where
   the number stands. Each space matches any run of spaces and line breaks, so a sentence that
   wraps still matches, and the number may be written `1234` or `1,234`. Every place the text
   matches must show the command's number, so take enough words to point at this number alone.
   When the command prints another number than the document, the document is out of date or the
   command counts the wrong thing: show the user both, and fix the wrong one with their yes. A
   count's command must exit 0, and `grep -c` exits 1 when it counts nothing; for a number that
   can be 0, end the command with `|| test $? -eq 1`, which still fails on a real grep error.
   Versions, dates, sizes, times and percentages are not counts: leave them out, and list the ones
   that matter for the user.
7. Add a suite, and a skip for each skipped test. A suite runs the tests in a form check can read,
   so that a test skipped without a reason fails the build:

   | The runner can give | `format` | `run`, for example |
   | --- | --- | --- |
   | `go test -json` events | `go-test-json` | `go test -json ./...` |
   | a JUnit XML report | `junit-xml` | the runner with its JUnit option; `report: PATH` when it writes a file |
   | the names of skipped tests, one per line | `lines` | a short script, as in `references/test-runners.md` |

   The suite's command must exit 0, so every test it runs must pass. A go-test-json or junit-xml
   suite also fails when its results record a failed test, even when its command exits 0
   (`E-SUITE-FAILED`), and when no test passed or failed. A lines suite is checked for neither, so
   make its script exit 1 when a test failed or no test ran. Run the suite, list every skipped
   test, and add a skip named by the test's name (the full name, such as
   `example.com/wordcount.TestLargeFile`, works too):

   ```text
   == suite go
   run: go test -json .
   format: go-test-json

   == skip TestLargeFile
   because: It needs a large text file, which this repository does not keep; set WORDCOUNT_LARGE to the path of one to run it.
   optional: yes
   ```

   `because` says why the test cannot run here and what would let it run, in three words or more,
   each with a letter or a digit. "flaky", "TODO", "known issue" and words that only name the test's
   state, such as "does not work", are refused. Take the reason from the test's own skip message and
   code; when you cannot find one, ask the user, and never make one up. Set `optional: yes` only
   when the test is skipped on some systems or runs and not others, as this one runs when
   WORDCOUNT_LARGE is set; check fails a skip that is not optional when its test runs.
8. Finish the file keys, lint, write the page, and check until green. `format: 1` is required;
   add `title`, keep `page: GREEN.md` (the page may not be CLAIMS itself or anything in `.git`),
   and set `trusted` to the files a sceptic must read to trust a green build, which are the test
   files and scripts the commands run: here `trusted: wordcount_test.go limits_test.go`. Set
   `timeout` (such as `2m` or `20m`) only when the default of 10 minutes does not fit. Lint also
   refuses a `run` of nothing but comments, an `exit` of 126 or 127, a line starting with `#` in a
   block of paths, and characters that cannot be seen. Then:

   ```sh
   soundline lint; echo "exit $?"
   ```

   Each problem is one line, and the last line counts them, exit 1:

   ```text
   CLAIMS:55: level read does not take run; remove it, or use level proved or tested [E-FILE-KEY]
   CLAIMS:59: "flaky" is not a reason; say why the test cannot run here and what would let it run, in three words or more [E-FILE-REASON]
   soundline: lint: CLAIMS: 2 problems
   ```

   Fix them and lint again until it exits 0, which ends like
   `soundline: lint: CLAIMS: 0 problems; 4 claims, 1 limit, 1 count, 1 suite and 1 skip`. Then
   write the page and run every check:

   ```sh
   soundline page && soundline check; echo "exit $?"
   ```

   Expect red at first ("What to expect" lists the usual codes). For each `FAIL` line, fix the
   entry, never the check: copy a text again from a run, or fix the command. After each change to
   CLAIMS, run `soundline page` again, since check fails a page that is not current. Green looks
   like this, exit 0:

   ```text
   ok    claim counts-spaces: tested: exited 0, printed "--- PASS: TestSpaces"
   ok    claim counts-line-breaks: tested: exited 0, printed "--- PASS: TestLineBreaks"
   ok    claim counts-letters: tested: exited 0, printed "--- PASS: TestLetters"
   ok    limit tabs: still fails, with "tabs are not separators"
   ok    count tests: README.md says 4, as the command prints
   ok    suite go: 3 tests ran, 1 skipped
   ok    skip TestLargeFile: skipped (suite go)
   ok    trusted wordcount_test.go: exists
   ok    trusted limits_test.go: exists
   ok    page GREEN.md: current
   soundline: ok: all 10 checks held; 1 assumed claim is not checked
   ```

   The assumed claim is `utf8-input`, which nothing checks. The last line always agrees with the
   exit status: 0 when every check held, 1 when one failed, 2 when the file has problems and
   nothing ran. For one check it says `1 check held` or `1 of 1 check failed`.
9. Break it on purpose, since a check you have never seen fail may check nothing. Change the
   number in README.md, 4 to 5, and run only that count:

   ```sh
   soundline check --only tests; echo "exit $?"
   ```

   It must fail with `E-COUNT-MISMATCH`, exit 1:

   ```text
   FAIL  count tests: README.md:30 says 5, but the command prints 4; if the command is right, write its number in the document; if not, fix the command [E-COUNT-MISMATCH]
       README.md:30: says 5, but the command prints 4
   soundline: FAILED: 1 of 1 check failed (only the entries named by --only)
   ```

   Put the number back. Then make a limit's case pass: change the limit's `run` to `true` and run
   `soundline check --only tabs`. It must fail with `E-LIMIT-PASSED`, exit 1:

   ```text
   FAIL  limit tabs: the case passed: the limit no longer holds; make sure the change that made it pass is wanted, then delete the limit and its case [E-LIMIT-PASSED]
   soundline: FAILED: 1 of 1 check failed (only the entries named by --only)
   ```

   Put the `run` back. `--only` runs the entries it names and leaves out the page, so the edit to
   CLAIMS shows one failure and not two (a whole run also fails `page GREEN.md` with
   `E-PAGE-STALE`, since the page shows each command). To see a `passes-with` work too, point a
   claim's `-run` at a test that does not exist, here `TestNope$`:

   ```text
   FAIL  claim counts-spaces: exited 0, but its output lacks "--- PASS: TestSpaces"; make sure the command runs what the claim says [E-CLAIM-OUTPUT]
       testing: warning: no tests to run
       PASS
       ok  	example.com/wordcount	0.147s [no tests to run]
   soundline: FAILED: 1 of 1 check failed (only the entries named by --only)
   ```

   Undo every edit, then run `soundline check` again: exit 0, and `git diff` shows none of the
   edits.
10. Read the page and tell the user. `soundline page --check` exits 0 when GREEN.md is current.
    Read GREEN.md: limits first, then the claims by level, the counted numbers, the skipped tests,
    what a green build does not show, and the files to read. Then tell the user, level by level:

    - tested (and proved): each claim, and the command that checks it;
    - read: each claim, which files a person must read, and that the person stamps it, not
      you; or that no claim is at this level;
    - argued: each claim, and where its argument is written;
    - assumed: each claim, and that nothing checks it;
    - the limits with their cases, the counted numbers, and the skipped tests with their reasons;
    - what the docs say that CLAIMS does not cover (from the list of step 2), and why;
    - every file you added, such as a limits test or a script, and every document you changed.

Done when `soundline lint` exits 0, `soundline check` exits 0 and its last line starts
`soundline: ok:`, as in `soundline: ok: all 10 checks held`, you have seen check fail with
`E-COUNT-MISMATCH` and `E-LIMIT-PASSED` and pass again after you undid each break,
`soundline page --check` exits 0, and the user has the account of step 10. Without the program: when
every command behaved by hand as check requires, and your report says that lint, check and page are
still to run.

## Running a command as check runs it

`soundline check` runs each command with `/bin/sh -c`, in the folder that holds CLAIMS, with your
environment and nothing on standard input. It reads standard output and standard error together for
`passes-with` and `fails-with`, and standard output alone for a count's number and a suite's
results. A terminal changes what many tools print (Node's test runner prints TAP instead of its
spec lines when its output is not a terminal), so copy text only from output that went to a pipe
or a file. To run a command exactly as check does, write its `run` value to a file (a block's
lines without their four spaces), then, in the folder that holds CLAIMS:

```sh
T=$(mktemp -d "${TMPDIR:-/tmp}/claims.XXXXXX")   # a new folder; put the run value in $T/cmd.txt
/bin/sh -c "$(cat "${T:?}/cmd.txt")" < /dev/null > "${T:?}/out.txt" 2>&1; echo "exit $?"
grep -n -F -e '--- PASS: TestSpaces' "${T:?}/out.txt"
```

`-e` keeps a text that starts with `-` from being read as an option. For a count or a suite, read
standard output alone: `/bin/sh -c "$(cat "${T:?}/cmd.txt")" < /dev/null 2> /dev/null`.

Without the program, this is the whole check, entry by entry:

| Entry | Holds when |
| --- | --- |
| claim, proved or tested | the command exits 0 and its output holds every `passes-with` text |
| limit | the case exits 1 to 125 (exactly `exit`, when set) and its output holds every `fails-with` text |
| count | the command exits 0 and prints one whole number, and every `in` text, with that number for `{}`, is in its document; read the document, since `grep` misses a sentence that wraps |
| suite | the command exits 0; for go-test-json and junit-xml, its results record no failed test, and at least one test passed or failed |
| skip | a suite skipped the test, unless the skip is optional; and every skipped test has a skip |
| argued | the file exists, and so does the heading named after `#` |
| trusted | each file exists |
| limits-doc | each top-level item under the heading begins with the `says` of one limit, and each limit has one item |

What you cannot do by hand: lint for sure, or write the page, which comes only
from `soundline page`. Leave `page` out of the file until the program can write it.

## Levels

| Level | Use it when | Not when |
| --- | --- | --- |
| `proved` | `run` runs a proof checker that verifies the claim, and exits 0 only when the proof holds | for tests or fuzzing, however many cases they run |
| `tested` | `run` runs a test that would fail if the claim were false | the test is skipped, checks something else, or does not exist yet |
| `read` | a person reads `files`, judges the claim true and stamps it | the reader is you, another agent, or nobody yet |
| `argued` | an argument written in the repository supports it (`argument: FILE#ANCHOR`), and no test does | the "argument" only says the claim again |
| `assumed` | the project takes it as given: the input's encoding, a platform's behaviour | a feature nobody tested: leave that out and tell the user |

## Read claims

A read claim says that a person read its `files` and judged the claim true. The person who read
them runs `soundline stamp ID`, which records a digest of those files; check fails with
`E-READ-STALE` as soon as any of them changes, until a person reads them again and stamps again.
An agent never runs `soundline stamp`: your reading, or another agent's, is not level `read`.

- Add a read claim only when the user asks for one, for a person to read the files and stamp
  them. Put who will read in `by`: a name or a role. Leave `digest` out: only `soundline stamp`
  writes it.
- Until that person stamps it, check fails, which is right:

  ```text
  FAIL  claim no-state: the files were never stamped; once a person has read them, run soundline stamp no-state [E-READ-UNSTAMPED]
  ```

  Tell the user which files to read and the command to run. When they stamp, it prints:

  ```text
  stamped no-state: sha256:590db05626fd844cb867a65e7bbcede556f2a681879dd094e5a2d284f98dd405
  Stamp only after the files were read: check fails when any of them changes.
  ```

- When no person will read the files soon, give the claim the level its other evidence supports,
  or leave it out, and tell the user which files a person would have to read to make it `read`.

## Shortcuts that are not allowed

Each of these turns the file green while it stops telling the truth. A green build that people
trust and that is not true does more harm than no CLAIMS file. If you cannot get to green
honestly, stop and report the entry that still fails, its code, and the output.

- Never give a claim a higher level than its evidence. No test is a proof, and your own reading,
  or another agent's, is not `read`.
- Never run `soundline stamp`: the person who read the files stamps them.
- Never weaken a command to get a pass: no `|| true`, `; exit 0`, `2>/dev/null` over an error, a
  test filter that leaves a failing test out, or `run: true`.
- Never choose a `passes-with` or `fails-with` text that any run prints (`ok`, `PASS`, `FAIL`,
  `Error`), and never copy one from memory, from this skill or from another machine: copy it from
  a run here.
- Never write a limit whose case fails for another reason than the limit: a missing file, a typo
  or a missing program.
- Never make a count's command print the document's number (`echo 12`), and never change a number
  in a document without the command's output to back it.
- Never invent a reason for a skip, and never mark a skip `optional` unless the test does run on
  some systems or runs.
- Never edit GREEN.md by hand: change CLAIMS, then run `soundline page`.

## What to expect

A new file takes a few rounds of edit and check, and red output in between is the normal state.
These codes are the usual ones in a first draft:

| Code | Usual cause | Fix |
| --- | --- | --- |
| `E-FILE-KEY` | a key the kind or level does not take, such as `run` on a read claim | the keys in `references/claims-format.md` |
| `E-FILE-REASON` | a skip reason under three words, or one such as "flaky" | why it cannot run here, and what would let it run |
| `E-CLAIM-OUTPUT` | `passes-with` copied from a terminal, or with a time in it | copy it again from a run through a pipe |
| `E-LIMIT-REASON` | `fails-with` holds a path, a time or a line number | copy only the words that name the reason |
| `E-COUNT-MISSING` | the `in` text differs from the document by a word or a mark | copy the words again, with `{}` where the number stands |
| `E-SUITE-EMPTY` | the suite's command found no test: a wrong folder, pattern or tag | fix the command until tests run in it |
| `E-SKIP-NO-ENTRY` | a skipped test without a skip | add the skip, with the real reason |
| `E-CANNOT-RUN` | a program the command needs is not on PATH | install it with the user's yes, or fix the command |
| `E-PAGE-STALE` | CLAIMS changed after the page was written | `soundline page` |
| `E-READ-UNSTAMPED` | a read claim not stamped yet | "Read claims" above |

The keep-claims-true skill lists every code in its `references/codes.md`, with the right fix and
the wrong ones; `docs/checks.md` in the soundline repository has every check and every code.

## What to copy

The `docs/` and `examples/` paths below are in the soundline repository,
https://github.com/ravistakumar/soundline.

| To | Copy |
| --- | --- |
| See a Go module's file: tested and assumed claims, a limit behind a build tag, a count, an optional skip | `examples/go-module/CLAIMS` |
| See a Python package's file: an argued claim and a `lines` suite | `examples/python-package/CLAIMS` |
| See a Node.js package's file: a `junit-xml` suite and `limits-doc` | `examples/node-package/CLAIMS` |
| Look up a key, a level or a lint code | `references/claims-format.md` |
| Run one test and copy the right line, per runner | `references/test-runners.md` |
| Read the format, which is binding | `docs/format.md` |
| See every check and every code | `docs/checks.md` |
| See a command's flags | `soundline help COMMAND` |
| Fix a check that fails later | the keep-claims-true skill |
| Run the check in CI | the check-claims-in-ci skill |
