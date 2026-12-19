package page

import (
	"bytes"
	"flag"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/ravistakumar/soundline/internal/claims"
)

// smallFile is testdata/cli/page/small.claims, built by hand so that the page can be tested
// without the parser.
func smallFile(dir string) *claims.File {
	return &claims.File{
		Path: filepath.Join(dir, "CLAIMS"), Name: "CLAIMS", Dir: dir,
		Format: 1, Title: "wordcount", Page: "GREEN.md", Timeout: claims.DefaultTimeout,
		Entries: []*claims.Entry{
			{
				Kind: claims.KindClaim, ID: "counts-spaces", Line: 6,
				Says: "Words separated by spaces are counted.", Level: claims.LevelTested,
				Run: "go test -run 'TestSpaces$' -v .", RunLine: 9,
				PassesWith: []string{"--- PASS: TestSpaces"},
			},
			{
				Kind: claims.KindLimit, ID: "tabs", Line: 12,
				Says: "A tab does not separate words.",
				Run:  "go test -tags limits -run 'TestTabs$' .", RunLine: 14,
				FailsWith: []string{"tabs are not separators"},
			},
		},
	}
}

// fullFile is testdata/cli/page/full.claims, built by hand: every kind and every level, notes, a
// block command, a page in a subfolder, trusted files and a limits-doc.
func fullFile(dir string) *claims.File {
	return &claims.File{
		Path: filepath.Join(dir, "CLAIMS"), Name: "CLAIMS", Dir: dir,
		Format: 1, Title: "wordcount", Page: "docs/GREEN.md", Timeout: claims.DefaultTimeout,
		Trusted:   []string{"CLAIMS", "wordcount_test.go", "scripts/check.sh"},
		LimitsDoc: &claims.DocRef{Path: "README.md", Anchor: "limits", Line: 6},
		Entries: []*claims.Entry{
			{
				Kind: claims.KindClaim, ID: "total", Line: 8,
				Says: "`Count` never panics.", Level: claims.LevelProved,
				Run: "set -e\ncd proof\nmake check", RunLine: 11,
				PassesWith: []string{"proof complete", "0 goals left"},
				Note:       "The proof covers inputs up to 1 KiB.",
			},
			{
				Kind: claims.KindClaim, ID: "counts-spaces", Line: 19,
				Says: "Words separated by spaces are counted.", Level: claims.LevelTested,
				Run: "go test -run 'TestSpaces$' -v . | tee out.txt", RunLine: 22,
				PassesWith: []string{"--- PASS: TestSpaces"},
			},
			{
				Kind: claims.KindClaim, ID: "no-alloc", Line: 25,
				Says: "Counting allocates nothing per word.", Level: claims.LevelRead,
				Files: []string{"wordcount.go", "internal"}, By: "the maintainer",
			},
			{
				Kind: claims.KindClaim, ID: "unicode-words", Line: 31,
				Says: "Words are split as Unicode says.", Level: claims.LevelArgued,
				Argument: &claims.DocRef{Path: "DESIGN.md", Anchor: "word-breaks", Line: 34},
			},
			{
				Kind: claims.KindClaim, ID: "utf8", Line: 36,
				Says: "Input is UTF-8.", Level: claims.LevelAssumed,
			},
			{
				Kind: claims.KindLimit, ID: "tabs", Line: 40,
				Says: "A tab does not separate words.",
				Run:  "go test -tags limits -run 'TestTabs$' .", RunLine: 42,
				FailsWith: []string{"tabs are not separators"},
			},
			{
				Kind: claims.KindLimit, ID: "big-input", Line: 45,
				Says: "Inputs over 2 GiB are refused.",
				Run:  "./wc --max 2G huge.txt", RunLine: 47,
				FailsWith: []string{"too large", "2 GiB"}, Exit: 3,
				Note: "Refusing is safer than reading it all into memory.",
			},
			{
				Kind: claims.KindCount, ID: "tests", Line: 53,
				Says: "The tests in the package.",
				Run:  "go test -list . . | grep -c '^Test'", RunLine: 55,
				In: []claims.Place{
					{Path: "README.md", Text: "{} tests", Line: 56},
					{Path: "docs/about.md", Text: "has {} tests", Line: 57},
				},
			},
			{
				Kind: claims.KindSuite, ID: "go", Line: 59,
				Run: "go test -json ./...", RunLine: 60, Format: claims.FormatGoTestJSON,
			},
			{
				Kind: claims.KindSuite, ID: "py", Line: 63,
				Run: "python3 tools/list_skips.py", RunLine: 64, Format: claims.FormatLines,
			},
			{
				Kind: claims.KindSkip, ID: "TestLargeFile", Line: 67,
				Because:  "It needs a 1 GB text file, named by WORDCOUNT_LARGE.",
				Optional: true,
			},
			{
				Kind: claims.KindSkip, ID: "test_windows (tests.test_paths.PathTests)", Line: 71,
				Because: "Windows paths are tested only on Windows.",
			},
		},
	}
}

