// Package markdown finds what soundline needs in a document: headings and their anchors, the
// list in a section, and numbers in a sentence (docs/format.md).
//
// It reads Markdown as GitHub shows it, as far as soundline needs: ATX headings, fenced code, HTML
// comments, list items with their continuation lines, and the inline links, images, code spans
// and backslash escapes in a heading. It is not a full CommonMark parser: setext headings
// (underlined with = or -), and headings inside block quotes, are not headings here.
package markdown

import "strings"

// Heading is an ATX heading outside fenced code.
type Heading struct {
	Level  int    // 1 to 6
	Text   string // as written, without the leading #s and spaces and any closing #s
	Anchor string // by GitHub's rule, with -1, -2, ... added to a repeated anchor
	Line   int    // from 1
}

// Headings returns the headings of src in order: lines of up to three spaces, one to six #s, and
// then a space, a tab or nothing, outside fenced code and HTML comments.
//
// An anchor is GitHub's: the heading's text with each link [text](url) turned into its text and
// each image ![alt](url) left out (but not inside a code span), lower-cased, keeping only
// letters, digits, spaces, hyphens and underscores (in the Unicode sense: letters, marks, numbers
// and connector punctuation), with each space turned into a hyphen. The second heading with the
// same anchor gets "-1" added, the third "-2", and so on.
func Headings(src []byte) []Heading {
	return headings(splitLines(src))
}

// HasAnchor reports whether a heading of src has this anchor.
func HasAnchor(src []byte, anchor string) bool {
	for _, h := range Headings(src) {
		if h.Anchor == anchor {
			return true
		}
	}
	return false
}

// Item is a top-level list item, with its continuation lines joined by one space.
type Item struct {
	Text string // without the list marker
	Line int    // the line of its first line
}

// ListItems returns the top-level list items of the section under the heading whose anchor is
// anchor, up to the next heading of the same or a higher level. ok is false when no heading has
// that anchor.
//
// A top-level item starts in the first column with "- ", "* ", "+ ", or a number of up to nine
// digits and ". " or ") " (a tab may stand for the space). Its text is its first paragraph: the
// rest of the line and each line that continues it, indented or not, trimmed and joined by one
// space. Nested lists, later paragraphs and code in an item are left out, as are list items
// inside fenced code or HTML comments, and thematic breaks such as "- - -". Items under a lower
// heading inside the section belong to the section.
func ListItems(src []byte, anchor string) (items []Item, ok bool) {
	lines := splitLines(src)
	hs := headings(lines)
	at := -1
	for i, h := range hs {
		if h.Anchor == anchor {
			at = i
			break
		}
	}
	if at < 0 {
		return nil, false
	}
	end := len(lines) + 1 // the line number just after the section
	for _, h := range hs[at+1:] {
		if h.Level <= hs[at].Level {
			end = h.Line
			break
		}
	}
	isHeading := make(map[int]bool, len(hs))
	for _, h := range hs {
		isHeading[h.Line] = true
	}
	return listItems(lines[hs[at].Line:end-1], isHeading), true
}

// Normalize returns s with *, _ and backticks deleted and every run of whitespace turned into one
// space, trimmed: the form in which limits and list items are compared.
func Normalize(s string) string {
	s = strings.Map(func(r rune) rune {
		if r == '*' || r == '_' || r == '`' {
			return -1
		}
		return r
	}, s)
	return strings.Join(strings.Fields(s), " ")
}

// Number is a number found by FindNumbers.
type Number struct {
	// Value is the number, with commas removed. A number too large for 64 bits gets
	// math.MaxUint64, so two such numbers have the same Value: compare Text, with its commas
	// removed, to tell them apart.
	Value uint64
	Text  string // the number as written, such as "1,234"
	Line  int    // the line it starts on, from 1
}

// FindNumbers returns every place where text occurs in src, with "{}" in text standing for a
// whole number written in digits, with or without commas, and each run of spaces in text standing
// for any run of whitespace. text must hold "{}" exactly once; otherwise FindNumbers returns nil.
//
// Commas must separate groups of three digits ("1,234"). Where "{}" begins text, a number directly
// after a letter, a digit, "." or "," does not count, so "{} tests" finds nothing in "v2 tests"
// or "1.25 tests". A number directly before "." or "," and a digit does not count wherever "{}"
// is ("have {}." finds nothing in "have 1.5."), and where "{}" ends text, neither does a number
// directly before a letter or a digit. The places are not limited to prose: fenced code counts too.
func FindNumbers(src []byte, text string) []Number {
	re := textPattern(text)
	if re == nil {
		return nil
	}
	var nums []Number
	line, counted := 1, 0 // the line at offset counted
	for _, m := range re.FindAllSubmatchIndex(src, -1) {
		start, end := m[2], m[3]
		if start == m[0] && gluedBefore(src[:start]) {
			continue
		}
		if continuedAfter(src[end:]) || end == m[1] && gluedAfter(src[end:]) {
			continue
		}
		line += countLines(src[counted:start])
		counted = start
		written := string(src[start:end])
		nums = append(nums, Number{Value: numberValue(written), Text: written, Line: line})
	}
	return nums
}
