package check

import (
	"errors"
	"fmt"
	"io"
	"os"
	"slices"
	"strings"
	"time"

	"github.com/ravistakumar/soundline/internal/claims"
	"github.com/ravistakumar/soundline/internal/run"
	"github.com/ravistakumar/soundline/internal/suite"
)

// reportSlack is how much older than the run a report may look and still count as written by it,
// for file systems whose clocks are coarse.
const reportSlack = time.Second

// suiteRuns is what the suites that ran showed.
type suiteRuns struct {
	ran     int  // suites that ran, whatever their outcome
	failed  bool // a suite failed, so no skip gives a result
	skipped []*skippedTest
	byFull  map[string]*skippedTest
}

// skippedTest is a test that one or more suites skipped, known by its full name.
type skippedTest struct {
	full   string
	names  []string        // every name the suites gave it, in the order seen
	suites []*claims.Entry // in file order
}

// name is the name that a skipped test with no skip is reported under: its shortest name, the
// first in byte order among the shortest, so that the order of the suites does not matter.
func (st *skippedTest) name() string {
	best := st.names[0]
	for _, n := range st.names[1:] {
		if len(n) < len(best) || (len(n) == len(best) && n < best) {
			best = n
		}
	}
	return best
}

// isNamed reports whether a skip named id names this test: by its full name or any of its names.
func (st *skippedTest) isNamed(id string) bool {
	return st.full == id || slices.Contains(st.names, id)
}

// add records the tests that the suite e skipped.
func (s *suiteRuns) add(e *claims.Entry, tests []suite.Test) {
	if s.byFull == nil {
		s.byFull = make(map[string]*skippedTest)
	}
	for _, t := range tests {
		st := s.byFull[t.Full]
		if st == nil {
			st = &skippedTest{full: t.Full}
			s.byFull[t.Full] = st
			s.skipped = append(s.skipped, st)
		}
		if !slices.Contains(st.names, t.Name) {
			st.names = append(st.names, t.Name)
		}
		if !slices.Contains(st.suites, e) {
			st.suites = append(st.suites, e)
		}
	}
}

// checkSuite checks a suite: its command must exit 0, its results must be readable, and in a
// go-test-json or junit-xml suite some test must have passed or failed. It records the tests the
// suite skipped, for checkSkips.
func (c *checker) checkSuite(e *claims.Entry) {
	fromReport := e.Format == claims.FormatJUnitXML && e.Report != ""
	var cmd run.Command
	var stream *resultStream
	if !fromReport {
		stream = startReading(e.Format)
		cmd.Stdout = stream
	}
	var before os.FileInfo // the report as it was before the run; nil when there was none
	if fromReport {
		before, _ = os.Stat(c.path(e.Report))
	}
	started := time.Now()
	res, ok := c.command(e, cmd)
	var results suite.Results
	var readErr error
	var failed []string // the tests the results record as failed
	if stream != nil {
		results, readErr, failed = stream.finish()
	}
	c.suites.ran++
	if !ok {
		c.suites.failed = true
		return
	}
	where := c.runWhere(e)
	if !res.Passed() {
		c.suites.failed = true
		detail := tail(res.Output)
		c.fail(e, where, res, CodeSuiteFailed,
			ended(res)+", so tests failed or did not run; fix them"+seeOutput(detail), detail)
		return
	}
	if fromReport {
		var problem string
		if results, failed, problem = c.readReport(e, before, started); problem != "" {
			c.suites.failed = true
			c.fail(e, where, res, CodeSuiteOutput, problem, tail(res.Output))
			return
		}
	}
	if readErr != nil {
		c.suites.failed = true
		c.fail(e, where, res, CodeSuiteOutput, fmt.Sprintf(
			"could not read the results as %s: %v; make sure the command prints them in that format", e.Format, readErr),
			tail(res.Output))
		return
	}
	if len(failed) > 0 {
		c.suites.failed = true
		c.fail(e, where, res, CodeSuiteFailed, fmt.Sprintf(
			"exited 0, but its results record %s: %s; fix them, and make the command exit non-zero when a test fails (a pipe such as | tee hides the status)",
			plural(len(failed), "failure", "failures"), failedList(failed)), tail(res.Output))
		return
	}
	if e.Format != claims.FormatLines && results.Ran == 0 {
		c.suites.failed = true
		c.fail(e, where, res, CodeSuiteEmpty,
			"no test passed or failed, so the run tested nothing; make sure the command runs the tests", tail(res.Output))
		return
	}
	c.suites.add(e, results.Skipped)
	c.pass(e, where, res, suiteMessage(e.Format, results))
}

