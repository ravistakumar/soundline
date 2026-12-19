package claims

import (
	"encoding/json"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"
)

// The fixtures live at the root of the repository, beside the other packages' fixtures.
const (
	okDir       = "../../testdata/format/ok"
	mustFailDir = "../../testdata/format/must-fail"
)

func TestOKFilesHaveNoProblems(t *testing.T) {
	paths, err := filepath.Glob(filepath.Join(okDir, "*.claims"))
	if err != nil || len(paths) == 0 {
		t.Fatalf("no files in %s (%v)", okDir, err)
	}
	for _, path := range paths {
		t.Run(filepath.Base(path), func(t *testing.T) {
			f, problems := Load(path)
			if len(problems) != 0 {
				t.Fatalf("problems: %v", problems)
			}
			if f == nil || len(f.Entries) == 0 {
				t.Fatalf("no entries in %+v", f)
			}
		})
	}
}

// head is the part of a File above its entries.
type head struct {
	Format      int
	Title       string
	Page        string
	PageLine    int
	Timeout     time.Duration
	Trusted     []string
	TrustedLine int
	LimitsDoc   *DocRef
}

func headOf(f *File) head {
	return head{f.Format, f.Title, f.Page, f.PageLine, f.Timeout, f.Trusted, f.TrustedLine, f.LimitsDoc}
}

func loadOK(t *testing.T, name string) *File {
	t.Helper()
	f, problems := Load(filepath.Join(okDir, name))
	if len(problems) != 0 {
		t.Fatalf("%s: problems: %v", name, problems)
	}
	return f
}

func sameHead(t *testing.T, f *File, want head) {
	t.Helper()
	if got := headOf(f); !reflect.DeepEqual(got, want) {
		t.Errorf("file keys:\n got %s\nwant %s", show(got), show(want))
	}
}

func sameEntries(t *testing.T, got, want []*Entry) {
	t.Helper()
	if len(got) != len(want) {
		t.Errorf("got %d entries, want %d", len(got), len(want))
	}
	for i := 0; i < len(got) && i < len(want); i++ {
		if !reflect.DeepEqual(got[i], want[i]) {
			t.Errorf("entry %d:\n got %s\nwant %s", i+1, show(got[i]), show(want[i]))
		}
	}
}

func show(v any) string {
	b, err := json.Marshal(v)
	if err != nil {
		return err.Error()
	}
	return string(b)
}

