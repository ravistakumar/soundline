// Package suite reads the results of a test run, to find the tests it skipped
// (docs/format.md, "suite").
//
// Each reader takes the stream as it comes and holds at most one line (go-test-json, lines) or one
// XML token (junit-xml) at a time, besides what it has found.
package suite

import (
	"bufio"
	"bytes"
	"cmp"
	"encoding/json"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"slices"
	"strings"
)

// Test is a skipped test. Name is the short name (go: the Test field; junit: the name
// attribute; lines: the line); Full is the long one (go: Package + "." + Test; junit:
// classname + "." + name, or name without a classname; lines: the line).
type Test struct {
	Name string
	Full string
}

// Results is what a run shows.
type Results struct {
	// Ran is the number of tests that passed or failed. It is 0 for ReadLines.
	Ran int
	// Skipped lists each skipped test once, sorted by Full.
	Skipped []Test
}

// ReadGoTestJSON reads the standard output of go test -json. Lines that are not JSON objects are
// ignored; it returns an error when there is no event at all.
//
// An event is a JSON object with an Action. For each test (Package and Test, with Test not empty)
// the last of its pass, fail and skip events counts: pass and fail mean it ran, skip that it was
// skipped. Other actions (run, output, pause, cont, ...) and events without a Test, such as the
// "skip" of a package with no test files or a build failure, change nothing. Without a Package
// (go tool test2json run without -p), Full is the test's name.
func ReadGoTestJSON(r io.Reader) (Results, error) {
	type key struct{ pkg, test string }
	last := make(map[key]string) // the test's last pass, fail or skip
	events := 0
	err := eachLine(r, func(line []byte) {
		line = bytes.TrimSpace(line)
		if len(line) == 0 || line[0] != '{' {
			return
		}
		var ev struct {
			Action  string
			Package string
			Test    string
		}
		if json.Unmarshal(line, &ev) != nil || ev.Action == "" {
			return
		}
		events++
		if ev.Test == "" {
			return
		}
		switch ev.Action {
		case "pass", "fail", "skip":
			last[key{ev.Package, ev.Test}] = ev.Action
		}
	})
	if err != nil {
		return Results{}, fmt.Errorf("cannot read the output: %w", err)
	}
	if events == 0 {
		return Results{}, errors.New("no go test -json event in the output")
	}
	var res Results
	for k, action := range last {
		if action != "skip" {
			res.Ran++
			continue
		}
		full := k.test
		if k.pkg != "" {
			full = k.pkg + "." + k.test
		}
		res.Skipped = append(res.Skipped, Test{Name: k.test, Full: full})
	}
	res.Skipped = sortTests(res.Skipped)
	return res, nil
}

// ReadJUnitXML reads JUnit XML. It returns an error when the XML is malformed or has no
// testsuites or testsuite root.
//
// Every testcase element counts, at any depth: one with a skipped child element was skipped, any
// other ran (with or without a failure or error). Its name attribute is Name, and classname "."
// name is Full (or the name alone without a classname); both are trimmed of spaces. A skipped
// testcase without a name is an error, as no skip could name it. Whatever comes before the
// first "<?xml" or "<testsuite" (a banner that npm test prints first, say) is skipped unread, so
// it may hold "&" or "<". Several reports one after another are all read; every top-level element
// must be testsuites or testsuite, and text between reports must be valid XML text. The XML may be
// UTF-8, ISO-8859-1 or US-ASCII. Line numbers in errors count from the start of the output.
func ReadJUnitXML(r io.Reader) (Results, error) {
	r, skipped, err := skipToReport(r)
	if err != nil {
		return Results{}, fmt.Errorf("cannot read the output: %w", err)
	}
	d := xml.NewDecoder(r)
	d.CharsetReader = charsetReader
	type testcase struct {
		depth           int // the number of elements around it
		name, classname string
		line            int
		skipped         bool
	}
	var (
		res     Results
		open    []testcase // the testcases being read, innermost last
		depth   int        // the number of elements open
		reports int        // top-level elements read
	)
	for {
		tok, err := d.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			var syntax *xml.SyntaxError
			if errors.As(err, &syntax) {
				syntax.Line += skipped
			}
			return Results{}, fmt.Errorf("cannot read the JUnit XML: %w", err)
		}
		switch t := tok.(type) {
		case xml.StartElement:
			name := t.Name.Local
			if depth == 0 {
				if name != "testsuites" && name != "testsuite" {
					return Results{}, fmt.Errorf("the top-level element <%s> is neither <testsuites> nor <testsuite>", name)
				}
				reports++
			}
			switch {
			case name == "testcase":
				line, _ := d.InputPos()
				line += skipped
				open = append(open, testcase{depth: depth, name: attr(t, "name"), classname: attr(t, "classname"), line: line})
			case name == "skipped" && len(open) > 0 && open[len(open)-1].depth == depth-1:
				open[len(open)-1].skipped = true
			}
			depth++
		case xml.EndElement:
			depth--
			n := len(open)
			if n == 0 || open[n-1].depth != depth {
				continue
			}
			tc := open[n-1]
			open = open[:n-1]
			if !tc.skipped {
				res.Ran++
				continue
			}
			if tc.name == "" {
				return Results{}, fmt.Errorf("the skipped <testcase> on line %d has no name attribute", tc.line)
			}
			full := tc.name
			if tc.classname != "" {
				full = tc.classname + "." + tc.name
			}
			res.Skipped = append(res.Skipped, Test{Name: tc.name, Full: full})
		}
	}
	if reports == 0 {
		return Results{}, errors.New("no <testsuites> or <testsuite> element in the output")
	}
	res.Skipped = sortTests(res.Skipped)
	return res, nil
}

