# Measured

What was run for v0.1, and what was not. The counts below (error codes, kinds of entry, levels,
test functions, examples and skills) are tied to commands in soundline's own [CLAIMS](../CLAIMS), so
`soundline check` fails if one goes out of date. The versions and the date are those of the runs
made by hand.

- soundline has 34 error codes, every one described in [docs/checks.md](checks.md). A `CLAIMS`
  file has 5 kinds of entry and a claim has one of 5 levels of evidence, as
  [docs/format.md](format.md) describes.
- The tests: 203 Go test functions, with fixtures for every malformed-file error, run with `-race`.
  A fuzz test of the parser ran for 30 seconds without a failure.
- Run by hand on 2026-12-21, on macOS 27.2.1 (Apple silicon) with Go 1.27.0 and again with Go
  1.26.5: `make check`, the tests with `-race`, the end-to-end script
  [scripts/e2e.sh](../scripts/e2e.sh) under sh, bash 3.2 and dash, `make demo-check`, the link check,
  and the cross build for Linux and macOS.
- 3 example repositories under [examples/](../examples/), in Go, Python and Node.js, each check green;
  the Python one with Python 3.9, 3.11 and 3.14, the Node.js one with Node.js 22.
- 3 Agent Skills under [skills/](../skills/), whose example output was copied from real runs.
- The steps of the GitHub Action, run by hand on macOS under sh and dash, with the variables a
  runner sets: on soundline's own `CLAIMS`, and on the Go example as a repository of its own.

In CI on every push to `main` and every pull request, first green on 2026-12-21
([run](https://github.com/ravistakumar/soundline/actions/runs/50916036907)): `make check`,
the end-to-end script, the demo and the link check on Linux and macOS; Go 1.25.0, the oldest
version `go.mod` allows; the Action on a GitHub runner, as `uses: ./`; and `govulncheck`.

Not run anywhere yet: the Action from another repository; the skills' trigger tests with a real
agent ([evals/](../evals/README.md) says what was run in their place); the install lines for the
skills and the plugins; and the tests as root, where two of them skip themselves.
