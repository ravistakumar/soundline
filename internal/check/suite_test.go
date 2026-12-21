package check

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/ravistakumar/soundline/internal/claims"
)

// tinyModule writes a Go module whose tests pass, skip, and skip a subtest, and returns its folder.
func tinyModule(t *testing.T) string {
	t.Helper()
	if _, err := exec.LookPath("go"); err != nil {
		t.Fatalf("this test runs go test -json, and go is not on PATH: %v", err)
	}
	dir := t.TempDir()
	write(t, dir, "go.mod", "module example.com/tiny\n\ngo 1.21\n")
	write(t, dir, "tiny_test.go", `package tiny

import "testing"

func TestPasses(t *testing.T) {}

func TestNeedsLargeFile(t *testing.T) { t.Skip("needs a large file") }

func TestNeedsNetwork(t *testing.T) { t.Skip("needs the network") }

func TestNobodyNamed(t *testing.T) { t.Skip("no skip names this test") }

func TestWithSubtests(t *testing.T) {
	t.Run("runs", func(t *testing.T) {})
	t.Run("skipped", func(t *testing.T) { t.Skip("a skipped subtest") })
}
`)
	return dir
}

func TestGoTestJSONSuite(t *testing.T) {
	dir := tinyModule(t)
	rep := check(t, newFile(dir,
		suiteOf("go", "go test -json .", claims.FormatGoTestJSON),
		skip("TestNeedsLargeFile"),
		skip("example.com/tiny.TestNeedsNetwork"),
		skip("TestWithSubtests/skipped"),
		skip("TestGone"),
		optionalSkip("TestMaybe"),
	))
	wantLines(t, rep,
		"suite go: ok",
		"skip TestNeedsLargeFile: ok",
		"skip example.com/tiny.TestNeedsNetwork: ok",
		"skip TestWithSubtests/skipped: ok",
		"skip TestGone: E-SKIP-STALE",
		"skip TestMaybe: ok",
		"skip TestNobodyNamed: E-SKIP-NO-ENTRY",
	)
	if len(rep.Results) != 7 {
		return
	}
	wantResult(t, rep.Results[0], "", "3 tests ran, 4 skipped")
	wantResult(t, rep.Results[1], "", "skipped (suite go)")
	wantResult(t, rep.Results[4], CodeSkipStale, "no suite skipped this test", "delete its skip")
	wantResult(t, rep.Results[5], "", "not skipped on this run, which an optional skip allows")
	wantResult(t, rep.Results[6], CodeSkipNoEntry, "skipped by suite go, but no skip names it")
	if r := rep.Results[4]; r.Where != "CLAIMS:50" {
		t.Errorf("stale skip: where %q, want its heading's line", r.Where)
	}
	if r := rep.Results[6]; r.Where != "CLAIMS:13" || r.Detail != "example.com/tiny.TestNobodyNamed" {
		t.Errorf("unnamed skip: where %q, detail %q; want the suite's run line and the full name", r.Where, r.Detail)
	}
}

const junitReportXML = `<?xml version="1.0" encoding="UTF-8"?>
<testsuites>
  <testsuite name="wordcount" tests="3" skipped="2">
    <testcase classname="wordcount.Spaces" name="counts words"/>
    <testcase classname="wordcount.Large" name="reads a large file">
      <skipped message="needs a large file"/>
    </testcase>
    <testcase name="no class">
      <skipped/>
    </testcase>
  </testsuite>
</testsuites>
`

func TestJUnitSuite(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, "report.xml", junitReportXML)
	for _, e := range []*claims.Entry{
		junitReport("junit", "mkdir -p reports && cp report.xml reports/junit.xml", "reports/junit.xml"),
		suiteOf("junit", "cat report.xml", claims.FormatJUnitXML),
	} {
		rep := check(t, newFile(dir, e, skip("wordcount.Large.reads a large file"), skip("no class")))
		wantLines(t, rep, "suite junit: ok", "skip wordcount.Large.reads a large file: ok", "skip no class: ok")
		if len(rep.Results) == 3 {
			wantResult(t, rep.Results[0], "", "1 test ran, 2 skipped")
		}
	}
}

func TestLinesSuite(t *testing.T) {
	dir := t.TempDir()
	rep := check(t, newFile(dir, suiteOf("py", `printf 'test_a\n\n  test_b  \ntest_a\n'`, claims.FormatLines), skip("test_a"), skip("test_b")))
	wantLines(t, rep, "suite py: ok", "skip test_a: ok", "skip test_b: ok")
	if len(rep.Results) == 3 {
		wantResult(t, rep.Results[0], "", "listed 2 skipped tests")
	}
	rep = check(t, newFile(dir, suiteOf("py", "true", claims.FormatLines)))
	wantResult(t, only(t, rep), "", "listed no skipped tests")
}

