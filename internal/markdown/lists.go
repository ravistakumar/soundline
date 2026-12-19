package markdown

import "strings"

// listItems returns the top-level list items among the lines of a section. isHeading tells which
// line numbers are headings.
//
// An item starts at a list marker in the first column. Its text is its first paragraph: the rest
// of that line and the lines that continue it, indented or (as a lazy continuation) not, joined by
// one space. A blank line, fenced code, a nested list or a thematic break ends the paragraph; the
// item itself ends at a line in the first column that is not a continuation, or at a heading.
// Lines inside fenced code or an HTML comment never start an item.
func listItems(section []line, isHeading map[int]bool) []Item {
	var items []Item
	cur := -1       // index in items of the item being read; -1 between items
	inText := false // the item's first paragraph goes on
	para := false   // a paragraph outside any item goes on
	for _, l := range section {
		t := l.text
		indented := t != "" && (t[0] == ' ' || t[0] == '\t')
		inPara := para
		para = false
		switch {
		case l.code:
			if l.opens && !indented {
				cur = -1
			}
			inText = false
		case strings.TrimSpace(t) == "":
			inText = false
		case isHeading[l.num]:
			cur, inText = -1, false
		case !indented && thematicBreak(t):
			cur, inText = -1, false
		case !indented:
			// After a paragraph line outside any item, a marker interrupts that paragraph. After
			// an item's text it does not: that line is outside the item, so a new item starts.
			if rest, ok := listMarker(t, inPara); ok {
				items = append(items, Item{Text: strings.TrimRight(rest, " \t"), Line: l.num})
				cur, inText = len(items)-1, true
			} else if cur >= 0 && inText && !strings.HasPrefix(t, ">") {
				items[cur].Text = joinText(items[cur].Text, t)
			} else {
				cur, inText, para = -1, false, !strings.HasPrefix(t, ">")
			}
		case cur < 0:
			// Indented text outside any item: it continues a paragraph that goes on.
			para = inPara
		default:
			s := strings.TrimLeft(t, " \t")
			if _, ok := listMarker(s, inText); ok || thematicBreak(s) {
				inText = false // a nested list, left out, or a break
			} else if inText {
				items[cur].Text = joinText(items[cur].Text, s)
			}
		}
	}
	return items
}

// joinText adds a continuation line to an item's text, with one space between.
func joinText(text, more string) string {
	more = strings.TrimSpace(more)
	if text == "" {
		return more
	}
	return text + " " + more
}

// listMarker reports whether s starts with a list marker (-, * or +, or one to nine digits and
// . or ), then a space, a tab or the end of the line) and returns what follows it. When the marker
// would interrupt a paragraph, an ordered one counts only if its number is 1, and an empty item
// does not count, as in CommonMark.
func listMarker(s string, interrupting bool) (rest string, ok bool) {
	if s == "" {
		return "", false
	}
	i := 0
	switch s[0] {
	case '-', '*', '+':
		i = 1
	default:
		for i < len(s) && i < 10 && s[i] >= '0' && s[i] <= '9' {
			i++
		}
		if i == 0 || i > 9 || i == len(s) || (s[i] != '.' && s[i] != ')') {
			return "", false
		}
		if interrupting && s[:i] != "1" {
			return "", false
		}
		i++
	}
	if i < len(s) && s[i] != ' ' && s[i] != '\t' {
		return "", false
	}
	rest = strings.TrimLeft(s[i:], " \t")
	if rest == "" && interrupting {
		return "", false
	}
	return rest, true
}

// thematicBreak reports whether t is a thematic break: up to three spaces, then three or more of
// the same -, * or _, with nothing else but spaces and tabs.
func thematicBreak(t string) bool {
	s := strings.TrimLeft(t, " ")
	if len(t)-len(s) > 3 || s == "" || (s[0] != '-' && s[0] != '*' && s[0] != '_') {
		return false
	}
	n := 0
	for i := 0; i < len(s); i++ {
		switch s[i] {
		case s[0]:
			n++
		case ' ', '\t':
		default:
			return false
		}
	}
	return n >= 3
}