// failedList quotes the first five failed tests, and says how many more there are.
func failedList(failed []string) string {
	const most = 5
	if len(failed) <= most {
		return quoteAll(failed)
	}
	return quoteAll(failed[:most]) + fmt.Sprintf(" and %d more", len(failed)-most)
}

// suiteMessage says what a suite that held showed.
func suiteMessage(format claims.SuiteFormat, results suite.Results) string {
	skipped := len(results.Skipped)
	if format == claims.FormatLines {
		if skipped == 0 {
			return "listed no skipped tests"
		}
		return "listed " + plural(skipped, "skipped test", "skipped tests")
	}
	ran := plural(results.Ran, "test ran", "tests ran")
	if skipped == 0 {
		return ran + ", none skipped"
	}
	return fmt.Sprintf("%s, %d skipped", ran, skipped)
}

func readerFor(format claims.SuiteFormat) func(io.Reader) (suite.Results, error) {
	switch format {
	case claims.FormatGoTestJSON:
		return suite.ReadGoTestJSON
	case claims.FormatJUnitXML:
		return suite.ReadJUnitXML
	}
	return suite.ReadLines
}

// readReport reads the JUnit report of the suite e, which the run that started at started must
// have written. before is the report as it was before the run, or nil. problem says what is wrong
// when the run did not write it, or when the report cannot be read.
func (c *checker) readReport(e *claims.Entry, before os.FileInfo, started time.Time) (results suite.Results, failed []string, problem string) {
	file, err := os.Open(c.path(e.Report))
	if errors.Is(err, os.ErrNotExist) {
		return results, nil, fmt.Sprintf("the report %s was not written by this run: it does not exist; make the command write it there", e.Report)
	}
	if err != nil {
		return results, nil, fmt.Sprintf("the report %s %v; make it readable", e.Report, fileError(err))
	}
	defer file.Close()
	info, err := file.Stat()
	if err != nil {
		return results, nil, fmt.Sprintf("the report %s %v; make it readable", e.Report, fileError(err))
	}
	if info.ModTime().Before(started.Add(-reportSlack)) {
		return results, nil, fmt.Sprintf("the report %s was not written by this run: it is older than the run; make the command write it on every run", e.Report)
	}
	if before != nil && os.SameFile(before, info) && before.Size() == info.Size() && before.ModTime().Equal(info.ModTime()) {
		return results, nil, fmt.Sprintf("the report %s was not written by this run: it is the file that was there before the run, unchanged; make the command write it on every run", e.Report)
	}
	if results, err = suite.ReadJUnitXML(file); err != nil {
		return results, nil, fmt.Sprintf("could not read the report %s as junit-xml: %v; make the command write JUnit XML there", e.Report, err)
	}
	if _, err := file.Seek(0, io.SeekStart); err != nil {
		return results, nil, fmt.Sprintf("the report %s %v; make it readable", e.Report, fileError(err))
	}
	return results, junitFailures(file), ""
}

// resultStream reads a suite's standard output while the command writes it, so that it need not
// be held whole: E4's reader for the results, and check's own reader for the failed tests.
type resultStream struct {
	results  *background
	failures *background // nil when the format records no outcomes

	read   suite.Results
	err    error
	failed []string
}

// errReadEnough is what a write gets once every reader has stopped reading.
var errReadEnough = errors.New("the results are read")

func startReading(format claims.SuiteFormat) *resultStream {
	s := &resultStream{}
	read := readerFor(format)
	s.results = inBackground(func(r io.Reader) { s.read, s.err = read(r) })
	if fail := failuresOf(format); fail != nil {
		s.failures = inBackground(func(r io.Reader) { s.failed = fail(r) })
	}
	return s
}

