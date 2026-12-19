# Test results for the suite readers

The tests in `internal/suite` read these files. Three were captured from real runs; one was
written by hand. Before a captured file was saved, it was searched for absolute paths, user names,
host names and temporary folder names, and none was left.

| File | Made by |
| --- | --- |
| `go-test.json` | a real run: `go test -json` on the module in `gomodule/` |
| `go-build-failure.json` | a real run: `go test -json` on a package of `gomodule/` that does not compile |
| `node-junit.xml` | a real run: Node.js 22's junit reporter on `node/suite.js`, with one attribute replaced |
| `handwritten-junit.xml` | written by hand, in the shape pytest and JUnit 5 write |

## go-test.json and go-build-failure.json

`gomodule/` is a tiny module, `example.com/fixture`, made for these files. Its package `words`
has a test that passes, a test that fails, a test that is skipped, and a test with one subtest
that runs and one that is skipped. Its package `notests` has no tests, and its package `broken`
does not compile (a type error, so that gofmt still reads it). The Go files sit in a folder named
`testdata`, so the soundline module's own `go build`, `go vet` and `go test` leave them out.

Both files were made with Go 1.27.0 on macOS, from a copy of `gomodule/` in a temporary folder,
with the time zone set to UTC so that the timestamps carry no local offset:

```sh
cp -R gomodule "$TMPDIR/gen" && cd "$TMPDIR/gen"
TZ=UTC GOFLAGS= GOWORK=off go test -json -count=1 ./words ./notests > go-test.json      # exits 1: TestFail fails
TZ=UTC GOFLAGS= GOWORK=off go test -json -count=1 ./broken > go-build-failure.json     # exits 1: the build fails
```

## node-junit.xml

`node/suite.js` has two tests that pass, two tests skipped with `test.skip`, one test that skips
itself with `t.skip`, and one `test.todo`, two of them inside a `describe` block. None fails, so
running it by mistake does no harm, and its name does not match the patterns `node --test` looks
for on its own.

It was made with Node.js 22.22.3 on macOS, from a copy of `node/suite.js` in a temporary folder:

```sh
cp node/suite.js "$TMPDIR/gen" && cd "$TMPDIR/gen"
TZ=UTC node --test --test-reporter=junit suite.js > node-raw.xml
sed 's/hostname="[^"]*"/hostname="localhost"/' node-raw.xml > node-junit.xml
```

Node's reporter writes the machine's host name in a `hostname` attribute; the `sed` replaces it
with `localhost`. Nothing else was changed.

## handwritten-junit.xml

Written by hand, not captured from a run, and labelled so inside. It has a `testsuites` root that
holds one suite in pytest's shape (`classname` and `name` on each `testcase`;
`<skipped type="pytest.skip" message="...">`, `<failure>` and `<error>` children) and one in the
shape JUnit 5 reports take in Maven Surefire's XML (`<properties>`, a nested `testsuite`,
`<skipped message="..."/>`, `<system-out>` with a CDATA section that holds the text `<skipped/>`),
and a skipped `testcase` without a `classname`.
