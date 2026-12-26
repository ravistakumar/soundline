# Demo: what soundline catches when an agent changes a repository

![The demo in a terminal: a green check, a change that breaks three claims, the fixes, and green again](../../docs/demo.gif)

From the root of a soundline clone, this takes a few seconds once Go has its build cache:

```sh
make demo        # or: bash examples/demo/run.sh
```

You need Go and bash. The script builds soundline from the checkout (or uses the program named in
`SOUNDLINE`). It copies [examples/go-module](../go-module) into a temporary folder, works there,
and deletes the folder at the end, also when a step fails; `KEEP=1 make demo` keeps it, so you can
look at the files. It copies only the example's own files, so build leftovers in the checkout
cannot change the run. Nothing in the repository is changed. When a soundline command ends with
another exit status than the story expects, the demo stops with an error.

The full output is in [transcript.txt](transcript.txt). The recording
above, [docs/demo.gif](../../docs/demo.gif), is drawn from that file alone.

## What each step shows

**Step 1: green, then a reviewer reads the code.** `soundline check` passes on the example. A
reviewer, a person and not the agent, reads `wordcount.go` and adds a claim at level `read` to
CLAIMS, naming the file. The example has no such claim, because no person has read it in the
repository; the story adds one. `soundline stamp` records a digest of the file. A stamp is a
person's word that they read the files, never an agent's. CLAIMS changed, so `soundline page`
writes GREEN.md again, and check is green.

**Step 2: the agent makes tabs separate words.** A coding agent changes one line of
`wordcount.go`. Every test still passes, but check fails twice. The case of the limit "A tab does
not separate words" now passes (`E-LIMIT-PASSED`): the limit no longer holds, so the limit and its
case must go. And `wordcount.go` is no longer the file the reviewer read (`E-READ-STALE`).

**Step 3: the agent adds tests.** It adds `TestTabSeparators`, so the README's "The package has 4
tests" is wrong (`E-COUNT-MISMATCH`). It also adds `TestNoBreakSpace`, which skips itself, and no
skip in CLAIMS says why (`E-SKIP-NO-ENTRY`).

**Step 4: the fixes.** The limit and its case are deleted, and the case's file is taken out of
`trusted`. The README says 6 tests. A skip with a real reason is added. The reviewer reads
`wordcount.go` again, corrects the claim's sentence, and runs `soundline stamp`.

**Step 5: green again.** `soundline page` writes GREEN.md, `soundline check` passes, and the
first lines of the page say what a green build covers.

Every step runs the real program on real files; nothing is replayed. No timing, path, date or
version reaches the output, so it is the same on every run and every system.

## How the transcript and the image are kept true

- `make demo-check` runs the demo and fails, with a diff, when its output differs from
  [transcript.txt](transcript.txt) by one byte. CI runs it on Linux and macOS.
- `python3 scripts/demo-gif.py` draws [docs/demo.gif](../../docs/demo.gif) from the transcript
  alone. Before it writes the image, it checks that every row of every frame is part of a line of
  the transcript, and stops if one is not, so the image cannot show what the program never
  printed. The script needs Python 3 and Pillow (`pip install Pillow`; the image was made with
  Pillow 11.3.0).

When the demo changes on purpose:

```sh
bash examples/demo/run.sh > examples/demo/transcript.txt
python3 scripts/demo-gif.py
```
