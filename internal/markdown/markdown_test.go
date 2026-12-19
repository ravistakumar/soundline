package markdown

import (
	"math"
	"reflect"
	"strings"
	"testing"
)

// doc joins lines into a document, each line ending in a line break. Line n of the document is
// lines[n-1].
func doc(lines ...string) []byte {
	return []byte(strings.Join(lines, "\n") + "\n")
}

// --- Headings and anchors ---

func TestHeadings(t *testing.T) {
	src := doc(
		"# soundline",                // 1
		"",                           // 2
		"Some text. # not a heading", // 3
		"## Limits ##",               // 4
		"### The `run` key",          // 5
		"## [Docs](docs/format.md) and [checks](checks.md \"title\")", // 6
		"```sh",                              // 7
		"# a comment in code, not a heading", // 8
		"```",                                // 9
		"~~~",                                // 10
		"## not a heading either",            // 11
		"```",                                // 12: a backtick fence does not close a tilde fence
		"## still code",                      // 13
		"~~~~",                               // 14
		"####### seven #s are not a heading", // 15
		"#no space, not a heading",           // 16
		"    # indented four spaces: code, not a heading", // 17
		"   ### Three spaces are allowed",                 // 18
		"## Limits",                                       // 19
		"## Q&A: what's \"green\"?",                       // 20
		"#\tA tab after the #s",                           // 21
		"# Closing #s need a space before them#",          // 22
		"## foo ### b",                                    // 23
		"## Ünïcödé Straße",                               // 24
		"# #",                                             // 25: only a closing sequence: empty
		"#",                                               // 26: empty
		"###### Six ######   ",                            // 27
	)
	want := []Heading{
		{1, "soundline", "soundline", 1},
		{2, "Limits", "limits", 4},
		{3, "The `run` key", "the-run-key", 5},
		{2, "[Docs](docs/format.md) and [checks](checks.md \"title\")", "docs-and-checks", 6},
		{3, "Three spaces are allowed", "three-spaces-are-allowed", 18},
		{2, "Limits", "limits-1", 19},
		{2, "Q&A: what's \"green\"?", "qa-whats-green", 20},
		{1, "A tab after the #s", "a-tab-after-the-s", 21},
		{1, "Closing #s need a space before them#", "closing-s-need-a-space-before-them", 22},
		{2, "foo ### b", "foo--b", 23},
		{2, "Ünïcödé Straße", "ünïcödé-straße", 24},
		{1, "", "", 25},
		{1, "", "-1", 26},
		{6, "Six", "six", 27},
	}
	got := Headings(src)
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Headings:\n got  %+v\n want %+v", got, want)
	}
}

func TestAnchors(t *testing.T) {
	for _, c := range []struct{ heading, anchor string }{
		{"Hello, World!", "hello-world"},
		{"soundline check --only", "soundline-check---only"},
		{"1. Install", "1-install"},
		{"What check runs", "what-check-runs"},
		{"The [`run`](#run) key", "the-run-key"}, // a code span inside a link
		{"[A link](https://example.com/a_(b)) here", "a-link-here"},
		{"An ![image](logo.png) too", "an--too"},               // an image has no text
		{"Area in m²", "area-in-m"},                            // a superscript is no digit
		{"Half ½ and ① and Ⅻ and ٣", "half--and--and-ⅻ-and-٣"}, // letter numbers and other digits stay
		{"`[not](a link)` in code", "nota-link-in-code"},       // no link inside a code span
		{"``a ` b`` and `c`", "a--b-and-c"},                    // a code span opened by two backticks
		{"`unclosed code", "unclosed-code"},
		{"\\[escaped\\](x)", "escapedx"}, // escaped brackets make no link
		{"snake_case_name and -hyphens-", "snake_case_name-and--hyphens-"},
		{"Emoji 🚀 rocket", "emoji--rocket"},
		{"tab\there", "tabhere"},
		{"Cafe\u0301 au lait", "cafe\u0301-au-lait"}, // a combining mark is kept
		{"ÀÉÎ Õ", "àéî-õ"},
		{"日本語の見出し", "日本語の見出し"},
		{"100% sure: 3.14 > 3", "100-sure-314--3"},
		{"*Emphasis* and **strong**", "emphasis-and-strong"},
	} {
		got := Headings([]byte("## " + c.heading + "\n"))
		if len(got) != 1 {
			t.Errorf("%q: %d headings", c.heading, len(got))
			continue
		}
		if got[0].Anchor != c.anchor {
			t.Errorf("%q: anchor %q, want %q", c.heading, got[0].Anchor, c.anchor)
		}
	}
}

