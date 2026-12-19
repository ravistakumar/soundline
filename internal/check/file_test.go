package check

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ravistakumar/soundline/internal/claims"
	"github.com/ravistakumar/soundline/internal/page"
)

// claimsText is a CLAIMS file on disk, so that the file's own checks can name the lines of its
// keys: trusted on line 4, limits-doc on line 5, page on line 6.
const claimsText = `# A CLAIMS file for the file's own checks.
format: 1
title: wordcount
trusted: CLAIMS wordcount.go
limits-doc: README.md#limits
page: GREEN.md

== claim works
says: It works.
level: tested
run: true
`

func TestTrusted(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, "CLAIMS", claimsText)
	write(t, dir, "wordcount.go", "package wordcount\n")
	write(t, dir, "docs/design.md", "# Design\n")
	f := newFile(dir)
	f.Trusted = []string{"CLAIMS", "wordcount.go", "docs", "gone.go"}
	f.TrustedLine = 4
	rep := check(t, f)
	wantLines(t, rep,
		"trusted CLAIMS: ok",
		"trusted wordcount.go: ok",
		"trusted docs: ok",
		"trusted gone.go: E-TRUSTED-MISSING",
	)
	for _, r := range rep.Results {
		if r.Where != "CLAIMS:4" {
			t.Errorf("%s: where %q, want the trusted key's line, CLAIMS:4", line(r), r.Where)
		}
	}
	if len(rep.Results) == 4 {
		wantResult(t, rep.Results[0], "", "exists")
		wantResult(t, rep.Results[3], CodeTrustedMissing, "does not exist")
	}
}

// The line of a file key comes from the File, as Parse filled it in; check does not read CLAIMS
// again. Without it, Where is empty.
func TestWhereWithoutAKeyLine(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, "CLAIMS", claimsText) // trusted on line 4, but the File does not say so
	f := newFile(dir)
	f.Trusted = []string{"gone.go"}
	r := only(t, check(t, f))
	wantResult(t, r, CodeTrustedMissing)
	if r.Where != "" {
		t.Errorf("where %q, want none", r.Where)
	}
}

func limitsDocFile(t *testing.T, readme string) *claims.File {
	t.Helper()
	dir := t.TempDir()
	write(t, dir, "CLAIMS", claimsText)
	write(t, dir, "README.md", readme)
	f := newFile(dir,
		limit("tabs", "A tab does not separate words.", "echo 'tabs are not separators'; exit 1", 0, "tabs are not separators"),
		limit("huge", "Files over 2 GB are not read.", "echo 'file too large'; exit 1", 0, "file too large"),
	)
	f.LimitsDoc = &claims.DocRef{Path: "README.md", Anchor: "limits", Line: 5}
	return f
}

func TestLimitsDoc(t *testing.T) {
	tests := []struct {
		name   string
		readme string
		code   string
		says   string
		where  string
		detail []string
	}{
		{name: "lists every limit, and nothing else",
			readme: "# wordcount\n\n## Limits\n\n- A tab does not separate words. See the case.\n" +
				"- Files over 2 GB\n  are not read. Split them first.\n\n## Usage\n\n- Not a limit.\n",
			says: "lists every limit, and nothing else", where: "CLAIMS:5"},
		{name: "Markdown marks, runs of spaces and line breaks are ignored",
			readme: "## Limits\n\n* A *tab* does not   `separate` words.\n1. Files over 2 GB are\n   __not__ read.\n",
			says:   "lists every limit, and nothing else"},
		{name: "an item that names no limit",
			readme: "## Limits\n\n- A tab does not separate words.\n- Files over 2 GB are not read.\n- Unicode is not supported.\n",
			code:   CodeLimitsDoc, where: "README.md:5", detail: []string{"README.md:5: ", "Unicode is not supported"}},
		{name: "a limit without an item",
			readme: "## Limits\n\n- A tab does not separate words.\n",
			code:   CodeLimitsDoc, where: "CLAIMS:20", detail: []string{"CLAIMS:20: ", "huge"}},
		{name: "a limit with two items",
			readme: "## Limits\n\n- A tab does not separate words.\n- Files over 2 GB are not read.\n- A tab does not separate words. Again.\n",
			code:   CodeLimitsDoc, detail: []string{"tabs", "README.md:3", "README.md:5"}},
		{name: "nested items are not top-level items",
			readme: "## Limits\n\n- A tab does not separate words.\n  - Files over 2 GB are not read.\n",
			code:   CodeLimitsDoc, detail: []string{"huge"}},
		{name: "the section ends at the next heading of the same level",
			readme: "## Limits\n\n- A tab does not separate words.\n\n## More\n\n- Files over 2 GB are not read.\n",
			code:   CodeLimitsDoc, detail: []string{"huge"}},
		{name: "no heading with the anchor",
			readme: "# wordcount\n\n## Known limits\n\n- A tab does not separate words.\n",
			code:   CodeLimitsDoc, says: `README.md has no heading with the anchor "limits"`, where: "CLAIMS:5"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rep := check(t, limitsDocFile(t, tt.readme))
			if len(rep.Results) != 3 {
				t.Fatalf("%d results, want the two limits and limits-doc\n%s", len(rep.Results), dump(rep))
			}
			r := rep.Results[2]
			if r.Kind != KindLimitsDoc || r.ID != "README.md#limits" {
				t.Errorf("kind %q, ID %q; want limits-doc, README.md#limits", r.Kind, r.ID)
			}
			wantResult(t, r, tt.code, tt.says)
			if tt.where != "" && r.Where != tt.where {
				t.Errorf("where %q, want %q", r.Where, tt.where)
			}
			for _, d := range tt.detail {
				if !strings.Contains(r.Detail, d) {
					t.Errorf("detail %q lacks %q", r.Detail, d)
				}
			}
		})
	}
}