// ReadLines reads one skipped test per line. Lines are trimmed; blank lines are ignored.
// A test named on several lines counts once. A byte order mark at the start is ignored.
func ReadLines(r io.Reader) (Results, error) {
	var res Results
	seen := make(map[string]bool)
	first := true
	err := eachLine(r, func(line []byte) {
		if first {
			line = bytes.TrimPrefix(line, []byte("\ufeff"))
			first = false
		}
		name := strings.TrimSpace(string(line))
		if name == "" || seen[name] {
			return
		}
		seen[name] = true
		res.Skipped = append(res.Skipped, Test{Name: name, Full: name})
	})
	if err != nil {
		return Results{}, fmt.Errorf("cannot read the output: %w", err)
	}
	res.Skipped = sortTests(res.Skipped)
	return res, nil
}

// skipToReport skips what comes before the first "<?xml" or "<testsuite" in r, holding only a
// small buffer, and returns the rest and the number of line breaks it skipped. When there is no
// such start the rest is empty.
func skipToReport(r io.Reader) (io.Reader, int, error) {
	br := bufio.NewReader(r)
	lines := 0
	for {
		c, err := br.ReadByte()
		if err == io.EOF {
			return br, lines, nil
		}
		if err != nil {
			return nil, 0, err
		}
		switch c {
		case '\n':
			lines++
		case '<':
			next, _ := br.Peek(len("testsuite"))
			if bytes.HasPrefix(next, []byte("?xml")) || bytes.HasPrefix(next, []byte("testsuite")) {
				return io.MultiReader(strings.NewReader("<"), br), lines, nil
			}
		}
	}
}

// eachLine calls fn with each line of r, without its line break. The slice is valid only during
// the call. A line may be of any length; only the current one is held.
func eachLine(r io.Reader, fn func(line []byte)) error {
	br := bufio.NewReaderSize(r, 64<<10)
	var long []byte // a line longer than the buffer, gathered piece by piece
	for {
		piece, err := br.ReadSlice('\n')
		if err == bufio.ErrBufferFull {
			long = append(long, piece...)
			continue
		}
		if err != nil && err != io.EOF {
			return err
		}
		line := piece
		if len(long) > 0 {
			line = append(long, piece...)
			long = nil
		}
		if len(line) > 0 {
			fn(bytes.TrimSuffix(line, []byte("\n")))
		}
		if err == io.EOF {
			return nil
		}
	}
}

// sortTests sorts tests by Full (then Name) and drops repeats.
func sortTests(tests []Test) []Test {
	slices.SortFunc(tests, func(a, b Test) int {
		if c := cmp.Compare(a.Full, b.Full); c != 0 {
			return c
		}
		return cmp.Compare(a.Name, b.Name)
	})
	return slices.Compact(tests)
}

// attr returns the value of the element's attribute name, without a namespace, trimmed.
func attr(e xml.StartElement, name string) string {
	for _, a := range e.Attr {
		if a.Name.Space == "" && a.Name.Local == name {
			return strings.TrimSpace(a.Value)
		}
	}
	return ""
}
