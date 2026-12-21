// Package run runs one shell script the way soundline check runs every command in a CLAIMS file:
// with /bin/sh -c, in a given folder, with the caller's environment and nothing on standard input,
// in a process group of its own, and with a timeout that stops every process in that group.
package run

import (
	"context"
	"errors"
	"io"
	"os"
	"os/exec"
	"sync"
	"sync/atomic"
	"time"
)

// Shell runs every script, as Shell -c SCRIPT.
const Shell = "/bin/sh"

// MaxOutput is the most output a Result keeps, in bytes: of standard output and standard error
// together, and of standard output alone.
const MaxOutput = 1 << 20

// WaitDelay is how long a script has to stop after SIGTERM before it is killed with SIGKILL. It is
// also how long Run waits, after the shell has exited, for a process that left the script's process
// group and still holds its output open.
const WaitDelay = 2 * time.Second

// Command is a script to run.
type Command struct {
	Script  string        // run as /bin/sh -c Script
	Dir     string        // the working folder
	Timeout time.Duration // how long the script may run; 0 for no limit but the context's

	// Find lists texts to look for in standard output and standard error together. Every byte
	// the script writes is searched, also the bytes that are cut from Result.Output.
	Find []string

	// Stdout, when not nil, is given standard output alone, as the script writes it. When a
	// Write returns an error, Stdout is given nothing more, and the script runs on.
	Stdout io.Writer

	// KeepStdout keeps standard output alone in Result.Stdout.
	KeepStdout bool
}

// Result is what a run gave.
type Result struct {
	// Output is standard output and standard error together. When neither Command.Stdout nor
	// Command.KeepStdout is set, both go through one pipe and keep the order the script wrote
	// them in; otherwise they come through two pipes, and a line on one may come before a line
	// written earlier on the other. When there were more than MaxOutput bytes, it holds the first
	// and the last MaxOutput/2 bytes, with a line between them that says how many bytes were cut.
	Output string
	// Stdout is standard output alone, its first MaxOutput bytes, when Command.KeepStdout is set.
	Stdout string
	// StdoutCut reports that standard output was longer than MaxOutput.
	StdoutCut bool
	// Found[i] reports whether Command.Find[i] occurred in the output.
	Found []bool
	// Exit is the shell's exit status, or -1 when the shell did not exit by itself (see Signal)
	// or did not start.
	Exit int
	// Signal names the signal that stopped the shell, such as "SIGKILL"; "" when none did.
	Signal string
	// TimedOut reports that the script ran past Command.Timeout and was stopped.
	TimedOut bool
	// Interrupted reports that the context was done before the script finished, for another
	// reason than the timeout, so the script was stopped or never started.
	Interrupted bool
	// StartErr says why the shell could not be started; nil when it started.
	StartErr error
	// Duration is how long Run took: for a script stopped at its timeout, never less than the
	// timeout.
	Duration time.Duration
}

// CannotRun reports whether the script could not run: the shell did not start, or it exited with
// status 126 (a command was found but could not be run) or 127 (a command was not found).
func (r *Result) CannotRun() bool {
	return r.StartErr != nil || r.Exit == 126 || r.Exit == 127
}

// Passed reports whether the shell exited 0 by itself, within its time.
func (r *Result) Passed() bool {
	return r.Exit == 0 && r.Signal == "" && !r.TimedOut && !r.Interrupted && r.StartErr == nil
}

// errTimedOut is the cause of the context of a script that ran past its timeout.
var errTimedOut = errors.New("the script ran past its timeout")

