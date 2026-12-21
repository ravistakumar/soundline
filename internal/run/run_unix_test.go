//go:build unix

package run

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"
)

// TestMain lets the test binary stand in for a program that leaves the script's process group:
// with SOUNDLINE_RUN_HELPER=escape it moves to a process group of its own, writes its process ID
// to escaped.pid in the working folder, and sleeps with standard output still open.
func TestMain(m *testing.M) {
	if os.Getenv("SOUNDLINE_RUN_HELPER") == "escape" {
		if err := syscall.Setpgid(0, 0); err != nil {
			os.Exit(3)
		}
		if err := os.WriteFile("escaped.pid", []byte(strconv.Itoa(os.Getpid())+"\n"), 0o644); err != nil {
			os.Exit(4)
		}
		time.Sleep(30 * time.Second)
		os.Exit(0)
	}
	os.Exit(m.Run())
}

// alive reports whether the process pid is still running. A zombie, which has exited but has not
// been reaped yet, is not running.
func alive(pid int) bool {
	if err := syscall.Kill(pid, 0); errors.Is(err, syscall.ESRCH) {
		return false
	}
	if runtime.GOOS == "linux" {
		stat, err := os.ReadFile("/proc/" + strconv.Itoa(pid) + "/stat")
		if err != nil {
			return false
		}
		// The state follows the command name, which is in parentheses.
		if i := bytes.LastIndexByte(stat, ')'); i >= 0 && i+2 < len(stat) && stat[i+2] == 'Z' {
			return false
		}
	}
	return true
}

// waitGone fails the test unless the process pid stops within two seconds.
func waitGone(t *testing.T, pid int) {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for alive(pid) {
		if time.Now().After(deadline) {
			_ = syscall.Kill(pid, syscall.SIGKILL)
			t.Fatalf("process %d is still running", pid)
		}
		time.Sleep(10 * time.Millisecond)
	}
}

// firstPID returns the number on the first line of output.
func firstPID(t *testing.T, output string) int {
	t.Helper()
	line, _, _ := strings.Cut(output, "\n")
	pid, err := strconv.Atoi(strings.TrimSpace(line))
	if err != nil {
		t.Fatalf("the script did not print a process ID first: %q", output)
	}
	return pid
}

func TestSignal(t *testing.T) {
	for _, tt := range []struct{ script, signal string }{
		{"kill -KILL $$", "SIGKILL"},
		{"kill -TERM $$", "SIGTERM"},
		{"kill -SEGV $$", "SIGSEGV"},
	} {
		r, _ := runScript(t, Command{Script: tt.script})
		if r.Signal != tt.signal || r.Exit != -1 || r.Passed() || r.CannotRun() {
			t.Errorf("%q: signal %q, exit %d, passed %v, cannot run %v; want %q, -1, false, false",
				tt.script, r.Signal, r.Exit, r.Passed(), r.CannotRun(), tt.signal)
		}
		if r.TimedOut || r.Interrupted {
			t.Errorf("%q: timed out %v, interrupted %v: a signal the script sent itself is neither", tt.script, r.TimedOut, r.Interrupted)
		}
	}
}

// A shell whose own command was killed by a signal exits with 128 plus the signal's number; the
// shell itself was not stopped by a signal.
func TestChildKilledBySignalGivesAStatus(t *testing.T) {
	r, _ := runScript(t, Command{Script: "sleep 30 & kill -KILL $!; wait $!"})
	if r.Exit != 137 || r.Signal != "" {
		t.Errorf("exit %d, signal %q; want 137 and no signal", r.Exit, r.Signal)
	}
}

