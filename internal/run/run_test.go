package run

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

// runScript runs c in a new temporary folder (unless c.Dir is set) with a ten-second timeout
// (unless c.Timeout is set), and returns the result and how long Run took.
func runScript(t *testing.T, c Command) (Result, time.Duration) {
	t.Helper()
	if c.Dir == "" {
		c.Dir = t.TempDir()
	}
	if c.Timeout == 0 {
		c.Timeout = 10 * time.Second
	}
	start := time.Now()
	r := Run(context.Background(), c)
	return r, time.Since(start)
}

// startTime is the timeout of the tests that need the script to print a line or set a trap before
// it is stopped. A loaded machine can stall a new shell for some hundred milliseconds, so it is a
// whole second.
const startTime = time.Second

// bigScript prints 200,000 lines of 12 bytes: 2,400,000 bytes, more than MaxOutput.
const bigScript = `awk 'BEGIN { for (i = 0; i < 200000; i++) printf "line %06d\n", i }'`

// bigOutput is what bigScript prints.
func bigOutput() string {
	var b strings.Builder
	for i := range 200000 {
		fmt.Fprintf(&b, "line %06d\n", i)
	}
	return b.String()
}

func TestExitStatus(t *testing.T) {
	tests := []struct {
		script string
		exit   int
		passed bool
	}{
		{"true", 0, true},
		{"exit 0", 0, true},
		{"exit 3", 3, false},
		{"exit 125", 125, false},
		{"exit 255", 255, false},
	}
	for _, tt := range tests {
		r, _ := runScript(t, Command{Script: tt.script})
		if r.Exit != tt.exit || r.Passed() != tt.passed {
			t.Errorf("%q: exit %d, passed %v; want exit %d, passed %v", tt.script, r.Exit, r.Passed(), tt.exit, tt.passed)
		}
		if r.Signal != "" || r.TimedOut || r.Interrupted || r.CannotRun() {
			t.Errorf("%q: signal %q, timed out %v, interrupted %v, cannot run %v", tt.script, r.Signal, r.TimedOut, r.Interrupted, r.CannotRun())
		}
	}
}

func TestOutputKeepsTheOrderWritten(t *testing.T) {
	r, _ := runScript(t, Command{Script: "echo one; echo two >&2; echo three; echo four >&2"})
	if want := "one\ntwo\nthree\nfour\n"; r.Output != want {
		t.Errorf("output %q, want %q", r.Output, want)
	}
}

func TestStdoutAlone(t *testing.T) {
	var stream strings.Builder
	r, _ := runScript(t, Command{Script: "echo out; echo err >&2; echo more", KeepStdout: true, Stdout: &stream})
	if want := "out\nmore\n"; r.Stdout != want || stream.String() != want {
		t.Errorf("kept %q, streamed %q, want %q for both", r.Stdout, stream.String(), want)
	}
	if r.StdoutCut {
		t.Error("standard output was not longer than MaxOutput, but StdoutCut is set")
	}
	// Two pipes cannot say which of out and err came first, so only the lines are compared.
	got := strings.Split(strings.TrimSuffix(r.Output, "\n"), "\n")
	slices.Sort(got)
	if want := []string{"err", "more", "out"}; !slices.Equal(got, want) {
		t.Errorf("output lines %q, want %q in some order", got, want)
	}
}

func TestStdoutIsNotKeptUnlessAsked(t *testing.T) {
	r, _ := runScript(t, Command{Script: "echo out"})
	if r.Stdout != "" || r.Output != "out\n" {
		t.Errorf("stdout %q, output %q; want stdout empty and output %q", r.Stdout, r.Output, "out\n")
	}
}

type countingWriter struct{ n int }

func (w *countingWriter) Write(p []byte) (int, error) {
	w.n += len(p)
	return len(p), nil
}

func TestStdoutStreamGetsEveryByte(t *testing.T) {
	var w countingWriter
	r, _ := runScript(t, Command{Script: bigScript, Stdout: &w})
	if !r.Passed() {
		t.Fatalf("exit %d, signal %q\n%s", r.Exit, r.Signal, r.Output)
	}
	if w.n != len(bigOutput()) {
		t.Errorf("the stream got %d bytes, want %d", w.n, len(bigOutput()))
	}
}

