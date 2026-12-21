# Running one test, and what to copy

Open this at steps 4, 5 and 7 of the skill: for each common test runner, the command that runs one
test, the text to copy into `passes-with`, what the runner prints when the command matches no test,
a limit's case, and a suite. Every output on this page comes from a real run on macOS, through a
pipe as check runs commands, with Go 1.27, Python 3.9 and 3.11, Node.js 22 and cargo 1.97; paths
are left out. Copy the shapes from here and the texts from your own run, since names, versions and
reporters differ.

## Go

| For | Command | Copy into CLAIMS |
| --- | --- | --- |
| a claim | `go test -run 'TestSpaces$' -v .` | `passes-with: --- PASS: TestSpaces` |
| a claim on a subtest | `go test -run 'TestParse$/^empty$' -v .` | `passes-with: --- PASS: TestParse/empty` |
| a limit | a test in a file that starts with `//go:build limits`, run with `go test -tags limits -run 'TestTabs$' .` | the words of its failure message that state the limit |
| a count of tests | `go test -list . . \| grep -c '^Test'` (with `./...` for every package) | the number it prints |
| a suite | `go test -json ./...` | `format: go-test-json` |

A claim's run:

```text
=== RUN   TestSpaces
--- PASS: TestSpaces (0.00s)
PASS
ok  	example.com/wordcount	0.232s
```

A subtest's line is indented, which does not matter, since `passes-with` is a text the output must
hold:

```text
--- PASS: TestParse (0.00s)
    --- PASS: TestParse/empty (0.00s)
```

A `-run` pattern that matches nothing still exits 0, which is why a claim needs `passes-with`:

```text
testing: warning: no tests to run
PASS
ok  	example.com/wordcount	0.100s [no tests to run]
```

A limit's case, exit 1; copy `tabs are not separators`:

```text
--- FAIL: TestTabs (0.00s)
    limits_test.go:14: tabs are not separators: Count("one\ttwo") = 1, want 2
FAIL
FAIL	example.com/wordcount	0.091s
FAIL
```

In a go-test-json suite, a skipped test is an event like this one (its time left out). Its skip is
`== skip TestLargeFile`; `== skip example.com/wordcount.TestLargeFile` matches too.

```text
{"Action":"skip","Package":"example.com/wordcount","Test":"TestLargeFile","Elapsed":0}
```

The limits test is not in `go test -list . .` and not in the suite, since both run without the
`limits` tag.

## Python, unittest

| For | Command | Copy into CLAIMS |
| --- | --- | --- |
| a claim | `python3 -m unittest -v tests.test_units.TestDistance.test_km_to_miles` | `passes-with: test_km_to_miles (tests.test_units.TestDistance` and `passes-with: ... ok` |
| a limit | `python3 -c 'from units import to_kelvin; to_kelvin(1, "F")'` | `fails-with: ValueError: unsupported unit: F` |
| a suite | `python3 tools/list_skips.py`, below | `format: lines` |

Put `PYTHONDONTWRITEBYTECODE=1` in front of each command, so that it leaves no `__pycache__`
folders in the repository. The verbose line names the test differently in Python 3.9 and 3.11, so
copy only the part that both print, and `... ok` as a second `passes-with`:

```text
test_km_to_miles (tests.test_units.TestDistance) ... ok
```

```text
test_km_to_miles (tests.test_units.TestDistance.test_km_to_miles) ... ok
```

The first text names the test but does not say that it passed: a skipped test prints a line that
names it too, and the command still exits 0. With one test in the command, the two texts together
mean that this test passed. The same test, skipped, on Python 3.9 and then 3.11:

```text
test_km_to_miles (tests.test_units.TestDistance) ... skipped 'needs the km table'
```

```text
test_km_to_miles (tests.test_units.TestDistance.test_km_to_miles) ... skipped 'needs the km table'
```

A `-k` pattern that matches nothing printed this and exited 0, on both versions:

```text
----------------------------------------------------------------------
Ran 0 tests in 0.000s

OK
```

A limit's case ends with the error the code raises, exit 1. The lines above it name the file by its
absolute path, which differs between machines: never copy those.

```text
    raise ValueError("unsupported unit: " + unit)
ValueError: unsupported unit: F
```

unittest cannot list its skipped tests on standard output, so a `lines` suite runs a small script.
This one prints each skipped test's id, which is the same in every Python 3, sends the runner's own
report to standard error, and exits 1 when a test failed or none ran:

