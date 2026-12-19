package check

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/ravistakumar/soundline/internal/claims"
)

// The tests build claims.File values by hand, as claims.Parse would give them, and run real
// commands in temporary folders.

// newFile returns the File of a CLAIMS file in dir that holds entries, in that order. It numbers
// the lines as a file would: entry i (from 0) has its heading on line 10*(i+1), its run or argument
// key three lines below, and its in keys from four lines below. The file-wide timeout is ten
// seconds, so that a test that goes wrong does not hang.
func newFile(dir string, entries ...*claims.Entry) *claims.File {
	for i, e := range entries {
		e.Line = 10 * (i + 1)
		if e.Run != "" {
			e.RunLine = e.Line + 3
		}
		if e.Argument != nil {
			e.Argument.Line = e.Line + 3
		}
		for j := range e.In {
			e.In[j].Line = e.Line + 4 + j
		}
	}
	return &claims.File{
		Path:    filepath.Join(dir, "CLAIMS"),
		Name:    "CLAIMS",
		Dir:     dir,
		Format:  claims.FormatVersion,
		Timeout: 10 * time.Second,
		Entries: entries,
	}
}

func tested(id, script string, passesWith ...string) *claims.Entry {
	return &claims.Entry{Kind: claims.KindClaim, ID: id, Says: "It works.", Level: claims.LevelTested, Run: script, PassesWith: passesWith}
}

func proved(id, script string) *claims.Entry {
	return &claims.Entry{Kind: claims.KindClaim, ID: id, Says: "It is proved.", Level: claims.LevelProved, Run: script}
}

func readClaim(id, digest string, files ...string) *claims.Entry {
	return &claims.Entry{Kind: claims.KindClaim, ID: id, Says: "A person read it.", Level: claims.LevelRead, Files: files, Digest: digest}
}

func argued(id, path, anchor string) *claims.Entry {
	return &claims.Entry{Kind: claims.KindClaim, ID: id, Says: "It is argued.", Level: claims.LevelArgued, Argument: &claims.DocRef{Path: path, Anchor: anchor}}
}

func assumed(id string) *claims.Entry {
	return &claims.Entry{Kind: claims.KindClaim, ID: id, Says: "It is taken as given.", Level: claims.LevelAssumed}
}

func limit(id, says, script string, exit int, failsWith ...string) *claims.Entry {
	return &claims.Entry{Kind: claims.KindLimit, ID: id, Says: says, Run: script, Exit: exit, FailsWith: failsWith}
}

func count(id, script string, in ...claims.Place) *claims.Entry {
	return &claims.Entry{Kind: claims.KindCount, ID: id, Says: "Something counted.", Run: script, In: in}
}

func in(path, text string) claims.Place { return claims.Place{Path: path, Text: text} }

func suiteOf(id, script string, format claims.SuiteFormat) *claims.Entry {
	return &claims.Entry{Kind: claims.KindSuite, ID: id, Run: script, Format: format}
}

func junitReport(id, script, report string) *claims.Entry {
	return &claims.Entry{Kind: claims.KindSuite, ID: id, Run: script, Format: claims.FormatJUnitXML, Report: report}
}

func skip(name string) *claims.Entry {
	return &claims.Entry{Kind: claims.KindSkip, ID: name, Because: "It needs a machine the tests do not have."}
}

func optionalSkip(name string) *claims.Entry {
	e := skip(name)
	e.Optional = true
	return e
}

// write writes content to the slash-separated path name under dir, making its folders.
func write(t *testing.T, dir, name, content string) {
	t.Helper()
	p := filepath.Join(dir, filepath.FromSlash(name))
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

// check runs every check of f.
func check(t *testing.T, f *claims.File, opts ...Options) *Report {
	t.Helper()
	var o Options
	if len(opts) > 0 {
		o = opts[0]
	}
	return Run(context.Background(), f, o)
}

// line is a result in short: "KIND ID: ok" or "KIND ID: CODE".
func line(r Result) string {
	if r.Status == OK && r.Code == "" {
		return fmt.Sprintf("%s %s: ok", r.Kind, r.ID)
	}
	return fmt.Sprintf("%s %s: %s", r.Kind, r.ID, r.Code)
}

// lines returns every result of rep in short, in order.
func lines(rep *Report) []string {
	var out []string
	for _, r := range rep.Results {
		out = append(out, line(r))
	}
	return out
}

// wantLines fails the test unless rep's results are want, in order.
func wantLines(t *testing.T, rep *Report, want ...string) {
	t.Helper()
	if got := lines(rep); !slices.Equal(got, want) {
		t.Errorf("results:\n  %s\nwant:\n  %s\n%s", strings.Join(got, "\n  "), strings.Join(want, "\n  "), dump(rep))
	}
}

// only returns the single result of rep, and fails the test when there is not exactly one.
func only(t *testing.T, rep *Report) Result {
	t.Helper()
	if len(rep.Results) != 1 {
		t.Fatalf("%d results, want 1\n%s", len(rep.Results), dump(rep))
	}
	return rep.Results[0]
}

// wantResult fails the test unless r has code (or is ok when code is "") and a message that holds
// every one of says.
func wantResult(t *testing.T, r Result, code string, says ...string) {
	t.Helper()
	switch {
	case code == "" && (r.Status != OK || r.Code != ""):
		t.Errorf("%s: want ok\n%s", line(r), dumpResult(r))
	case code != "" && (r.Status != Failed || r.Code != code):
		t.Errorf("%s: want %s\n%s", line(r), code, dumpResult(r))
	}
	for _, s := range says {
		if !strings.Contains(r.Message, s) {
			t.Errorf("%s: message %q lacks %q", line(r), r.Message, s)
		}
	}
	if strings.ContainsAny(r.Message, "\n\r") {
		t.Errorf("%s: message %q has a line break", line(r), r.Message)
	}
}

func dump(rep *Report) string {
	var b strings.Builder
	for _, r := range rep.Results {
		b.WriteString(dumpResult(r))
	}
	return b.String()
}

func dumpResult(r Result) string {
	s := fmt.Sprintf("  %s %s %s %q [%s] where %q\n", r.Status, r.Kind, r.ID, r.Message, r.Code, r.Where)
	if r.Detail != "" {
		s += "    | " + strings.ReplaceAll(r.Detail, "\n", "\n    | ") + "\n"
	}
	return s
}
