package markdown

import "strings"

// line is one line of a document.
type line struct {
	text string // without its line break or a trailing carriage return
	num  int    // from 1
	// code is true for a line of fenced code or of an HTML comment, including the lines that open
	// and close them: such a line is never a heading or a list item.
	code bool
	// opens is true for the line that opens fenced code or an HTML comment.
	opens bool
}

// splitLines splits src into lines and marks fenced code and HTML comments. A leading byte order
// mark is dropped.
//
// A fence is three or more backticks or tildes; a backtick fence's info string may not hold a
// backtick. It closes at a line of the same character, at least as many of them, and nothing
// after them but spaces; without one, it runs to the end. Fences and comments may be indented by
// any amount, as they are inside list items. An HTML comment starts at a line that begins with
// "<!--" and ends at the first line that holds "-->".
func splitLines(src []byte) []line {
	s := strings.TrimPrefix(string(src), "\ufeff")
	if s == "" {
		return nil
	}
	raw := strings.Split(strings.TrimSuffix(s, "\n"), "\n")
	lines := make([]line, len(raw))
	var (
		inFence   bool
		fenceChar byte
		fenceLen  int
		inComment bool
	)
	for i, t := range raw {
		t = strings.TrimSuffix(t, "\r")
		l := line{text: t, num: i + 1}
		switch {
		case inFence:
			l.code = true
			inFence = !closesFence(t, fenceChar, fenceLen)
		case inComment:
			l.code = true
			inComment = !strings.Contains(t, "-->")
		default:
			if c, n, ok := opensFence(t); ok {
				l.code, l.opens = true, true
				inFence, fenceChar, fenceLen = true, c, n
			} else if rest, ok := strings.CutPrefix(strings.TrimLeft(t, " \t"), "<!--"); ok {
				l.code, l.opens = true, true
				inComment = !strings.Contains(rest, "-->")
			}
		}
		lines[i] = l
	}
	return lines
}

// opensFence reports whether t opens fenced code, and with which character and how many.
func opensFence(t string) (char byte, n int, ok bool) {
	s := strings.TrimLeft(t, " \t")
	if s == "" || (s[0] != '`' && s[0] != '~') {
		return 0, 0, false
	}
	n = runOf(s, s[0])
	if n < 3 || (s[0] == '`' && strings.Contains(s[n:], "`")) {
		return 0, 0, false
	}
	return s[0], n, true
}

// closesFence reports whether t closes fenced code opened with n of char.
func closesFence(t string, char byte, n int) bool {
	s := strings.TrimLeft(t, " \t")
	k := runOf(s, char)
	return k >= n && strings.TrimRight(s[k:], " \t") == ""
}

// runOf returns how many times c repeats at the start of s.
func runOf(s string, c byte) int {
	n := 0
	for n < len(s) && s[n] == c {
		n++
	}
	return n
}
