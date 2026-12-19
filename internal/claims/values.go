package claims

import (
	"fmt"
	"path"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

// ValidID reports whether id follows the rule for the ID of a claim, limit, count or suite:
// lower-case letters and digits, in words joined by single hyphens, at most MaxIDLen bytes.
func ValidID(id string) bool { return len(id) <= MaxIDLen && idShape(id) }

// idShape reports whether id is lower-case letters and digits in words joined by single hyphens,
// whatever its length.
func idShape(id string) bool {
	hyphen := true // the byte before was a hyphen, or there was none
	for i := 0; i < len(id); i++ {
		switch c := id[i]; {
		case 'a' <= c && c <= 'z', '0' <= c && c <= '9':
			hyphen = false
		case c == '-' && !hyphen:
			hyphen = true
		default:
			return false
		}
	}
	return !hyphen
}

// cleanPath checks a path written in the file and returns it cleaned. A path must not be empty,
// absolute or hold a backslash, and must stay inside the folder that holds the file; it may name
// that folder itself only when folderOK is true. When the path breaks a rule, cleanPath returns ""
// and a message that says what is wrong and what to do.
func cleanPath(p string, folderOK bool) (string, string) {
	switch {
	case p == "":
		return "", "the path is empty; name a file in the folder that holds CLAIMS"
	case strings.Contains(p, `\`):
		return "", fmt.Sprintf("%s holds a backslash; separate folders with /", quote(p))
	case path.IsAbs(p):
		return "", fmt.Sprintf("%s is an absolute path; write it relative to the folder that holds CLAIMS", quote(p))
	}
	c := path.Clean(p)
	switch {
	case c == ".." || strings.HasPrefix(c, "../"):
		return "", fmt.Sprintf("%s leads out of the folder that holds CLAIMS; name a path inside it", quote(p))
	case c == "." && !folderOK:
		return "", fmt.Sprintf("%s names the folder that holds CLAIMS, not a file; name a file in it", quote(p))
	}
	return c, ""
}

// parseTimeout reads a timeout: a whole number without leading zeros, then s, m or h.
func parseTimeout(v string) (time.Duration, string) {
	bad := fmt.Sprintf("timeout %s is not a whole number from 1 up, then s, m or h; write it as 90s, 15m or 2h", quote(v))
	if len(v) < 2 {
		return 0, bad
	}
	var unit time.Duration
	switch v[len(v)-1] {
	case 's':
		unit = time.Second
	case 'm':
		unit = time.Minute
	case 'h':
		unit = time.Hour
	default:
		return 0, bad
	}
	digits := v[:len(v)-1]
	if digits[0] == '0' || strings.Trim(digits, "0123456789") != "" {
		return 0, bad
	}
	n, err := strconv.ParseInt(digits, 10, 64)
	if err != nil || time.Duration(n) > maxDuration/unit {
		return 0, fmt.Sprintf("timeout %s is too long to count; use a shorter one, such as 2h", quote(v))
	}
	return time.Duration(n) * unit, ""
}

// maxDuration is the longest time.Duration.
const maxDuration = time.Duration(1<<63 - 1)

// parseExit reads a limit's exit status: a whole number from 1 to 255, written plainly, but not
// 126 or 127, which the shell gives a command it could not run.
func parseExit(v string) (int, string) {
	n, err := strconv.Atoi(v)
	if err != nil || n < 1 || n > 255 || strconv.Itoa(n) != v {
		return 0, fmt.Sprintf("exit %s is not a whole number from 1 to 255; write the status the case must end with, such as 1", quote(v))
	}
	if n == 126 || n == 127 {
		return 0, fmt.Sprintf("exit %d is the shell's status for a command it could not run, so check reports E-CANNOT-RUN and the limit could never hold; use another status", n)
	}
	return n, ""
}

// validDigest reports whether v is "sha256:" and 64 lower-case hex digits.
func validDigest(v string) bool {
	hex, ok := strings.CutPrefix(v, "sha256:")
	if !ok || len(hex) != 64 {
		return false
	}
	for i := 0; i < len(hex); i++ {
		if c := hex[i]; (c < '0' || c > '9') && (c < 'a' || c > 'f') {
			return false
		}
	}
	return true
}

// notReasons name a test's state, not why it cannot run. A skip's because is refused when, in
// lower case and without the punctuation around it, it is one of these.
var notReasons = map[string]bool{
	"flaky": true, "todo": true, "fixme": true, "broken": true, "skip": true, "skipped": true,
	"wip": true, "temporary": true, "temp": true, "tbd": true, "later": true, "fails": true,
	"failing": true, "n/a": true, "known issue": true, "known bug": true, "known fault": true,
	"not working": true, "does not work": true, "doesn't work": true, "needs fixing": true,
	"to be fixed": true,
}

// isReason reports whether because is a reason for a skip: three words or more, and not one of
// notReasons. A word holds a letter or a digit: "- - -" is no words.
func isReason(because string) bool {
	words := slices.DeleteFunc(strings.Fields(strings.ToLower(because)), func(w string) bool {
		return !strings.ContainsFunc(w, func(r rune) bool { return unicode.IsLetter(r) || unicode.IsDigit(r) })
	})
	if len(words) < 3 {
		return false
	}
	bare := strings.TrimFunc(strings.Join(words, " "), func(r rune) bool {
		return unicode.IsPunct(r) || unicode.IsSymbol(r) || unicode.IsSpace(r)
	})
	return !notReasons[bare]
}

// quote returns s in double quotes, with what cannot be printed escaped as in Go, and cut to
// about 60 bytes, so that a message stays one short line.
func quote(s string) string {
	const most = 60
	if len(s) <= most {
		return strconv.Quote(s)
	}
	cut := most
	for cut > 0 && !utf8.RuneStart(s[cut]) {
		cut--
	}
	return strconv.Quote(s[:cut] + "...")
}

// andList writes words as "a, b and c"; orList as "a, b or c".
func andList[S ~string](words []S) string { return list(words, " and ") }
func orList[S ~string](words []S) string  { return list(words, " or ") }

func list[S ~string](words []S, last string) string {
	var b strings.Builder
	for i, w := range words {
		switch {
		case i == 0:
		case i == len(words)-1:
			b.WriteString(last)
		default:
			b.WriteString(", ")
		}
		b.WriteString(string(w))
	}
	return b.String()
}

// onlyComments reports whether every line of a script is empty or, after its leading spaces and
// tabs, starts with #: such a script runs nothing, and exits 0.
func onlyComments(script string) bool {
	for _, line := range strings.Split(script, "\n") {
		if line = strings.TrimLeft(line, " \t"); line != "" && line[0] != '#' {
			return false
		}
	}
	return true
}
