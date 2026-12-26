# Changelog

Notable changes to soundline are listed here. The format follows
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and versions follow
[Semantic Versioning](https://semver.org/). A release takes its notes from its section of this file
([docs/releasing.md](docs/releasing.md)).

## [Unreleased]

The first version, not released yet. soundline checks a repository's `CLAIMS` file (what it claims
and at which level of evidence, the limits it admits, the numbers its documents state, and the
tests it skips) and writes one page, `GREEN.md`, on what passing CI proves there. One Go
binary, standard library only, for macOS and Linux.

### Added

- **A 34 second film** of the whole flow at the top of a shorter README (`docs/film.gif`,
  `docs/film.mp4`); the details moved to pages in `docs/`.
- **The CLAIMS format**, format 1, on one page in `docs/format.md`: file keys, then entries of the
  kinds `claim`, `limit`, `count`, `suite` and `skip`, as plain `key: value` lines under
  `== KIND NAME` headings, with indented blocks for commands that need more than one line.
- **Levels of evidence** for claims: `proved`, `tested`, `read`, `argued` and `assumed`. A `read`
  claim carries the digest of the files a person read; an `argued` claim, the place of its argument.
- **`soundline check`** runs every check and exits 0 only when all of them held: each claim's command
  exits 0 and prints its `passes-with` text; each limit's case still fails with its `fails-with`
  text; each number in the documents equals what its count's command prints; each test that a
  suite skips (read from `go test -json`, JUnit XML or one name per line) has a skip with a reason,
  and each skip a skipped test; read claims' files are unchanged; argued claims' arguments exist;
  trusted files exist; the `limits-doc` list names every limit; the page is current. `--only`,
  `--json` and `--summary`. Commands run with a timeout, in a process group of their own, and
  their output is capped.
- **`soundline page`** writes `GREEN.md` from `CLAIMS` alone, limits first, the same bytes on every
  machine. `--check` says whether it is current.
- **`soundline lint`, `list`, `stamp`, `init`, `version` and `help`.** None of them runs a command.
- **Error codes** that never change their meaning, each listed with its remedy in `docs/checks.md`.
- **A GitHub Action** (`action.yml`) that builds soundline with the job's Go and runs `check`,
  with a report in the job summary. It has not been used from another repository yet.
- **Examples** in `examples/go-module`, `examples/python-package` and `examples/node-package`, each a
  small project with its own `CLAIMS` and `GREEN.md`, checked in CI.
- **Agent Skills:** `write-claims-file`, `keep-claims-true` and `check-claims-in-ci`. Their trigger
  tests have not been run with a real agent.
- **soundline's own `CLAIMS` and `GREEN.md`**, checked by `make check` and in CI, with its limits
  tied to the list in the README.
- **CI** on macOS and Linux running `make check`, `scripts/e2e.sh`, the demo, the link check and the
  Action, and a release workflow that builds archives for linux and darwin, amd64 and arm64, with
  `SHA256SUMS`, as a draft release.
- **A demo** in `examples/demo` (`make demo`) and `docs/demo.gif`: a coding agent's change breaks a
  limit, a count and a skip, a read claim that a person stamped goes stale when its file changes,
  and check says so each time. CI checks that its output still matches its
  transcript.
