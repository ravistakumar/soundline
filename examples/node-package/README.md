# durations: an example of soundline

This folder is a small Node.js package with a [CLAIMS](CLAIMS) file. It is one of three examples
of [soundline](../../README.md), which checks what a repository claims about itself: that each
claim's command passes, that each stated limit still fails for the reason given, that each number
in the documents equals what its command prints, and that each skipped test has a reason.
[GREEN.md](GREEN.md) is the page that `soundline page` wrote from CLAIMS. It says what a green
build means here.

durations reads a duration such as `1h30m` and returns it in milliseconds. It has no dependencies
and needs Node.js 22 or later. It is not published on npm (its `package.json` says
`"private": true`): to use it, copy `index.js`.

```js
import { parse } from "./index.js";

parse("1h30m"); // 5400000
parse("250ms"); // 250
```

A duration is one or more parts with nothing between them, each a whole number and a unit. It
knows 5 units: d, h, m, s and ms. Text that is not a duration throws a `RangeError`.

## Limits

- A fraction such as `1.5h` is refused: write `1h30m`. Other parsers, such as Go's
  `time.ParseDuration`, accept fractions.
- A negative duration such as `-5m` is refused.

Each of these is a limit in CLAIMS, with a case that must still fail. CLAIMS also names this
section (`limits-doc: README.md#limits`), so the check fails when the list and the limits differ:
each item must begin with the sentence of one limit, and each limit must have an item.

## Run the tests

```sh
node --test
```

One test, `agrees with Temporal.Duration`, is marked `test.skip`. It compares `parse` with
Temporal, the new date and time API of JavaScript, which Node 22 has only as an unfinished
experiment behind a flag.

The suite in CLAIMS runs the same tests and writes a JUnit report to `build/junit.xml`, which
`.gitignore` leaves out:

```sh
mkdir -p build
node --test --test-reporter=junit --test-reporter-destination=build/junit.xml
```

## Run soundline check

With soundline on your PATH, run this in this folder:

```sh
soundline check
```

From the root of a soundline clone, without installing it:

```sh
make build
bin/soundline check --file examples/node-package/CLAIMS
```

soundline runs every command in the folder that holds CLAIMS, whichever folder you start it from.
It exits 0 only when every check holds.

## What the CLAIMS file shows

- **Three claims at level tested.** Each runs its tests with the spec reporter, which prints a
  check mark (✔) before a test that passed, and `passes-with` asks for those lines. A name pattern
  that matches no test still exits 0, so a renamed test cannot pass the claim. The claim `refuses`
  asks for three lines, one for each of its tests.
- **Two limits**, `no-fractions` and `no-negative`. Each case is a `node -e` one-liner that must
  fail with the error `parse` throws. The `## Limits` list above must match them.
- **A count**, `units`: the number of units given above. Its command prints the size of the
  table of units in `index.js`, turned into a string first: where `FORCE_COLOR` is set,
  `console.log` colours a number, and a count's command must print the bare number.
- **A suite**, `node`, in the `junit-xml` format, with `report: build/junit.xml`. Its command is a
  block of two lines, since `node --test` does not make the report's folder. soundline refuses a
  report that this run did not write, so an old report cannot stand in for a new run.
- **A skip**, `agrees with Temporal.Duration`, with its reason.

The file keys `title`, `page`, `trusted` and `limits-doc` are set too: `trusted` names the test
file, which a sceptic must read to know what a green build is worth.
