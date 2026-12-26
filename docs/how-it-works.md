# How it works

## What check checks, and the page

`soundline check` runs the commands one at a time, in file order, with `/bin/sh -c` in the folder
that holds `CLAIMS`, and prints one line per check:

- **Claims.** A claim at level `proved` or `tested` runs its command, which must exit 0 and print
  every `passes-with` text; a claim that names such texts therefore does not pass on a run that
  tested nothing. A `read` claim checks that its files still have the digest that `soundline stamp`
  recorded after a person read them; an `argued` claim, that the file and heading of its argument
  exist. An `assumed` claim is not checked, and the last line says how many there are.
- **Limits.** A limit's case must still fail, with every `fails-with` text in its output, and with
  its `exit` status when the file sets one. When the case passes, the build fails until the limit
  and its case are deleted. A case that fails for another reason, such as a missing tool or a
  timeout, fails too.
- **Numbers in the docs.** A count's `in` text must still occur in its document, and wherever it
  occurs, its number must equal what the count's command prints.
- **Skipped tests.** A suite runs the tests and reports which were skipped, from `go test -json`,
  JUnit XML, or one name per line. Every skipped test needs a skip with a reason of three words or
  more ("flaky" and "TODO" are refused), and a skip whose test ran fails unless it is optional.

It also checks that each `trusted` file exists, that the list under `limits-doc` names every limit
and nothing else, and that the page is current.

`soundline page` writes the page, usually `GREEN.md`, from `CLAIMS` alone. It runs nothing and reads
no other file, so the same `CLAIMS` gives the same bytes on every machine. The page leads with the
limits, then lists the claims by level with the command that checks each, the numbers, the skipped
tests and why, what a green build does not show, and the files to read to trust one.
soundline's own page is [GREEN.md](../GREEN.md).

## Levels of evidence

Each claim says how strong its evidence is. From strongest to weakest:

| Level | It means | What `check` does |
| --- | --- | --- |
| `proved` | A machine-checked proof shows it. | Runs `run`, which must exit 0 and print each `passes-with` text. |
| `tested` | Tests show it. | Runs `run`, which must exit 0 and print each `passes-with` text. |
| `read` | A person read the files and judged it true. | Checks that the files are as they were when `soundline stamp` recorded their digest. |
| `argued` | An argument in prose supports it, and no test does. | Checks that the file and the heading of the argument exist. |
| `assumed` | It is taken as given. | Nothing; the page lists it as an assumption. |

The level is the author's word. `check` cannot tell a proof from a test, or a good test from a
poor one; the page shows each command beside its claim, so that a reader can judge. Stamp a `read`
claim only after a person has read the files: an agent's reading is not level `read`.
