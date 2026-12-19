package check

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"

	"github.com/ravistakumar/soundline/internal/claims"
	"github.com/ravistakumar/soundline/internal/page"
	"github.com/ravistakumar/soundline/internal/run"
)

// KindOnly is the kind of the result for an ID that Options.Only names but the file does not
// have.
const KindOnly = "only"

// renderPage is page.Render; tests stand in for it.
var renderPage = page.Render

// Run runs every check of f, which must have been parsed without problems, and returns the
// report. It runs the commands one at a time in file order, and stops early only when ctx is
// cancelled. The order of Report.Results is: every entry that is not a skip, in file order; then
// the skips in file order, followed by each skipped test that no skip names, sorted by name; then
// trusted (in file order), limits-doc, and page.
//
// An assumed claim gives no result: nothing checks it. When Options.Only names an ID that is not
// a claim, limit, count or suite of f, Run runs nothing and reports each such ID as a failed
// result of kind KindOnly. When ctx is cancelled, the command that was running is stopped with its
// process group, its entry fails with CodeInterrupted, and nothing after it runs: a check that was
// interrupted is never OK.
func Run(ctx context.Context, f *claims.File, opts Options) *Report {
	c := &checker{
		ctx:    ctx,
		f:      f,
		opts:   opts,
		report: &Report{File: f.Path, Partial: len(opts.Only) > 0},
	}
	c.run()
	return c.report
}

// checker is one run of Run.
type checker struct {
	ctx    context.Context
	f      *claims.File
	opts   Options
	report *Report

	chosen  map[string]bool // the IDs Options.Only names; nil when every entry runs
	stopped bool            // ctx was cancelled: nothing more runs

	suites suiteRuns
}

func (c *checker) run() {
	if !c.choose() {
		return
	}
	for _, e := range c.f.Entries {
		if e.Kind == claims.KindSkip || (c.chosen != nil && !c.chosen[e.ID]) {
			continue
		}
		switch e.Kind {
		case claims.KindClaim:
			switch {
			case e.Level.Runs():
				c.checkCommandClaim(e)
			case e.Level == claims.LevelRead:
				c.checkReadClaim(e)
			case e.Level == claims.LevelArgued:
				c.checkArguedClaim(e)
			}
			// An assumed claim is taken as given: nothing checks it, so it gives no result.
		case claims.KindLimit:
			c.checkLimit(e)
		case claims.KindCount:
			c.checkCount(e)
		case claims.KindSuite:
			c.checkSuite(e)
		}
		if c.stopped {
			return
		}
	}
	c.checkSkips()
	if c.chosen != nil {
		return
	}
	c.checkTrusted()
	c.checkLimitsDoc()
	c.checkPage()
}

// choose reads Options.Only. It reports each ID that is not a claim, limit, count or suite, and
// returns false when there was one: then nothing runs.
func (c *checker) choose() bool {
	if len(c.opts.Only) == 0 {
		return true
	}
	c.chosen = make(map[string]bool)
	var unknown []Result
	for _, id := range c.opts.Only {
		e := c.f.Lookup(id)
		switch {
		case e == nil:
			unknown = append(unknown, Result{Kind: KindOnly, ID: id, Status: Failed, Code: CodeUnknownID,
				Message: "no claim, limit, count or suite has this ID; check its spelling against CLAIMS"})
		case e.Kind == claims.KindSkip:
			unknown = append(unknown, Result{Kind: KindOnly, ID: id, Status: Failed, Code: CodeUnknownID,
				Message: "is a skip, and only claims, limits, counts and suites can be chosen; choose the suite that runs the test"})
		default:
			c.chosen[id] = true
		}
	}
	for _, r := range unknown {
		c.add(r)
	}
	return len(unknown) == 0
}

// add appends r to the report and passes it to Options.Progress.
func (c *checker) add(r Result) {
	c.report.Results = append(c.report.Results, r)
	if c.opts.Progress != nil {
		c.opts.Progress(r)
	}
}

// pass adds an ok result for e.
func (c *checker) pass(e *claims.Entry, where string, res run.Result, message string) {
	c.add(Result{Kind: string(e.Kind), ID: e.ID, Status: OK, Message: message, Where: where, Duration: res.Duration})
}