func TestRepeatedAnchors(t *testing.T) {
	got := Headings(doc("# Setup", "## Setup", "### Setup!", "## Other", "# setup"))
	var anchors []string
	for _, h := range got {
		anchors = append(anchors, h.Anchor)
	}
	if want := []string{"setup", "setup-1", "setup-2", "other", "setup-3"}; !reflect.DeepEqual(anchors, want) {
		t.Errorf("anchors %q, want %q", anchors, want)
	}
}

func TestFences(t *testing.T) {
	src := doc(
		"````markdown",                      // 1: four backticks
		"```",                               // 2: too short to close it
		"# inside",                          // 3
		"````",                              // 4: closes
		"# one",                             // 5
		"  ```",                             // 6: an indented fence, as in a list item
		"# inside",                          // 7
		"  ```   ",                          // 8: closes, trailing spaces allowed
		"# two",                             // 9
		"``` not`a fence",                   // 10: an info string with a backtick: not a fence
		"# three",                           // 11
		"```go",                             // 12
		"```go",                             // 13: an info string: does not close
		"# inside",                          // 14
		"```",                               // 15
		"<!--",                              // 16: a comment block
		"# commented out",                   // 17
		"-->",                               // 18
		"# four <!-- a comment -->",         // 19
		"<!-- one line --> # not a heading", // 20
		"# five",                            // 21
		"~~~",                               // 22: never closed: code to the end
		"# inside",                          // 23
	)
	var texts []string
	for _, h := range Headings(src) {
		texts = append(texts, h.Text)
	}
	if want := []string{"one", "two", "three", "four <!-- a comment -->", "five"}; !reflect.DeepEqual(texts, want) {
		t.Errorf("headings %q, want %q", texts, want)
	}
}