var update = flag.Bool("update", false, "rewrite the pages in testdata/cli/page from the .claims files beside them")

// TestGolden renders each testdata/cli/page/NAME.claims and compares the page with NAME.md. Run
// go test ./internal/page -update to rewrite the pages, then read the diff.
func TestGolden(t *testing.T) {
	paths, err := filepath.Glob("../../testdata/cli/page/*.claims")
	if err != nil || len(paths) < 3 {
		t.Fatalf("want at least 3 .claims files in testdata/cli/page, found %d (%v)", len(paths), err)
	}
	for _, p := range paths {
		name := strings.TrimSuffix(filepath.Base(p), ".claims")
		t.Run(name, func(t *testing.T) {
			data, err := os.ReadFile(p)
			if err != nil {
				t.Fatal(err)
			}
			got := Render(parse(t, filepath.Join(t.TempDir(), "CLAIMS"), data))
			tablesAreWhole(t, string(got))
			golden := strings.TrimSuffix(p, ".claims") + ".md"
			if *update {
				if err := os.WriteFile(golden, got, 0o644); err != nil {
					t.Fatal(err)
				}
			}
			want, err := os.ReadFile(golden)
			if err != nil {
				t.Fatalf("%v (run go test ./internal/page -update to write it)", err)
			}
			if !bytes.Equal(got, want) {
				t.Errorf("the page for %s differs from %s:\n%s", filepath.Base(p), filepath.Base(golden), diff(string(want), string(got)))
			}
		})
	}
}

// tablesAreWhole checks that every row of every table in page is one line with as many cells as
// its header: a line break or an unescaped | from CLAIMS would break a row.
func tablesAreWhole(t *testing.T, page string) {
	t.Helper()
	unescaped := regexp.MustCompile(`(^|[^\\])\|`)
	cells := -1
	for i, line := range strings.Split(page, "\n") {
		if !strings.HasPrefix(line, "|") {
			cells = -1
			continue
		}
		n := len(unescaped.FindAllString(line, -1))
		if !strings.HasPrefix(line, "| ") || !strings.HasSuffix(line, " |") {
			t.Errorf("line %d is a broken table row: %q", i+1, line)
		}
		if cells == -1 {
			cells = n
		} else if n != cells {
			t.Errorf("line %d has %d cell borders, its table's header %d: %q", i+1, n, cells, line)
		}
	}
}

