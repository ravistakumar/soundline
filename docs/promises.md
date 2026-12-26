# What soundline never does

1. **It never reports green when a check failed, or when nothing was checked.** `check` exits 0
   only when at least one check ran and none failed, and its last line always agrees with its exit
   status.
2. **It never lets a limit disappear quietly.** A limit whose case passes fails the build with
   `E-LIMIT-PASSED` until the limit and its case are deleted, and a case that fails for another
   reason fails too.
3. **It does not count a run that tested nothing as a pass, where the file lets it tell.** A file
   with no claim is refused; a `go-test-json` or `junit-xml` suite in which no test passed or failed
   fails; a claim that names `passes-with` texts fails unless the output holds them, which is how a
   claim demands proof that the right test ran (a claim without them passes on exit 0 alone); and a
   JUnit report not written by this run is refused.
4. **It never accepts a skip without a reason, or a reason without a skip.** A skipped test that no
   skip names fails; a skip whose test ran fails unless it is optional; and lint refuses a reason
   of fewer than three words, such as "flaky" or "TODO", and a few stock phrases, such as "does
   not work". It cannot judge a longer text: the page prints every reason, so that a reader can.
5. **The page never depends on the machine.** `soundline page` reads `CLAIMS` and nothing else, and
   runs nothing: the same `CLAIMS` gives the same bytes everywhere, with no date, version, absolute
   path, user name or folder name in it.
6. **It never runs a command outside `check`, and never writes a file it was not asked to write.**
   `lint`, `page`, `list`, `stamp`, `init` and `version` run nothing. The files it writes are the
   page, the digest lines of read claims (`stamp`), a new `CLAIMS` (`init`, never over an existing
   file) and the file named by `--summary`. soundline itself opens no network connection.
7. **It never depends on anything outside Go's standard library.**

Each promise is backed by a test, or by a claim in soundline's own [CLAIMS](../CLAIMS), which
`make check` checks here and CI checks on every push to `main` and every pull request.
[GREEN.md](../GREEN.md), written from it, lists each claim with the command that checks it.