func TestEveryKindFields(t *testing.T) {
	f := loadOK(t, "every-kind.claims")
	sameHead(t, f, head{
		Format:      1,
		Title:       "every kind",
		Page:        "docs/GREEN.md",
		PageLine:    4,
		Timeout:     90 * time.Second,
		Trusted:     []string{"CLAIMS", "src/main.go"},
		TrustedLine: 6,
		LimitsDoc:   &DocRef{Path: "README.md", Anchor: "limits", Line: 7},
	})
	sameEntries(t, f.Entries, []*Entry{
		{
			Kind: KindClaim, ID: "proved-sorts", Line: 9,
			Note:       "The proof covers lists of any length.",
			Says:       "The sort is proved correct.",
			Level:      LevelProved,
			PassesWith: []string{"All goals proved"},
			Run:        "make proof", RunLine: 12,
			Timeout: 2 * time.Hour,
		},
		{
			Kind: KindClaim, ID: "tested-counts", Line: 17,
			Note:       "The test reads a fixed text.",
			Says:       "Words separated by spaces are counted.",
			Level:      LevelTested,
			PassesWith: []string{"--- PASS: TestSpaces", "ok"},
			Run:        "go test -run 'TestSpaces$' -v .", RunLine: 21,
		},
		{
			Kind: KindClaim, ID: "read-parser", Line: 26,
			Note:   "Read before the first release.",
			Says:   "The parser rejects lines it does not know.",
			Level:  LevelRead,
			Files:  []string{"internal/parse.go", "docs/format.md"},
			Digest: "sha256:0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef",
			By:     "a reviewer",
		},
		{
			Kind: KindClaim, ID: "argued-no-network", Line: 34,
			Note:     "No test can show an absence.",
			Says:     "The program opens no network connection.",
			Level:    LevelArgued,
			Argument: &DocRef{Path: "DESIGN.md", Anchor: "network", Line: 37},
		},
		{
			Kind: KindClaim, ID: "assumed-utf8", Line: 40,
			Note:  "Other encodings are not supported.",
			Says:  "Input files are UTF-8.",
			Level: LevelAssumed,
		},
		{
			Kind: KindLimit, ID: "tabs", Line: 45,
			Note: "Tabs may come later.",
			Says: "A tab does not separate words.",
			Run:  "go test -tags limits -run 'TestTabs$' .", RunLine: 47,
			Timeout:   time.Minute,
			FailsWith: []string{"tabs are not separators", "FAIL"},
			Exit:      1,
		},
		{
			Kind: KindCount, ID: "tests", Line: 54,
			Note: "Counted by go test -list.",
			Says: "The tests in the package.",
			Run:  "go test -list . . | grep -c '^Test'", RunLine: 56,
			Timeout: 5 * time.Minute,
			In: []Place{
				{Path: "README.md", Text: "{} tests", Line: 57},
				{Path: "docs/index.md", Text: "There are {} tests.", Line: 58},
			},
		},
		{
			Kind: KindSuite, ID: "go", Line: 63,
			Note: "Every package.",
			Run:  "go test -json ./...", RunLine: 64,
			Timeout: 10 * time.Minute,
			Format:  FormatGoTestJSON,
		},
		{
			Kind: KindSuite, ID: "junit", Line: 69,
			Run: "npm test", RunLine: 70,
			Format: FormatJUnitXML,
			Report: "reports/junit.xml",
		},
		{
			Kind: KindSuite, ID: "listed", Line: 74,
			Run: "./list-skips.sh", RunLine: 75,
			Format: FormatLines,
		},
		{
			Kind: KindSkip, ID: "TestLargeFile", Line: 78,
			Note:     "Run it by hand before a release.",
			Because:  "It needs a 1 GB text file, named by WORDCOUNT_LARGE.",
			Optional: true,
		},
		{
			Kind: KindSkip, ID: "TestWindowsPaths", Line: 83,
			Note:    "CI runs on macOS and Linux.",
			Because: "The test runs only on Windows, which CI does not have.",
		},
	})
}

func TestBlockFields(t *testing.T) {
	f := loadOK(t, "blocks.claims")
	sameHead(t, f, head{
		Format:      1,
		Timeout:     DefaultTimeout,
		Trusted:     []string{"CLAIMS", "src/a.go", "src/b.go"},
		TrustedLine: 3,
	})
	sameEntries(t, f.Entries, []*Entry{
		{
			Kind: KindClaim, ID: "block-run", Line: 7,
			Note:       "A note on two lines.",
			Says:       "A claim whose says is given as a block.",
			Level:      LevelTested,
			PassesWith: []string{"--- PASS: TestA\n--- PASS: TestB"},
			Run:        "set -e\ngo build ./...\n\nif true; then\n    go test ./...\nfi", RunLine: 12,
		},
		{
			Kind: KindClaim, ID: "read-block", Line: 28,
			Says:  "Files given as a block.",
			Level: LevelRead,
			Files: []string{"a.go", "docs", "b.go"},
			By:    "a reviewer",
		},
		{
			Kind: KindCount, ID: "block-in", Line: 39,
			Says: "A count whose in is a block.",
			Run:  "go test -list . . |\n    grep -c '^Test'", RunLine: 41,
			In: []Place{{Path: "README.md", Text: "The package has {} tests.", Line: 44}},
		},
		{
			Kind: KindSkip, ID: "TestBlockReason", Line: 48,
			Because: "It needs a database server, which CI does not start.",
		},
		{
			Kind: KindSuite, ID: "go", Line: 53,
			Run: "go test -json ./...", RunLine: 54,
			Format: FormatGoTestJSON,
		},
	})
}

