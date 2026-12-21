package check

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/ravistakumar/soundline/internal/claims"
	"github.com/ravistakumar/soundline/internal/run"
)

// TestResultOrder checks the order of Report.Results: every entry that is not a skip, in file
// order, with no result for an assumed claim; the skips in file order; each skipped test that no
// skip names, by name; then trusted, limits-doc and page.
func TestResultOrder(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, "CLAIMS", claimsText)
	write(t, dir, "README.md", "# wordcount\n\n## Limits\n\n- A tab does not separate words.\n\n## Tests\n\nThere are 3 tests.\n")
	write(t, dir, "DESIGN.md", "# Why\n")
	write(t, dir, "wordcount.go", "package wordcount\n")
	write(t, dir, "GREEN.md", "the page\n")
	renderWith(t, func(*claims.File) []byte { return []byte("the page\n") })
	f := newFile(dir,
		tested("works", "true"),
		skip("TestB"),
		assumed("given"),
		limit("tabs", "A tab does not separate words.", "echo 'tabs are not separators'; exit 1", 0, "tabs are not separators"),
		count("tests", "echo 3", in("README.md", "There are {} tests")),
		suiteOf("listed", `printf 'TestZ\nTestB\nTestA\n'`, claims.FormatLines),
		argued("why", "DESIGN.md", "why"),
		readClaim("reviewed", "", "wordcount.go"),
		skip("TestC"),
	)
	f.Trusted = []string{"wordcount.go", "CLAIMS"}
	f.LimitsDoc = &claims.DocRef{Path: "README.md", Anchor: "limits", Line: 5}
	f.Page = "GREEN.md"

	var progress []Result
	rep := check(t, f, Options{Progress: func(r Result) { progress = append(progress, r) }})
	wantLines(t, rep,
		"claim works: ok",
		"limit tabs: ok",
		"count tests: ok",
		"suite listed: ok",
		"claim why: ok",
		"claim reviewed: E-READ-UNSTAMPED",
		"skip TestB: ok",
		"skip TestC: E-SKIP-STALE",
		"skip TestA: E-SKIP-NO-ENTRY",
		"skip TestZ: E-SKIP-NO-ENTRY",
		"trusted wordcount.go: ok",
		"trusted CLAIMS: ok",
		"limits-doc README.md#limits: ok",
		"page GREEN.md: ok",
	)
	if rep.File != f.Path || rep.Partial || rep.OK() || rep.Failed() != 4 {
		t.Errorf("file %q, partial %v, ok %v, failed %d; want %q, false, false, 4", rep.File, rep.Partial, rep.OK(), rep.Failed(), f.Path)
	}
	wantSameResults(t, progress, rep.Results)
}

// wantSameResults fails the test unless Progress was called with every result, in order.
func wantSameResults(t *testing.T, progress, results []Result) {
	t.Helper()
	if len(progress) != len(results) {
		t.Fatalf("Progress was called %d times for %d results", len(progress), len(results))
	}
	for i := range results {
		if progress[i] != results[i] {
			t.Errorf("Progress call %d was %s, want %s", i, line(progress[i]), line(results[i]))
		}
	}
}

// Progress is called with each result as soon as it is known: before the next command starts.
func TestProgressComesBeforeTheNextCommand(t *testing.T) {
	dir := t.TempDir()
	f := newFile(dir, tested("first", "true"), tested("second", "test -f progress-seen"))
	var progress []Result
	rep := check(t, f, Options{Progress: func(r Result) {
		progress = append(progress, r)
		write(t, dir, "progress-seen", "")
	}})
	wantLines(t, rep, "claim first: ok", "claim second: ok")
	wantSameResults(t, progress, rep.Results)
}

func TestOnly(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, "CLAIMS", claimsText)
	f := newFile(dir,
		tested("first", "touch ran-first"),
		tested("second", "touch ran-second"),
		limit("third", "It fails.", "touch ran-third; echo no; exit 1", 0, "no"),
	)
	// The file's own checks would fail, but --only leaves them out.
	f.Trusted = []string{"gone.go"}
	f.Page = "GREEN.md"
	rep := check(t, f, Options{Only: []string{"third", "second"}})
	wantLines(t, rep, "claim second: ok", "limit third: ok")
	if !rep.Partial || !rep.OK() {
		t.Errorf("partial %v, ok %v; want true, true", rep.Partial, rep.OK())
	}
	if _, err := os.Stat(filepath.Join(dir, "ran-first")); err == nil {
		t.Error("the entry --only left out ran")
	}
}