// fail adds a failed result for e.
func (c *checker) fail(e *claims.Entry, where string, res run.Result, code, message, detail string) {
	c.add(Result{Kind: string(e.Kind), ID: e.ID, Status: Failed, Code: code, Message: message, Detail: detail,
		Where: where, Duration: res.Duration})
}

// command runs e's script with the file's folder and e's timeout, and returns what it gave. ok is
// false when the script did not end by itself: it ran past its timeout, could not run, or soundline
// was interrupted. Then the failed result is added already.
func (c *checker) command(e *claims.Entry, cmd run.Command) (res run.Result, ok bool) {
	where := c.runWhere(e)
	if c.ctx.Err() != nil {
		c.stopped = true
		c.fail(e, where, res, CodeInterrupted, "was not run, because soundline was interrupted; run check again", "")
		return res, false
	}
	cmd.Script, cmd.Dir, cmd.Timeout = e.Run, c.f.Dir, c.f.TimeoutFor(e)
	res = run.Run(c.ctx, cmd)
	switch {
	case res.Interrupted:
		c.stopped = true
		c.fail(e, where, res, CodeInterrupted,
			"was stopped before it finished, because soundline was interrupted; run check again", tail(res.Output))
	case res.TimedOut:
		c.fail(e, where, res, CodeTimeout, fmt.Sprintf(
			"ran past its timeout of %s and was stopped, with its process group; find out why it is slow or hangs, and give it a longer timeout only if it needs one",
			formatTimeout(cmd.Timeout)), tail(res.Output))
	case res.CannotRun():
		c.fail(e, where, res, CodeCannotRun, cannotRun(res), tail(res.Output))
	default:
		return res, true
	}
	return res, false
}

// cannotRun says why a script could not run.
func cannotRun(res run.Result) string {
	switch {
	case res.StartErr != nil:
		return fmt.Sprintf("could not run: %s did not start (%v)", run.Shell, res.StartErr)
	case res.Exit == 127:
		return "could not run: exited 127, the shell's status for a command it did not find; install the program, or correct its name"
	default:
		return "could not run: exited 126, the shell's status for a command it found but could not run; check that the file is executable"
	}
}

// ended says how a script that did not pass ended: "exited 1" or "was stopped by signal SIGSEGV".
func ended(res run.Result) string {
	if res.Signal != "" {
		return "was stopped by signal " + res.Signal
	}
	return "exited " + strconv.Itoa(res.Exit)
}

// name is the CLAIMS file's name in a Where.
func (c *checker) name() string {
	if c.f.Name != "" {
		return c.f.Name
	}
	return "CLAIMS"
}

// at returns "PATH:LINE", or "" when line is not known.
func at(path string, line int) string {
	if line <= 0 {
		return ""
	}
	return path + ":" + strconv.Itoa(line)
}

// claimsAt returns the Where of a line of the CLAIMS file.
func (c *checker) claimsAt(line int) string { return at(c.name(), line) }

// runWhere returns the Where of an entry that runs a command: its run key's line, or its
// heading's.
func (c *checker) runWhere(e *claims.Entry) string {
	if e.RunLine > 0 {
		return c.claimsAt(e.RunLine)
	}
	return c.claimsAt(e.Line)
}

// path returns the path of a file named in CLAIMS, which is relative to its folder.
func (c *checker) path(rel string) string { return filepath.Join(c.f.Dir, filepath.FromSlash(rel)) }

// readDoc reads a document named in CLAIMS. Its error says what is wrong in a few words, without
// the folder: "does not exist", or "could not be read: REASON".
func (c *checker) readDoc(rel string) ([]byte, error) {
	data, err := os.ReadFile(c.path(rel))
	if err != nil {
		return nil, fileError(err)
	}
	return data, nil
}

// errDoesNotExist is the error of readDoc for a document that does not exist.
var errDoesNotExist = errors.New("does not exist")

// fileError turns an error from the os package into a few words without the path: "does not
// exist", or "could not be read: REASON".
func fileError(err error) error {
	if errors.Is(err, os.ErrNotExist) {
		return errDoesNotExist
	}
	var pe *os.PathError
	if errors.As(err, &pe) {
		err = pe.Err
	}
	return fmt.Errorf("could not be read: %w", err)
}
