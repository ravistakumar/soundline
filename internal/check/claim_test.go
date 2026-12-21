package check

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/ravistakumar/soundline/internal/digest"
	"github.com/ravistakumar/soundline/internal/run"
)

func TestClaimThatExitsZero(t *testing.T) {
	r := only(t, check(t, newFile(t.TempDir(), tested("works", "true"))))
	wantResult(t, r, "", "tested: exited 0")
	if r.Kind != "claim" || r.ID != "works" || r.Where != "CLAIMS:13" || r.Detail != "" || r.Duration <= 0 {
		t.Errorf("kind %q, ID %q, where %q, detail %q, duration %v; want claim, works, CLAIMS:13, no detail, a duration",
			r.Kind, r.ID, r.Where, r.Detail, r.Duration)
	}
}

func TestProvedClaim(t *testing.T) {
	r := only(t, check(t, newFile(t.TempDir(), proved("sound", "echo checked"))))
	wantResult(t, r, "", "proved: exited 0")
}

func TestClaimPrintsPassesWith(t *testing.T) {
	r := only(t, check(t, newFile(t.TempDir(),
		tested("spaces", `echo "=== RUN   TestSpaces"; echo "--- PASS: TestSpaces (0.00s)"`, "--- PASS: TestSpaces", "=== RUN"))))
	wantResult(t, r, "", `tested: exited 0, printed "--- PASS: TestSpaces"`)
}

func TestClaimOutputLacksPassesWith(t *testing.T) {
	r := only(t, check(t, newFile(t.TempDir(),
		tested("spaces", `echo "ok  	example.com/wordcount	0.01s [no tests to run]"`, "--- PASS: TestSpaces", "ok"))))
	wantResult(t, r, CodeClaimOutput, "exited 0", `"--- PASS: TestSpaces"`)
	if strings.Contains(r.Message, `"ok"`) {
		t.Errorf("message %q names a text that is in the output", r.Message)
	}
	if !strings.Contains(r.Detail, "[no tests to run]") {
		t.Errorf("detail %q, want the output", r.Detail)
	}
}

func TestClaimThatFails(t *testing.T) {
	r := only(t, check(t, newFile(t.TempDir(), tested("works", "echo the test failed; exit 1"))))
	wantResult(t, r, CodeClaimFailed, "exited 1", "the end of its output is below")
	if r.Detail != "the test failed" {
		t.Errorf("detail %q, want the output", r.Detail)
	}

	r = only(t, check(t, newFile(t.TempDir(), tested("works", "exit 1"))))
	wantResult(t, r, CodeClaimFailed, "exited 1", "it printed nothing")
	if r.Detail != "" {
		t.Errorf("detail %q, want none", r.Detail)
	}
}

func TestClaimStoppedBySignal(t *testing.T) {
	r := only(t, check(t, newFile(t.TempDir(), tested("works", "kill -SEGV $$"))))
	wantResult(t, r, CodeClaimFailed, "signal SIGSEGV")
}

func TestClaimThatCannotRun(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, "not-executable.sh", "#!/bin/sh\nexit 0\n")
	for _, tt := range []struct{ script, says string }{
		{"soundline-test-no-such-command --version", "127"},
		{"./not-executable.sh", "126"},
	} {
		r := only(t, check(t, newFile(dir, tested("works", tt.script))))
		wantResult(t, r, CodeCannotRun, tt.says)
	}
}

// The timeout here and in the next test is a whole second because the shell must print its line or
// set its trap first, and a loaded machine can stall a new shell for some hundred milliseconds.
func TestClaimThatTimesOut(t *testing.T) {
	e := tested("works", "echo started; sleep 30")
	e.Timeout = time.Second
	start := time.Now()
	r := only(t, check(t, newFile(t.TempDir(), e)))
	// A command that SIGTERM did not stop at once would take at least run.WaitDelay longer.
	if took := time.Since(start); took >= e.Timeout+run.WaitDelay {
		t.Errorf("check took %v", took)
	}
	wantResult(t, r, CodeTimeout, "its timeout of 1s and")
	if r.Detail != "started" {
		t.Errorf("detail %q, want the output before the timeout", r.Detail)
	}
}

