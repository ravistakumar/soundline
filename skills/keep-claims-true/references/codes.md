# Every soundline code: what it means, the fix, and the fixes that are not allowed

Open this when `soundline lint` or `soundline check` prints a code in square brackets. It lists
every code soundline has: first the problems in the file, found without running anything, then the
failed checks. `docs/checks.md` in the soundline repository lists every check and every code, and a
test keeps it in step with the program; where this page and that one differ, that one is right.

Each row's "Not this" column holds the ways around the check that turn the build green while the
file stops telling the truth. None of them is allowed, whatever the deadline.

A changed claim needs the user's agreement, said in the pull request. "Claim" here means any entry
of CLAIMS: a claim, a limit, a count, a suite or a skip, and the documents they point at.

## Problems in the file

`soundline lint` prints each as `CLAIMS:LINE: MESSAGE [CODE]`, ends with a count, and exits 1.
`soundline check` prints the same lines, then the line below, and exits 2. Fix every problem
before anything else: no check runs until the file is clean.

```text
CLAIMS:55: level read does not take run; remove it, or use level proved or tested [E-FILE-KEY]
CLAIMS:59: "flaky" is not a reason; say why the test cannot run here and what would let it run, in three words or more [E-FILE-REASON]
soundline: FAILED: CLAIMS has 2 problems; nothing was run
```