// An ID that --only names but the file does not have fails the check before anything runs.
func TestOnlyUnknownID(t *testing.T) {
	dir := t.TempDir()
	f := newFile(dir,
		tested("first", "touch ran-first"),
		suiteOf("listed", "echo TestA", claims.FormatLines),
		skip("TestA"),
	)
	var progress []Result
	rep := check(t, f, Options{Only: []string{"first", "frist", "TestA"}, Progress: func(r Result) { progress = append(progress, r) }})
	wantLines(t, rep, "only frist: E-UNKNOWN-ID", "only TestA: E-UNKNOWN-ID")
	if len(rep.Results) == 2 {
		wantResult(t, rep.Results[0], CodeUnknownID, "no claim, limit, count or suite has this ID")
		wantResult(t, rep.Results[1], CodeUnknownID, "is a skip")
	}
	if !rep.Partial || rep.OK() {
		t.Errorf("partial %v, ok %v; want true, false", rep.Partial, rep.OK())
	}
	if _, err := os.Stat(filepath.Join(dir, "ran-first")); err == nil {
		t.Error("a command ran, though --only named an unknown ID")
	}
	wantSameResults(t, progress, rep.Results)
}

// A file whose claims are all assumed gives no result, and a check that ran nothing is not green.
func TestOnlyAssumedClaimsIsNotGreen(t *testing.T) {
	rep := check(t, newFile(t.TempDir(), assumed("given")))
	if len(rep.Results) != 0 || rep.OK() {
		t.Errorf("%d results, ok %v; want none, false", len(rep.Results), rep.OK())
	}
}

// A check that soundline was interrupted in is never green: the command that was stopped fails,
// and nothing after it runs.
func TestInterruptedCheckIsNotGreen(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, "CLAIMS", claimsText)
	f := newFile(dir, tested("first", "true"), tested("slow", "sleep 30"), tested("after", "touch ran-after"))
	f.Trusted = []string{"CLAIMS"}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	// The first claim must finish before the interrupt, and a loaded machine can stall a new shell
	// for some hundred milliseconds, so the interrupt comes after a whole second.
	const interruptAfter = time.Second
	start := time.Now()
	time.AfterFunc(interruptAfter, cancel)
	rep := Run(ctx, f, Options{})
	// A command that SIGTERM did not stop at once would take at least run.WaitDelay longer.
	if took := time.Since(start); took >= interruptAfter+run.WaitDelay {
		t.Errorf("check took %v after it was interrupted", took)
	}
	wantLines(t, rep, "claim first: ok", "claim slow: E-INTERRUPTED")
	if len(rep.Results) == 2 {
		wantResult(t, rep.Results[1], CodeInterrupted, "was stopped", "interrupted")
	}
	if rep.OK() {
		t.Error("an interrupted check is green")
	}
	if _, err := os.Stat(filepath.Join(dir, "ran-after")); err == nil {
		t.Error("a command ran after soundline was interrupted")
	}

	rep = Run(ctx, f, Options{}) // ctx is done before Run starts
	wantLines(t, rep, "claim first: E-INTERRUPTED")
	if len(rep.Results) == 1 {
		wantResult(t, rep.Results[0], CodeInterrupted, "was not run", "interrupted")
	}
}

func TestTail(t *testing.T) {
	var hundred strings.Builder
	for i := range 100 {
		hundred.WriteString(strings.Repeat("x", i%7) + "line\n")
	}
	got := tail(hundred.String())
	if n := strings.Count(got, "\n") + 1; n != 40 || !strings.HasSuffix(got, "line") || strings.HasSuffix(got, "\n") {
		t.Errorf("tail of 100 lines: %d lines, ending %q; want the last 40, without the last line break", n, got[max(0, len(got)-10):])
	}
	if want := strings.Join(strings.Split(strings.TrimSuffix(hundred.String(), "\n"), "\n")[60:], "\n"); got != want {
		t.Errorf("tail of 100 lines is not the last 40 lines")
	}

	long := strings.Repeat(strings.Repeat("y", 299)+"\n", 30) // 30 lines of 300 bytes: 9000 bytes
	got = tail(long + "the end\n\n\n")
	if len(got) > 4096 || !strings.HasPrefix(got, "yyy") || !strings.HasSuffix(got, "\nthe end") {
		t.Errorf("tail of long lines: %d bytes, starting %q; want at most 4096 bytes that start at a line", len(got), got[:min(len(got), 10)])
	}
	if strings.Count(got, "\n") != 13 {
		t.Errorf("tail of long lines has %d lines, want the 13 whole lines that fit in 4096 bytes", strings.Count(got, "\n")+1)
	}

	// One line of 6001 bytes: 3000 two-byte characters and a z. Its last 4096 bytes start inside a
	// character, which is left out.
	huge := strings.Repeat("é", 3000) + "z"
	got = tail(huge)
	if len(got) != 4095 || !utf8.ValidString(got) || !strings.HasSuffix(huge, got) {
		t.Errorf("tail of one long line: %d bytes, valid %v; want the 4095 bytes of whole characters at its end", len(got), utf8.ValidString(got))
	}

	if got := tail("ok\xff\xfe\n"); got != "ok\uFFFD" {
		t.Errorf("tail of invalid UTF-8: %q", got)
	}
	if got := tail("a\r\nb\r\n"); got != "a\nb" {
		t.Errorf("tail of CRLF lines: %q", got)
	}
	if got := tail(""); got != "" {
		t.Errorf("tail of nothing: %q", got)
	}
	if got := tail("\n\n"); got != "" {
		t.Errorf("tail of blank lines: %q", got)
	}
}