// TestBlockTexts: a passes-with or fails-with text given as a block keeps its line breaks. The
// page shows each of its lines, in order, on one line of Markdown.
func TestBlockTexts(t *testing.T) {
	for _, tt := range []struct {
		in         string
		cell       bool
		code, text string
	}{
		{"one line", false, "`one line`", `"one line"`},
		{"proof complete\n0 goals left", false,
			"the 2 lines `proof complete` then `0 goals left`", `the 2 lines "proof complete" then "0 goals left"`},
		{"total | 3\n\nend of `report`", true,
			"the 3 lines `total \\| 3` then a blank line then `` end of `report` ``", "the 3 lines \"total \\| 3\" then a blank line then \"end of \\`report\\`\""},
		{"a\n   \n\tb", false, "the 3 lines `a` then a blank line then ` b`", `the 3 lines "a" then a blank line then "b"`},
	} {
		if got := text(tt.in, tt.cell); got != tt.code {
			t.Errorf("text(%q, %v) = %q, want %q", tt.in, tt.cell, got, tt.code)
		}
		if got := quoted([]string{tt.in}, tt.cell)[0]; got != tt.text {
			t.Errorf("quoted(%q, %v) = %q, want %q", tt.in, tt.cell, got, tt.text)
		}
	}
}

// TestParsedMatchesHandBuilt checks that the files built by hand in this test are what the
// parser makes of the fixtures they stand for, so that the tests above test real files.
func TestParsedMatchesHandBuilt(t *testing.T) {
	for name, hand := range map[string]*claims.File{"small": smallFile("/a"), "full": fullFile("/a")} {
		data, err := os.ReadFile("../../testdata/cli/page/" + name + ".claims")
		if err != nil {
			t.Fatal(err)
		}
		parsed := parse(t, "/a/CLAIMS", data)
		if a, b := Render(parsed), Render(hand); !bytes.Equal(a, b) {
			t.Errorf("%s.claims: the parsed file and the one built by hand give different pages:\n%s", name, diff(string(b), string(a)))
		}
	}
}

// TestParsedIsTheSameInEveryFolder parses each fixture as a CLAIMS file in two folders: the pages
// must be the same bytes, and hold neither folder.
func TestParsedIsTheSameInEveryFolder(t *testing.T) {
	paths, _ := filepath.Glob("../../testdata/cli/page/*.claims")
	for _, p := range paths {
		data, err := os.ReadFile(p)
		if err != nil {
			t.Fatal(err)
		}
		one, two := filepath.Join(t.TempDir(), "folder-qx1"), filepath.Join(t.TempDir(), "folder-qx2")
		a := Render(parse(t, filepath.Join(one, "CLAIMS"), data))
		b := Render(parse(t, filepath.Join(two, "CLAIMS"), data))
		if !bytes.Equal(a, b) {
			t.Errorf("%s: two folders gave two pages:\n%s", p, diff(string(a), string(b)))
		}
		for _, dir := range []string{one, two, "folder-qx", os.TempDir()} {
			if bytes.Contains(a, []byte(dir)) {
				t.Errorf("%s: the page holds %q", p, dir)
			}
		}
	}
}

// parse parses data as the CLAIMS file at path, which must have no problem.
func parse(t *testing.T, path string, data []byte) *claims.File {
	t.Helper()
	f, problems := claims.Parse(path, data)
	if len(problems) > 0 {
		t.Fatalf("%s has problems: %+v", path, problems)
	}
	return f
}

func TestRenderSmall(t *testing.T) {
	want, err := os.ReadFile("../../testdata/cli/page/small.md")
	if err != nil {
		t.Fatal(err)
	}
	got := Render(smallFile(t.TempDir()))
	if !bytes.Equal(got, want) {
		t.Errorf("Render(small) differs from testdata/cli/page/small.md:\n%s", diff(string(want), string(got)))
	}
}

