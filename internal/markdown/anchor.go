package markdown

import (
	"regexp"
	"strconv"
	"strings"
	"unicode"
)

// headings returns the ATX headings among lines, with their anchors.
func headings(lines []line) []Heading {
	var hs []Heading
	seen := make(map[string]int) // how many headings had each anchor before its number was added
	for _, l := range lines {
		if l.code {
			continue
		}
		level, text, ok := atxHeading(l.text)
		if !ok {
			continue
		}
		base := anchor(text)
		a := base
		if n := seen[base]; n > 0 {
			a = base + "-" + strconv.Itoa(n)
		}
		seen[base]++
		hs = append(hs, Heading{Level: level, Text: text, Anchor: a, Line: l.num})
	}
	return hs
}

// atxHeading parses an ATX heading: up to three spaces, one to six #s, then a space, a tab or the
// end of the line. text is what follows, trimmed, without a closing run of #s (which must follow
// a space or a tab, or be all there is).
func atxHeading(t string) (level int, text string, ok bool) {
	s := strings.TrimLeft(t, " ")
	if len(t)-len(s) > 3 {
		return 0, "", false
	}
	level = runOf(s, '#')
	if level == 0 || level > 6 {
		return 0, "", false
	}
	rest := s[level:]
	if rest != "" && rest[0] != ' ' && rest[0] != '\t' {
		return 0, "", false
	}
	text = strings.Trim(rest, " \t")
	if before := strings.TrimRight(text, "#"); before != text {
		if before == "" {
			text = ""
		} else if c := before[len(before)-1]; c == ' ' || c == '\t' {
			text = strings.TrimRight(before, " \t")
		}
	}
	return level, text, true
}

// anchor returns the anchor GitHub gives a heading with this text, before a repeated anchor gets
// its number: the text as rendered (see plainText), lower-cased, keeping only letters, marks,
// decimal digits, letter numbers (such as "Ⅻ"), connector punctuation such as "_", hyphens and
// spaces, and each space turned into a hyphen. Other numbers ("²", "½", "①") are dropped.
func anchor(text string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(plainText(text)) {
		switch {
		case r == ' ':
			b.WriteByte('-')
		case r == '-' || unicode.IsLetter(r) || unicode.IsMark(r) || unicode.IsDigit(r) || unicode.Is(unicode.Nl, r) || unicode.Is(unicode.Pc, r):
			b.WriteRune(r)
		}
	}
	return b.String()
}

// linkPattern matches an inline link [text](url) or image ![alt](url), as scripts/links.sh does.
var linkPattern = regexp.MustCompile(`!?\[([^\]]*)\]\([^)]*\)`)

// plainText returns as much of a heading's rendered text as anchors need: a link becomes its
// text and an image disappears, except inside a code span or where a backslash escapes the
// bracket. The rest (backticks, emphasis marks, other punctuation) is left for anchor to drop.
func plainText(s string) string {
	masked := maskCode(s)
	var b strings.Builder
	last := 0
	for _, m := range linkPattern.FindAllStringSubmatchIndex(masked, -1) {
		b.WriteString(s[last:m[0]])
		if masked[m[0]] != '!' {
			b.WriteString(s[m[2]:m[3]])
		}
		last = m[1]
	}
	b.WriteString(s[last:])
	return b.String()
}

// maskCode returns s with every code span (backticks included) and every backslash escape
// replaced by NUL bytes, so that no bracket in them starts or ends a link. The result has the same
// length as s, so positions in it are positions in s. A code span opens at a run of backticks and
// closes at the next run of exactly as many; a run that is never closed is literal.
func maskCode(s string) string {
	b := []byte(s)
	for i := 0; i < len(s); {
		switch {
		case s[i] == '\\' && i+1 < len(s) && isASCIIPunct(s[i+1]):
			b[i], b[i+1] = 0, 0
			i += 2
		case s[i] == '`':
			n := runOf(s[i:], '`')
			end := closingRun(s, i+n, n)
			if end < 0 {
				i += n
				continue
			}
			for k := i; k < end; k++ {
				b[k] = 0
			}
			i = end
		default:
			i++
		}
	}
	return string(b)
}

// closingRun returns the end of the first run of exactly n backticks in s from from, or -1.
func closingRun(s string, from, n int) int {
	for j := from; j < len(s); {
		if s[j] != '`' {
			j++
			continue
		}
		k := runOf(s[j:], '`')
		if k == n {
			return j + k
		}
		j += k
	}
	return -1
}

// isASCIIPunct reports whether c is an ASCII punctuation character, which a backslash escapes.
func isASCIIPunct(c byte) bool {
	return strings.IndexByte("!\"#$%&'()*+,-./:;<=>?@[\\]^_`{|}~", c) >= 0
}