| Code | What it means | The right fix | Not this |
| --- | --- | --- | --- |
| `E-FILE-READ` | The file could not be read: it does not exist, it is a folder, or it cannot be opened. | Give the path of the `CLAIMS` file with `--file`. A repository without one can start with `soundline init`. | Writing a new, nearly empty CLAIMS so that something passes, or pointing `--file` at another copy. |
| `E-FILE-FORMAT` | The `format` key is missing, or its value is not `1`. | Write `format: 1` above the first heading. A file written for a newer format needs the soundline that reads it. | Rewriting the file in YAML or JSON, which soundline does not read. |
| `E-FILE-LINE` | A line is none of: blank, a comment, a key, a block line, a heading. Also a line with a carriage return or bytes that are not UTF-8; a line that holds or starts with a character that cannot be seen, a control character other than tab, a line or paragraph separator, or a direction control; and a block line indented with a tab or by fewer than four spaces. | Fix the line as the message says: UTF-8 with LF line ends, only characters that can be seen (and tabs), keys and headings at the left edge, block lines indented by four spaces. | Deleting the entry the line belongs to, or squeezing a block `run` onto one line that does less. |
| `E-FILE-KEY` | An unknown key, a key that this kind or level does not take, a key given twice that may appear once, or a required key that is missing. | Add the missing key, remove the extra one, or correct its spelling. [format.md](https://github.com/ravistakumar/soundline/blob/main/docs/format.md) lists the keys of each kind. | Changing a claim's level to one that needs fewer keys, such as `tested` to `assumed` to drop `run`, without the user's agreement. |
| `E-FILE-ENTRY` | A heading with an unknown kind, or without a name. | Write `== KIND NAME`, where KIND is `claim`, `limit`, `count`, `suite` or `skip`. | Turning a limit into a claim, or a claim into a limit, to make the heading parse: the kind is the meaning. |
| `E-FILE-ID` | An ID that breaks the rule for IDs, or an ID or skip name used twice. | Use lower-case letters and digits in words joined by single hyphens, at most 48 bytes, one ID per entry. A test needs one skip, however many suites skip it. | Deleting the second entry without reading what it checked. |
| `E-FILE-VALUE` | A value that is not allowed: an unknown level or format; a bad timeout, optional or digest; an exit status outside 1 to 255, or 126 or 127, which mean that a command could not run; an `in` value without exactly one `{}`; an empty value; a `run` of only comments; a comment line in a block of paths. | Write a value that [format.md](https://github.com/ravistakumar/soundline/blob/main/docs/format.md) allows. For a bad digest, remove it, and run `soundline stamp ID` once a person has read the files. For `exit`, use the status the case really ends with. A `run` needs a command; a block of paths holds only paths. | Writing or copying a `digest` by hand: only `soundline stamp` writes one, after a person read the files. |
| `E-FILE-PATH` | A path that is absolute, that leaves the folder of the `CLAIMS` file, or that holds a backslash; a `page` that is the `CLAIMS` file itself or is in `.git`. | Write the path relative to the folder that holds `CLAIMS`, with `/`. To cover files outside that folder, move `CLAIMS` up. Give the page a file of its own, such as `GREEN.md`. | Copying the outside file into the folder so that the path passes: the copy goes stale while the original changes. |
| `E-FILE-REASON` | A skip whose `because` is not a reason: fewer than three words, words with no letter or digit, or words that name the test's state instead of a reason, such as "does not work" or "to be fixed". | Say why the test cannot run here, and what would let it run. A test that can run should run, without a skip. | Padding a non-reason to three words ("flaky on CI"), or inventing a reason. |
| `E-FILE-EMPTY` | The file has no claim. | Add the claims the repository makes, each at the level its evidence supports. | A placeholder claim such as `says: It works.` at `assumed`, or a tested claim whose `run` is `true`. |
| `E-FILE-NO-SUITE` | The file has a skip, but no suite. | Add a suite whose `run` runs the tests and reports what was skipped, so that `check` can see each skip. | A suite that lists nothing, such as a `lines` suite whose `run` is `true`. |

## Failed checks

`soundline check` prints each as `FAIL  KIND ID: MESSAGE [CODE]`, with more lines indented by four
spaces below it when there is more to show (often the end of the command's output), and ends with
the count of failures, exit 1. Before you fix one, decide whether the code or the claim is wrong
(the skill's step 4); the right fixes below say what to do in each case.

```text
FAIL  limit tabs: the case passed: the limit no longer holds; make sure the change that made it pass is wanted, then delete the limit and its case [E-LIMIT-PASSED]
FAIL  count tests: README.md:30 says 4, but the command prints 5; if the command is right, write its number in the document; if not, fix the command [E-COUNT-MISMATCH]
    README.md:30: says 4, but the command prints 5
soundline: FAILED: 2 of 10 checks failed; 1 assumed claim is not checked
```

| Code | What it means | The right fix | Not this |
| --- | --- | --- | --- |
| `E-CLAIM-FAILED` | A claim's command exited with a status other than 0, or was stopped by a signal: the claim does not hold. | Read the end of the output under the result, and fix what broke. If the claim is no longer true, change what the file claims: say less, or make it a limit. Never weaken the command. Change what CLAIMS claims only with the user's agreement, said in the pull request. | `\|\| true` or `; exit 0` on the command; a test filter that leaves the failing test out; lowering the level, or deleting the claim, to stop it running. |
| `E-CLAIM-OUTPUT` | A claim's command exited 0, but its output lacks a `passes-with` text, so it may have tested nothing. | Make the command run what the claim says: a test filter that matches no test, or a script that skips its work, shows up here. Keep the `passes-with` text. | Deleting `passes-with`, or shortening it to a text that any run prints, such as `ok` or `PASS`. |
| `E-LIMIT-PASSED` | A limit's case exited 0: the limit no longer holds. | First run the case by hand and make sure it still tests the limit: a case that runs nothing, such as a test filter that matches no test, exits 0 too, and then it is the case that needs the fix, not the limit. When it does test the limit, make sure the change that made it pass is wanted. If it is, delete the limit and its case in the same change, and say what works now. If it is not, undo that change. Change what CLAIMS claims only with the user's agreement, said in the pull request. | Making the case fail again by other means: `; exit 1`, other input, a broken path. Keeping the limit with a new case that fails for another reason. Deleting a limit whose case passed only because it ran nothing. |
| `E-LIMIT-REASON` | A limit's case failed for another reason than the one it names: its output lacks a `fails-with` text, it exited with another status than `exit` (by default 1 to 125), or a signal stopped it. | Find out from the output why the case fails now, and fix the case so that it shows the limit again. When the limit itself changed, change `says`, `fails-with` or `exit` to tell what fails now. Change what CLAIMS claims only with the user's agreement, said in the pull request. | Widening `fails-with` to a text any failure prints (`Error`, `FAIL`, `exit status 1`), or removing `exit`. |
| `E-COUNT-MISMATCH` | A number in a document differs from the number the count's command prints. | When the command is right, write its number in the document. When it is wrong, fix the command. | Changing the number in the document without the change that moved it; changing the command so it prints the old number (`echo 12`, `head`, a `grep -v` that drops the new item). |
| `E-COUNT-MISSING` | An `in` text does not occur in its document, or the document does not exist. | Restore the sentence, or correct the `in` text to the sentence as it is written now, with `{}` where the number stands. Change what CLAIMS claims only with the user's agreement, said in the pull request. | Putting the old sentence back somewhere a reader does not look, such as an HTML comment, or pointing `in` at another file that happens to hold the number. |
| `E-COUNT-OUTPUT` | A count's command failed, or did not print one whole number on standard output. | Make the command exit 0 and print only the number, such as `42`, on standard output. | `\|\| echo 0`, `\|\| true`, or the number written into the command. |
| `E-SUITE-FAILED` | A suite's command exited with a status other than 0, or was stopped by a signal; or it exited 0, but its `go-test-json` or `junit-xml` results record a failed test or package. | Fix the failing tests, and make the command exit non-zero when a test fails (a pipe such as `\| tee` hides the status). The end of the output, or the failed tests, are under the result. | `\|\| true`; switching to `lines`, which records no failed test; leaving the failing test out of the suite's run; skipping it without a real reason. |
| `E-SUITE-OUTPUT` | A suite's results could not be read in its format, or its `report` was not written by this run. | Make the command print its results in the suite's format (`go test -json` output, JUnit XML, or one name per line), or write the report at the path in `report` on every run. | Pointing `report` at a file kept in the repository or left by an earlier step; switching to `lines` to avoid reading the results. |
| `E-SUITE-EMPTY` | In a `go-test-json` or `junit-xml` suite, no test passed or failed: the run tested nothing. | Make the command run the tests: check its folder, package pattern and test filter. | Switching the suite to `lines`, which does not catch an empty run, or adding a test that checks nothing. |
| `E-SKIP-NO-ENTRY` | A suite skipped a test that no skip names. | Make the test run. If it truly cannot run here, add a skip with its name and the reason. The skip, too, needs the user's agreement, since the page lists it. | A reason that is not one, or one you invented; deleting the test; filtering it out of the suite's run. |
| `E-SKIP-STALE` | No suite skipped the test a skip names, and the skip is not optional. | If the test runs now, delete its skip. If it was renamed, write its new name. If it is skipped only on some systems or runs, mark the skip `optional: yes`. | `optional: yes` on a test that runs everywhere now; putting a skip back into the test code to match the file. |
| `E-READ-STALE` | A read claim's files changed since a person read them. | Have a person read the files again. When they still support the claim, run `soundline stamp ID`. An agent's reading is not level `read`. The person who read the files runs `soundline stamp`; an agent never does. | Running `soundline stamp` without a person's new reading; lowering the claim's level, deleting it, or taking the changed file out of `files`, without the user's agreement. |
| `E-READ-UNSTAMPED` | A read claim has no `digest`: no one has stamped it. | Once a person has read the files, run `soundline stamp ID`. The person who read the files runs `soundline stamp`; an agent never does. When no person will read them, the claim is not `read`: with the user's agreement, give it the level its other evidence supports. | Stamping on your own reading, or another agent's. |
| `E-READ-MISSING` | A file or folder in a read claim's `files` does not exist, or could not be read. | Restore it as it was, and the digest matches again. If `files` must change, correct it, and have a person read the files again before running `soundline stamp ID`. The person who read the files runs `soundline stamp`; an agent never does. | Putting an empty file at the old path; dropping the path from `files` and stamping again without a reading. |
| `E-ARGUED-MISSING` | An argued claim's file, or the heading its anchor names, does not exist. | Restore the argument, or correct `argument` to the place it is written now. | An empty heading with the old name, added only to satisfy the check. |
| `E-LIMITS-DOC` | The list in the `limits-doc` section and the limits disagree, or the document or its heading is missing. | Make the list name each limit once, each item beginning with that limit's `says`. Add an item for a new limit, and remove the item of a limit that was deleted. | Deleting a limit whose case still fails because the document dropped it; moving the list out of the section. |
| `E-TRUSTED-MISSING` | A path in `trusted` does not exist. | Restore it. If it is gone for good, take it out of `trusted` and add the files that took its place. | An empty file at the old path. |
| `E-PAGE-STALE` | The page is missing, is a symbolic link, is in a folder outside the folder of `CLAIMS` once links are resolved, or differs from what `soundline page` writes. | Run `soundline page` (after deleting a link in the page's place, or setting `page` to a path inside the folder of `CLAIMS`). To change the page, change `CLAIMS`, never the page itself. | Editing GREEN.md by hand; removing the `page` key. |
| `E-CANNOT-RUN` | A command could not run: `/bin/sh` did not start, or it exited 126 (found but not executable) or 127 (not found). | Install the program it needs, correct its name or path, or make the script executable. | Deleting the entry, or replacing the command with one that exists but checks less. A limit's case that cannot run shows no limit. |
| `E-TIMEOUT` | A command ran past its timeout and was stopped, with every process in its process group. A process that left the group keeps running. | Find out why the command is slow or hangs, and fix that. Give it a longer `timeout` only when it needs one. | A file-wide `timeout` of hours; sending the command into the background with `&` so that it returns at once. |
| `E-INTERRUPTED` | `check` was interrupted (Ctrl-C, or SIGTERM) while a command ran, or before it ran. The command was stopped, and nothing after it ran. | Run `check` again. Nothing in the repository needs to change. | Changing anything in CLAIMS or the code because of it; reporting the run as green. |
| `E-UNKNOWN-ID` | `--only` names an ID that no claim, limit, count or suite of the file has. | Correct the ID: `soundline list` prints them. A skip's name cannot be chosen either: name the suite that runs the test. | A placeholder entry with the old ID. |

## Exit statuses

| Command | 0 | 1 | 2 |
| --- | --- | --- | --- |
| `soundline check` | every check held | a check failed, no check ran, or `--only` names an unknown ID (`E-UNKNOWN-ID`) | the file has problems or cannot be read (nothing was run), the command line is wrong, the `--summary` file could not be written, or check was interrupted (`E-INTERRUPTED`) |
| `soundline lint` | no problem | problems, including a file that cannot be read | the command line is wrong |
| `soundline page` | written, or current with `--check` | with `--check`: the page is not current, or is missing | the file has problems or cannot be read, the command line is wrong, the page is a symbolic link, its folder is outside the folder of `CLAIMS` once links are resolved, or it could not be written |
| `soundline list` | listed | | the file has problems or cannot be read, or the command line is wrong |
| `soundline stamp` | stamped | a file in `files` is missing | the file has problems or could not be written, the ID is unknown or not a read claim, or the command line is wrong |
| `soundline init` | written | | the file exists or could not be written, or the command line is wrong |

`soundline version` and `soundline help` exit 0. An unknown command or flag exits 2 with one line
on standard error that names it and `soundline help`.