func TestHeadingsOfOtherDocuments(t *testing.T) {
	if got := Headings(nil); got != nil {
		t.Errorf("Headings(nil) = %+v", got)
	}
	if got := Headings([]byte("no headings\nat all\n")); got != nil {
		t.Errorf("Headings(text) = %+v", got)
	}
	// CRLF line ends, a byte order mark, and no line break at the end.
	got := Headings([]byte("\ufeff# First\r\ntext\r\n## Second ##\r\n### Third"))
	want := []Heading{{1, "First", "first", 1}, {2, "Second", "second", 3}, {3, "Third", "third", 4}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

func TestHasAnchor(t *testing.T) {
	src := doc("# Title", "## Limits", "```", "## Hidden", "```", "## Limits")
	for anchor, want := range map[string]bool{
		"title":    true,
		"limits":   true,
		"limits-1": true,
		"limits-2": false,
		"hidden":   false,
		"Limits":   false,
		"":         false,
		"#limits":  false,
	} {
		if got := HasAnchor(src, anchor); got != want {
			t.Errorf("HasAnchor(%q) = %v, want %v", anchor, got, want)
		}
	}
}

// --- ListItems ---

var limitsDoc = doc(
	"# wordcount",                               // 1
	"",                                          // 2
	"## Limits",                                 // 3
	"",                                          // 4
	"- Tabs do not separate words.",             // 5
	"* A file over 1 GB is not read,",           // 6
	"  because it is read whole.",               // 7
	"+ Counts are *whole* numbers",              // 8
	"only (a lazy continuation line).",          // 9
	"1. Ordered, with a dot.",                   // 10
	"2) Ordered, with a parenthesis.",           // 11
	"10.\tA tab after the marker.",              // 12
	"- An item with a nested list:",             // 13
	"  - a nested item, left out",               // 14
	"    and its continuation, left out",        // 15
	"  more of the nested item, left out",       // 16
	"- An item with a second paragraph:",        // 17
	"",                                          // 18
	"  the second paragraph is not in the text", // 19
	"- An item with code:",                      // 20
	"  ```sh",                                   // 21
	"  - not an item",                           // 22
	"  ```",                                     // 23
	"  after the code, not in the text",         // 24
	"```text",                                   // 25
	"- not an item either",                      // 26
	"```",                                       // 27
	"<!--",                                      // 28
	"- commented out",                           // 29
	"-->",                                       // 30
	"A paragraph.",                              // 31
	"-not an item",                              // 32
	"- - -",                                     // 33: a thematic break, not an item
	"***",                                       // 34
	"#### A lower heading stays in the section", // 35
	"", // 36
	"- Under the lower heading, still listed.", // 37
	"    continued with deeper indentation",    // 38
	"## Next",                                  // 39
	"",                                         // 40
	"- Not in the section.",                    // 41
	"### Deeper",                               // 42
	"- In the deeper section.",                 // 43
	"# Top",                                    // 44
	"- After the top heading.",                 // 45
)

func TestListItems(t *testing.T) {
	got, ok := ListItems(limitsDoc, "limits")
	if !ok {
		t.Fatal("no heading with anchor limits")
	}
	want := []Item{
		{"Tabs do not separate words.", 5},
		{"A file over 1 GB is not read, because it is read whole.", 6},
		{"Counts are *whole* numbers only (a lazy continuation line).", 8},
		{"Ordered, with a dot.", 10},
		{"Ordered, with a parenthesis.", 11},
		{"A tab after the marker.", 12},
		{"An item with a nested list:", 13},
		{"An item with a second paragraph:", 17},
		{"An item with code:", 20},
		{"Under the lower heading, still listed. continued with deeper indentation", 37},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("ListItems(limits):\n got  %q\n want %q", got, want)
	}
}

func TestListItemsSectionEnds(t *testing.T) {
	// "next" (level 2) runs past its level-3 subsection to the level-1 heading.
	got, ok := ListItems(limitsDoc, "next")
	want := []Item{{"Not in the section.", 41}, {"In the deeper section.", 43}}
	if !ok || !reflect.DeepEqual(got, want) {
		t.Errorf("ListItems(next) = %q, %v; want %q", got, ok, want)
	}
	// "deeper" (level 3) ends at the level-1 heading.
	got, ok = ListItems(limitsDoc, "deeper")
	if want := []Item{{"In the deeper section.", 43}}; !ok || !reflect.DeepEqual(got, want) {
		t.Errorf("ListItems(deeper) = %q, %v; want %q", got, ok, want)
	}
	// The last section runs to the end of the document.
	got, ok = ListItems(limitsDoc, "top")
	if want := []Item{{"After the top heading.", 45}}; !ok || !reflect.DeepEqual(got, want) {
		t.Errorf("ListItems(top) = %q, %v; want %q", got, ok, want)
	}
}

func TestListItemsRepeatedHeading(t *testing.T) {
	src := doc("# A", "## Limits", "- first", "# B", "## Limits", "- second", "- third")
	got, ok := ListItems(src, "limits-1")
	if want := []Item{{"second", 6}, {"third", 7}}; !ok || !reflect.DeepEqual(got, want) {
		t.Errorf("ListItems(limits-1) = %q, %v; want %q", got, ok, want)
	}
}

func TestListItemsNoList(t *testing.T) {
	got, ok := ListItems(doc("## Limits", "None yet.", "## Next", "- x"), "limits")
	if !ok || len(got) != 0 {
		t.Errorf("ListItems = %q, %v; want no items and true", got, ok)
	}
}

func TestListItemsNoHeading(t *testing.T) {
	for _, anchor := range []string{"missing", "Limits", ""} {
		if got, ok := ListItems(limitsDoc, anchor); ok || got != nil {
			t.Errorf("ListItems(%q) = %q, %v; want nil, false", anchor, got, ok)
		}
	}
	// A heading inside fenced code is no heading.
	if _, ok := ListItems(doc("```", "## Limits", "```", "- x"), "limits"); ok {
		t.Error("found a heading inside fenced code")
	}
}

// After a paragraph outside any list, only an ordered marker numbered 1 starts an item, and an
// empty item starts none (CommonMark). After an item's own text, the line is outside that item,
// so any marker starts a new one.
func TestListItemsInterruptingAParagraph(t *testing.T) {
	src := doc("## Limits", "",
		"The list was written in",
		"2024. It is short.",
		"*",
		"Another paragraph",
		"1. starts a list.",
		"- One limit, written in",
		"2024. A new item.",
		"-",
		"1.",
		"- Last.")
	got, ok := ListItems(src, "limits")
	want := []Item{{"starts a list.", 7}, {"One limit, written in", 8}, {"A new item.", 9}, {"", 10}, {"", 11}, {"Last.", 12}}
	if !ok || !reflect.DeepEqual(got, want) {
		t.Errorf("ListItems = %q, %v; want %q", got, ok, want)
	}
}

func TestListItemsCRLF(t *testing.T) {
	src := []byte("## Limits\r\n\r\n- One,\r\n  continued.\r\n- Two.\r\n")
	got, ok := ListItems(src, "limits")
	if want := []Item{{"One, continued.", 3}, {"Two.", 5}}; !ok || !reflect.DeepEqual(got, want) {
		t.Errorf("ListItems = %q, %v; want %q", got, ok, want)
	}
}

// --- Normalize ---

func TestNormalize(t *testing.T) {
	for in, want := range map[string]string{
		"  **Tabs**  do   not\n separate `words`.  ": "Tabs do not separate words.",
		"A _file_ over\t1 GB\r\nis *not* read":       "A file over 1 GB is not read",
		"snake_case":                                 "snakecase",
		"a * b":                                      "a b",
		"no\u00a0break":                              "no break",
		"***":                                        "",
		"":                                           "",
		"plain":                                      "plain",
	} {
		if got := Normalize(in); got != want {
			t.Errorf("Normalize(%q) = %q, want %q", in, got, want)
		}
	}
}

// --- FindNumbers ---

func TestFindNumbers(t *testing.T) {
	type num = Number
	for _, c := range []struct {
		name string
		src  string
		text string
		want []Number
	}{
		{"plain", "There are 42 tests.\n", "{} tests", []num{{42, "42", 1}}},
		{"commas", "In all 1,234 tests ran.", "{} tests", []num{{1234, "1,234", 1}}},
		{"several commas", "12,345,678 tests", "{} tests", []num{{12345678, "12,345,678", 1}}},
		{"several matches", "12 tests here, 12 tests there\nand 13 tests\n", "{} tests",
			[]num{{12, "12", 1}, {12, "12", 1}, {13, "13", 2}}},
		{"a sentence that wraps", "# Title\n\nThe suite has\n  1,024 tests in\nall.\n", "The suite has {} tests in all",
			[]num{{1024, "1,024", 4}}},
		{"spaces in TEXT", "has 7\ttests", "  has   {}   tests  ", []num{{7, "7", 1}}},
		{"CRLF", "42\r\ntests", "{} tests", []num{{42, "42", 1}}},
		{"leading zeros", "007 tests", "{} tests", []num{{7, "007", 1}}},
		{"not there", "no numbers here\n", "{} tests", nil},
		{"words differ", "42 Tests", "{} tests", nil},
		{"no space between", "42tests", "{} tests", nil},
		{"after a letter", "v2 tests", "{} tests", nil},
		{"after a dot", "1.25 tests", "{} tests", nil},
		{"after a comma", "1,23 tests", "{} tests", nil},
		{"after a digit (never split)", "123 tests", "{} tests", []num{{123, "123", 1}}},
		{"after a non-ASCII letter", "é5 tests", "{} tests", nil},
		{"after other punctuation", "(5 tests) #6 tests -7 tests", "{} tests",
			[]num{{5, "5", 1}, {6, "6", 1}, {7, "7", 1}}},
		{"a glued match skipped, the next found", "v2 tests and 3 tests", "{} tests", []num{{3, "3", 1}}},
		{"before a letter", "tests: 12a", "tests: {}", nil},
		{"before a digit after a comma", "tests: 1234,5", "tests: {}", nil},
		{"before a dot and a digit", "tests: 12.5", "tests: {}", nil},
		{"before a comma and a digit", "tests: 1,234,5", "tests: {}", nil},
		{"before a full stop", "tests: 12.", "tests: {}", []num{{12, "12", 1}}},
		{"before a comma and a space", "tests: 12, and more", "tests: {}", []num{{12, "12", 1}}},
		{"at the end", "tests: 12", "tests: {}", []num{{12, "12", 1}}},
		{"TEXT glued to the number", "v2 tests", "v{} tests", []num{{2, "2", 1}}},
		{"TEXT ends glued", "about 3x faster", "about {}x faster", []num{{3, "3", 1}}},
		{"regexp characters in TEXT", "coverage (85%) [ok]", "({}%) [ok]", []num{{85, "85", 1}}},
		{"TEXT is only the number", "a 1 b 22,000 c3", "{}", []num{{1, "1", 1}, {22000, "22,000", 1}}},
		{"too large for 64 bits", "99,999,999,999,999,999,999 tests", "{} tests",
			[]num{{math.MaxUint64, "99,999,999,999,999,999,999", 1}}},
		{"largest 64-bit value", "18446744073709551615 tests", "{} tests",
			[]num{{math.MaxUint64, "18446744073709551615", 1}}},
		{"TEXT ends in a full stop, number goes on", "We have 1.5. More", "have {}.", nil},
		{"TEXT ends in a comma, number goes on", "It has 1,234 tests", "has {},", nil},
		{"TEXT ends in a full stop", "We have 1. More", "have {}.", []num{{1, "1", 1}}},
		{"TEXT goes on after a comma", "It has 1,234, tests", "has {}, tests", []num{{1234, "1,234", 1}}},
		{"TEXT that is not UTF-8", "42 tests", "{} t\xffests", nil},
		{"no {} in TEXT", "42 tests", "tests", nil},
		{"two {} in TEXT", "4 of 5 tests", "{} of {} tests", nil},
	} {
		t.Run(c.name, func(t *testing.T) {
			got := FindNumbers([]byte(c.src), c.text)
			if !reflect.DeepEqual(got, c.want) {
				t.Errorf("FindNumbers(%q, %q) = %+v, want %+v", c.src, c.text, got, c.want)
			}
		})
	}
}

func TestFindNumbersLines(t *testing.T) {
	src := strings.Repeat("filler line\n", 99) + "Line 100 says 5 tests,\nline 101 says\n6\ntests.\n"
	got := FindNumbers([]byte(src), "says {} tests")
	want := []Number{{5, "5", 100}, {6, "6", 102}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
}
