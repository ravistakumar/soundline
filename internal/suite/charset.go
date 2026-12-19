package suite

import (
	"errors"
	"io"
	"strings"
	"unicode/utf8"
)

// charsetReader lets encoding/xml read a report that declares an encoding other than UTF-8:
// ISO-8859-1 (which older writers such as CppUnit use) or US-ASCII. Any other is an error.
func charsetReader(label string, input io.Reader) (io.Reader, error) {
	switch strings.ToLower(label) {
	case "utf8", "us-ascii", "ascii":
		return input, nil
	case "iso-8859-1", "iso8859-1", "iso_8859-1", "latin1", "latin-1", "l1":
		return &latin1Reader{r: input}, nil
	}
	return nil, errors.New("soundline reads only UTF-8, ISO-8859-1 and US-ASCII")
}

// latin1Reader turns ISO-8859-1 into UTF-8: each byte is the code point of the same value.
type latin1Reader struct {
	r       io.Reader
	pending []byte // UTF-8 not yet returned
	err     error  // from r, returned once pending is empty
}

func (l *latin1Reader) Read(p []byte) (int, error) {
	for len(l.pending) == 0 {
		if l.err != nil {
			return 0, l.err
		}
		var raw [4096]byte
		k, err := l.r.Read(raw[:])
		l.err = err
		for _, b := range raw[:k] {
			l.pending = utf8.AppendRune(l.pending, rune(b))
		}
	}
	n := copy(p, l.pending)
	l.pending = l.pending[n:]
	return n, nil
}
