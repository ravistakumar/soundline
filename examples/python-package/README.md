# unitconv: an example of soundline

This folder is a small Python package with a [CLAIMS](CLAIMS) file. It is one of three examples of
[soundline](../../README.md), which checks what a repository claims about itself: that each
claim's command passes, that each stated limit still fails for the reason given, that each number
in the documents equals what its command prints, and that each skipped test has a reason.
[GREEN.md](GREEN.md) is the page that `soundline page` wrote from CLAIMS. It says what a green
build means here.

unitconv converts lengths and masses between metric and imperial units. It uses the standard
library only and needs Python 3.9 or later. It is not published anywhere: to use it, copy the
`unitconv` folder.

```python
>>> from unitconv import convert
>>> convert(3, "ft", "m")
0.9144
>>> convert("2.5", "lb", "kg")
1.133980925
```

From the command line, in this folder:

```sh
python3 -m unitconv 3 ft m    # prints: 0.9144 m
```

On Windows, start it with the py launcher: `py -m unitconv 3 ft m`.

unitconv knows 12 units: mm, cm, m, km, in, ft, yd and mi for length, and g, kg, oz and lb for
mass. Each is kept as an exact fraction of a metre or a kilogram, and a result is rounded once, at
the end. [DESIGN.md](DESIGN.md) says where each fraction comes from. Temperatures are not
converted: a temperature scale needs an offset as well as a factor, and unitconv only multiplies.

## Run the tests

```sh
PYTHONDONTWRITEBYTECODE=1 python3 -m unittest -v
```

`PYTHONDONTWRITEBYTECODE=1` stops Python from writing `__pycache__` folders here; `.gitignore`
covers them when you leave it out. One test, `test_py_launcher`, runs only on Windows, where it
checks the py launcher line above. On macOS and Linux it is always skipped.

To see the skipped tests the way soundline reads them:

```sh
PYTHONDONTWRITEBYTECODE=1 python3 tools/list_skips.py
```

[tools/list_skips.py](tools/list_skips.py) runs every test and prints the id of each skipped test,
one per line, such as `tests.test_cli.CommandLineTests.test_py_launcher`. A test's id is the same
in every Python 3, while the text of `python3 -m unittest -v` changed in Python 3.11. The script
exits 1 when a test fails or when no test ran.

## Run soundline check

With soundline on your PATH, run this in this folder:

```sh
soundline check
```

From the root of a soundline clone, without installing it:

```sh
make build
bin/soundline check --file examples/python-package/CLAIMS
```

soundline runs every command in the folder that holds CLAIMS, whichever folder you start it from.
It exits 0 only when every check holds.

## What the CLAIMS file shows

- **Five claims at level tested**, such as `rounded-once`. Each runs, with `unittest -v`, the
  tests that show it, named one by one, and asks for `... ok`, which unittest prints after a test
  that passed. If a named test is deleted or renamed, unittest exits 1 and the claim fails. If it
  is skipped, the suite below reports a skipped test that no skip names, and the check fails.
- **A claim at level argued**, `exact-factors`: every factor in the table is exact by definition.
  A test cannot show that, since it would only repeat the number the table holds, so the argument
  is written in [DESIGN.md](DESIGN.md#where-the-factors-come-from). soundline checks that the file
  and its heading exist; whether the argument is sound is for the reader to judge.
- **A limit**, `no-temperatures`. Its case is a one-line `python3 -c` that asks for a temperature
  and must fail, with exit status 1 and `ValueError: temperatures are not supported` in its output.
- **A count**, `units`: the number of units given above, and the same number at the end of
  DESIGN.md. Its command prints the size of the table, so a unit added to the table without a
  change to both documents fails the check.
- **A suite**, `unittest`, in the `lines` format: soundline reads the skipped tests from the output
  of `tools/list_skips.py`.
- **A skip**, `tests.test_cli.CommandLineTests.test_py_launcher`, with its reason. It is not
  optional: on macOS and Linux the test is always skipped, and the check fails if it ever runs
  there without its skip being deleted.

The tests' commands and the limit's case set `NO_COLOR=1`. Where `FORCE_COLOR` is set, Python
3.13 and later colour their output even when it goes to a pipe, and a colour code inside `... ok`
or the `ValueError` line would fail the check.

The file keys `title`, `page` and `trusted` are set too: `trusted` names the test files and
`tools/list_skips.py`, which a sceptic must read to know what a green build is worth.
