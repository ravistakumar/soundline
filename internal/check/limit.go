package check

import (
	"fmt"
	"strings"

	"github.com/ravistakumar/soundline/internal/claims"
	"github.com/ravistakumar/soundline/internal/run"
)

// The exit statuses a limit's case may end with when its exit key is not set. 126 and 127 mean
// that a command could not run, and statuses above 128 usually that a signal stopped one.
const (
	lowestFailure  = 1
	highestFailure = 125
)

// checkLimit checks a limit: its case must still fail, for the reason the limit names.
func (c *checker) checkLimit(e *claims.Entry) {
	res, ok := c.command(e, run.Command{Find: e.FailsWith})
	if !ok {
		return
	}
	where := c.runWhere(e)
	if res.Passed() {
		c.fail(e, where, res, CodeLimitPassed,
			"the case passed: the limit no longer holds; make sure the change that made it pass is wanted, then delete the limit and its case", "")
		return
	}
	var reasons []string
	switch {
	case res.Signal != "":
		reasons = append(reasons, "it was stopped by signal "+res.Signal)
	case e.Exit != 0 && res.Exit != e.Exit:
		reasons = append(reasons, fmt.Sprintf("it exited %d, not %d", res.Exit, e.Exit))
	case e.Exit == 0 && (res.Exit < lowestFailure || res.Exit > highestFailure):
		reason := fmt.Sprintf("it exited %d, not %d to %d", res.Exit, lowestFailure, highestFailure)
		if res.Exit > 128 {
			reason += " (a status above 128 usually means that a signal stopped a command)"
		}
		reasons = append(reasons, reason)
	}
	if lacks := missing(e.FailsWith, res.Found); len(lacks) > 0 {
		reasons = append(reasons, "its output lacks "+quoteAll(lacks))
	}
	if len(reasons) > 0 {
		detail := tail(res.Output)
		c.fail(e, where, res, CodeLimitReason,
			"the case failed for another reason than the limit names: "+strings.Join(reasons, ", and ")+
				"; fix the case so that it shows the limit again, or change the limit if its reason changed"+seeOutput(detail),
			detail)
		return
	}
	message := "still fails"
	if len(e.FailsWith) > 0 {
		message += ", with " + quote(e.FailsWith[0])
	}
	c.pass(e, where, res, message)
}
