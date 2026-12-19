package suite

import (
	"errors"
	"io"
	"os"
	"reflect"
	"strings"
	"testing"
	"testing/iotest"
)

func open(t *testing.T, name string) *os.File {
	t.Helper()
	f, err := os.Open(name)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { f.Close() })
	return f
}

func checkResults(t *testing.T, got Results, err error, want Results) {
	t.Helper()
	if err != nil {
		t.Fatalf("error: %v", err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got  %+v\nwant %+v", got, want)
	}
}

// --- go-test-json ---

func TestGoTestJSONFromARealRun(t *testing.T) {
	// testdata/go-test.json: TestPass passes, TestFail fails, TestSkip is skipped, TestTable passes
	// with TestTable/runs passing and TestTable/skipped skipped, and the package notests, which
	// has no tests, is reported skipped at package level and must not count.
	got, err := ReadGoTestJSON(open(t, "testdata/go-test.json"))
	checkResults(t, got, err, Results{
		Ran: 4,
		Skipped: []Test{
			{Name: "TestSkip", Full: "example.com/fixture/words.TestSkip"},
			{Name: "TestTable/skipped", Full: "example.com/fixture/words.TestTable/skipped"},
		},
	})
}

func TestGoTestJSONBuildFailure(t *testing.T) {
	// A package that does not compile gives events but no test: nothing ran, nothing was skipped,
	// and it is not an error of the reader (the command's exit status tells that it failed).
	got, err := ReadGoTestJSON(open(t, "testdata/go-build-failure.json"))
	checkResults(t, got, err, Results{})
}

func TestGoTestJSONNoEvent(t *testing.T) {
	for name, in := range map[string]string{
		"empty":             "",
		"blank lines":       "\n\n  \n",
		"plain go test":     "=== RUN   TestA\n--- PASS: TestA (0.00s)\nPASS\nok  \texample.com/a\t0.01s\n",
		"not objects":       "[1, 2]\n\"text\"\n42\nnull\ntrue\n",
		"broken objects":    "{\"Action\":\"pass\"\n{not json}\n{\"Action\": \"pass\", }\n",
		"objects, no event": "{}\n{\"Action\":\"\"}\n{\"Package\":\"a\",\"Test\":\"TestA\"}\n{\"Action\":42}\n",
	} {
		t.Run(name, func(t *testing.T) {
			got, err := ReadGoTestJSON(strings.NewReader(in))
			if err == nil {
				t.Fatalf("no error; results %+v", got)
			}
			if !strings.Contains(err.Error(), "go test -json") {
				t.Errorf("error %q does not say what was expected", err)
			}
		})
	}
}

func TestGoTestJSONIgnoresOtherLines(t *testing.T) {
	in := "go: downloading example.com/dep v1.0.0\n" +
		"\n" +
		`{"Action":"run","Package":"a","Test":"TestA"}` + "\r\n" +
		"some text a test printed straight to standard output\n" +
		`   {"Action":"pass","Package":"a","Test":"TestA"}   ` + "\n" +
		`{"Action":"skip","Package":"a","Test":"TestB"} trailing text` + "\n" +
		`[{"Action":"skip","Package":"a","Test":"TestC"}]` + "\n" +
		`{"Action":"skip","Package":"a","Test":"TestD"}` // no line break at the end
	got, err := ReadGoTestJSON(strings.NewReader(in))
	checkResults(t, got, err, Results{Ran: 1, Skipped: []Test{{Name: "TestD", Full: "a.TestD"}}})
}

func TestGoTestJSONLastOutcomeCounts(t *testing.T) {
	// As with -count=2: a test that passed and then was skipped is skipped; one skipped and then
	// passed ran. Output after the outcome, and the run, pause and cont actions, change nothing.
	in := strings.Join([]string{
		`{"Action":"run","Package":"a","Test":"TestFirstPassThenSkip"}`,
		`{"Action":"pass","Package":"a","Test":"TestFirstPassThenSkip"}`,
		`{"Action":"run","Package":"a","Test":"TestFirstPassThenSkip"}`,
		`{"Action":"skip","Package":"a","Test":"TestFirstPassThenSkip"}`,
		`{"Action":"run","Package":"a","Test":"TestFirstSkipThenPass"}`,
		`{"Action":"skip","Package":"a","Test":"TestFirstSkipThenPass"}`,
		`{"Action":"run","Package":"a","Test":"TestFirstSkipThenPass"}`,
		`{"Action":"pause","Package":"a","Test":"TestFirstSkipThenPass"}`,
		`{"Action":"cont","Package":"a","Test":"TestFirstSkipThenPass"}`,
		`{"Action":"pass","Package":"a","Test":"TestFirstSkipThenPass"}`,
		`{"Action":"output","Package":"a","Test":"TestFirstSkipThenPass","Output":"late\n"}`,
		`{"Action":"run","Package":"a","Test":"TestFails"}`,
		`{"Action":"fail","Package":"a","Test":"TestFails"}`,
		`{"Action":"run","Package":"a","Test":"TestNeverEnds"}`,
		`{"Action":"output","Package":"a","Test":"TestNeverEnds","Output":"panic: boom\n"}`,
		`{"Action":"skip","Package":"b"}`,
		`{"Action":"fail","Package":"a"}`,
	}, "\n")
	got, err := ReadGoTestJSON(strings.NewReader(in))
	checkResults(t, got, err, Results{
		Ran:     2,
		Skipped: []Test{{Name: "TestFirstPassThenSkip", Full: "a.TestFirstPassThenSkip"}},
	})
}

func TestGoTestJSONSameNameInTwoPackages(t *testing.T) {
	in := `{"Action":"skip","Package":"example.com/m/b","Test":"TestX"}` + "\n" +
		`{"Action":"skip","Package":"example.com/m/a","Test":"TestX"}` + "\n" +
		`{"Action":"skip","Package":"example.com/m/a","Test":"TestX"}` + "\n" +
		`{"Action":"pass","Package":"example.com/m/a","Test":"TestY"}` + "\n" +
		`{"Action":"pass","Package":"example.com/m/b","Test":"TestY"}` + "\n"
	got, err := ReadGoTestJSON(strings.NewReader(in))
	checkResults(t, got, err, Results{
		Ran: 2,
		Skipped: []Test{
			{Name: "TestX", Full: "example.com/m/a.TestX"},
			{Name: "TestX", Full: "example.com/m/b.TestX"},
		},
	})
}

func TestGoTestJSONWithoutPackage(t *testing.T) {
	// go tool test2json without -p names no package: the full name is the test's name.
	in := `{"Action":"run","Test":"TestA"}` + "\n" +
		`{"Action":"skip","Test":"TestA"}` + "\n" +
		`{"Action":"pass","Test":"TestB"}` + "\n" +
		`{"Action":"pass"}` + "\n"
	got, err := ReadGoTestJSON(strings.NewReader(in))
	checkResults(t, got, err, Results{Ran: 1, Skipped: []Test{{Name: "TestA", Full: "TestA"}}})
}

func TestGoTestJSONLongLine(t *testing.T) {
	long := strings.Repeat("x", 300_000)
	in := `{"Action":"output","Package":"a","Test":"TestA","Output":"` + long + `\n"}` + "\n" +
		`{"Action":"skip","Package":"a","Test":"TestA"}` + "\n" +
		long + "\n" +
		`{"Action":"pass","Package":"a","Test":"TestB"}` + "\n"
	got, err := ReadGoTestJSON(strings.NewReader(in))
	checkResults(t, got, err, Results{Ran: 1, Skipped: []Test{{Name: "TestA", Full: "a.TestA"}}})
}

func TestGoTestJSONReadsAStream(t *testing.T) {
	// One byte at a time, as a pipe may give it.
	got, err := ReadGoTestJSON(iotest.OneByteReader(open(t, "testdata/go-test.json")))
	if err != nil || got.Ran != 4 || len(got.Skipped) != 2 {
		t.Errorf("got %+v, %v", got, err)
	}
}

// --- junit-xml ---

func TestJUnitXMLFromNode(t *testing.T) {
	// testdata/node-junit.xml: two tests pass; test.skip twice, t.skip once and test.todo once are
	// reported as <skipped>. Node gives every testcase the classname "test".
	got, err := ReadJUnitXML(open(t, "testdata/node-junit.xml"))
	checkResults(t, got, err, Results{
		Ran: 2,
		Skipped: []Test{
			{Name: "needs a large file", Full: "test.needs a large file"},
			{Name: "reads a 1 GB file", Full: "test.reads a 1 GB file"},
			{Name: "skips itself", Full: "test.skips itself"},
			{Name: "splits on tabs", Full: "test.splits on tabs"},
		},
	})
}

func TestJUnitXMLHandWritten(t *testing.T) {
	// testdata/handwritten-junit.xml: pytest's shape and JUnit 5's, nested. A testcase with a
	// <failure> or an <error> ran; "<skipped/>" inside CDATA is text, not an element.
	got, err := ReadJUnitXML(open(t, "testdata/handwritten-junit.xml"))
	checkResults(t, got, err, Results{
		Ran: 5,
		Skipped: []Test{
			{Name: "readsLargeFile()", Full: "com.example.WordsTest$Tabs.readsLargeFile()"},
			{Name: "standalone check", Full: "standalone check"},
			{Name: "test_read_windows", Full: "tests.test_io.test_read_windows"},
			{Name: "test_large_file", Full: "tests.test_words.test_large_file"},
		},
	})
}

func TestJUnitXMLTestsuiteRoot(t *testing.T) {
	// Maven Surefire writes one file per class, with a testsuite root.
	in := `<?xml version="1.0" encoding="UTF-8"?>
<testsuite xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance" name="com.example.WordsTest" time="0.02" tests="3" errors="0" skipped="1" failures="1">
  <testcase name="spaces" classname="com.example.WordsTest" time="0.01"/>
  <testcase name="tabs" classname="com.example.WordsTest" time="0.01">
    <failure message="expected: &lt;2&gt; but was: &lt;1&gt;" type="org.opentest4j.AssertionFailedError"><![CDATA[stack]]></failure>
  </testcase>
  <testcase name="largeFile" classname="com.example.WordsTest" time="0">
    <skipped/>
  </testcase>
</testsuite>
`
	got, err := ReadJUnitXML(strings.NewReader(in))
	checkResults(t, got, err, Results{
		Ran:     2,
		Skipped: []Test{{Name: "largeFile", Full: "com.example.WordsTest.largeFile"}},
	})
}

func TestJUnitXMLSkippedMustBeAChild(t *testing.T) {
	in := `<testsuites><testsuite>
  <testcase name="a"><properties><skipped/></properties></testcase>
  <testcase name="b"><skipped></skipped><system-out>out</system-out></testcase>
  <testcase name="c"><system-out>out</system-out><skipped message="late"/></testcase>
</testsuite></testsuites>`
	got, err := ReadJUnitXML(strings.NewReader(in))
	checkResults(t, got, err, Results{
		Ran:     1,
		Skipped: []Test{{Name: "b", Full: "b"}, {Name: "c", Full: "c"}},
	})
}

func TestJUnitXMLNamesAreTrimmedAndCountedOnce(t *testing.T) {
	in := `<testsuites>
  <testsuite name="first"><testcase classname=" pkg.Words " name=" spaces "><skipped/></testcase></testsuite>
  <testsuite name="again"><testcase classname="pkg.Words" name="spaces"><skipped/></testcase></testsuite>
  <testcase classname="" name="bare"><skipped/></testcase>
</testsuites>`
	got, err := ReadJUnitXML(strings.NewReader(in))
	checkResults(t, got, err, Results{
		Skipped: []Test{{Name: "bare", Full: "bare"}, {Name: "spaces", Full: "pkg.Words.spaces"}},
	})
}

func TestJUnitXMLTextAroundTheReport(t *testing.T) {
	// npm test prints a banner on standard output before the reporter's XML.
	in := "\n> example@1.0.0 test\n> node --test --test-reporter=junit\n\n" +
		`<?xml version="1.0" encoding="utf-8"?>` + "\n" +
		`<testsuites><testcase name="a" classname="test"><skipped type="skipped" message="true"/></testcase></testsuites>` + "\n"
	got, err := ReadJUnitXML(strings.NewReader(in))
	checkResults(t, got, err, Results{Skipped: []Test{{Name: "a", Full: "test.a"}}})
}

// A banner may hold characters that XML does not allow in text; it is skipped unread, and line
// numbers in errors still count from the start of the output.
func TestJUnitXMLBannerWithXMLCharacters(t *testing.T) {
	banner := "\n> example@1.0.0 test\n> npm run build && node --test <files>\n\n"
	in := banner + `<testsuites><testcase name="a"><skipped/></testcase></testsuites>` + "\n"
	got, err := ReadJUnitXML(strings.NewReader(in))
	checkResults(t, got, err, Results{Skipped: []Test{{Name: "a", Full: "a"}}})

	in = banner + "<testsuites>\n<testcase>\n<skipped/>\n</testcase>\n</testsuites>\n"
	if _, err := ReadJUnitXML(strings.NewReader(in)); err == nil || !strings.Contains(err.Error(), "line 6 ") {
		t.Errorf("error %v, want it to name line 6, the testcase's line in the output", err)
	}
	in = banner + "<testsuites>\n<testsuite>\n</testsuites>\n"
	if _, err := ReadJUnitXML(strings.NewReader(in)); err == nil || !strings.Contains(err.Error(), "line 7:") {
		t.Errorf("error %v, want it to name line 7, where the XML goes wrong", err)
	}
}

func TestJUnitXMLTwoReports(t *testing.T) {
	// Two runs that each print a report: both are read.
	in := `<?xml version="1.0"?><testsuites><testcase name="a"/></testsuites>` + "\n" +
		`<?xml version="1.0"?><testsuite><testcase name="b"><skipped/></testcase></testsuite>` + "\n"
	got, err := ReadJUnitXML(strings.NewReader(in))
	checkResults(t, got, err, Results{Ran: 1, Skipped: []Test{{Name: "b", Full: "b"}}})
}

func TestJUnitXMLLatin1(t *testing.T) {
	in := "<?xml version=\"1.0\" encoding=\"ISO-8859-1\"?>\n" +
		"<testsuite><testcase name=\"caf\xe9\"><skipped/></testcase></testsuite>\n"
	got, err := ReadJUnitXML(strings.NewReader(in))
	checkResults(t, got, err, Results{Skipped: []Test{{Name: "café", Full: "café"}}})
}

func TestJUnitXMLMalformed(t *testing.T) {
	for name, in := range map[string]string{
		"truncated":          `<testsuites><testsuite><testcase name="a">`,
		"mismatched tags":    `<testsuites><testsuite></testsuites>`,
		"bare ampersand":     `<testsuites><testcase name="a &amp b"/></testsuites>`,
		"unquoted attribute": `<testsuites><testcase name=a/></testsuites>`,
		"stray end tag":      `<testsuites></testsuites></testsuite>`,
		"unknown encoding":   `<?xml version="1.0" encoding="EBCDIC-CP-US"?><testsuites/>`,
	} {
		t.Run(name, func(t *testing.T) {
			got, err := ReadJUnitXML(strings.NewReader(in))
			if err == nil {
				t.Fatalf("no error; results %+v", got)
			}
		})
	}
}

func TestJUnitXMLWrongRoot(t *testing.T) {
	for name, in := range map[string]string{
		"html":           `<!DOCTYPE html><html><body>report</body></html>`,
		"testcase":       `<testcase name="a"><skipped/></testcase>`,
		"other":          `<?xml version="1.0"?><report><testsuite><testcase name="a"/></testsuite></report>`,
		"second root":    `<testsuites/><results/>`,
		"different case": `<TestSuites><testcase name="a"/></TestSuites>`,
	} {
		t.Run(name, func(t *testing.T) {
			got, err := ReadJUnitXML(strings.NewReader(in))
			if err == nil {
				t.Fatalf("no error; results %+v", got)
			}
			if !strings.Contains(err.Error(), "testsuites") {
				t.Errorf("error %q does not name the roots it accepts", err)
			}
		})
	}
}

func TestJUnitXMLNoRoot(t *testing.T) {
	for name, in := range map[string]string{
		"empty":            "",
		"declaration only": `<?xml version="1.0" encoding="utf-8"?>`,
		"text":             "TAP version 13\nok 1 - a\n",
		"comment only":     "<!-- nothing ran -->\n",
	} {
		t.Run(name, func(t *testing.T) {
			got, err := ReadJUnitXML(strings.NewReader(in))
			if err == nil {
				t.Fatalf("no error; results %+v", got)
			}
		})
	}
}

func TestJUnitXMLSkippedWithoutName(t *testing.T) {
	_, err := ReadJUnitXML(strings.NewReader("<testsuite>\n<testcase classname=\"a.B\">\n<skipped/>\n</testcase>\n</testsuite>"))
	if err == nil || !strings.Contains(err.Error(), "name") {
		t.Errorf("error %v, want one about the missing name", err)
	}
	// A testcase without a name that ran is only counted.
	got, err := ReadJUnitXML(strings.NewReader(`<testsuite><testcase classname="a.B"/></testsuite>`))
	checkResults(t, got, err, Results{Ran: 1})
}

func TestJUnitXMLEmptySuite(t *testing.T) {
	// A report in which nothing ran is read; whether that fails the suite is the check's call.
	got, err := ReadJUnitXML(strings.NewReader(`<testsuites name="none" tests="0"></testsuites>`))
	checkResults(t, got, err, Results{})
}

func TestJUnitXMLReadsAStream(t *testing.T) {
	got, err := ReadJUnitXML(iotest.OneByteReader(open(t, "testdata/node-junit.xml")))
	if err != nil || got.Ran != 2 || len(got.Skipped) != 4 {
		t.Errorf("got %+v, %v", got, err)
	}
}

// --- lines ---

func TestLines(t *testing.T) {
	in := "\ufeffTestLarge\n" +
		"\n" +
		"   tests.test_io.TestIO.test_windows   \n" +
		"\t\n" +
		"TestLarge\n" +
		"a name with spaces\r\n" +
		"TestLarge" // no line break at the end
	got, err := ReadLines(strings.NewReader(in))
	checkResults(t, got, err, Results{
		Skipped: []Test{
			{Name: "TestLarge", Full: "TestLarge"},
			{Name: "a name with spaces", Full: "a name with spaces"},
			{Name: "tests.test_io.TestIO.test_windows", Full: "tests.test_io.TestIO.test_windows"},
		},
	})
}

func TestLinesEmpty(t *testing.T) {
	for _, in := range []string{"", "\n", "  \n\t\n\r\n"} {
		got, err := ReadLines(strings.NewReader(in))
		checkResults(t, got, err, Results{})
	}
}

func TestLinesLongLine(t *testing.T) {
	long := strings.Repeat("n", 200_000)
	got, err := ReadLines(strings.NewReader("a\n" + long + "\nb\n"))
	checkResults(t, got, err, Results{Skipped: []Test{{Name: "a", Full: "a"}, {Name: "b", Full: "b"}, {Name: long, Full: long}}})
}

// --- read errors ---

func TestReadErrors(t *testing.T) {
	boom := errors.New("boom")
	readers := map[string]func(io.Reader) (Results, error){
		"go-test-json": ReadGoTestJSON,
		"junit-xml":    ReadJUnitXML,
		"lines":        ReadLines,
	}
	for name, read := range readers {
		t.Run(name, func(t *testing.T) {
			in := io.MultiReader(strings.NewReader(`<testsuites>{"Action":"skip","Test":"TestA"}`+"\n"), iotest.ErrReader(boom))
			if _, err := read(in); !errors.Is(err, boom) {
				t.Errorf("error %v, want one that wraps the read error", err)
			}
		})
	}
}
