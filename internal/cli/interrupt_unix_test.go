//go:build unix

package cli

import (
	"bytes"
	"os"
	"path/filepath"
	"regexp"
	"syscall"
	"testing"
	"time"
)

// TestCheckInterrupted: Ctrl-C stops check. The entry that was running fails, nothing after it
// runs, the last line says that not every check ran, and the exit status is 2.
func TestCheckInterrupted(t *testing.T) {
	code, out, errOut, dir := interruptCheck(t)
	if code != 2 || errOut != "" {
		t.Errorf("exit %d, want 2; stderr %q", code, errOut)
	}
	// Whatever its code (E-TIMEOUT today; E2 may give the stop a code of its own), the entry that
	// was running fails.
	if !regexp.MustCompile(`(?m)^FAIL  claim waits: .* \[E-[A-Z0-9-]+\]$`).MatchString(out) {
		t.Errorf("the entry that was running did not fail with a code:\n%s", out)
	}
	if last := finalLine(out); last != "soundline: FAILED: stopped before every check ran" {
		t.Errorf("last line %q", last)
	}
	if _, err := os.Stat(filepath.Join(dir, "ran-after")); err == nil {
		t.Error("check ran an entry after the interrupt")
	}
}

// TestCheckInterruptedJSON: after an interrupt, the JSON report says ok false and partial true.
func TestCheckInterruptedJSON(t *testing.T) {
	code, out, _, _ := interruptCheck(t, "--json")
	got := oneJSONObject(t, out)
	if code != 2 || got["ok"] != false || got["partial"] != true {
		t.Errorf("exit %d, ok %v, partial %v", code, got["ok"], got["partial"])
	}
}

// interruptCheck runs check with extra arguments on a CLAIMS file whose first command waits, and
// interrupts it once that command has started.
func interruptCheck(t *testing.T, extra ...string) (code int, stdout, stderr, dir string) {
	t.Helper()
	dir = t.TempDir()
	file := filepath.Join(dir, "CLAIMS")
	writeFile(t, file, "format: 1\n\n"+
		"== claim waits\nsays: The claim waits to be stopped.\nlevel: tested\nrun: touch started; sleep 30\n\n"+
		"== claim after\nsays: Nothing runs after the stop.\nlevel: tested\nrun: touch ran-after\n")
	var out, errOut bytes.Buffer
	done := make(chan int, 1)
	go func() { done <- Main(append([]string{"check", "--file", file}, extra...), &out, &errOut) }()

	// The interrupt goes to this test's own process once the first command runs: check catches it
	// from then on.
	for deadline := time.Now().Add(20 * time.Second); ; time.Sleep(10 * time.Millisecond) {
		if _, err := os.Stat(filepath.Join(dir, "started")); err == nil {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("the first command did not start")
		}
	}
	if err := syscall.Kill(os.Getpid(), syscall.SIGINT); err != nil {
		t.Fatal(err)
	}
	select {
	case code = <-done:
	case <-time.After(20 * time.Second):
		t.Fatal("check did not stop after the interrupt")
	}
	return code, out.String(), errOut.String(), dir
}