type failingWriter struct{ calls int }

func (w *failingWriter) Write([]byte) (int, error) {
	w.calls++
	return 0, errors.New("the reader stopped")
}

func TestStreamThatFailsDoesNotStopTheScript(t *testing.T) {
	var w failingWriter
	r, _ := runScript(t, Command{Script: "echo first; sleep 0.1; echo second; echo done >&2", Stdout: &w})
	if !r.Passed() {
		t.Fatalf("exit %d, signal %q\n%s", r.Exit, r.Signal, r.Output)
	}
	if w.calls != 1 {
		t.Errorf("Write was called %d times, want once: after an error the stream gets nothing more", w.calls)
	}
	for _, line := range []string{"first\n", "second\n", "done\n"} {
		if !strings.Contains(r.Output, line) {
			t.Errorf("output %q lacks %q", r.Output, line)
		}
	}
}

func TestStdinIsTheNullDevice(t *testing.T) {
	r, _ := runScript(t, Command{
		Script:  `cat; if read line; then echo "read a line"; else echo "nothing to read"; fi`,
		Timeout: 5 * time.Second,
	})
	if r.TimedOut || r.Output != "nothing to read\n" {
		t.Errorf("timed out %v, output %q; want %q at once", r.TimedOut, r.Output, "nothing to read\n")
	}
}

func TestCallerEnvironment(t *testing.T) {
	t.Setenv("SOUNDLINE_RUN_TEST", "from the caller")
	r, _ := runScript(t, Command{Script: `printf '%s\n' "$SOUNDLINE_RUN_TEST"`})
	if r.Output != "from the caller\n" {
		t.Errorf("output %q, want the caller's variable", r.Output)
	}
}

func TestRunsInTheFolder(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "marker.txt"), []byte("in the folder\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	r, _ := runScript(t, Command{Script: "cat marker.txt", Dir: dir})
	if r.Output != "in the folder\n" {
		t.Errorf("output %q: the script did not run in its folder", r.Output)
	}
}

func TestShellThatCannotStart(t *testing.T) {
	r, _ := runScript(t, Command{Script: "true", Dir: filepath.Join(t.TempDir(), "missing")})
	if r.StartErr == nil || !r.CannotRun() || r.Passed() || r.Exit != -1 {
		t.Errorf("start error %v, cannot run %v, passed %v, exit %d; want an error, true, false, -1",
			r.StartErr, r.CannotRun(), r.Passed(), r.Exit)
	}
}

func TestStatusesThatMeanCannotRun(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "not-executable.sh"), []byte("#!/bin/sh\necho hi\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		script    string
		exit      int
		cannotRun bool
	}{
		{"soundline-test-no-such-command", 127, true},
		{"./not-executable.sh", 126, true},
		{"exit 125", 125, false},
		{"exit 128", 128, false},
	}
	for _, tt := range tests {
		r, _ := runScript(t, Command{Script: tt.script, Dir: dir})
		if r.Exit != tt.exit || r.CannotRun() != tt.cannotRun {
			t.Errorf("%q: exit %d, cannot run %v; want %d, %v\n%s", tt.script, r.Exit, r.CannotRun(), tt.exit, tt.cannotRun, r.Output)
		}
	}
}

func TestTimeout(t *testing.T) {
	r, took := runScript(t, Command{Script: "echo started; sleep 30", Timeout: startTime})
	if !r.TimedOut || r.Interrupted || r.Passed() {
		t.Errorf("timed out %v, interrupted %v, passed %v; want true, false, false", r.TimedOut, r.Interrupted, r.Passed())
	}
	// Had SIGTERM not stopped sleep, Run would have sent SIGKILL WaitDelay after the timeout. Any
	// time below that proves the point and leaves a loaded machine room.
	if took >= startTime+WaitDelay {
		t.Errorf("Run took %v; SIGTERM should have stopped sleep at once, well before SIGKILL", took)
	}
	if r.Duration < startTime {
		t.Errorf("duration %v, want at least the timeout", r.Duration)
	}
	if r.Output != "started\n" {
		t.Errorf("output %q, want the output written before the timeout", r.Output)
	}
}

