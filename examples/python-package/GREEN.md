# What a green build means in unitconv

<!-- Written by soundline page from CLAIMS. Do not edit: change CLAIMS, then run soundline page. -->

When `soundline check` passes, every check on this page held on that run: 6 claims, of which 5 are
checked by a command, 1 limit, 1 number in the documents and 1 skipped test. Anything not on this
page is not claimed. `soundline check` also fails when this page is out of date.

## Limits

Each of these has a case that must still fail, for the reason given. When a case passes, the build
fails until its limit is deleted.

- **no-temperatures**: Temperatures are not converted. The case `PYTHONDONTWRITEBYTECODE=1 NO_COLOR=1 python3 -c 'import unitconv; unitconv.convert(20, "degC", "degF")'` fails with "ValueError: temperatures are not supported" and exits with status 1. A temperature scale needs an offset as well as a factor, and unitconv only multiplies.

## Claims

### Tested

Tests show each of these: `soundline check` runs its command, which must exit 0 and print any text
shown.

| ID | Claim | Checked by |
| --- | --- | --- |
| lengths | Lengths convert between metric and imperial units: an inch is 25.4 mm and a mile is 1.609344 km. | `PYTHONDONTWRITEBYTECODE=1 NO_COLOR=1 python3 -m unittest -v tests.test_convert.LengthTests.test_inch_is_25_4_mm tests.test_convert.LengthTests.test_mile_is_1_609344_km`, which must print `... ok` |
| masses | Masses convert between metric and imperial units: a pound is 0.45359237 kg and 16 ounces. | `PYTHONDONTWRITEBYTECODE=1 NO_COLOR=1 python3 -m unittest -v tests.test_convert.MassTests.test_pound_is_0_45359237_kg tests.test_convert.MassTests.test_pound_is_16_ounces`, which must print `... ok` |
| rounded-once | A result is the float nearest the exact answer: 3 ft is 0.9144 m, where multiplying floats gives 0.9144000000000001. | `PYTHONDONTWRITEBYTECODE=1 NO_COLOR=1 python3 -m unittest -v tests.test_convert.RoundingTests.test_rounded_once`, which must print `... ok` |
| no-mixing | A length is never converted to a mass, nor a mass to a length: convert raises ValueError. | `PYTHONDONTWRITEBYTECODE=1 NO_COLOR=1 python3 -m unittest -v tests.test_convert.RefusalTests.test_length_to_mass tests.test_convert.RefusalTests.test_mass_to_length`, which must print `... ok` |
| command-line | python3 -m unitconv 3 ft m prints 0.9144 m. | `PYTHONDONTWRITEBYTECODE=1 NO_COLOR=1 python3 -m unittest -v tests.test_cli.CommandLineTests.test_converts`, which must print `... ok` |

### Argued

An argument in prose supports each of these, and no test does: `soundline check` checks only that
the argument's file and heading exist.

| ID | Claim | Argument |
| --- | --- | --- |
| exact-factors | Every factor in the unit table is exact by definition, so a result's only error is its final rounding to a float. | [DESIGN.md#where-the-factors-come-from](DESIGN.md#where-the-factors-come-from) |

## Numbers in the documents

Each of these numbers is written in a document, and a command prints it. `soundline check` runs the
command and fails when the document says another number.

| ID | What is counted | Command | Written in |
| --- | --- | --- | --- |
| units | The units in unitconv's table. | `PYTHONDONTWRITEBYTECODE=1 python3 -c 'import unitconv; print(len(unitconv.UNITS))'` | `unitconv knows {} units` in [README.md](README.md); `The table has {} units` in [DESIGN.md](DESIGN.md) |

## Skipped tests

Each of these tests is skipped, for the reason given. `soundline check` fails when a suite skips a
test that is not listed here, or does not skip one listed for every run.

| Test | Why it is skipped | Skipped on |
| --- | --- | --- |
| `tests.test_cli.CommandLineTests.test_py_launcher` | It runs the py launcher, which Python installs only on Windows; it runs when the tests run on Windows. | every run |

Read from: suite unittest (`PYTHONDONTWRITEBYTECODE=1 python3 tools/list_skips.py`), whose command must exit 0.

## What a green build does not show

- How good the tests are. `soundline check` runs each command and reads its exit status and output.
  It cannot tell a proof from a test, or a good test from a poor one: the level of a claim is the
  author's word.
- That an argument is sound. For an argued claim, `soundline check` checks only that its file and
  heading exist.
- That there are no other limits. Only the limits written in CLAIMS are checked.
- That other numbers in the documents are right. Only the places listed under
  [Numbers in the documents](#numbers-in-the-documents) are checked.
- That a lines suite names every skipped test, or that its tests ran. soundline reads only the names
  it prints.
- That the checks hold on another machine, or on a later run. A green build shows what held on one
  run, on one machine.

## To trust a green build, read

- [CLAIMS](CLAIMS): what each check runs or reads.
- [tests/test_convert.py](tests/test_convert.py)
- [tests/test_cli.py](tests/test_cli.py)
- [tools/list_skips.py](tools/list_skips.py)