// Run runs c and returns what it gave.
//
// The script runs in a process group of its own. When it runs past c.Timeout, or ctx is done,
// the group gets SIGTERM, and the shell SIGKILL WaitDelay later if it is still running. Once the
// shell has exited, whatever is left of its group is killed with SIGKILL, so Run returns only when
// every process the script started and left in its group is stopped. A process that left the
// group can hold the output open for at most WaitDelay after the shell exits.
func Run(ctx context.Context, c Command) Result {
	if ctx.Err() != nil {
		return Result{Exit: -1, Interrupted: true, Found: make([]bool, len(c.Find))}
	}
	// The clock starts before the timeout's, so that the Duration of a script that was stopped at
	// its timeout is never shorter than the timeout.
	start := time.Now()
	runCtx, cancel := ctx, context.CancelFunc(func() {})
	if c.Timeout > 0 {
		runCtx, cancel = context.WithTimeoutCause(ctx, c.Timeout, errTimedOut)
	}
	defer cancel()

	out := newOutput(c)
	cmd := exec.CommandContext(runCtx, Shell, "-c", c.Script)
	cmd.Dir = c.Dir
	cmd.WaitDelay = WaitDelay
	ownProcessGroup(cmd)
	var stopped atomic.Bool // set when the timeout or ctx stopped the script
	cmd.Cancel = func() error {
		stopped.Store(true)
		return terminate(cmd)
	}

	var p pipes
	if err := p.open(cmd, out); err != nil {
		res := out.result()
		res.Exit, res.StartErr = -1, err
		return res
	}
	if err := cmd.Start(); err != nil {
		p.closeAll()
		res := out.result()
		res.Exit, res.Duration = -1, time.Since(start)
		switch {
		case context.Cause(runCtx) == errTimedOut:
			res.TimedOut = true
		case runCtx.Err() != nil:
			res.Interrupted = true
		default:
			res.StartErr = err
		}
		return res
	}
	p.start()
	_ = cmd.Wait() // the outcome is read from cmd.ProcessState below
	killProcessGroup(cmd)
	p.wait(WaitDelay)

	res := out.result()
	res.Duration = time.Since(start)
	res.Exit = cmd.ProcessState.ExitCode()
	res.Signal = signalOf(cmd.ProcessState)
	if stopped.Load() {
		if context.Cause(runCtx) == errTimedOut {
			res.TimedOut = true
		} else {
			res.Interrupted = true
		}
	}
	return res
}

// pipes carries the script's output to an output. The shell gets the write ends as files of its
// own, so that cmd.Wait returns as soon as the shell exits, even while a process it started still
// holds them; Run reads the read ends itself.
type pipes struct {
	read, write []*os.File
	sinks       []func([]byte)
	wg          sync.WaitGroup
}

// open makes one pipe for standard output and standard error together, or two when standard
// output is needed alone, and hands the write ends to cmd.
func (p *pipes) open(cmd *exec.Cmd, out *output) error {
	add := func(sink func([]byte)) (*os.File, error) {
		r, w, err := os.Pipe()
		if err != nil {
			p.closeAll()
			return nil, err
		}
		p.read, p.write, p.sinks = append(p.read, r), append(p.write, w), append(p.sinks, sink)
		return w, nil
	}
	if !out.separate() {
		w, err := add(out.both)
		cmd.Stdout, cmd.Stderr = w, w
		return err
	}
	stdout, err := add(out.stdoutOnly)
	if err != nil {
		return err
	}
	stderr, err := add(out.both)
	cmd.Stdout, cmd.Stderr = stdout, stderr
	return err
}

// start closes this process's copies of the write ends, which the shell now holds, and starts
// reading the read ends.
func (p *pipes) start() {
	for _, w := range p.write {
		_ = w.Close()
	}
	for i, r := range p.read {
		p.wg.Add(1)
		go func() {
			defer p.wg.Done()
			pump(r, p.sinks[i])
		}()
	}
}

// wait waits until every pipe is read to its end, but no longer than delay: then a process that
// left the script's process group still holds a write end, and the reading stops.
func (p *pipes) wait(delay time.Duration) {
	done := make(chan struct{})
	go func() {
		p.wg.Wait()
		close(done)
	}()
	timer := time.NewTimer(delay)
	defer timer.Stop()
	select {
	case <-done:
	case <-timer.C:
		for _, r := range p.read {
			if err := r.SetReadDeadline(time.Now()); err != nil {
				_ = r.Close()
			}
		}
		<-done
	}
	for _, r := range p.read {
		_ = r.Close()
	}
}

func (p *pipes) closeAll() {
	for _, f := range append(p.read, p.write...) {
		_ = f.Close()
	}
}

// pump reads r until its end, or until reading fails, and gives each piece to sink.
func pump(r io.Reader, sink func([]byte)) {
	buf := make([]byte, 32*1024)
	for {
		n, err := r.Read(buf)
		if n > 0 {
			sink(buf[:n])
		}
		if err != nil {
			return
		}
	}
}