// The results of a suite are read as the command writes them, so a suite may print more than
// the output that is kept.
func TestSuiteReadsEveryByte(t *testing.T) {
	script := `awk 'BEGIN { for (i = 0; i < 30000; i++) printf "{\"Action\":\"pass\",\"Package\":\"example.com/big\",\"Test\":\"Test%05d\"}\n", i }'
echo '{"Action":"skip","Package":"example.com/big","Test":"TestLast"}'`
	rep := check(t, newFile(t.TempDir(), suiteOf("big", script, claims.FormatGoTestJSON), skip("TestLast")))
	wantLines(t, rep, "suite big: ok", "skip TestLast: ok")
	if len(rep.Results) == 2 {
		wantResult(t, rep.Results[0], "", "30000 tests ran, 1 skipped")
	}
}

// TestEmptyRunFails checks promise P3: a run that tested nothing is not green, and neither is a
// report that the run did not write.
func TestEmptyRunFails(t *testing.T) {
	onlySkips := `printf '%s\n' '{"Action":"skip","Package":"example.com/p","Test":"TestA"}'`
	// What go test -json prints for a package without tests: package events, and no test events.
	noTests := `printf '%s\n' '{"Action":"start","Package":"example.com/p"}' '{"Action":"output","Package":"example.com/p","Output":"?   \texample.com/p\t[no test files]\n"}' '{"Action":"skip","Package":"example.com/p","Elapsed":0}'`
	junitOnlySkips := `printf '%s\n' '<testsuites><testsuite name="s"><testcase name="a"><skipped/></testcase></testsuite></testsuites>'`
	tests := []struct {
		name  string
		entry *claims.Entry
		old   bool // write the report before the run, and date it an hour back
		code  string
		says  string
	}{
		{"go-test-json, every test skipped", suiteOf("s", onlySkips, claims.FormatGoTestJSON), false, CodeSuiteEmpty, "no test passed or failed"},
		{"go-test-json, no test at all", suiteOf("s", noTests, claims.FormatGoTestJSON), false, CodeSuiteEmpty, "no test passed or failed"},
		{"junit-xml, every test skipped", suiteOf("s", junitOnlySkips, claims.FormatJUnitXML), false, CodeSuiteEmpty, "no test passed or failed"},
		{"junit-xml report left from before the run", junitReport("s", "echo the tests ran", "junit.xml"), true, CodeSuiteOutput, "junit.xml was not written by this run"},
		{"junit-xml report written elsewhere", junitReport("s", "cp report.xml other.xml", "junit.xml"), false, CodeSuiteOutput, "junit.xml was not written by this run"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			write(t, dir, "report.xml", junitReportXML)
			if tt.old {
				write(t, dir, "junit.xml", junitReportXML)
				hourAgo := time.Now().Add(-time.Hour)
				if err := os.Chtimes(filepath.Join(dir, "junit.xml"), hourAgo, hourAgo); err != nil {
					t.Fatal(err)
				}
			}
			rep := check(t, newFile(dir, tt.entry, skip("TestA"), skip("a")))
			wantResult(t, only(t, rep), tt.code, tt.says)
		})
	}
}

// When a suite fails, its list of skipped tests cannot be trusted, so no skip gives a result.
func TestFailedSuiteGivesNoSkipResults(t *testing.T) {
	tests := []struct {
		name    string
		entry   *claims.Entry
		timeout time.Duration
		code    string
		says    string
		detail  string
	}{
		{"exits 1", suiteOf("s", "echo TestA; echo FAIL; exit 1", claims.FormatLines), 0, CodeSuiteFailed, "exited 1", "TestA\nFAIL"},
		{"stopped by a signal", suiteOf("s", "echo TestA; kill -KILL $$", claims.FormatLines), 0, CodeSuiteFailed, "signal SIGKILL", "TestA"},
		{"not go test output", suiteOf("s", "echo PASS", claims.FormatGoTestJSON), 0, CodeSuiteOutput, "go-test-json", "PASS"},
		{"malformed XML", suiteOf("s", "echo '<testsuites><testsuite>'", claims.FormatJUnitXML), 0, CodeSuiteOutput, "junit-xml", "<testsuites><testsuite>"},
		{"malformed XML in the report", junitReport("s", "echo writing; echo '<testsuites><testsuite>' > junit.xml", "junit.xml"), 0,
			CodeSuiteOutput, "could not read the report junit.xml as junit-xml", "writing"},
		{"a report that is a folder", junitReport("s", "mkdir -p junit.xml; echo writing", "junit.xml"), 0,
			CodeSuiteOutput, "could not read the report junit.xml", "writing"},
		{"not found", suiteOf("s", "soundline-test-no-such-command", claims.FormatLines), 0, CodeCannotRun, "127", "not found"},
		// A whole second, because the shell must print its line first, and a loaded machine can stall
		// a new shell for some hundred milliseconds.
		{"timeout", suiteOf("s", "echo TestA; sleep 30", claims.FormatLines), time.Second, CodeTimeout, "its timeout of 1s and", "TestA"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.entry.Timeout = tt.timeout
			rep := check(t, newFile(t.TempDir(), tt.entry, skip("TestA"), skip("TestGone")))
			r := only(t, rep)
			wantResult(t, r, tt.code, tt.says)
			if r.Where != "CLAIMS:13" {
				t.Errorf("where %q, want the run key's line", r.Where)
			}
			if !strings.Contains(r.Detail, tt.detail) {
				t.Errorf("detail %q, want the output, with %q", r.Detail, tt.detail)
			}
		})
	}
}