// An item begins with a limit's says only when the says is followed by the end of the item or by
// a character that is not a letter or a digit: "Big files" does not begin "Big filesystems".
func TestLimitsDocItemBeginsWithTheWholeSays(t *testing.T) {
	tests := []struct {
		name, readme, want, where, detail string
	}{
		{"the item is the says", "## Limits\n\n- Big files\n", "limits-doc README.md#limits: ok", "CLAIMS:5", ""},
		{"punctuation after the says", "## Limits\n\n- Big files, over 2 GB, are not read.\n", "limits-doc README.md#limits: ok", "CLAIMS:5", ""},
		{"a longer word", "## Limits\n\n- Big filesystems are slow to scan.\n- Big files, over 2 GB, are not read.\n",
			"limits-doc README.md#limits: E-LIMITS-DOC", "README.md:3", "Big filesystems"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			write(t, dir, "CLAIMS", claimsText)
			write(t, dir, "README.md", tt.readme)
			f := newFile(dir, limit("big", "Big files", "echo 'file too large'; exit 1", 0, "file too large"))
			f.LimitsDoc = &claims.DocRef{Path: "README.md", Anchor: "limits", Line: 5}
			rep := check(t, f)
			wantLines(t, rep, "limit big: ok", tt.want)
			if len(rep.Results) != 2 {
				return
			}
			if r := rep.Results[1]; r.Where != tt.where || !strings.Contains(r.Detail, tt.detail) {
				t.Errorf("where %q, detail %q; want %q, and a detail with %q", r.Where, r.Detail, tt.where, tt.detail)
			}
		})
	}
}

func TestLimitsDocMissing(t *testing.T) {
	f := limitsDocFile(t, "")
	if err := os.Remove(filepath.Join(f.Dir, "README.md")); err != nil {
		t.Fatal(err)
	}
	rep := check(t, f)
	if len(rep.Results) != 3 {
		t.Fatalf("%d results\n%s", len(rep.Results), dump(rep))
	}
	wantResult(t, rep.Results[2], CodeLimitsDoc, "README.md does not exist")
}

// renderWith stands in for page.Render for the length of the test.
func renderWith(t *testing.T, render func(*claims.File) []byte) {
	t.Helper()
	saved := renderPage
	renderPage = render
	t.Cleanup(func() { renderPage = saved })
}

