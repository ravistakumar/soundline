package check

import (
	"fmt"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

// The most of a command's output that a Detail holds.
const (
	detailLines = 40
	detailBytes = 4 << 10
)

// tail returns the end of a command's output for a Detail: at most its last 40 lines and 4 KiB,
// starting at the start of a line when there is one in reach, with CRLF line ends turned into LF,
// without the line breaks at the end, and with invalid UTF-8 replaced.
func tail(output string) string {
	s := strings.ReplaceAll(strings.ToValidUTF8(output, "\uFFFD"), "\r\n", "\n")
	s = strings.TrimRight(s, "\r\n")
	breaks := 0
	for i := len(s) - 1; i >= 0; i-- {
		if s[i] == '\n' {
			if breaks++; breaks == detailLines {
				s = s[i+1:]
				break
			}
		}
	}
	if len(s) > detailBytes {
		s = s[len(s)-detailBytes:]
		if i := strings.IndexByte(s, '\n'); i >= 0 {
			s = s[i+1:]
		} else {
			for len(s) > 0 && !utf8.RuneStart(s[0]) {
				s = s[1:]
			}
		}
	}
	return s
}

// seeOutput points from a message to the output under it: " (the end of its output is below)",
// or " (it printed nothing)" when detail is empty.
func seeOutput(detail string) string {
	if detail == "" {
		return " (it printed nothing)"
	}
	return " (the end of its output is below)"
}

// quote returns s in double quotes, with line breaks and other control characters escaped, so that
// a message stays on one line.
func quote(s string) string { return strconv.Quote(s) }

// quoteShort quotes at most the first 40 bytes of s, and says when there was more.
func quoteShort(s string) string {
	const most = 40
	if len(s) <= most {
		return quote(s)
	}
	cut := most
	for cut > 0 && !utf8.RuneStart(s[cut]) {
		cut--
	}
	return quote(s[:cut]) + "..."
}

// quoteAll quotes each text and joins them: "a", "a" and "b", or "a", "b" and "c".
func quoteAll(texts []string) string {
	quoted := make([]string, len(texts))
	for i, t := range texts {
		quoted[i] = quote(t)
	}
	return andList(quoted)
}

// andList joins items as a sentence does: "a", "a and b", or "a, b and c".
func andList(items []string) string {
	switch len(items) {
	case 0:
		return ""
	case 1:
		return items[0]
	}
	return strings.Join(items[:len(items)-1], ", ") + " and " + items[len(items)-1]
}

// plural returns "1 test" or "2 tests".
func plural(n int, one, many string) string {
	if n == 1 {
		return "1 " + one
	}
	return strconv.Itoa(n) + " " + many
}

// formatTimeout writes a timeout as CLAIMS does, in its largest whole unit: "10m", "90s", "1h".
// A timeout that is no whole number of seconds, which only tests use, is written as Go writes it.
func formatTimeout(d time.Duration) string {
	switch {
	case d <= 0 || d%time.Second != 0:
		return d.String()
	case d%time.Hour == 0:
		return fmt.Sprintf("%dh", d/time.Hour)
	case d%time.Minute == 0:
		return fmt.Sprintf("%dm", d/time.Minute)
	}
	return fmt.Sprintf("%ds", d/time.Second)
}

// missing returns the texts that were not found: texts[i] where found[i] is false.
func missing(texts []string, found []bool) []string {
	var out []string
	for i, t := range texts {
		if i >= len(found) || !found[i] {
			out = append(out, t)
		}
	}
	return out
}
