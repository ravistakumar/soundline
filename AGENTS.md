# AGENTS.md

Instructions for coding agents, and the people working with them, who change **this repository**.
People should also read [CONTRIBUTING.md](CONTRIBUTING.md). To use soundline from an agent instead,
see the [README](README.md#using-soundline-from-a-coding-agent).

soundline checks a repository's `CLAIMS` file and writes the page on what passing CI proves
there. Its value is that green never means more than what was checked: people read the page
and trust the build, so a check that passes when it should fail is worse than no check at all.
Every rule below protects that. The format is in [docs/format.md](docs/format.md), which is
binding; every check and every code is in [docs/checks.md](docs/checks.md). soundline checks
itself: its own [CLAIMS](CLAIMS) runs in `make check` and in CI, and [GREEN.md](GREEN.md) is
written from it.

## Commands

```sh
make check        # gofmt check, go vet, tests, build, lint, pages current, then soundline check on its own CLAIMS. Run before finishing.
make build        # bin/soundline
make test         # Go tests only
make lint         # bin/soundline lint on CLAIMS and on each example's CLAIMS; runs no command
make claims       # bin/soundline check on soundline's own CLAIMS, which checks each example too
make page         # rewrite GREEN.md and each example's GREEN.md from their CLAIMS
make fmt          # gofmt -w .
sh scripts/e2e.sh # the program end to end in a temporary folder; run it when CLI behaviour changes
make demo-check   # the demo still prints exactly examples/demo/transcript.txt

bin/soundline check --only ID                          # one entry of soundline's own CLAIMS
bin/soundline check --file examples/go-module/CLAIMS   # one example
```

The Makefile runs Go with `GOTOOLCHAIN=local`, so it never downloads a toolchain, and with Go's own
per-user build cache. In a sandbox that cannot write that cache, set `GOCACHE` to a folder only you
can write, such as one under a per-user `TMPDIR`; never a shared path like `/tmp/gocache`. Run Go by
hand the same way: `GOTOOLCHAIN=local go test ./...`. `make claims` and `make check` also run the
examples' commands, so they need python3 (3.9 or later) and Node.js 22 or later.

## Changing the format

1. [docs/format.md](docs/format.md) is binding: where the code and that page disagree, the code is
   wrong. Change the page in the same change as the parser.
2. A change that makes a `CLAIMS` file that passes lint today fail, or mean something else, breaks
   every repository that has one. Open an issue first, and say so in the pull request.
3. Add fixtures under `testdata/format/`: a file the change must accept, and a file it must refuse
   with its code.
4. Change `internal/claims`, test first. Lint reports every problem with its line and never stops at
   the first.
5. When the page or a check changes with it, change `internal/page` or `internal/check`, then
   [docs/checks.md](docs/checks.md), and the skills that teach the format, under `skills/`.
6. `make check`, then `sh scripts/e2e.sh`.

## Adding a check code

1. Add the constant to `internal/check/codes.go` for a failed check, or to
   `internal/claims/codes.go` for a problem found without running anything, and add it to that
   file's `Codes` list.
2. Add its row to the table in [docs/checks.md](docs/checks.md): what it means and what to do. The
   remedy is the right fix, never a way around the check. A test fails until the lists and the
   table agree.
3. Write the test that fails with the new code before the code that reports it, beside the
   package's other tests. A problem in the file also gets a fixture under
   `testdata/format/must-fail/`.
4. Add the code to the keep-claims-true skill's table of codes,
   [skills/keep-claims-true/references/codes.md](skills/keep-claims-true/references/codes.md).

A code is never renamed, and never reused for another failure: skills, scripts and people look
codes up.

## Definition of done

- `make check` exits 0. Paste its last line, `soundline: ok: all N checks held`, in your report or
  pull request.
- For a change to Go code: a test that failed before the change and passes after it.
- For a change to what a command prints or how it exits: `sh scripts/e2e.sh` and `make demo-check`
  exit 0.
- Every `GREEN.md` is current (`make page`), and docs and `CHANGELOG.md` (under `## [Unreleased]`)
  say what changed.

## Never

- Weaken a command in soundline's own `CLAIMS`, or in an example's, to get a pass: no `|| true`, no
  `2>/dev/null`, no narrower test pattern, no dropped `passes-with` line, no longer timeout to hide
  a hang.
- Delete a limit whose case still fails, or change its case so that it fails for another reason. A
  limit goes only when its case passes, together with the change that made it pass.
- Rename an error code, or reuse one for another failure.
- Edit a `GREEN.md` by hand. `soundline page` writes them (`make page`).
- Add a skip without a real reason, or change a count's number without the change that moved it.
- Stamp a read claim (`soundline stamp`) for files no person has read. An agent's reading is not
  level `read`.
- Make soundline run a command outside `check`, open a network connection, or write a file it was
  not asked to write.
- Add a module. soundline uses the Go standard library only, and `go.sum` must not exist.
- Put a home path, a user name, an e-mail address or a secret in a `CLAIMS` file, a test, a fixture
  or a doc.
- Add assistant attribution to a commit or a pull request (see [Commits](#commits)).
- Push, tag, release, or change repository settings or CI secrets.

## Commits

One change per commit, and each commit builds. The subject is `area: lower-case sentence`, where
the area is a folder or a part of the program, for example:

```text
check: fail a limit whose case was stopped by a signal
claims: refuse a skip whose reason is a single word
```

Commits carry no assistant attribution lines: no trailer that names a coding agent as co-author, and
no line saying that a tool wrote the change. The person who submits a change answers for it.

## Where things stand

v0.1 is not released. The checks, the page and the command line are tested on macOS by hand; Linux
is left to CI. The Action has not been used from another repository: soundline's own CI is set up
to run it from its checkout, as `uses: ./`. The skills' trigger tests have not been run with a real
agent. The README's [Measured](README.md#measured) section says what was run, and where.