func TestRenderIsTheSameInEveryFolder(t *testing.T) {
	a := Render(fullFile(filepath.Join(t.TempDir(), "one", "repo")))
	b := Render(fullFile(filepath.Join(t.TempDir(), "two", "other-name")))
	if !bytes.Equal(a, b) {
		t.Errorf("the same CLAIMS gave two pages in two folders:\n%s", diff(string(a), string(b)))
	}
	if !bytes.Equal(a, Render(fullFile("/elsewhere"))) {
		t.Error("Render gave different bytes for a third folder")
	}
	for _, bad := range []string{"/Users/", "/home/", "/tmp", "/private/", "/elsewhere", "one/repo", "other-name", `C:\`} {
		if bytes.Contains(a, []byte(bad)) {
			t.Errorf("the page holds %q, which comes from the machine", bad)
		}
	}
}

// TestRenderShape checks the rules every page follows, on files of several shapes.
func TestRenderShape(t *testing.T) {
	files := map[string]*claims.File{
		"small": smallFile("/a"),
		"full":  fullFile("/a"),
		"bare": {
			Path: "CLAIMS", Name: "CLAIMS", Dir: "/a", Format: 1,
			Entries: []*claims.Entry{{Kind: claims.KindClaim, ID: "given", Line: 3, Says: "It is given.", Level: claims.LevelAssumed}},
		},
	}
	for name, f := range files {
		t.Run(name, func(t *testing.T) {
			page := string(Render(f))
			if !strings.HasSuffix(page, "\n") || strings.HasSuffix(page, "\n\n") {
				t.Error("the page must end with exactly one line break")
			}
			if strings.Contains(page, "\r") {
				t.Error("the page holds a carriage return")
			}
			if strings.Contains(page, "\n\n\n") {
				t.Error("the page holds two blank lines in a row")
			}
			for i, line := range strings.Split(page, "\n") {
				if strings.TrimRight(line, " \t") != line {
					t.Errorf("line %d ends with a space: %q", i+1, line)
				}
				if strings.Contains(line, "<!--") {
					if i != 2 {
						t.Errorf("line %d: the only HTML comment must be line 3", i+1)
					}
					continue
				}
				if html.MatchString(withoutCode(line)) {
					t.Errorf("line %d holds HTML: %q", i+1, line)
				}
			}
			if !bytes.Equal(Render(f), []byte(page)) {
				t.Error("two renders of the same file differ")
			}
		})
	}
}

// html matches a < that is not escaped, outside code spans.
var html = regexp.MustCompile(`(^|[^\\])<`)

// withoutCode returns line with its code spans removed.
func withoutCode(line string) string {
	return regexp.MustCompile("(`+)[^`]*?(`+)").ReplaceAllString(line, "")
}

func TestRenderSections(t *testing.T) {
	full := string(Render(fullFile("/a")))
	order := []string{
		"# What a green build means in wordcount\n",
		"\n## Limits\n",
		"\n## Claims\n",
		"\n### Proved\n",
		"\n### Tested\n",
		"\n### Read\n",
		"\n### Argued\n",
		"\n### Assumed\n",
		"\n## Numbers in the documents\n",
		"\n## Skipped tests\n",
		"\n## What a green build does not show\n",
		"\n## To trust a green build, read\n",
	}
	at := 0
	for _, h := range order {
		i := strings.Index(full[at:], h)
		if i < 0 {
			t.Fatalf("the full page lacks %q after byte %d:\n%s", h, at, full)
		}
		at += i + len(h)
	}

	small := string(Render(smallFile("/a")))
	for _, h := range []string{"### Proved", "### Read", "### Argued", "### Assumed", "## Numbers in the documents", "## Skipped tests"} {
		if strings.Contains(small, h) {
			t.Errorf("the small page has an empty section %q", h)
		}
	}

	bare := string(Render(&claims.File{Name: "CLAIMS", Format: 1, Entries: []*claims.Entry{
		{Kind: claims.KindClaim, ID: "given", Says: "It is given.", Level: claims.LevelAssumed},
	}}))
	for _, want := range []string{
		"# What a green build means\n",
		"## Limits\n\nCLAIMS states no limits.\n",
		"## What a green build does not show\n",
		"## To trust a green build, read\n\n- [CLAIMS](CLAIMS): what each check runs or reads.\n",
		"of which 0 are checked by a command",
	} {
		if !strings.Contains(bare, want) && !strings.Contains(oneLine(bare), want) {
			t.Errorf("a file with one assumed claim and no title: the page lacks %q:\n%s", want, bare)
		}
	}
	if strings.Contains(bare, "out of date") {
		t.Error("a file without page must not say that check fails when the page is out of date")
	}
}

