package check

import (
	"fmt"
	"strings"

	"github.com/ravistakumar/soundline/internal/claims"
	"github.com/ravistakumar/soundline/internal/markdown"
	"github.com/ravistakumar/soundline/internal/run"
)

// countProblem is one thing wrong with a count's places.
type countProblem struct {
	code    string
	where   string // "FILE:LINE": the number in the document, or the in key in CLAIMS
	message string // for the result's message: says where, in words
	detail  string // for the result's detail, after "WHERE: "
	remedy  string // what to do, for the message when it is the first problem
}

// checkCount checks a count: its command must print one whole number, and every number its places
// show must equal it.
func (c *checker) checkCount(e *claims.Entry) {
	res, ok := c.command(e, run.Command{KeepStdout: true})
	if !ok {
		return
	}
	where := c.runWhere(e)
	if !res.Passed() {
		c.fail(e, where, res, CodeCountOutput,
			ended(res)+"; a count's command must exit 0 and print one whole number", tail(res.Output))
		return
	}
	value, problem := countValue(res)
	if problem != "" {
		c.fail(e, where, res, CodeCountOutput, problem+"; a count's command must print one whole number, such as 42", tail(res.Output))
		return
	}

	var problems []countProblem
	found := 0
	firstDoc := "" // the first document that holds a number, for the message
	for _, place := range e.In {
		src, err := c.readDoc(place.Path)
		if err != nil {
			text := fmt.Sprintf("%s %v", place.Path, err)
			problems = append(problems, countProblem{CodeCountMissing, c.claimsAt(place.Line), text, text,
				"restore the document, or correct the in key"})
			continue
		}
		numbers := markdown.FindNumbers(src, place.Text)
		if len(numbers) == 0 {
			text := fmt.Sprintf("%s does not occur in %s", quote(place.Text), place.Path)
			problems = append(problems, countProblem{CodeCountMissing, c.claimsAt(place.Line), text, text,
				"restore the sentence, or correct the in key to the sentence as it is written now"})
			continue
		}
		if firstDoc == "" {
			firstDoc = place.Path
		}
		for _, n := range numbers {
			found++
			if canonical(strings.ReplaceAll(n.Text, ",", "")) != value {
				says := fmt.Sprintf("says %s, but the command prints %s", n.Text, value)
				problems = append(problems, countProblem{CodeCountMismatch, at(place.Path, n.Line),
					at(place.Path, n.Line) + " " + says, says,
					"if the command is right, write its number in the document; if not, fix the command"})
			}
		}
	}
	if len(problems) > 0 {
		first := problems[0]
		message := first.message
		if len(problems) > 1 {
			message += fmt.Sprintf(", and %s below", plural(len(problems)-1, "more problem", "more problems"))
		}
		message += "; " + first.remedy
		details := make([]string, len(problems))
		for i, p := range problems {
			details[i] = p.detail
			if p.where != "" {
				details[i] = p.where + ": " + p.detail
			}
		}
		c.fail(e, first.where, res, first.code, message, strings.Join(details, "\n"))
		return
	}
	if found == 1 {
		c.pass(e, where, res, fmt.Sprintf("%s says %s, as the command prints", firstDoc, value))
		return
	}
	c.pass(e, where, res, fmt.Sprintf("%d places say %s, as the command prints", found, value))
}

// countValue reads the number a count's command printed on standard output, as canonical returns
// it. problem says what is wrong when it is not one whole number.
func countValue(res run.Result) (value, problem string) {
	if res.StdoutCut {
		return "", "printed more than 1 MiB, not one whole number"
	}
	s := strings.TrimSpace(res.Stdout)
	if s == "" {
		return "", "printed nothing"
	}
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return "", fmt.Sprintf("printed %s, not one whole number", quoteShort(s))
		}
	}
	return canonical(s), ""
}

// canonical writes a whole number given in digits without its leading zeros, so that two numbers
// are equal when their canonical forms are: exactly, however many digits they have.
func canonical(digits string) string {
	if s := strings.TrimLeft(digits, "0"); s != "" {
		return s
	}
	return "0"
}
