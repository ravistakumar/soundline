package cli

import (
	"context"
	"fmt"
	"io"
	"os"
	"os/signal"
	"strings"
	"sync"
	"syscall"

	"github.com/ravistakumar/soundline/internal/check"
	"github.com/ravistakumar/soundline/internal/claims"
)

// checkCmd runs every check of the file. Exit: 0 every check held; 1 a check failed; 2 the file
// has problems, the command line is wrong, a file could not be written, or the run was stopped.
func checkCmd(e *env, args []string) int {
	fs := newFlags("check")
	file := fs.String("file", defaultFile, "check the CLAIMS file at `PATH`")
	var only idList
	fs.Var(&only, "only", "check only the entries named, as `ID,...`; may be given more than once")
	asJSON := fs.Bool("json", false, "print the results as one JSON object, and nothing else")
	summaryPath := fs.String("summary", "", "also append a short Markdown report to the file at `PATH`, such as a CI job summary")
	ops, code, done := e.parseOrRefuse("check", fs, args)
	if done {
		return code
	}
	if code, done := e.noOperands("check", ops); done {
		return code
	}
	onlySet := isSet(fs, "only")
	if onlySet && len(only) == 0 {
		return e.usage("check", "name at least one ID with --only, as in --only tests-pass")
	}

	// The summary file is opened first, so that a path that cannot be written stops check before
	// anything runs.
	var sum *os.File
	if *summaryPath != "" {
		var err error
		if sum, err = openSummary(*summaryPath); err != nil {
			return e.fail("check: cannot write the summary %s: %v", *summaryPath, cause(err))
		}
		defer sum.Close()
	}

	f, problems := loadFile(*file)
	if len(problems) > 0 {
		last := problemsLine(*file, len(problems), "nothing was run")
		// The summary is written first, so that the last line can say when it could not be.
		if sum != nil && !e.writeSummary(sum, *summaryPath, summary(last, nil, problems)) {
			last = summaryFailed
		}
		if *asJSON {
			j := checkJSON(*file, nil, problems, 0)
			j.Partial = onlySet
			writeJSON(e.stdout, j)
		} else {
			for _, p := range problems {
				writeProblem(e.stdout, *file, p)
			}
			fmt.Fprintln(e.stdout, last)
		}
		return exitUsage
	}

	// The assumed claims, which nothing checks; with --only, those it names.
	named := map[string]bool{}
	for _, id := range only {
		named[id] = true
	}
	assumed := 0
	for _, c := range f.Of(claims.KindClaim) {
		if c.Level == claims.LevelAssumed && (!onlySet || named[c.ID]) {
			assumed++
		}
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	var mu sync.Mutex
	written := 0
	opts := check.Options{Only: only}
	if !*asJSON {
		opts.Progress = func(r check.Result) {
			mu.Lock()
			defer mu.Unlock()
			writeResult(e.stdout, r)
			written++
		}
	}
	rep := check.Run(ctx, f, opts)
	interrupted := ctx.Err() != nil
	stop()

	exit, last := exitOK, lastLine(rep, assumed, onlySet)
	if !rep.OK() {
		exit = exitFailed
	}
	if interrupted {
		exit, last = exitUsage, "soundline: FAILED: stopped before every check ran"
	}
	// The summary is written before the last line or the JSON, so that they can say when it could
	// not be: stdout never says ok when check exits non-zero.
	if sum != nil && !e.writeSummary(sum, *summaryPath, summary(last, rep, nil)) {
		exit, last = exitUsage, summaryFailed
	}
	if *asJSON {
		j := checkJSON(*file, rep, nil, assumed)
		j.Partial = j.Partial || onlySet || interrupted
		j.OK = exit == exitOK
		writeJSON(e.stdout, j)
	} else {
		mu.Lock()
		// Results that Progress did not show, if any, come before the last line.
		for _, r := range rep.Results[min(written, len(rep.Results)):] {
			writeResult(e.stdout, r)
		}
		mu.Unlock()
		fmt.Fprintln(e.stdout, last)
	}
	return exit
}

// summaryFailed is check's last line when the summary could not be written.
const summaryFailed = "soundline: FAILED: the summary could not be written"

// writeSummary appends block to sum, the summary file at path. When it cannot, it says so on
// stderr and returns false.
func (e *env) writeSummary(sum *os.File, path, block string) bool {
	if err := appendSummaryTo(sum, block); err != nil {
		e.fail("check: cannot append to the summary %s: %v", path, cause(err))
		return false
	}
	return true
}

// writeResult writes one result: "ok    KIND ID: MESSAGE", or "FAIL  KIND ID: MESSAGE [CODE]"
// followed by each line of its detail, indented by four spaces.
func writeResult(w io.Writer, r check.Result) {
	msg := strings.ReplaceAll(r.Message, "\n", " ")
	if r.Status == check.OK {
		fmt.Fprintf(w, "ok    %s %s: %s\n", r.Kind, r.ID, msg)
	} else {
		if r.Code != "" {
			msg += " [" + r.Code + "]"
		}
		fmt.Fprintf(w, "FAIL  %s %s: %s\n", r.Kind, r.ID, msg)
	}
	if d := strings.TrimSuffix(r.Detail, "\n"); d != "" {
		for _, line := range strings.Split(d, "\n") {
			fmt.Fprintln(w, strings.TrimRight("    "+line, " \t"))
		}
	}
}

// lastLine is check's last line, which always agrees with its exit status: it starts with
// "soundline: ok: " exactly when at least one check ran and none failed.
func lastLine(rep *check.Report, assumed int, only bool) string {
	n, failed := len(rep.Results), rep.Failed()
	var s string
	switch {
	case n == 0:
		s = "soundline: FAILED: no check ran"
	case failed > 0:
		s = fmt.Sprintf("soundline: FAILED: %d of %s failed", failed, plural(n, "check"))
	case n == 1:
		s = "soundline: ok: 1 check held"
	default:
		s = fmt.Sprintf("soundline: ok: all %d checks held", n)
	}
	if assumed > 0 {
		s += fmt.Sprintf("; %s %s not checked", plural(assumed, "assumed claim"), isAre(assumed))
	}
	if only {
		s += " (only the entries named by --only)"
	}
	return s
}

type jsonCheck struct {
	File     string        `json:"file"`
	OK       bool          `json:"ok"`
	Partial  bool          `json:"partial"`
	Checks   int           `json:"checks"`
	Failed   int           `json:"failed"`
	Assumed  int           `json:"assumed"`
	Results  []jsonResult  `json:"results"`
	Problems []jsonProblem `json:"problems"`
}

type jsonResult struct {
	Kind       string `json:"kind"`
	ID         string `json:"id"`
	Status     string `json:"status"`
	Code       string `json:"code"`
	Message    string `json:"message"`
	Detail     string `json:"detail"`
	Where      string `json:"where"`
	DurationMS int64  `json:"duration_ms"`
}

// checkJSON returns what check --json prints for the file at path: the report when the checks
// ran, or the problems when they did not.
func checkJSON(path string, rep *check.Report, problems []claims.Problem, assumed int) jsonCheck {
	j := jsonCheck{File: path, Assumed: assumed, Results: []jsonResult{}, Problems: jsonProblems(problems)}
	if rep == nil {
		return j
	}
	j.OK, j.Partial, j.Checks, j.Failed = rep.OK() && len(problems) == 0, rep.Partial, len(rep.Results), rep.Failed()
	for _, r := range rep.Results {
		j.Results = append(j.Results, jsonResult{
			Kind: r.Kind, ID: r.ID, Status: string(r.Status), Code: r.Code, Message: r.Message,
			Detail: r.Detail, Where: r.Where, DurationMS: r.Duration.Milliseconds(),
		})
	}
	return j
}

// summary returns the Markdown that --summary appends: a heading with the words of the last
// line, then a table of the failed checks, or of the file's problems.
func summary(last string, rep *check.Report, problems []claims.Problem) string {
	var b strings.Builder
	b.WriteString("### " + last + "\n")
	if len(problems) > 0 {
		b.WriteString("\n| Line | Code | Message |\n| --- | --- | --- |\n")
		for _, p := range problems {
			line := ""
			if p.Line > 0 {
				line = fmt.Sprint(p.Line)
			}
			fmt.Fprintf(&b, "| %s | %s | %s |\n", line, cell(p.Code), cell(p.Message))
		}
		return b.String()
	}
	if rep == nil || rep.Failed() == 0 {
		return b.String()
	}
	b.WriteString("\n| Kind | ID | Code | Message |\n| --- | --- | --- | --- |\n")
	for _, r := range rep.Results {
		if r.Status != check.OK {
			fmt.Fprintf(&b, "| %s | %s | %s | %s |\n", cell(r.Kind), cell(r.ID), cell(r.Code), cell(r.Message))
		}
	}
	return b.String()
}

// cell returns s as the text of a Markdown table cell that shows it as written.
func cell(s string) string {
	var b strings.Builder
	for _, r := range strings.Join(strings.Fields(s), " ") {
		if strings.ContainsRune("\\`*_[]<>&~$|", r) {
			b.WriteByte('\\')
		}
		b.WriteRune(r)
	}
	return b.String()
}

// openSummary opens the file at path to append to it, and creates it when it does not exist.
func openSummary(path string) (*os.File, error) {
	return os.OpenFile(path, os.O_RDWR|os.O_APPEND|os.O_CREATE, 0o644)
}

// appendSummaryTo is appendSummary; tests replace it.
var appendSummaryTo = appendSummary

// appendSummary appends block to f, after a blank line when f already holds text.
func appendSummary(f *os.File, block string) error {
	info, err := f.Stat()
	if err != nil {
		return err
	}
	if size := info.Size(); size > 0 {
		last := make([]byte, 1)
		if _, err := f.ReadAt(last, size-1); err != nil {
			return err
		}
		if last[0] == '\n' {
			block = "\n" + block
		} else {
			block = "\n\n" + block
		}
	}
	_, err = f.WriteString(block)
	return err
}
