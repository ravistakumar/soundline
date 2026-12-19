package check

import (
	"bufio"
	"encoding/json"
	"encoding/xml"
	"io"
	"slices"

	"github.com/ravistakumar/soundline/internal/claims"
)

// suite.Results does not say which tests failed, so check reads the stream a second time for
// that: a suite whose command exits 0 while its results record a failed test, as with
// "go test -json ./... | tee out.json", must not pass.

// failuresOf returns the reader of failed tests for a suite format, or nil for lines, which
// records no outcomes.
func failuresOf(format claims.SuiteFormat) func(io.Reader) []string {
	switch format {
	case claims.FormatGoTestJSON:
		return goTestFailures
	case claims.FormatJUnitXML:
		return junitFailures
	}
	return nil
}

// goTestFailures returns the full names (PACKAGE.TEST) of the tests whose last pass, fail or skip
// event in go test -json output was a fail, and "PACKAGE (the package)" for each named package that
// failed with no failed test (it did not build, or failed outside its tests), sorted. Lines that
// are not JSON objects are ignored.
func goTestFailures(r io.Reader) []string {
	type key struct{ pkg, test string }
	last := make(map[key]string)
	var order []key
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 64<<10), 16<<20)
	for sc.Scan() {
		var ev struct{ Action, Package, Test string }
		if json.Unmarshal(sc.Bytes(), &ev) != nil {
			continue
		}
		switch ev.Action {
		case "pass", "fail", "skip":
			k := key{ev.Package, ev.Test}
			if _, seen := last[k]; !seen {
				order = append(order, k)
			}
			last[k] = ev.Action
		}
	}
	// A line longer than 16 MiB ends the scan; the failures before it are still reported.
	var failed []string
	testFailedIn := make(map[string]bool)
	for _, k := range order {
		if k.test != "" && last[k] == "fail" {
			testFailedIn[k.pkg] = true
			name := k.test
			if k.pkg != "" {
				name = k.pkg + "." + k.test
			}
			failed = append(failed, name)
		}
	}
	for _, k := range order {
		if k.test == "" && k.pkg != "" && last[k] == "fail" && !testFailedIn[k.pkg] {
			failed = append(failed, k.pkg+" (the package)")
		}
	}
	slices.Sort(failed)
	return failed
}

// junitFailures returns the full names (CLASSNAME.NAME, or NAME) of the testcases with a
// failure or error element, sorted. It stops at the first XML error; E4's reader reports that.
func junitFailures(r io.Reader) []string {
	d := xml.NewDecoder(r)
	d.CharsetReader = func(_ string, in io.Reader) (io.Reader, error) { return in, nil }
	var failed []string
	var current string // the testcase being read; "" outside one
	failedHere := false
	for {
		tok, err := d.Token()
		if err != nil {
			break
		}
		switch t := tok.(type) {
		case xml.StartElement:
			switch t.Name.Local {
			case "testcase":
				current, failedHere = testcaseName(t), false
			case "failure", "error":
				if current != "" && !failedHere {
					failed = append(failed, current)
					failedHere = true
				}
			}
		case xml.EndElement:
			if t.Name.Local == "testcase" {
				current = ""
			}
		}
	}
	slices.Sort(failed)
	return failed
}

func testcaseName(e xml.StartElement) string {
	var name, class string
	for _, a := range e.Attr {
		switch a.Name.Local {
		case "name":
			name = a.Value
		case "classname":
			class = a.Value
		}
	}
	if name == "" {
		name = "(unnamed)"
	}
	if class != "" {
		return class + "." + name
	}
	return name
}
