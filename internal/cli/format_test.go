package cli

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/ravistakumar/soundline/internal/check"
	"github.com/ravistakumar/soundline/internal/claims"
)

// These tests check how check's results are written, from reports built by hand, so that the
// output is pinned whatever the checks find.

var sample = []check.Result{
	{Kind: "claim", ID: "counts-spaces", Status: check.OK, Message: `tested: exited 0, printed "--- PASS: TestSpaces"`, Where: "CLAIMS:9", Duration: 1500 * time.Millisecond},
	{Kind: "limit", ID: "tabs", Status: check.Failed, Code: "E-LIMIT-PASSED", Message: "the case passed: the limit no longer holds; delete the limit and its case", Where: "CLAIMS:14"},
	{Kind: "claim", ID: "parse", Status: check.Failed, Code: "E-CLAIM-FAILED", Message: "exited 1", Detail: "--- FAIL: TestParse\n\nFAIL\n", Where: "CLAIMS:20", Duration: 20 * time.Millisecond},
	{Kind: "skip", ID: "Test|Odd *name*", Status: check.Failed, Code: "E-SKIP-NO-ENTRY", Message: "skipped by suite go, but no skip names it"},
	{Kind: "page", ID: "GREEN.md", Status: check.OK, Message: "current", Where: "CLAIMS:4"},
}

func TestResultLines(t *testing.T) {
	var b bytes.Buffer
	for _, r := range sample {
		writeResult(&b, r)
	}
	want := `ok    claim counts-spaces: tested: exited 0, printed "--- PASS: TestSpaces"
FAIL  limit tabs: the case passed: the limit no longer holds; delete the limit and its case [E-LIMIT-PASSED]
FAIL  claim parse: exited 1 [E-CLAIM-FAILED]
    --- FAIL: TestParse

    FAIL
FAIL  skip Test|Odd *name*: skipped by suite go, but no skip names it [E-SKIP-NO-ENTRY]
ok    page GREEN.md: current
`
	if got := b.String(); got != want {
		t.Errorf("got:\n%s\nwant:\n%s", got, want)
	}
}

func TestLastLine(t *testing.T) {
	ok := check.Result{Status: check.OK}
	bad := check.Result{Status: check.Failed, Code: "E-CLAIM-FAILED"}
	rep := func(rs ...check.Result) *check.Report { return &check.Report{Results: rs} }
	tests := []struct {
		rep     *check.Report
		assumed int
		only    bool
		want    string
	}{
		{rep(ok, ok, ok, ok, ok), 0, false, "soundline: ok: all 5 checks held"},
		{rep(ok), 0, false, "soundline: ok: 1 check held"},
		{rep(ok, bad, ok, bad, ok), 0, false, "soundline: FAILED: 2 of 5 checks failed"},
		{rep(bad), 0, false, "soundline: FAILED: 1 of 1 check failed"},
		{rep(ok, ok, ok), 2, false, "soundline: ok: all 3 checks held; 2 assumed claims are not checked"},
		{rep(ok, bad), 1, false, "soundline: FAILED: 1 of 2 checks failed; 1 assumed claim is not checked"},
		{rep(ok, ok), 0, true, "soundline: ok: all 2 checks held (only the entries named by --only)"},
		{rep(ok, ok), 1, true, "soundline: ok: all 2 checks held; 1 assumed claim is not checked (only the entries named by --only)"},
		{rep(), 0, false, "soundline: FAILED: no check ran"},
		{rep(), 3, false, "soundline: FAILED: no check ran; 3 assumed claims are not checked"},
	}
	for _, tt := range tests {
		got := lastLine(tt.rep, tt.assumed, tt.only)
		if got != tt.want {
			t.Errorf("lastLine(%d results, %d failed, %d assumed, only %v) = %q, want %q",
				len(tt.rep.Results), tt.rep.Failed(), tt.assumed, tt.only, got, tt.want)
		}
		if strings.HasPrefix(got, "soundline: ok: ") != tt.rep.OK() {
			t.Errorf("%q does not agree with Report.OK() = %v", got, tt.rep.OK())
		}
	}
}

