package check

import (
	"testing"

	"github.com/ravistakumar/soundline/internal/claims"
)

// TestSkipsBothWays checks promise P4: a skipped test that no skip names fails, and so does a skip
// whose test was not skipped, unless the skip is optional.
func TestSkipsBothWays(t *testing.T) {
	rep := check(t, newFile(t.TempDir(),
		suiteOf("listed", `printf 'TestA\nTestZ\nTestB\n'`, claims.FormatLines),
		skip("TestA"),
		skip("TestGone"),
		optionalSkip("TestMaybe"),
		optionalSkip("TestZ"),
	))
	wantLines(t, rep,
		"suite listed: ok",
		"skip TestA: ok",
		"skip TestGone: E-SKIP-STALE",
		"skip TestMaybe: ok",
		"skip TestZ: ok",
		// The tests no skip names come last, sorted by name.
		"skip TestB: E-SKIP-NO-ENTRY",
	)
	if len(rep.Results) != 6 {
		return
	}
	wantResult(t, rep.Results[1], "", "skipped (suite listed)")
	wantResult(t, rep.Results[2], CodeSkipStale, "no suite skipped this test; if it runs now, delete its skip")
	wantResult(t, rep.Results[3], "", "not skipped on this run, which an optional skip allows")
	wantResult(t, rep.Results[4], "", "skipped (suite listed)")
	wantResult(t, rep.Results[5], CodeSkipNoEntry, "skipped by suite listed, but no skip names it")
	for i, where := range []string{"CLAIMS:13", "CLAIMS:20", "CLAIMS:30", "CLAIMS:40", "CLAIMS:50", "CLAIMS:13"} {
		if rep.Results[i].Where != where {
			t.Errorf("%s: where %q, want %q", line(rep.Results[i]), rep.Results[i].Where, where)
		}
	}
}

func TestUnnamedSkipsAreSortedByName(t *testing.T) {
	rep := check(t, newFile(t.TempDir(), suiteOf("listed", `printf 'TestZ\nTestB\nTestM\n'`, claims.FormatLines)))
	wantLines(t, rep,
		"suite listed: ok",
		"skip TestB: E-SKIP-NO-ENTRY",
		"skip TestM: E-SKIP-NO-ENTRY",
		"skip TestZ: E-SKIP-NO-ENTRY",
	)
}

// A test skipped by several suites needs one skip.
func TestTestSkippedBySeveralSuites(t *testing.T) {
	rep := check(t, newFile(t.TempDir(),
		suiteOf("first", `printf 'TestA\nTestB\n'`, claims.FormatLines),
		suiteOf("second", `printf 'TestB\nTestA\n'`, claims.FormatLines),
		skip("TestA"),
	))
	wantLines(t, rep, "suite first: ok", "suite second: ok", "skip TestA: ok", "skip TestB: E-SKIP-NO-ENTRY")
	if len(rep.Results) == 4 {
		wantResult(t, rep.Results[2], "", "skipped (suites first and second)")
		wantResult(t, rep.Results[3], CodeSkipNoEntry, "skipped by suites first and second, but no skip names it")
	}
}

// With --only, a skip whose test no suite skipped is not reported when some suite did not run: that
// suite might have skipped it.
func TestSkipsWhenOnlySomeSuitesRun(t *testing.T) {
	f := newFile(t.TempDir(),
		suiteOf("first", `printf 'TestA\nTestB\n'`, claims.FormatLines),
		suiteOf("second", `printf 'TestC\n'`, claims.FormatLines),
		skip("TestA"),
		skip("TestC"),
		skip("TestGone"),
		optionalSkip("TestMaybe"),
	)
	// The second suite did not run and might skip TestC, TestGone or TestMaybe: no result for them.
	rep := check(t, f, Options{Only: []string{"first"}})
	wantLines(t, rep, "suite first: ok", "skip TestA: ok", "skip TestB: E-SKIP-NO-ENTRY")

	rep = check(t, f, Options{Only: []string{"second", "first"}})
	wantLines(t, rep,
		"suite first: ok",
		"suite second: ok",
		"skip TestA: ok",
		"skip TestC: ok",
		"skip TestGone: E-SKIP-STALE",
		"skip TestMaybe: ok",
		"skip TestB: E-SKIP-NO-ENTRY",
	)
}

// Skips are checked only when a suite runs.
func TestNoSkipResultsWithoutASuite(t *testing.T) {
	f := newFile(t.TempDir(),
		tested("works", "true"),
		suiteOf("listed", "echo TestA", claims.FormatLines),
		skip("TestGone"),
	)
	rep := check(t, f, Options{Only: []string{"works"}})
	wantLines(t, rep, "claim works: ok")
}

// Two suites may give one test different names for the same full name: go-test-json calls it
// TestX, and a JUnit report without a class name calls it pkg.TestX. A skip of either name
// matches, whichever suite runs first.
func TestSkipMatchesEveryNameOfATest(t *testing.T) {
	goJSON := suiteOf("go", `printf '%s\n' '{"Action":"pass","Package":"pkg","Test":"TestOK"}' '{"Action":"skip","Package":"pkg","Test":"TestX"}'`,
		claims.FormatGoTestJSON)
	junit := suiteOf("junit", `echo '<testsuite><testcase name="ok"/><testcase name="pkg.TestX"><skipped/></testcase></testsuite>'`,
		claims.FormatJUnitXML)
	for _, order := range [][]*claims.Entry{{goJSON, junit}, {junit, goJSON}} {
		for _, name := range []string{"TestX", "pkg.TestX"} {
			first, second := *order[0], *order[1]
			rep := check(t, newFile(t.TempDir(), &first, &second, skip(name)))
			wantLines(t, rep, "suite "+first.ID+": ok", "suite "+second.ID+": ok", "skip "+name+": ok")
		}
		// With no skip, the test is reported once, under its shorter name.
		first, second := *order[0], *order[1]
		rep := check(t, newFile(t.TempDir(), &first, &second))
		wantLines(t, rep, "suite "+first.ID+": ok", "suite "+second.ID+": ok", "skip TestX: E-SKIP-NO-ENTRY")
	}
}
