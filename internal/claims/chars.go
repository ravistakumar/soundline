package claims

import (
	"fmt"
	"strings"
	"unicode"
)

// startsInvisible reports whether r, first on a line, cannot be seen: a format character (a byte
// order mark, a zero width space, a bidirectional control), a control character other than tab,
// or a line or paragraph separator. Such a character hides the key or heading after it.
func startsInvisible(r rune) bool {
	return unicode.Is(unicode.Cf, r) || unicode.IsControl(r) && r != '\t' && r != '\r' ||
		r == '\u2028' || r == '\u2029'
}

// hides reports whether r, anywhere in a line, can hide or change what the line says: a control
// character other than tab, next line, a line or paragraph separator, or a bidirectional control.
func hides(r rune) bool {
	switch {
	case r < 0x20:
		return r != '\t' && r != '\r' // a carriage return is reported on its own
	case r == '\u0085', r == '\u2028', r == '\u2029':
		return true
	}
	return '\u202A' <= r && r <= '\u202E' || '\u2066' <= r && r <= '\u2069'
}

// runeNames name the characters that hides and startsInvisible find most often.
var runeNames = map[rune]string{
	0x00: "NUL", 0x08: "backspace", 0x0B: "vertical tab", 0x0C: "form feed", 0x1B: "escape",
	0x7F: "delete", 0x85: "next line", 0xAD: "soft hyphen",
	0x200B: "zero width space", 0x200C: "zero width non-joiner", 0x200D: "zero width joiner",
	0x200E: "left-to-right mark", 0x200F: "right-to-left mark",
	0x2028: "line separator", 0x2029: "paragraph separator",
	0x202A: "left-to-right embedding", 0x202B: "right-to-left embedding",
	0x202C: "pop directional formatting", 0x202D: "left-to-right override",
	0x202E: "right-to-left override", 0x2060: "word joiner",
	0x2066: "left-to-right isolate", 0x2067: "right-to-left isolate",
	0x2068: "first strong isolate", 0x2069: "pop directional isolate", 0xFEFF: "byte order mark",
}

// runeName writes r as U+XXXX and its name, such as "U+000C (form feed)".
func runeName(r rune) string {
	name, ok := runeNames[r]
	if !ok {
		name = "a control character"
		if !unicode.IsControl(r) {
			name = "a character that cannot be seen"
		}
	}
	return fmt.Sprintf("U+%04X (%s)", r, name)
}

// checkCharacters reports, at most once for line n, a character that cannot be seen at its start
// or one that hides what it says, and returns s without the characters at its start that cannot
// be seen, so that the key or heading after them is still read. reported says the line already
// has a problem for its bytes.
func (p *parser) checkCharacters(n int, s string, reported bool) string {
	rest := strings.TrimLeftFunc(s, startsInvisible)
	if rest != s {
		if !reported {
			r := []rune(s[:len(s)-len(rest)])[0]
			p.problem(n, CodeLine, fmt.Sprintf("the line starts with %s, which cannot be seen; delete it", runeName(r)))
		}
		return rest
	}
	if i := strings.IndexFunc(s, hides); i >= 0 && !reported {
		r := []rune(s[i:])[0]
		p.problem(n, CodeLine, fmt.Sprintf("the line holds %s, which can hide or change what the line says; delete it", runeName(r)))
	}
	return s
}
