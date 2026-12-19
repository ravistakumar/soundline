# wordcount: an example of soundline

This folder is a small Go module with a [CLAIMS](CLAIMS) file. It is one of three examples of
[soundline](../../README.md), which checks what a repository claims about itself: that each
claim's command passes, that each stated limit still fails for the reason given, that each number
in the documents equals what its command prints, and that each skipped test has a reason.
[GREEN.md](GREEN.md) is the page that `soundline page` wrote from CLAIMS. It says what a green
build means here.

The module, `example.com/wordcount`, has one function. `Count` counts the words in a text. Three
characters separate words: the space, the line feed (LF) and the carriage return (CR). A tab or any
other white space does not.

```go
wordcount.Count("one two\nthree") // 3
wordcount.Count("one\ttwo")       // 1: a tab does not separate words
```

`example.com/wordcount` is a placeholder: change the module path in `go.mod` if you copy the
folder.

## Run the tests

You need Go 1.21 or later.

```sh
go test .
```

The package has 4 tests. One of them, `TestLargeFile`, is skipped unless the variable
`WORDCOUNT_LARGE` names a large text file:

```sh
WORDCOUNT_LARGE=/path/to/large.txt go test -run 'TestLargeFile$' -v .
```

[limits_test.go](limits_test.go) holds the case for the limit: a test that asks for tabs to
separate words. Its build tag, `limits`, keeps it out of a plain `go test`. Run with the tag, it
fails, and its message gives the reason, `tabs are not separators`:

```sh
go test -tags limits -run 'TestTabs$' .
```

## Run soundline check

With soundline on your PATH, run this in this folder:

```sh
soundline check
```

From the root of a soundline clone, without installing it:

```sh
make build
bin/soundline check --file examples/go-module/CLAIMS
```

soundline runs every command in the folder that holds CLAIMS, whichever folder you start it from.
It exits 0 only when every check holds.

## What the CLAIMS file shows

- **Three claims at level tested**, `counts-spaces`, `counts-line-breaks` and `counts-letters`.
  Each runs one test, and `passes-with` asks for that test's `--- PASS:` line: `go test -run` with
  a pattern that matches no test passes without running anything, so a renamed test cannot pass
  the claim.
- **A claim at level assumed**, `utf8-input`: the text is UTF-8. Nothing checks it. The page lists
  it as an assumption.
- **A limit**, `tabs`: a tab does not separate words. Its case must fail, with
  `tabs are not separators` in its output. If tabs ever do separate words, the case passes, and the
  check fails until the limit and its case are deleted.
- **A count**, `tests`: the number of tests stated under [Run the tests](#run-the-tests). Its
  command lists the tests that `go test` runs, which leaves out the limit's case. Add a test, and
  the check fails until that sentence says 5.
- **A suite**, `go`: `go test -json .`, from which soundline learns which tests were skipped.
- **A skip**, `TestLargeFile`, with its reason. It is optional: the test runs when
  `WORDCOUNT_LARGE` is set, and the check allows that.

There is no claim at level read here: such a claim needs a person who read the files, and the
demo in `examples/demo` shows one.

The file keys `title`, `page`, `timeout` and `trusted` are set too: `trusted` names the test
files, which a sceptic must read to know what a green build is worth.
