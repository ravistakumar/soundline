# Checks and codes

`soundline check` reads a `CLAIMS` file and checks that what it says is still true. This page
says what each check does, in the order `check` runs them, and what each error code means and
how to fix what it reports. The format itself is in [format.md](format.md).

Every fix below is the right fix: it makes the file true again. None of them is a way to make a
check pass while the claim does not hold, because then green would mean more than was checked.

## What check does, in order

`check` first reads the whole file. When it has any problem (the codes in
[Problems in the file](#problems-in-the-file)), `check` lists them, runs nothing, and exits 2.
`soundline lint` finds the same problems without running anything.

Then it checks the entries that are not skips, one at a time, in file order. Each gives one
result: `ok`, or `FAIL` with a code.

1. **claim, level `proved` or `tested`.** Runs `run`. It must exit 0, and its output must
   contain each `passes-with` text.
2. **claim, level `read`.** Computes the [digest](#the-digest) of `files`. Each file and folder
   must exist, the claim must have a `digest` (written by `soundline stamp`), and the digest of
   the files as they are now must equal it.
3. **claim, level `argued`.** The file named in `argument` must exist and, when it has an
   `#ANCHOR`, hold a heading with that anchor.
4. **claim, level `assumed`.** Nothing checks it, so it gives no result. The last line of
   `check` counts the assumed claims, and the page lists them as assumptions.
5. **limit.** Runs the case. It must fail for the reason the limit names: end with the status
   that `exit` names (by default any status from 1 to 125), not be stopped by a signal, and
   print each `fails-with` text. A case that exits 0 fails the check: the limit no longer holds.
6. **count.** Runs `run`. It must exit 0 and print one whole number on standard output. Then,
   for each `in`, in order, the document must exist, the text must occur in it at least once,
   and every number found there must equal the printed number. A count gives one result, with
   the code of its first problem; the detail lists every problem with its file and line.
7. **suite.** Runs `run`. It must exit 0, and its results must be readable in its format. With
   `report`, the file must have been written by this run: it must exist after the run, not be
   older than the run, and not be the very file that was there before the run, unchanged (as when
   another suite wrote it). With `go-test-json` and `junit-xml`, at least one test must have
   passed or failed, and no test may have failed: a command that exits 0 while its results record
   a failed test (as `go test -json ./... | tee out.json` does) fails. In `go-test-json`, a test
   counts as failed when its last result is a fail, so a test that failed and then passed on a
   rerun has passed; a package that failed with no failed test (it did not build, or failed
   outside its tests) counts too. In `junit-xml`, a testcase with a `failure` or `error` element has failed. The suite's skipped tests are kept for the skips.

Then come the skips, but only when at least one suite ran and every suite that ran held. A
failed suite's list of skipped tests cannot be trusted, and its own result already fails the
run.

8. **skip.** In file order, each skip must name a test that a suite skipped: by any name a
   suite gave it, or by its full name (go: `PACKAGE.TEST`; junit: `CLASSNAME.NAME`; lines: the
   line). A skip marked `optional: yes` may name a test that ran this time. A test that several
   suites skipped needs one skip.
9. **skipped test with no skip.** Each test that a suite skipped and no skip names fails, sorted
   by name, one result per name; a test with several names is reported under its shortest. Its kind is `skip` and its ID the test's name.

Last come the checks of the file itself:

10. **trusted.** Each path in `trusted` must exist.
11. **limits-doc.** Each top-level item of the list in the section must begin with the whole
    `says` of exactly one limit, and each limit must have exactly one item. See
    [Limits in a document](format.md#limits-in-a-document).
12. **page.** The page must be what `soundline page` would write from `CLAIMS` now. A page that
    is a symbolic link fails, whatever it points to, as `soundline page` does not write through one.
    So does a page whose folder, once links are resolved, is outside the folder of `CLAIMS`, as
    `soundline page` will not write there.

`check` exits 0 when every check held, 1 when any failed, and 2 when the file has an error, the
command line is wrong, check was stopped before every check ran (E-INTERRUPTED, below), or the
summary named by `--summary` could not be written. A run in which no check ran, such as a file
whose claims are all assumed, is not green: it exits 1.

### Running commands

Each command runs with `/bin/sh -c`, in the folder that holds `CLAIMS`, with the caller's
environment and nothing on standard input. Commands run one at a time, in file order.

- **Timeout.** Each command may run for its entry's `timeout`, else the file's, else 10 minutes.
  Each command runs in a process group of its own. A command that runs longer is sent SIGTERM,
  and SIGKILL 2 seconds later, together with every process in that group. When the shell exits,
  whatever is left in the group is stopped too. A process that left the group (a daemon, for
  example) keeps running: `check` stops waiting for the output it holds open 2 seconds after the
  shell exits, and goes on. A command that is still running when its timeout ends fails with
  E-TIMEOUT, even when it then exits 0.
- **Output.** Standard output and standard error are read together, and `passes-with` and
  `fails-with` are looked for in all of it, however long it is. A count's number is read from
  standard output alone, and so are a suite's results, unless the suite names a `report` file.
  For those, standard output and standard error come through separate pipes, so a line on one
  may show up before a line written earlier on the other; elsewhere they share one pipe and keep
  the order they were written in.
- **Could not run.** When `/bin/sh` does not start, or the command exits 126 (found but not
  executable) or 127 (not found), the check fails with E-CANNOT-RUN, whatever the entry is.
  A timeout is checked first of all.
- **Detail.** A failed result shows the end of the output: at most its last 40 lines and 4 KiB.

### Where

Each result names where to look, as `FILE:LINE`:

- an entry that runs a command: the line of its `run` key;
- a read claim or a skip: its heading; an argued claim: its `argument` key;
- trusted, limits-doc and page: their key;
- a skipped test with no skip: the `run` key of the first suite that skipped it.

A failed count or limits-doc points to its first problem instead: the line of a wrong number in
its document, the `in` key whose sentence is missing, a list item that names no limit, or the
heading of a limit without an item. A stale page points to the first line where it differs.

### Only some entries

`check --only ID,...` runs only the claims, limits, counts and suites named. Skips are checked
against the suites that ran: a skip whose test no suite that ran skipped gives no result, optional
or not, as a suite that did not run may skip it. `trusted`, `limits-doc` and `page` are not checked. The last
line says that only some entries were checked. When an ID is not that of a claim, limit, count or
suite, `check` runs nothing, reports one failed check with E-UNKNOWN-ID, and exits 1;
`soundline list` prints the IDs.

### Stopping check

When `check` is interrupted (Ctrl-C, or SIGTERM), it stops the command that is running, together
with its process group, fails that entry with E-INTERRUPTED, runs nothing more, and exits 2.

## Codes

A code is never renamed, and never reused for another failure.

### Problems in the file

`soundline lint` reports these, each with its line, and `soundline check` then runs nothing.

| Code | What it means | What to do |
| --- | --- | --- |
| `E-FILE-READ` | The file could not be read: it does not exist, it is a folder, or it cannot be opened. | Give the path of the `CLAIMS` file with `--file`. A repository without one can start with `soundline init`. |
| `E-FILE-FORMAT` | The `format` key is missing, or its value is not `1`. | Write `format: 1` above the first heading. A file written for a newer format needs the soundline that reads it. |
| `E-FILE-LINE` | A line is none of: blank, a comment, a key, a block line, a heading. Also a line with a carriage return or bytes that are not UTF-8; a line that holds or starts with a character that cannot be seen, a control character other than tab, a line or paragraph separator, or a direction control; and a block line indented with a tab or by fewer than four spaces. | Fix the line as the message says: UTF-8 with LF line ends, only characters that can be seen (and tabs), keys and headings at the left edge, block lines indented by four spaces. |
| `E-FILE-KEY` | An unknown key, a key that this kind or level does not take, a key given twice that may appear once, or a required key that is missing. | Add the missing key, remove the extra one, or correct its spelling. [format.md](format.md) lists the keys of each kind. |
| `E-FILE-ENTRY` | A heading with an unknown kind, or without a name. | Write `== KIND NAME`, where KIND is `claim`, `limit`, `count`, `suite` or `skip`. |
| `E-FILE-ID` | An ID that breaks the rule for IDs, or an ID or skip name used twice. | Use lower-case letters and digits in words joined by single hyphens, at most 48 bytes, one ID per entry. A test needs one skip, however many suites skip it. |
| `E-FILE-VALUE` | A value that is not allowed: an unknown level or format; a bad timeout, optional or digest; an exit status outside 1 to 255, or 126 or 127, which mean that a command could not run; an `in` value without exactly one `{}`; an empty value; a `run` of only comments; a comment line in a block of paths. | Write a value that [format.md](format.md) allows. For a bad digest, remove it, and run `soundline stamp ID` once a person has read the files. For `exit`, use the status the case really ends with. A `run` needs a command; a block of paths holds only paths. |
| `E-FILE-PATH` | A path that is absolute, that leaves the folder of the `CLAIMS` file, or that holds a backslash; a `page` that is the `CLAIMS` file itself or is in `.git`. | Write the path relative to the folder that holds `CLAIMS`, with `/`. To cover files outside that folder, move `CLAIMS` up. Give the page a file of its own, such as `GREEN.md`. |
| `E-FILE-REASON` | A skip whose `because` is not a reason: fewer than three words, words with no letter or digit, or words that name the test's state instead of a reason, such as "does not work" or "to be fixed". | Say why the test cannot run here, and what would let it run. A test that can run should run, without a skip. |
| `E-FILE-EMPTY` | The file has no claim. | Add the claims the repository makes, each at the level its evidence supports. |
| `E-FILE-NO-SUITE` | The file has a skip, but no suite. | Add a suite whose `run` runs the tests and reports what was skipped, so that `check` can see each skip. |

### Failed checks

| Code | What it means | What to do |
| --- | --- | --- |
| `E-CLAIM-FAILED` | A claim's command exited with a status other than 0, or was stopped by a signal: the claim does not hold. | Read the end of the output under the result, and fix what broke. If the claim is no longer true, change what the file claims: say less, or make it a limit. Never weaken the command. |
| `E-CLAIM-OUTPUT` | A claim's command exited 0, but its output lacks a `passes-with` text, so it may have tested nothing. | Make the command run what the claim says: a test filter that matches no test, or a script that skips its work, shows up here. Keep the `passes-with` text. |
| `E-LIMIT-PASSED` | A limit's case exited 0: the limit no longer holds. | First run the case by hand and make sure it still tests the limit: a case that runs nothing, such as a test filter that matches no test, exits 0 too, and then it is the case that needs the fix, not the limit. When it does test the limit, make sure the change that made it pass is wanted. If it is, delete the limit and its case in the same change, and say what works now. If it is not, undo that change. |
| `E-LIMIT-REASON` | A limit's case failed for another reason than the one it names: its output lacks a `fails-with` text, it exited with another status than `exit` (by default 1 to 125), or a signal stopped it. | Find out from the output why the case fails now, and fix the case so that it shows the limit again. When the limit itself changed, change `says`, `fails-with` or `exit` to tell what fails now. |
| `E-COUNT-MISMATCH` | A number in a document differs from the number the count's command prints. | When the command is right, write its number in the document. When it is wrong, fix the command. |
| `E-COUNT-MISSING` | An `in` text does not occur in its document, or the document does not exist. | Restore the sentence, or correct the `in` text to the sentence as it is written now, with `{}` where the number stands. |
| `E-COUNT-OUTPUT` | A count's command failed, or did not print one whole number on standard output. | Make the command exit 0 and print only the number, such as `42`, on standard output. |
| `E-SUITE-FAILED` | A suite's command exited with a status other than 0, or was stopped by a signal; or it exited 0, but its `go-test-json` or `junit-xml` results record a failed test or package. | Fix the failing tests, and make the command exit non-zero when a test fails (a pipe such as `\| tee` hides the status). The end of the output, or the failed tests, are under the result. |
| `E-SUITE-OUTPUT` | A suite's results could not be read in its format, or its `report` was not written by this run. | Make the command print its results in the suite's format (`go test -json` output, JUnit XML, or one name per line), or write the report at the path in `report` on every run. |
| `E-SUITE-EMPTY` | In a `go-test-json` or `junit-xml` suite, no test passed or failed: the run tested nothing. | Make the command run the tests: check its folder, package pattern and test filter. |
| `E-SKIP-NO-ENTRY` | A suite skipped a test that no skip names. | Make the test run. If it truly cannot run here, add a skip with its name and the reason. |
| `E-SKIP-STALE` | No suite skipped the test a skip names, and the skip is not optional. | If the test runs now, delete its skip. If it was renamed, write its new name. If it is skipped only on some systems or runs, mark the skip `optional: yes`. |
| `E-READ-STALE` | A read claim's files changed since a person read them. | Have a person read the files again. When they still support the claim, run `soundline stamp ID`. An agent's reading is not level `read`. |
| `E-READ-UNSTAMPED` | A read claim has no `digest`: no one has stamped it. | Once a person has read the files, run `soundline stamp ID`. |
| `E-READ-MISSING` | A file or folder in a read claim's `files` does not exist, or could not be read. | Restore it as it was, and the digest matches again. If `files` must change, correct it, and have a person read the files again before running `soundline stamp ID`. |
| `E-ARGUED-MISSING` | An argued claim's file, or the heading its anchor names, does not exist. | Restore the argument, or correct `argument` to the place it is written now. |
| `E-LIMITS-DOC` | The list in the `limits-doc` section and the limits disagree, or the document or its heading is missing. | Make the list name each limit once, each item beginning with that limit's `says`. Add an item for a new limit, and remove the item of a limit that was deleted. |
| `E-TRUSTED-MISSING` | A path in `trusted` does not exist. | Restore it. If it is gone for good, take it out of `trusted` and add the files that took its place. |
| `E-PAGE-STALE` | The page is missing, is a symbolic link, is in a folder outside the folder of `CLAIMS` once links are resolved, or differs from what `soundline page` writes. | Run `soundline page` (after deleting a link in the page's place, or setting `page` to a path inside the folder of `CLAIMS`). To change the page, change `CLAIMS`, never the page itself. |
| `E-CANNOT-RUN` | A command could not run: `/bin/sh` did not start, or it exited 126 (found but not executable) or 127 (not found). | Install the program it needs, correct its name or path, or make the script executable. |
| `E-TIMEOUT` | A command ran past its timeout and was stopped, with every process in its process group. A process that left the group keeps running. | Find out why the command is slow or hangs, and fix that. Give it a longer `timeout` only when it needs one. |
| `E-INTERRUPTED` | `check` was interrupted (Ctrl-C, or SIGTERM) while a command ran, or before it ran. The command was stopped, and nothing after it ran. | Run `check` again. Nothing in the repository needs to change. |
| `E-UNKNOWN-ID` | `--only` names an ID that no claim, limit, count or suite of the file has. | Correct the ID: `soundline list` prints them. A skip cannot be chosen; choose the suite that runs its test. |

## The digest

A read claim's `digest` stands for the files a person read. `soundline stamp` writes it, and
`check` computes it again. Another tool can compute it the same way:

1. Start from the paths in `files`, relative to the folder that holds `CLAIMS`, with `/`.
   A named file or symbolic link stands for itself. A named folder stands for every file and
   symbolic link below it, at any depth, leaving out anything named `.git` and everything below
   it. Other kinds of file (devices, sockets, pipes) are left out.
2. A symbolic link is never followed: it is an entry whose content is its target, as `readlink`
   prints it.
3. Each entry's path is its path relative to the folder of `CLAIMS`, with `/` between its parts,
   and with no `./` in front. Sort the entries by path in byte order, and count each once, even
   when two named paths cover it.
4. For each entry, in that order, write: `file` or `link`, a NUL byte, the path, a NUL byte, the
   length of the content in bytes as a decimal number, a NUL byte, and the content. Nothing
   separates one entry from the next.
5. The digest is `sha256:` followed by the SHA-256 of all of that, in lower-case hex.

For example, with `files: src notes.txt` and these files:

```text
notes.txt        "read me" and a line break (8 bytes)
src/a.go         "package a" and a line break (10 bytes)
src/link         a symbolic link to a.go
src/.git/HEAD    left out
```

the entries are `notes.txt`, `src/a.go` and `src/link`, and the bytes hashed are, written as a
Python bytes literal:

```python
b"file\x00notes.txt\x008\x00read me\n"
b"file\x00src/a.go\x0010\x00package a\n"
b"link\x00src/link\x004\x00a.go"
```

and the digest is
`sha256:3d1efc3efb0d1ca2a6d21bd0e98c2d5ed167fc97e8cb1e6211eb485cf89f99cf`.