func TestInterruptedWhileRunning(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	time.AfterFunc(200*time.Millisecond, cancel)
	start := time.Now()
	r := Run(ctx, Command{Script: "sleep 30", Dir: t.TempDir(), Timeout: 10 * time.Second})
	if took := time.Since(start); took >= WaitDelay {
		t.Errorf("Run took %v; SIGTERM should have stopped sleep at once, well before SIGKILL", took)
	}
	if !r.Interrupted || r.TimedOut || r.Passed() {
		t.Errorf("interrupted %v, timed out %v, passed %v; want true, false, false", r.Interrupted, r.TimedOut, r.Passed())
	}
}

func TestInterruptedBeforeStart(t *testing.T) {
	dir := t.TempDir()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	r := Run(ctx, Command{Script: "touch ran", Dir: dir, Timeout: 10 * time.Second})
	if !r.Interrupted || r.Passed() || r.Exit != -1 {
		t.Errorf("interrupted %v, passed %v, exit %d; want true, false, -1", r.Interrupted, r.Passed(), r.Exit)
	}
	if _, err := os.Stat(filepath.Join(dir, "ran")); err == nil {
		t.Error("the script ran, though the context was cancelled before Run")
	}
}

func TestDuration(t *testing.T) {
	r, _ := runScript(t, Command{Script: "sleep 0.2"})
	if r.Duration < 200*time.Millisecond || r.Duration > 5*time.Second {
		t.Errorf("duration %v, want about 200ms", r.Duration)
	}
}

func TestOutputIsCutInTheMiddle(t *testing.T) {
	r, _ := runScript(t, Command{Script: bigScript})
	full := bigOutput()
	half := MaxOutput / 2
	// The first half ends inside a line, so a line break comes before the line that says what
	// was cut.
	want := full[:half] + "\n" + fmt.Sprintf("[soundline cut %d bytes here]", len(full)-MaxOutput) + "\n" + full[len(full)-half:]
	if r.Output != want {
		t.Errorf("output of %d bytes, starting %q and ending %q; want %d bytes, the first and last %d with a line between",
			len(r.Output), headOf(r.Output), tailOf(r.Output), len(want), half)
	}
}

func TestShortOutputIsNotCut(t *testing.T) {
	r, _ := runScript(t, Command{Script: `awk 'BEGIN { for (i = 0; i < 1000; i++) printf "line %06d\n", i }'`})
	if len(r.Output) != 12000 || strings.Contains(r.Output, "[soundline cut") {
		t.Errorf("output of %d bytes, want all 12000 bytes, uncut", len(r.Output))
	}
}

func TestFindSearchesEveryByte(t *testing.T) {
	r, _ := runScript(t, Command{Script: bigScript, Find: []string{"line 100000\n", "line 199999", "line 200000"}})
	if want := []bool{true, true, false}; !slices.Equal(r.Found, want) {
		t.Errorf("found %v, want %v", r.Found, want)
	}
	if strings.Contains(r.Output, "line 100000") {
		t.Error("line 100000 is in the kept output; the test needs it in the part that was cut")
	}
}

func TestFindAcrossWrites(t *testing.T) {
	for _, keep := range []bool{false, true} {
		r, _ := runScript(t, Command{
			Script:     `printf 'ab'; sleep 0.1; printf 'cd\n'`,
			Find:       []string{"bc", "abcd", "x", "d\n"},
			KeepStdout: keep,
		})
		if want := []bool{true, true, false, true}; !slices.Equal(r.Found, want) {
			t.Errorf("keep stdout %v: found %v, want %v", keep, r.Found, want)
		}
	}
}

func TestFindNothing(t *testing.T) {
	r, _ := runScript(t, Command{Script: "echo hi"})
	if len(r.Found) != 0 {
		t.Errorf("found %v, want an empty list when nothing is searched for", r.Found)
	}
}

func TestStdoutIsKeptUpToMaxOutput(t *testing.T) {
	r, _ := runScript(t, Command{Script: bigScript, KeepStdout: true})
	if !r.StdoutCut || r.Stdout != bigOutput()[:MaxOutput] {
		t.Errorf("stdout cut %v, %d bytes kept; want true and the first %d bytes", r.StdoutCut, len(r.Stdout), MaxOutput)
	}
}

func headOf(s string) string { return s[:min(len(s), 24)] }
func tailOf(s string) string { return s[max(0, len(s)-24):] }
