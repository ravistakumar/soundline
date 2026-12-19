package markdown

import (
	"bytes"
	"math"
	"regexp"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

// numberPattern stands for "{}": digits with commas between groups of three, or digits alone.
const numberPattern = `([0-9]{1,3}(?:,[0-9]{3})+|[0-9]+)`

// textPattern turns a count's TEXT into a regular expression: its words quoted and joined by
// \s+, with "{}" turned into numberPattern. It returns nil unless text holds "{}" exactly once,
// and nil when text is not valid UTF-8 (no pattern can be made of it).
func textPattern(text string) *regexp.Regexp {
	if strings.Count(text, "{}") != 1 {
		return nil
	}
	words := strings.Fields(text)
	for i, w := range words {
		before, after, found := strings.Cut(w, "{}")
		if found {
			words[i] = regexp.QuoteMeta(before) + numberPattern + regexp.QuoteMeta(after)
		} else {
			words[i] = regexp.QuoteMeta(w)
		}
	}
	re, err := regexp.Compile(strings.Join(words, `\s+`))
	if err != nil {
		return nil
	}
	return re
}

// gluedBefore reports whether the number is joined to what comes before it: a letter, a digit,
// "." or ",".
func gluedBefore(before []byte) bool {
	r, _ := utf8.DecodeLastRune(before)
	return r == '.' || r == ',' || unicode.IsLetter(r) || unicode.IsDigit(r)
}

// continuedAfter reports whether the number goes on after it: "." or "," and then a digit, as in
// "1.5" or "1,2345". Such a number is never whole, whatever text says.
func continuedAfter(after []byte) bool {
	r, n := utf8.DecodeRune(after)
	if r != '.' && r != ',' {
		return false
	}
	next, _ := utf8.DecodeRune(after[n:])
	return unicode.IsDigit(next)
}

// gluedAfter reports whether the number is joined to what follows it: a letter or a digit.
func gluedAfter(after []byte) bool {
	r, _ := utf8.DecodeRune(after)
	return unicode.IsLetter(r) || unicode.IsDigit(r)
}

// numberValue returns the value of a number as written, with commas: math.MaxUint64 when it is
// too large for 64 bits.
func numberValue(written string) uint64 {
	v, err := strconv.ParseUint(strings.ReplaceAll(written, ",", ""), 10, 64)
	if err != nil {
		return math.MaxUint64
	}
	return v
}

// countLines returns the number of line breaks in b.
func countLines(b []byte) int {
	return bytes.Count(b, []byte("\n"))
}
