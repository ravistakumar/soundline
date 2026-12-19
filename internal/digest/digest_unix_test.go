//go:build unix

package digest

import (
	"path/filepath"
	"syscall"
	"testing"
)

func TestOtherFileTypesAreSkipped(t *testing.T) {
	dir := makeTree(t)
	if err := syscall.Mkfifo(filepath.Join(dir, "x", "pipe"), 0o644); err != nil {
		t.Skipf("cannot make a named pipe here: %v", err)
	}
	// Inside a named folder, the pipe is left out (and never opened, which would block).
	if got := mustFiles(t, dir, "x", "a.txt", "x.txt", "x-y.txt"); got != knownAnswer {
		t.Errorf("Files with a named pipe in x = %s, want %s", got, knownAnswer)
	}
	// Named on its own, it stands for nothing.
	if got := mustFiles(t, dir, "x/pipe"); got != emptyDigest {
		t.Errorf("Files(x/pipe) = %s, want the digest of no bytes", got)
	}
}