// A report that an earlier command wrote a moment ago, and this run left as it was, is not this
// suite's: two suites share a report path, and the second writes none.
func TestReportWrittenByAnotherSuite(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, "report.xml", junitReportXML)
	rep := check(t, newFile(dir,
		junitReport("first", "mkdir -p reports && cp report.xml reports/junit.xml", "reports/junit.xml"),
		junitReport("second", "echo the second suite wrote nothing", "reports/junit.xml"),
		skip("reads a large file"), skip("no class"),
	))
	wantLines(t, rep, "suite first: ok", "suite second: E-SUITE-OUTPUT")
	if len(rep.Results) == 2 {
		wantResult(t, rep.Results[1], CodeSuiteOutput, "reports/junit.xml was not written by this run")
	}

	// A suite that writes the report again wrote it, though the path is the same. The first check's
	// report is removed, because the first suite would copy the same bytes over the same file, and
	// where modification times are coarse that looks like a file the run left as it was.
	if err := os.RemoveAll(filepath.Join(dir, "reports")); err != nil {
		t.Fatal(err)
	}
	rep = check(t, newFile(dir,
		junitReport("first", "mkdir -p reports && cp report.xml reports/junit.xml", "reports/junit.xml"),
		// The second report differs in size from the first suite's, which it replaces, so that a file
		// system that reuses the inode and keeps coarse modification times cannot make the two look
		// like one file.
		junitReport("second", "rm reports/junit.xml && { cat report.xml; echo; } > reports/junit.xml", "reports/junit.xml"),
		skip("reads a large file"), skip("no class"),
	))
	wantLines(t, rep, "suite first: ok", "suite second: ok", "skip reads a large file: ok", "skip no class: ok")
}

// A suite whose command exits 0 but whose results record a failed test fails: a pipe such as
// "go test -json ./... | tee out.json" must not hide a failure.
func TestSuiteResultsWithAFailure(t *testing.T) {
	event := func(action, test string) string {
		return fmt.Sprintf(`{"Action":"%s","Package":"example.com/p","Test":"%s"}`, action, test)
	}
	jsonScript := func(events ...string) string {
		return "printf '%s\\n' '" + strings.Join(events, "' '") + "' | tee out.json"
	}
	tests := []struct {
		name  string
		entry *claims.Entry
		code  string
		says  []string
	}{
		{"go-test-json, a failed test", suiteOf("s", jsonScript(event("pass", "TestA"), event("fail", "TestB"), event("fail", "TestC"), `{"Action":"fail","Package":"example.com/p"}`), claims.FormatGoTestJSON),
			CodeSuiteFailed, []string{"exited 0", "2 failures", "example.com/p.TestB", "example.com/p.TestC"}},
		{"go-test-json, a package that failed outside its tests", suiteOf("s", jsonScript(event("pass", "TestA"), `{"Action":"fail","Package":"example.com/p"}`), claims.FormatGoTestJSON),
			CodeSuiteFailed, []string{"1 failure", `"example.com/p (the package)"`}},
		{"go-test-json, failed then passed on a rerun", suiteOf("s", jsonScript(event("fail", "TestA"), event("pass", "TestA")), claims.FormatGoTestJSON),
			"", []string{"1 test ran"}},
		{"junit-xml, a failure", suiteOf("s", `echo '<testsuite><testcase name="a"/><testcase classname="c" name="b"><failure message="x"/></testcase></testsuite>'`, claims.FormatJUnitXML),
			CodeSuiteFailed, []string{"1 failure", "c.b"}},
		{"junit-xml, an error", suiteOf("s", `echo '<testsuites><testsuite><testcase name="a"><error/></testcase></testsuite></testsuites>'`, claims.FormatJUnitXML),
			CodeSuiteFailed, []string{"1 failure", `"a"`}},
		{"junit-xml report, a failure", junitReport("s", `echo '<testsuite><testcase name="a"><failure/></testcase></testsuite>' > junit.xml`, "junit.xml"),
			CodeSuiteFailed, []string{"1 failure"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rep := check(t, newFile(t.TempDir(), tt.entry))
			r := only(t, rep)
			wantResult(t, r, tt.code, tt.says...)
		})
	}
}
