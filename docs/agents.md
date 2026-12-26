# Using soundline from a coding agent

- `soundline check` prints one line per check as soon as it is known: `ok    KIND ID: MESSAGE`, or
  `FAIL  KIND ID: MESSAGE [CODE]` with the last lines of the command's output indented below it. The
  last line, `soundline: ok: ...` or `soundline: FAILED: ...`, always agrees with the exit status.
- `check --json` prints one JSON object and nothing else: `file`, `ok`, `partial` (true with
  `--only`), the numbers `checks`, `failed` and `assumed`, one entry in `results` per check with
  its `kind`, `id`, `status` (`ok` or `failed`), `code`, `message`, `detail`, `where`
  (`FILE:LINE`) and `duration_ms`, and the file's `problems`, each with its `line`, `code` and
  `message`. Every key is always present; empty lists are `[]`.
- `--only ID,ID` runs only those entries, and the last line says so. `--summary FILE` also appends
  a short Markdown report to FILE.
- `soundline lint` checks the file and runs nothing. `lint --json` prints one JSON object: `file`,
  `ok`, the file's `problems`, and how many `claims`, `limits`, `counts`, `suites` and `skips` it
  holds.
- `soundline list --json` prints the entries as one JSON array, each entry with its `kind`, `id`,
  `line` and its keys from the file. When `CLAIMS` has problems, it prints them as text on stderr
  and no JSON, and exits 2: run `lint --json` for the problems.
- `soundline page --check` exits 1 when the page is stale.
- Every code, such as `E-LIMIT-PASSED` or `E-COUNT-MISMATCH`, is in [docs/checks.md](checks.md)
  with what it means and what to do.
- `lint`, `page`, `list`, `stamp`, `init` and `version` run no command, and soundline itself opens
  no network connection.

| Command | Exit 0 | Exit 1 | Exit 2 |
| --- | --- | --- | --- |
| `check` | every check held | a check failed, no check ran, or `--only` names an unknown ID | `CLAIMS` has problems or cannot be read (each problem is printed with its line; nothing was run), check was interrupted (`E-INTERRUPTED`), the `--summary` file could not be written, or the command line is wrong |
| `lint` | no problems | problems, or the file cannot be read | the command line is wrong |
| `page` | the page was written; with `--check`, it is current | with `--check`: the page is stale or missing | `CLAIMS` has problems or cannot be read; the page is a symbolic link, is in a folder outside the folder of `CLAIMS`, or could not be written; or the command line is wrong |
| `list` | the entries were listed | | `CLAIMS` has problems or cannot be read, or the command line is wrong |
| `stamp ID...` | the claims were stamped | a file is missing | `CLAIMS` has problems or could not be written, the command line is wrong, or an ID is unknown or not a read claim |
| `init` | `CLAIMS` was written | | the file exists or could not be written, or the command line is wrong |

`version` and `help` exit 0. An unknown command or flag exits 2 with one line on stderr.

When `check` fails, fix the code or the claim, never the check. Decide which one is wrong: if the
change was meant, change the claim, and say so where a person will read it; if not, fix the code.
Never weaken a command, delete a limit whose case still fails, add a skip without a real reason,
change a count without the change that moved it, or stamp files nobody read. The
[keep-claims-true](../skills/keep-claims-true/SKILL.md) skill walks an agent through it.