func TestProblemLines(t *testing.T) {
	ps := []claims.Problem{
		{Line: 0, Code: "E-FILE-READ", Message: "cannot read the file: no such file"},
		{Line: 12, Code: "E-FILE-KEY", Message: "level read does not take run; delete the run line"},
	}
	var b bytes.Buffer
	for _, p := range ps {
		writeProblem(&b, "examples/go/CLAIMS", p)
	}
	want := "examples/go/CLAIMS: cannot read the file: no such file [E-FILE-READ]\n" +
		"examples/go/CLAIMS:12: level read does not take run; delete the run line [E-FILE-KEY]\n"
	if b.String() != want {
		t.Errorf("got:\n%s\nwant:\n%s", b.String(), want)
	}
	if got := problemsLine("CLAIMS", 1, "nothing was run"); got != "soundline: FAILED: CLAIMS has 1 problem; nothing was run" {
		t.Errorf("problemsLine = %q", got)
	}
	if got := problemsLine("CLAIMS", 3, "nothing was run"); got != "soundline: FAILED: CLAIMS has 3 problems; nothing was run" {
		t.Errorf("problemsLine = %q", got)
	}
}

// jsonKeys lists the keys every check --json object has, and every result and problem in it.
var (
	reportKeys  = []string{"file", "ok", "partial", "checks", "failed", "assumed", "results", "problems"}
	resultKeys  = []string{"kind", "id", "status", "code", "message", "detail", "where", "duration_ms"}
	problemKeys = []string{"line", "code", "message"}
)

