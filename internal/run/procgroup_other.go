//go:build !unix

package run

import (
	"os"
	"os/exec"
)

// soundline supports macOS and Linux. Elsewhere it compiles, but a script has no process group of
// its own: a timeout stops the shell alone, and no signal is named.

func ownProcessGroup(*exec.Cmd) {}

func terminate(cmd *exec.Cmd) error { return cmd.Process.Kill() }

func killProcessGroup(*exec.Cmd) {}

func signalOf(*os.ProcessState) string { return "" }
