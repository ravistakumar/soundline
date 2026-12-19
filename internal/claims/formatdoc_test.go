package claims

import (
	"os"
	"slices"
	"strings"
	"testing"
)

// The example at the top of docs/format.md must stay a valid file: a change to the page that
// breaks it fails here.
func TestFormatPageExampleParses(t *testing.T) {
	page, err := os.ReadFile("../../docs/format.md")
	if err != nil {
		t.Fatal(err)
	}
	example, ok := firstTextBlock(string(page))
	if !ok {
		t.Fatal("docs/format.md has no ```text block")
	}
	f, problems := Parse("CLAIMS", []byte(example))
	if len(problems) != 0 {
		t.Fatalf("the example in docs/format.md has problems: %v", problems)
	}
	var kinds []Kind
	for _, e := range f.Entries {
		kinds = append(kinds, e.Kind)
	}
	wantKinds := []Kind{KindClaim, KindLimit, KindCount, KindSuite, KindSkip}
	if !slices.Equal(kinds, wantKinds) {
		t.Errorf("kinds %q, want %q", kinds, wantKinds)
	}
	if f.Format != 1 || f.Title == "" || f.Page == "" || len(f.Trusted) == 0 {
		t.Errorf("file keys: %s", show(headOf(f)))
	}
}

// firstTextBlock returns the lines of the first ```text block in a Markdown page.
func firstTextBlock(page string) (string, bool) {
	_, rest, ok := strings.Cut(page, "\n```text\n")
	if !ok {
		return "", false
	}
	block, _, ok := strings.Cut(rest, "\n```\n")
	if !ok {
		return "", false
	}
	return block + "\n", true
}
