package wordcount

import (
	"os"
	"strings"
	"testing"
)

func TestSpaces(t *testing.T) {
	cases := []struct {
		in   string
		want int
	}{
		{"", 0},
		{" ", 0},
		{"one", 1},
		{"one two", 2},
		{"  one   two  three  ", 3},
	}
	for _, c := range cases {
		if got := Count(c.in); got != c.want {
			t.Errorf("Count(%q) = %d, want %d", c.in, got, c.want)
		}
	}
}

func TestLineBreaks(t *testing.T) {
	cases := []struct {
		in   string
		want int
	}{
		{"\n", 0},
		{"one\ntwo", 2},
		{"one\r\ntwo\r\n", 2},
		{"one\rtwo", 2},
		{"one two\nthree\n\nfour", 4},
	}
	for _, c := range cases {
		if got := Count(c.in); got != c.want {
			t.Errorf("Count(%q) = %d, want %d", c.in, got, c.want)
		}
	}
}

// TestLetters checks that letters outside ASCII are part of words, whatever their length in UTF-8.
func TestLetters(t *testing.T) {
	cases := []struct {
		in   string
		want int
	}{
		{"naïve café", 2},
		{"日本語 テキスト", 2},
		{"Grüße\naus Köln", 3},
	}
	for _, c := range cases {
		if got := Count(c.in); got != c.want {
			t.Errorf("Count(%q) = %d, want %d", c.in, got, c.want)
		}
	}
}

// TestLargeFile counts a large text file and checks the result against the sum of its lines' counts:
// a line break always ends a word, so the two must agree. It runs only when WORDCOUNT_LARGE names
// the file, since this repository keeps no large file.
func TestLargeFile(t *testing.T) {
	name := os.Getenv("WORDCOUNT_LARGE")
	if name == "" {
		t.Skip("set WORDCOUNT_LARGE to the path of a large text file to run this test")
	}
	data, err := os.ReadFile(name)
	if err != nil {
		t.Fatal(err)
	}
	text := string(data)
	want := 0
	for _, line := range strings.Split(text, "\n") {
		want += Count(line)
	}
	got := Count(text)
	if got != want {
		t.Errorf("Count(file) = %d, but its lines hold %d words", got, want)
	}
	t.Logf("%s: %d bytes, %d words", name, len(data), got)
}