func TestPage(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, "CLAIMS", claimsText)
	renderWith(t, func(*claims.File) []byte { return []byte("# What a green build means\n\nLine three.\nLine four.\n") })
	f := newFile(dir)
	f.Page = "GREEN.md"
	f.PageLine = 6

	write(t, dir, "GREEN.md", "# What a green build means\n\nLine three.\nLine four.\n")
	r := only(t, check(t, f))
	wantResult(t, r, "", "current")
	if r.Kind != KindPage || r.ID != "GREEN.md" || r.Where != "CLAIMS:6" {
		t.Errorf("kind %q, ID %q, where %q; want page, GREEN.md, CLAIMS:6", r.Kind, r.ID, r.Where)
	}

	write(t, dir, "GREEN.md", "# What a green build means\n\nLine three, edited by hand.\nLine four.\n")
	r = only(t, check(t, f))
	wantResult(t, r, CodePageStale, "differs from what soundline page writes", "run soundline page")
	if r.Where != "GREEN.md:3" {
		t.Errorf("where %q, want the first line that differs, GREEN.md:3", r.Where)
	}

	write(t, dir, "GREEN.md", "# What a green build means\n\nLine three.\nLine four.\nA line too many.\n")
	r = only(t, check(t, f))
	wantResult(t, r, CodePageStale)
	if r.Where != "GREEN.md:5" {
		t.Errorf("where %q, want GREEN.md:5", r.Where)
	}

	if err := os.Remove(filepath.Join(dir, "GREEN.md")); err != nil {
		t.Fatal(err)
	}
	r = only(t, check(t, f))
	wantResult(t, r, CodePageStale, "does not exist", "run soundline page")
	if r.Where != "CLAIMS:6" {
		t.Errorf("where %q, want the page key's line", r.Where)
	}
}

// The page check calls the real page.Render unless a test stands in for it.
func TestPageUsesPageRender(t *testing.T) {
	dir := t.TempDir()
	f := newFile(dir, tested("works", "true"))
	f.Page = "GREEN.md"
	write(t, dir, "GREEN.md", string(page.Render(f)))
	rep := check(t, f)
	wantLines(t, rep, "claim works: ok", "page GREEN.md: ok")
}

// soundline page does not write through a symbolic link, so a page that is one is stale even when
// the file it points to holds the right bytes.
func TestPageThatIsALink(t *testing.T) {
	dir := t.TempDir()
	renderWith(t, func(*claims.File) []byte { return []byte("the page\n") })
	write(t, dir, "real.md", "the page\n")
	if err := os.Symlink("real.md", filepath.Join(dir, "GREEN.md")); err != nil {
		t.Fatal(err)
	}
	f := newFile(dir)
	f.Page, f.PageLine = "GREEN.md", 6
	r := only(t, check(t, f))
	wantResult(t, r, CodePageStale, "symbolic link", "run soundline page")
	if r.Where != "CLAIMS:6" {
		t.Errorf("where %q, want the page key's line", r.Where)
	}
}

// A page whose folder, once links are resolved, is outside the folder of CLAIMS is a place
// soundline page will not write, so check does not call it current even when it matches.
func TestPageInAFolderOutsideTheClaimsFolder(t *testing.T) {
	outside := t.TempDir()
	renderWith(t, func(*claims.File) []byte { return []byte("the page\n") })
	write(t, outside, "GREEN.md", "the page\n")
	for _, page := range []string{"docs/GREEN.md", "docs/more/GREEN.md"} {
		t.Run(page, func(t *testing.T) {
			dir := t.TempDir()
			if err := os.Symlink(outside, filepath.Join(dir, "docs")); err != nil {
				t.Fatal(err)
			}
			f := newFile(dir)
			f.Page, f.PageLine = page, 6
			r := only(t, check(t, f))
			wantResult(t, r, CodePageStale, "outside the folder of CLAIMS once links are resolved", "set page to a path inside it")
			if r.Where != "CLAIMS:6" {
				t.Errorf("where %q, want the page key's line", r.Where)
			}
		})
	}

	// A link that stays inside the folder of CLAIMS is fine, and so is a CLAIMS folder that is
	// itself reached through a link.
	real := t.TempDir()
	if err := os.MkdirAll(filepath.Join(real, "site"), 0o755); err != nil {
		t.Fatal(err)
	}
	write(t, filepath.Join(real, "site"), "GREEN.md", "the page\n")
	if err := os.Symlink("site", filepath.Join(real, "docs")); err != nil {
		t.Fatal(err)
	}
	linked := filepath.Join(t.TempDir(), "repo")
	if err := os.Symlink(real, linked); err != nil {
		t.Fatal(err)
	}
	f := newFile(linked)
	f.Page = "docs/GREEN.md"
	wantResult(t, only(t, check(t, f)), "", "current")
}