```python
"""Run the tests; print the id of each skipped test, one per line."""
import sys
import unittest

suite = unittest.defaultTestLoader.discover("tests", top_level_dir=".")
result = unittest.TextTestRunner(stream=sys.stderr).run(suite)
for test, _reason in result.skipped:
    print(test.id())
if result.testsRun == 0 or not result.wasSuccessful():
    sys.exit(1)
```

Its standard output, on Python 3.9 and 3.11 alike, gives the skip `== skip
tests.test_units.TestDistance.test_windows_paths`:

```text
tests.test_units.TestDistance.test_windows_paths
```

## Python, pytest

No pytest output is quoted here, since pytest was not run for this page: copy the line from your own
run. For a claim, `python3 -m pytest -v tests/test_units.py::test_km_to_miles` prints a line that
names the test and says it passed. For a suite, `python3 -m pytest --junitxml=build/junit.xml` with
`format: junit-xml` and `report: build/junit.xml`.

## Node.js, node:test

| For | Command | Copy into CLAIMS |
| --- | --- | --- |
| a claim | `node --test --test-reporter=spec --test-name-pattern='^parses hours$'` | `passes-with: ✔ parses hours` |
| a limit | `node -e "import('./index.js').then(m => m.parse('3w'))"` | `fails-with: unsupported unit in "3w"` |
| a suite | the block below | `format: junit-xml` and `report: build/junit.xml` |

Name the reporter in the command. Without `--test-reporter`, Node.js 22 prints its spec lines in a
terminal but TAP when its output goes to a pipe, as it does under check, so a text copied from the
terminal would not be found. Through a pipe, with `--test-reporter=spec`:

```text
✔ parses hours (0.377125ms)
ℹ tests 1
ℹ pass 1
```

And without it:

```text
TAP version 13
# Subtest: parses hours
ok 1 - parses hours
```

A name pattern that matches nothing exits 0 and reports the file as passed:

```text
✔ test/parse.test.js (32.027958ms)
ℹ tests 1
ℹ pass 1
```

A limit's case, exit 1. The lines above the error hold the file's URL, with its absolute path:
never copy those.

```text
Error: unsupported unit in "3w"
```

The JUnit reporter does not make the report's folder: without it, the run exited 7 with
`Error: ENOENT: no such file or directory, open 'build/junit.xml'`. So the suite makes the folder
first, and `build/` belongs in `.gitignore`:

```text
== suite node
run:
    mkdir -p build
    node --test --test-reporter=junit --test-reporter-destination=build/junit.xml
format: junit-xml
report: build/junit.xml
```

A skipped test in that report gives the skip `== skip parses weeks` (or `test.parses weeks`):

```text
<testcase name="parses weeks" time="0.000045" classname="test">
	<skipped type="skipped" message="true"/>
</testcase>
```

## Rust, cargo

| For | Command | Copy into CLAIMS |
| --- | --- | --- |
| a claim | `cargo test --lib tests::adds -- --exact` | `passes-with: test tests::adds ... ok` |
| a suite | the block below | `format: lines` |

```text
running 1 test
test tests::adds ... ok

test result: ok. 1 passed; 0 failed; 0 ignored; 0 measured; 1 filtered out; finished in 0.00s
```

A filter that matches nothing exits 0:

```text
running 0 tests

test result: ok. 0 passed; 0 failed; 0 ignored; 0 measured; 2 filtered out; finished in 0.00s
```

cargo marks a test with `#[ignore]` like this, with its reason when the attribute gives one:

```text
test tests::on_gpu ... ignored, needs a GPU
```

cargo has no stable machine-readable output, so a `lines` suite keeps its output in a file, fails
when the tests fail or none ran, and prints the ignored tests' names. Its standard output was
`tests::on_gpu`, which gives the skip `== skip tests::on_gpu`:

```text
== suite cargo
run:
    mkdir -p target
    cargo test > target/claims-test.txt 2>&1 || { cat target/claims-test.txt >&2; exit 1; }
    grep -q '^test result: ok\. [1-9]' target/claims-test.txt || { echo 'no test ran' >&2; exit 1; }
    sed -n 's/^test \(.*\) \.\.\. ignored.*$/\1/p' target/claims-test.txt
format: lines
```

## Any other runner

- For a claim, run one test and look for a line that names it and says it passed. When no such
  line exists, raise the runner's verbosity until one does. Then make the command match nothing
  and see whether it still exits 0: most runners do, and `passes-with` is what catches it.
- For a suite, use JUnit XML when the runner can write it. Otherwise write a `lines` script like
  the two above: it prints only skipped tests' names on standard output, sends everything else to
  standard error, and exits 1 when a test failed or no test ran.
- Never end a suite's command with a pipe into another program that hides the runner's exit status,
  as `cargo test | sed ...` would: check sees only the last program's status.