// Write gives p to each reader that still reads. It fails only when none does, so that run gives
// the stream nothing more while the command runs on.
func (s *resultStream) Write(p []byte) (int, error) {
	live := s.results.write(p)
	if s.failures != nil && s.failures.write(p) {
		live = true
	}
	if !live {
		return 0, errReadEnough
	}
	return len(p), nil
}

// finish ends the stream and returns what the readers read.
func (s *resultStream) finish() (suite.Results, error, []string) {
	s.results.finish()
	if s.failures != nil {
		s.failures.finish()
	}
	return s.read, s.err, s.failed
}

// background is a reader running in its own goroutine, fed through a pipe.
type background struct {
	w    *io.PipeWriter
	done chan struct{}
	dead bool // the reader stopped early; it gets nothing more
}

func inBackground(read func(io.Reader)) *background {
	r, w := io.Pipe()
	b := &background{w: w, done: make(chan struct{})}
	go func() {
		defer close(b.done)
		read(r)
		// A reader that stops early, at an error, wants nothing more: later writes fail at once.
		_ = r.CloseWithError(errReadEnough)
	}()
	return b
}

// write gives p to the reader, and reports whether it still reads.
func (b *background) write(p []byte) bool {
	if b.dead {
		return false
	}
	if _, err := b.w.Write(p); err != nil {
		b.dead = true
	}
	return !b.dead
}

func (b *background) finish() {
	_ = b.w.Close()
	<-b.done
}

// checkSkips checks each skip against the tests the suites skipped, then reports each skipped
// test that no skip names. It gives no result unless some suite ran, and none failed.
func (c *checker) checkSkips() {
	if c.suites.ran == 0 || c.suites.failed {
		return
	}
	// With Options.Only, a suite that did not run might have skipped the test of a skip.
	everySuiteRan := c.suites.ran == len(c.f.Of(claims.KindSuite))
	named := make(map[*skippedTest]bool)
	for _, e := range c.f.Of(claims.KindSkip) {
		var by []*claims.Entry
		for _, st := range c.suites.skipped {
			if st.isNamed(e.ID) {
				named[st] = true
				by = mergeSuites(by, st.suites)
			}
		}
		where := c.claimsAt(e.Line)
		switch {
		case len(by) > 0:
			c.pass(e, where, run.Result{}, "skipped ("+suiteList(by)+")")
		case e.Optional && everySuiteRan:
			c.pass(e, where, run.Result{}, "not skipped on this run, which an optional skip allows")
		case everySuiteRan:
			c.fail(e, where, run.Result{}, CodeSkipStale,
				"no suite skipped this test; if it runs now, delete its skip (if it was renamed, correct the name)", "")
		}
	}

	unnamed := make(map[string][]*skippedTest)
	var names []string
	for _, st := range c.suites.skipped {
		if named[st] {
			continue
		}
		name := st.name()
		if unnamed[name] == nil {
			names = append(names, name)
		}
		unnamed[name] = append(unnamed[name], st)
	}
	slices.Sort(names)
	for _, name := range names {
		var by []*claims.Entry
		var full []string
		for _, st := range unnamed[name] {
			by = mergeSuites(by, st.suites)
			if st.full != name {
				full = append(full, st.full)
			}
		}
		slices.Sort(full)
		c.add(Result{Kind: string(claims.KindSkip), ID: name, Status: Failed, Code: CodeSkipNoEntry,
			Message: "skipped by " + suiteList(by) + ", but no skip names it; make it run, or add a skip that says why it cannot",
			Detail:  strings.Join(full, "\n"), Where: c.runWhere(by[0])})
	}
}

// mergeSuites adds the suites of more to by, keeping file order and each suite once.
func mergeSuites(by, more []*claims.Entry) []*claims.Entry {
	for _, e := range more {
		if !slices.Contains(by, e) {
			by = append(by, e)
		}
	}
	slices.SortFunc(by, func(a, b *claims.Entry) int { return a.Line - b.Line })
	return by
}

// suiteList names suites: "suite go", or "suites go and py".
func suiteList(suites []*claims.Entry) string {
	ids := make([]string, len(suites))
	for i, e := range suites {
		ids[i] = e.ID
	}
	if len(ids) == 1 {
		return "suite " + ids[0]
	}
	return "suites " + andList(ids)
}