func TestPathsAreCleaned(t *testing.T) {
	f := loadOK(t, "paths.claims")
	sameHead(t, f, head{
		Format:      1,
		Page:        "GREEN.md",
		PageLine:    3,
		Timeout:     DefaultTimeout,
		Trusted:     []string{"CLAIMS", "docs/a.md"},
		TrustedLine: 4,
		LimitsDoc:   &DocRef{Path: "README.md", Anchor: "limits", Line: 5},
	})
	sameEntries(t, f.Entries, []*Entry{
		{
			Kind: KindClaim, ID: "whole-folder", Line: 7,
			Says:  "Everything in the folder was read.",
			Level: LevelRead,
			Files: []string{".", "src"},
		},
		{
			Kind: KindClaim, ID: "argued-no-anchor", Line: 12,
			Says:     "The argument is a whole file.",
			Level:    LevelArgued,
			Argument: &DocRef{Path: "docs/DESIGN.md", Line: 15},
		},
		{
			Kind: KindCount, ID: "in-cleaned", Line: 17,
			Says: "A count whose document path needs cleaning.",
			Run:  "echo 3", RunLine: 19,
			In: []Place{{Path: "README.md", Text: "{} files", Line: 20}},
		},
		{
			Kind: KindSuite, ID: "junit", Line: 22,
			Run: "npm test", RunLine: 23,
			Format: FormatJUnitXML,
			Report: "out/junit.xml",
		},
	})
}

func TestSmallOKFiles(t *testing.T) {
	ids := func(f *File) []string {
		var out []string
		for _, e := range f.Entries {
			out = append(out, e.ID)
		}
		return out
	}

	bom := loadOK(t, "bom.claims")
	if bom.Format != 1 || !slices.Equal(ids(bom), []string{"byte-order-mark"}) {
		t.Errorf("bom.claims: format %d, IDs %q", bom.Format, ids(bom))
	}

	last := loadOK(t, "no-final-newline.claims")
	if e := last.Lookup("last-line"); e == nil || e.Run != "go vet ./...\ngo test ./..." {
		t.Errorf("no-final-newline.claims: entry %s", show(e))
	}

	late := loadOK(t, "format-last.claims")
	sameHead(t, late, head{Format: 1, Title: "format comes last", Timeout: 2 * time.Minute})

	names := loadOK(t, "names.claims")
	want := []string{"extra-spaces", "suite name > handles spaces (case 2)", "example.com/pkg.TestFull/sub_case", "junit"}
	if got := ids(names); !slices.Equal(got, want) {
		t.Errorf("names.claims: IDs %q, want %q", got, want)
	}
}

// A line that starts with # is ignored, except inside a block, where it is a line of the value.
func TestCommentLines(t *testing.T) {
	f := loadOK(t, "comments.claims")
	sameHead(t, f, head{Format: 1, Title: "comments", Timeout: DefaultTimeout})
	sameEntries(t, f.Entries, []*Entry{{
		Kind: KindClaim, ID: "shell-comments", Line: 6,
		Note:       "A note.",
		Says:       "A run block keeps its own comment lines.",
		Level:      LevelTested,
		PassesWith: []string{"ok\n# This line is text to find, not a comment."},
		Run:        "# Build first, then test.\ngo build ./...\n\n# The tests.\ngo test ./...", RunLine: 10,
	}})
}

func TestLoadMissingFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "CLAIMS")
	f, problems := Load(path)
	if f != nil {
		t.Errorf("File %s, want nil", show(f))
	}
	if len(problems) != 1 || problems[0].Code != CodeRead || problems[0].Line != 0 ||
		!strings.HasPrefix(problems[0].Message, "the file does not exist; ") {
		t.Fatalf("problems:\n%s", problemList(problems))
	}
	if strings.Contains(problems[0].Message, filepath.Dir(path)) {
		t.Errorf("the message names the folder: %q", problems[0].Message)
	}
}

func TestLoadNamesTheFile(t *testing.T) {
	path := filepath.Join(okDir, "every-kind.claims")
	f, problems := Load(path)
	if len(problems) != 0 {
		t.Fatalf("problems: %v", problems)
	}
	wantDir, err := filepath.Abs(okDir)
	if err != nil {
		t.Fatal(err)
	}
	if f.Path != path || f.Name != "every-kind.claims" || f.Dir != wantDir {
		t.Errorf("Path %q, Name %q, Dir %q; want %q, %q, %q", f.Path, f.Name, f.Dir, path, "every-kind.claims", wantDir)
	}
	if !filepath.IsAbs(f.Dir) {
		t.Errorf("Dir %q is not absolute", f.Dir)
	}
}
