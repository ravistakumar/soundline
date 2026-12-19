// Package wordcount counts the words in a text.
//
// A word is a run of bytes between separators. The separators are the space (U+0020) and the two
// line break characters, line feed (U+000A) and carriage return (U+000D). A tab is not a
// separator, and neither is any other white space, such as the no-break space.
//
// The text is taken to be UTF-8. In UTF-8 the separators are single bytes that never occur inside
// another character, so Count can look at bytes and never splits a letter.
package wordcount

// Count returns the number of words in s.
func Count(s string) int {
	words := 0
	inWord := false
	for i := 0; i < len(s); i++ {
		switch s[i] {
		case ' ', '\n', '\r':
			inWord = false
		default:
			if !inWord {
				words++
				inWord = true
			}
		}
	}
	return words
}