func TestRenderFullDetails(t *testing.T) {
	full := string(Render(fullFile("/a")))
	for _, want := range []string{
		// Links are relative to the page's folder, docs.
		"- [CLAIMS](../CLAIMS): what each check runs or reads.\n- [wordcount_test.go](../wordcount_test.go)\n- [scripts/check.sh](../scripts/check.sh)\n",
		"[README.md#limits](../README.md#limits)",
		"[DESIGN.md#word-breaks](../DESIGN.md#word-breaks)",
		"[wordcount.go](../wordcount.go), [internal](../internal); read by the maintainer",
		"`{} tests` in [README.md](../README.md); `has {} tests` in [docs/about.md](about.md)",
		// A block command: its first line, how many lines, where.
		"`set -e` (3 lines, CLAIMS line 11), which must print `proof complete` and `0 goals left`",
		// A | in a table is escaped, also inside a code span.
		"`go test -list . . \\| grep -c '^Test'`",
		"`go test -run 'TestSpaces$' -v . \\| tee out.txt`",
		// The author's code span is kept.
		"| total | `Count` never panics. The proof covers inputs up to 1 KiB. |",
		// Limits: texts, exit status, note.
		"- **big-input**: Inputs over 2 GiB are refused. The case `./wc --max 2G huge.txt` fails with \"too large\" and \"2 GiB\" and exits with status 3. Refusing is safer than reading it all into memory.\n",
		// Skips: the test's name as code, every run or some runs, and where they are read from.
		"| `TestLargeFile` | It needs a 1 GB text file, named by WORDCOUNT_LARGE. | some runs |",
		"| `test_windows (tests.test_paths.PathTests)` | Windows paths are tested only on Windows. | every run |",
		"Read from: suite go (`go test -json ./...`) and suite py (`python3 tools/list_skips.py`), whose commands must exit 0.\n",
		// The levels and features in use add bullets.
		"- That a person really read the files",
		"- That an argument is sound.",
		"- That the assumptions hold.",
		"- That other numbers in the documents are right.",
		"- That a lines suite names every skipped test",
		"5 claims, of which 2 are checked by a command, 2 limits, 1 number in the documents and 2 skipped tests.",
	} {
		if !strings.Contains(full, want) && !strings.Contains(oneLine(full), want) {
			t.Errorf("the full page lacks %q:\n%s", want, full)
		}
	}
	// CLAIMS is in trusted too, but is listed once.
	if n := strings.Count(full, "[CLAIMS]("); n != 1 {
		t.Errorf("CLAIMS is listed %d times in the trust section, want once", n)
	}
	if strings.Contains(full, "Whether any test was skipped") {
		t.Error("a file with suites must not say that no suite is read")
	}
}

func TestCode(t *testing.T) {
	tests := []struct {
		in   string
		cell bool
		want string
	}{
		{"go test ./...", false, "`go test ./...`"},
		{"echo `date`", false, "`` echo `date` ``"},
		{"`date`", false, "`` `date` ``"},
		{"a ``b`` c", false, "```a ``b`` c```"},
		{"a | b", true, "`a \\| b`"},
		{"a | b", false, "`a | b`"},
		{" leading", false, "` leading`"},
	}
	for _, tt := range tests {
		if got := code(tt.in, tt.cell); got != tt.want {
			t.Errorf("code(%q, %v) = %q, want %q", tt.in, tt.cell, got, tt.want)
		}
	}
}

func TestProse(t *testing.T) {
	tests := []struct {
		in   string
		cell bool
		want string
	}{
		{"Words are counted.", false, "Words are counted."},
		{"`Parse` never panics.", false, "`Parse` never panics."},
		{"Uses a < b and *stars* and [x](y).", false, `Uses a \< b and \*stars\* and \[x\](y).`},
		{"Costs $5 & more ~ less.", false, `Costs \$5 \& more \~ less.`},
		{"a_b keeps it, _c_ does not", false, `a_b keeps it, \_c\_ does not`},
		{`back\slash`, false, `back\\slash`},
		{"one ` tick", false, "one \\` tick"},
		{"`a < b | c` and d | e", true, "`a < b \\| c` and d \\| e"},
		{"line\nbreak\tand tab", false, "line break and tab"},
		{"  spaced  ", false, "spaced"},
	}
	for _, tt := range tests {
		if got := prose(tt.in, tt.cell); got != tt.want {
			t.Errorf("prose(%q, %v) = %q, want %q", tt.in, tt.cell, got, tt.want)
		}
	}
}