// This test and the others with the timeout startTime need the shell to have printed its line or
// set its trap before the timeout; startTime says why it is that long. What waits WaitDelay after
// the timeout takes at least startTime+WaitDelay, so that is the bound between the two cases.
func TestTimeoutStopsTheBackgroundChild(t *testing.T) {
	r, took := runScript(t, Command{Script: "sleep 30 & echo $!; sleep 30", Timeout: startTime})
	if !r.TimedOut {
		t.Errorf("timed out %v, want true", r.TimedOut)
	}
	// A child that held the pipe would keep run waiting WaitDelay after the timeout.
	if took >= startTime+WaitDelay {
		t.Errorf("Run took %v: the background child held the pipe after the timeout", took)
	}
	waitGone(t, firstPID(t, r.Output))
}

func TestShellExitStopsTheBackgroundChild(t *testing.T) {
	r, took := runScript(t, Command{Script: "sleep 30 & echo $!"})
	if !r.Passed() {
		t.Errorf("exit %d, signal %q, want exit 0", r.Exit, r.Signal)
	}
	// A child that held the pipe would keep run waiting WaitDelay after the shell exited.
	if took >= WaitDelay {
		t.Errorf("Run took %v: the background child was not stopped when the shell exited", took)
	}
	waitGone(t, firstPID(t, r.Output))
}

func TestKillWhenTermIsIgnored(t *testing.T) {
	r, took := runScript(t, Command{Script: "trap '' TERM; sleep 30 & echo $!; sleep 30", Timeout: startTime})
	if !r.TimedOut || r.Signal != "SIGKILL" {
		t.Errorf("timed out %v, signal %q; want true, SIGKILL", r.TimedOut, r.Signal)
	}
	if took < startTime+WaitDelay || took >= startTime+WaitDelay+10*time.Second {
		t.Errorf("Run took %v; want SIGKILL %v after SIGTERM, and a prompt return after it", took, WaitDelay)
	}
	waitGone(t, firstPID(t, r.Output))
}

// A program that leaves the script's process group cannot be stopped with it, and may hold the
// output open for as long as it runs. Run gives up on the output WaitDelay after the shell exits.
func TestEscapedChildCannotHoldRun(t *testing.T) {
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("SOUNDLINE_RUN_EXE", exe)
	dir := t.TempDir()
	script := `SOUNDLINE_RUN_HELPER=escape "$SOUNDLINE_RUN_EXE" &
while [ ! -s escaped.pid ]; do sleep 0.01; done
echo shell done`
	r, took := runScript(t, Command{Script: script, Dir: dir})
	data, err := os.ReadFile(filepath.Join(dir, "escaped.pid"))
	if err != nil {
		t.Fatalf("the helper did not start: %v\n%s", err, r.Output)
	}
	pid, err := strconv.Atoi(strings.TrimSpace(string(data)))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = syscall.Kill(pid, syscall.SIGKILL) })
	if !r.Passed() || r.Output != "shell done\n" {
		t.Errorf("exit %d, signal %q, output %q; want exit 0 and %q", r.Exit, r.Signal, r.Output, "shell done\n")
	}
	if took < WaitDelay-500*time.Millisecond || took >= WaitDelay+10*time.Second {
		t.Errorf("Run took %v; want about %v: it waits that long for the output, then gives up", took, WaitDelay)
	}
	if !alive(pid) {
		t.Error("the helper is gone; the test needs it to hold the output open")
	}
}

// A script that traps SIGTERM and exits 0 after its timeout still timed out: it did not finish in
// time, however it ended.
func TestTimeoutThenExitZero(t *testing.T) {
	r, took := runScript(t, Command{Script: "trap 'echo stopping; exit 0' TERM; sleep 30 & wait", Timeout: startTime})
	if !r.TimedOut || r.Passed() || r.Exit != 0 {
		t.Errorf("timed out %v, passed %v, exit %d; want true, false, 0", r.TimedOut, r.Passed(), r.Exit)
	}
	if took >= startTime+WaitDelay {
		t.Errorf("Run took %v: the background sleep held the pipe after the shell exited", took)
	}
	if r.Output != "stopping\n" {
		t.Errorf("output %q, want the trap's line", r.Output)
	}
}