// A command that traps SIGTERM and exits 0 once its timeout ends fails with E-TIMEOUT, not ok.
func TestClaimThatExitsZeroAfterItsTimeout(t *testing.T) {
	e := tested("works", "trap 'echo stopping; exit 0' TERM; sleep 30 & wait")
	e.Timeout = time.Second
	r := only(t, check(t, newFile(t.TempDir(), e)))
	wantResult(t, r, CodeTimeout, "its timeout of 1s and")
	if r.Detail != "stopping" {
		t.Errorf("detail %q, want the output", r.Detail)
	}
}

func TestFileTimeoutAppliesToEveryEntry(t *testing.T) {
	f := newFile(t.TempDir(), tested("works", "sleep 30"))
	f.Timeout = 200 * time.Millisecond
	wantResult(t, only(t, check(t, f)), CodeTimeout, "200ms")
}

func TestReadClaim(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, "wordcount.go", "package wordcount\n")
	write(t, dir, "docs/design.md", "# Design\n")
	files := []string{"wordcount.go", "docs"}
	stamp, err := digest.Files(dir, files)
	if err != nil {
		t.Fatal(err)
	}

	r := only(t, check(t, newFile(dir, readClaim("reviewed", "", files...))))
	wantResult(t, r, CodeReadUnstamped, "soundline stamp reviewed")
	if r.Where != "CLAIMS:10" {
		t.Errorf("where %q, want the heading's line", r.Where)
	}

	r = only(t, check(t, newFile(dir, readClaim("reviewed", stamp, files...))))
	wantResult(t, r, "", "read: files unchanged since they were read")

	write(t, dir, "docs/design.md", "# Design\n\nChanged after the reading.\n")
	r = only(t, check(t, newFile(dir, readClaim("reviewed", stamp, files...))))
	wantResult(t, r, CodeReadStale, "read them again", "soundline stamp reviewed")

	if err := os.Remove(filepath.Join(dir, "wordcount.go")); err != nil {
		t.Fatal(err)
	}
	r = only(t, check(t, newFile(dir, readClaim("reviewed", stamp, files...))))
	wantResult(t, r, CodeReadMissing, "wordcount.go does not exist")
}

// A missing file is reported before a missing stamp: stamping cannot help until the file is back.
func TestReadClaimMissingAndUnstamped(t *testing.T) {
	r := only(t, check(t, newFile(t.TempDir(), readClaim("reviewed", "", "gone.go"))))
	wantResult(t, r, CodeReadMissing, "gone.go does not exist")
}

func TestArguedClaim(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, "DESIGN.md", "# Design\n\n## Why tabs are not separators\n\nBecause.\n")

	r := only(t, check(t, newFile(dir, argued("tabs", "DESIGN.md", "why-tabs-are-not-separators"))))
	wantResult(t, r, "", "argued: the argument is in DESIGN.md#why-tabs-are-not-separators")
	if r.Where != "CLAIMS:13" {
		t.Errorf("where %q, want the argument key's line", r.Where)
	}

	r = only(t, check(t, newFile(dir, argued("tabs", "DESIGN.md", ""))))
	wantResult(t, r, "", "argued: the argument is in DESIGN.md")

	r = only(t, check(t, newFile(dir, argued("tabs", "DESIGN.md", "no-such-heading"))))
	wantResult(t, r, CodeArguedMissing, "DESIGN.md", `"no-such-heading"`)

	r = only(t, check(t, newFile(dir, argued("tabs", "MISSING.md", "why"))))
	wantResult(t, r, CodeArguedMissing, "MISSING.md does not exist")
}

// Parse refuses an argued claim without an argument; one built by hand fails instead of panicking.
func TestArguedClaimWithoutArgument(t *testing.T) {
	e := argued("why", "DESIGN.md", "")
	e.Argument = nil
	r := only(t, check(t, newFile(t.TempDir(), e)))
	wantResult(t, r, CodeArguedMissing, "names no argument")
	if r.Where != "CLAIMS:10" {
		t.Errorf("where %q, want the heading's line", r.Where)
	}
}

func TestAssumedClaimGivesNoResult(t *testing.T) {
	rep := check(t, newFile(t.TempDir(), assumed("given"), tested("works", "true"), assumed("also-given")))
	wantLines(t, rep, "claim works: ok")
}