func TestCheckJSONShape(t *testing.T) {
	rep := &check.Report{File: "CLAIMS", Results: sample, Partial: true}
	var b bytes.Buffer
	writeJSON(&b, checkJSON("CLAIMS", rep, nil, 2))
	var got map[string]any
	if err := json.Unmarshal(b.Bytes(), &got); err != nil {
		t.Fatalf("not JSON: %v\n%s", err, b.String())
	}
	hasKeys(t, "report", got, reportKeys)
	if got["ok"] != false || got["partial"] != true || got["checks"] != float64(5) || got["failed"] != float64(3) || got["assumed"] != float64(2) {
		t.Errorf("wrong values: %v", got)
	}
	results, _ := got["results"].([]any)
	if len(results) != 5 {
		t.Fatalf("%d results, want 5:\n%s", len(results), b.String())
	}
	for _, r := range results {
		hasKeys(t, "result", r.(map[string]any), resultKeys)
	}
	first := results[0].(map[string]any)
	if first["status"] != "ok" || first["code"] != "" || first["detail"] != "" || first["duration_ms"] != float64(1500) || first["where"] != "CLAIMS:9" {
		t.Errorf("first result: %v", first)
	}
	if third := results[2].(map[string]any); third["status"] != "failed" || third["detail"] != "--- FAIL: TestParse\n\nFAIL\n" {
		t.Errorf("third result: %v", third)
	}
	if ps, ok := got["problems"].([]any); !ok || len(ps) != 0 {
		t.Errorf("problems must be [] when there are none, got %#v", got["problems"])
	}
	if !strings.Contains(b.String(), `"problems": []`) {
		t.Errorf("problems is not written as []:\n%s", b.String())
	}
	if strings.Contains(b.String(), `\u003c`) || strings.Contains(b.String(), `\u0026`) {
		t.Error("the JSON escapes < or &, which it need not")
	}

	// A file with problems: no result, every problem.
	b.Reset()
	writeJSON(&b, checkJSON("CLAIMS", nil, []claims.Problem{{Line: 3, Code: "E-FILE-KEY", Message: "m"}}, 0))
	got = nil
	if err := json.Unmarshal(b.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	hasKeys(t, "report", got, reportKeys)
	if got["ok"] != false || got["checks"] != float64(0) || !strings.Contains(b.String(), `"results": []`) {
		t.Errorf("a file with problems: %s", b.String())
	}
	ps, _ := got["problems"].([]any)
	if len(ps) != 1 {
		t.Fatalf("%d problems, want 1:\n%s", len(ps), b.String())
	}
	hasKeys(t, "problem", ps[0].(map[string]any), problemKeys)

	// No check ran: results is [] and ok is false.
	b.Reset()
	writeJSON(&b, checkJSON("CLAIMS", &check.Report{}, nil, 1))
	if !strings.Contains(b.String(), `"results": []`) || !strings.Contains(b.String(), `"ok": false`) {
		t.Errorf("an empty report: %s", b.String())
	}
}

func hasKeys(t *testing.T, what string, m map[string]any, keys []string) {
	t.Helper()
	for _, k := range keys {
		if _, ok := m[k]; !ok {
			t.Errorf("the %s lacks the key %q: %v", what, k, m)
		}
	}
	if len(m) != len(keys) {
		t.Errorf("the %s has %d keys, want %d (%v): %v", what, len(m), len(keys), keys, m)
	}
}

func TestSummary(t *testing.T) {
	ok := &check.Report{Results: []check.Result{sample[0], sample[4]}}
	if got, want := summary(lastLine(ok, 0, false), ok, nil), "### soundline: ok: all 2 checks held\n"; got != want {
		t.Errorf("summary of a green run = %q, want %q", got, want)
	}

	failed := &check.Report{Results: sample}
	want := "### soundline: FAILED: 3 of 5 checks failed\n\n" +
		"| Kind | ID | Code | Message |\n" +
		"| --- | --- | --- | --- |\n" +
		"| limit | tabs | E-LIMIT-PASSED | the case passed: the limit no longer holds; delete the limit and its case |\n" +
		"| claim | parse | E-CLAIM-FAILED | exited 1 |\n" +
		"| skip | Test\\|Odd \\*name\\* | E-SKIP-NO-ENTRY | skipped by suite go, but no skip names it |\n"
	if got := summary(lastLine(failed, 0, false), failed, nil); got != want {
		t.Errorf("summary of a failed run:\n%s\nwant:\n%s", got, want)
	}

	problems := []claims.Problem{{Line: 0, Code: "E-FILE-READ", Message: "cannot read CLAIMS"}, {Line: 7, Code: "E-FILE-KEY", Message: "unknown key <x>"}}
	want = "### soundline: FAILED: CLAIMS has 2 problems; nothing was run\n\n" +
		"| Line | Code | Message |\n" +
		"| --- | --- | --- |\n" +
		"|  | E-FILE-READ | cannot read CLAIMS |\n" +
		"| 7 | E-FILE-KEY | unknown key \\<x\\> |\n"
	if got := summary(problemsLine("CLAIMS", 2, "nothing was run"), nil, problems); got != want {
		t.Errorf("summary of a file with problems:\n%s\nwant:\n%s", got, want)
	}
}

func TestAppendSummary(t *testing.T) {
	path := filepath.Join(t.TempDir(), "summary.md")
	for _, block := range []string{"### one\n", "### two\n"} {
		f, err := openSummary(path)
		if err != nil {
			t.Fatal(err)
		}
		if err := appendSummary(f, block); err != nil {
			t.Fatal(err)
		}
		f.Close()
	}
	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "### one\n\n### two\n" {
		t.Errorf("two appends gave %q", got)
	}
	// Appending after text that does not end with a line break starts a new block.
	if err := os.WriteFile(path, []byte("earlier step"), 0o644); err != nil {
		t.Fatal(err)
	}
	f, err := openSummary(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := appendSummary(f, "### three\n"); err != nil {
		t.Fatal(err)
	}
	f.Close()
	if got, _ := os.ReadFile(path); string(got) != "earlier step\n\n### three\n" {
		t.Errorf("an append after text gave %q", got)
	}
}
