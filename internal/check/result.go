// Package check runs the checks of a CLAIMS file: it runs every command, reads every document
// the file names, and reports one Result per check. docs/format.md says what each check means;
// docs/checks.md lists every code.
package check

import "time"

// Status is a check's outcome.
type Status string

// The outcomes.
const (
	OK     Status = "ok"
	Failed Status = "failed"
)

// The kinds of check that are not entries of the file.
const (
	KindTrusted   = "trusted"
	KindLimitsDoc = "limits-doc"
	KindPage      = "page"
)

// Result is the outcome of one check.
type Result struct {
	// Kind is an entry's kind ("claim", "limit", "count", "suite", "skip"), or KindTrusted,
	// KindLimitsDoc or KindPage.
	Kind string
	// ID is the entry's ID or the skipped test's name. For KindTrusted it is the path, for
	// KindLimitsDoc the "FILE#ANCHOR" value, for KindPage the page's path.
	ID     string
	Status Status
	// Code is one of the codes in codes.go when Status is Failed, and "" otherwise.
	Code string
	// Message says what held, or what is wrong and what to do, in one line with no line break.
	Message string
	// Detail is more about a failure, such as the tail of a command's output. It may hold
	// several lines; "" when there is nothing more.
	Detail string
	// Where is "FILE:LINE" for the place that matters most, in the CLAIMS file or a document,
	// or "" when there is none.
	Where string
	// Duration is how long the entry's command ran, 0 when nothing ran.
	Duration time.Duration
}

// Report is the outcome of a check of a whole file.
type Report struct {
	File    string // the CLAIMS file's path as it was given
	Results []Result
	// Partial is true when Options.Only chose some entries, so not every check ran.
	Partial bool
}

// Failed returns the number of results that failed.
func (r *Report) Failed() int {
	n := 0
	for _, res := range r.Results {
		if res.Status == Failed {
			n++
		}
	}
	return n
}

// OK reports whether at least one check ran and none failed.
func (r *Report) OK() bool { return len(r.Results) > 0 && r.Failed() == 0 }

// Options change what Run does.
type Options struct {
	// Only, when not empty, names the claims, limits, counts and suites to run (by ID). Skips
	// are checked only when at least one suite runs; the file's own checks (trusted,
	// limits-doc, page) are not run. Run reports an unknown ID as a failed result.
	Only []string
	// Progress, when not nil, is called with each result as soon as it is known, in the order
	// of Report.Results.
	Progress func(Result)
}