func TestLink(t *testing.T) {
	tests := []struct {
		pageDir, path, anchor, want string
	}{
		{".", "README.md", "", "[README.md](README.md)"},
		{".", "README.md", "limits", "[README.md#limits](README.md#limits)"},
		{"docs", "README.md", "", "[README.md](../README.md)"},
		{"docs", "docs/format.md", "", "[docs/format.md](format.md)"},
		{"docs/a", "docs/b/c.md", "", "[docs/b/c.md](../b/c.md)"},
		{"docs", "docs", "", "[docs](.)"},
		{".", ".", "", "[.](.)"},
		{"docs", ".", "", "[.](..)"},
		{".", "my file (1).md", "", `[my file (1).md](my%20file%20%281%29.md)`},
		{".", "notes_v2.md", "", "[notes_v2.md](notes_v2.md)"},
		{".", "a*b.md", "", `[a\*b.md](a%2Ab.md)`},
	}
	for _, tt := range tests {
		if got := link(tt.pageDir, tt.path, tt.anchor, false); got != tt.want {
			t.Errorf("link(%q, %q, %q) = %q, want %q", tt.pageDir, tt.path, tt.anchor, got, tt.want)
		}
	}
	if got := link(".", "a|b.md", "", true); got != `[a\|b.md](a%7Cb.md)` {
		t.Errorf("a | in a link in a table cell: got %q", got)
	}
}

// oneLine returns s with each line break and the indentation after it turned into one space, as
// Markdown reads a paragraph or a list item.
func oneLine(s string) string {
	return regexp.MustCompile(`\n +|\n`).ReplaceAllString(s, " ")
}

// diff returns the first line where want and got differ, with a little context.
func diff(want, got string) string {
	w, g := strings.Split(want, "\n"), strings.Split(got, "\n")
	for i := 0; i < len(w) || i < len(g); i++ {
		var wl, gl string
		if i < len(w) {
			wl = w[i]
		}
		if i < len(g) {
			gl = g[i]
		}
		if wl != gl {
			return "line " + strconv.Itoa(i+1) + ":\nwant: " + wl + "\ngot:  " + gl
		}
	}
	return "(no line differs)"
}

func TestWrap(t *testing.T) {
	long := strings.Repeat("word ", 18) // 90 bytes with the trailing space
	tests := []struct {
		in, first, rest, want string
	}{
		{"a b c", "", "", "a b c"},
		{long + "abcdefghij", "", "", strings.TrimSpace(long) + " abcdefghij"},
		{long + "abcdefghijk", "", "", strings.TrimSpace(long) + "\nabcdefghijk"},
		// A code span or a link's text is never split across lines.
		{long + "`soundline check` runs", "", "", strings.TrimSpace(long) + "\n`soundline check` runs"},
		{long + "[Numbers in the documents](#numbers-in-the-documents) x", "- ", "  ", "- " + strings.TrimSpace(long) + "\n  [Numbers in the documents](#numbers-in-the-documents) x"},
	}
	for _, tt := range tests {
		if got := wrap(tt.in, tt.first, tt.rest); got != tt.want {
			t.Errorf("wrap(%q) =\n%s\nwant\n%s", tt.in, got, tt.want)
		}
		for _, line := range strings.Split(wrap(tt.in, tt.first, tt.rest), "\n") {
			if len(line) > 100 && strings.Count(line, " ") > 0 && !strings.Contains(line, "`") && !strings.Contains(line, "[") {
				t.Errorf("a line is longer than 100 bytes: %q", line)
			}
		}
	}
}
