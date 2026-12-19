// Package words counts words. It exists only to give go test -json something to run: see
// ../README.md.
package words

import "strings"

// Count returns the number of words in s, separated by spaces.
func Count(s string) int {
	return len(strings.Split(strings.TrimSpace(s), " "))
}
