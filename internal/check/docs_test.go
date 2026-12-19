package check

import (
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/ravistakumar/soundline/internal/claims"
	"github.com/ravistakumar/soundline/internal/digest"
)

func readChecksDoc(t *testing.T) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("..", "..", "docs", "checks.md"))
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

// TestCodesDocumented checks that docs/checks.md has one row for every code in claims.Codes and
// check.Codes, in the order of those lists, and that every code it names is in one of them.
func TestCodesDocumented(t *testing.T) {
	doc := readChecksDoc(t)
	want := append(slices.Clone(claims.Codes), Codes...)
	known := make(map[string]bool)
	for _, c := range want {
		known[c] = true
	}

	row := regexp.MustCompile("^\\| `(E-[A-Z]+(?:-[A-Z]+)*)` \\|")
	var rows []string
	for _, l := range strings.Split(doc, "\n") {
		if m := row.FindStringSubmatch(l); m != nil {
			rows = append(rows, m[1])
		}
	}
	for _, c := range want {
		if !slices.Contains(rows, c) {
			t.Errorf("%s has no row in the table of docs/checks.md", c)
		}
	}
	if !slices.Equal(rows, want) {
		t.Errorf("the rows of the table are, in order:\n  %s\nwant claims.Codes, then check.Codes:\n  %s",
			strings.Join(rows, " "), strings.Join(want, " "))
	}

	for _, c := range regexp.MustCompile(`\bE-[A-Z]+(?:-[A-Z]+)*\b`).FindAllString(doc, -1) {
		if !known[c] {
			t.Errorf("docs/checks.md names %s, which is in neither claims.Codes nor check.Codes", c)
		}
	}
}

// TestDigestExampleInDocs checks the worked example of the digest in docs/checks.md against
// digest.Files, so that a tool written from the page computes what soundline computes.
func TestDigestExampleInDocs(t *testing.T) {
	const example = "sha256:3d1efc3efb0d1ca2a6d21bd0e98c2d5ed167fc97e8cb1e6211eb485cf89f99cf"
	if doc := readChecksDoc(t); !strings.Contains(doc, example) {
		t.Fatalf("docs/checks.md does not show the digest %s", example)
	}
	dir := t.TempDir()
	write(t, dir, "notes.txt", "read me\n")
	write(t, dir, "src/a.go", "package a\n")
	write(t, dir, "src/.git/HEAD", "ref: refs/heads/main\n")
	if err := os.Symlink("a.go", filepath.Join(dir, "src", "link")); err != nil {
		t.Fatal(err)
	}
	got, err := digest.Files(dir, []string{"src", "notes.txt"})
	if err != nil {
		t.Fatal(err)
	}
	if got != example {
		t.Errorf("digest.Files gives %s for the example in docs/checks.md, which shows %s", got, example)
	}
}
