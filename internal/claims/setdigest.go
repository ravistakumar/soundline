package claims

import (
	"bytes"
	"fmt"
)

// SetDigest returns data with the digest of the read claim id set to digest. It replaces the
// claim's digest line, or adds one directly after its files key (or block). Every other byte is
// kept as it was. It returns an error when there is no read claim with that ID.
//
// It also returns an error, and changes nothing, when digest is not "sha256:" and 64 lower-case
// hex digits, or when Parse finds a problem in data: a file that cannot be read in full is never
// written to.
func SetDigest(data []byte, id, digest string) ([]byte, error) {
	if !validDigest(digest) {
		return nil, fmt.Errorf("%s is not a digest; a digest is sha256: and 64 lower-case hex digits", quote(digest))
	}
	p := parse(data, "") // the name is not known: a page that names the file is not refused here
	if n := len(p.problems); n > 0 {
		return nil, fmt.Errorf("the file has %s, so no digest was set; the first: %s", plural(n, "problem"), describe(p.problems[0]))
	}
	var target *entryFields
	for _, ef := range p.entries {
		if ef.entry != nil && ef.entry.ID == id {
			target = ef
			break
		}
	}
	switch {
	case target == nil:
		return nil, fmt.Errorf("no entry has the ID %s", quote(id))
	case target.entry.Kind != KindClaim:
		return nil, fmt.Errorf("%s is a %s, not a claim at level read", quote(id), target.entry.Kind)
	case target.entry.Level != LevelRead:
		return nil, fmt.Errorf("claim %s is at level %s; only a claim at level read has a digest", quote(id), target.entry.Level)
	}
	line := "digest: " + digest
	if f := target.first("digest"); f != nil {
		return splice(data, lineStart(data, f.line), lineEnd(data, f.last), line), nil
	}
	f := target.first("files")
	if f == nil { // Parse reports a read claim without files, so this does not happen
		return nil, fmt.Errorf("claim %s has no files", quote(id))
	}
	at := lineEnd(data, f.last)
	return splice(data, at, at, "\n"+line), nil
}

// splice returns a copy of data with the bytes from offset from to offset to replaced by s.
func splice(data []byte, from, to int, s string) []byte {
	out := make([]byte, 0, len(data)-(to-from)+len(s))
	out = append(out, data[:from]...)
	out = append(out, s...)
	return append(out, data[to:]...)
}

// lineStart returns the offset in data of the start of line n, counted from 1.
func lineStart(data []byte, n int) int {
	at := 0
	for ; n > 1; n-- {
		i := bytes.IndexByte(data[at:], '\n')
		if i < 0 {
			return len(data)
		}
		at += i + 1
	}
	return at
}

// lineEnd returns the offset in data of the end of line n, before its line break.
func lineEnd(data []byte, n int) int {
	start := lineStart(data, n)
	if i := bytes.IndexByte(data[start:], '\n'); i >= 0 {
		return start + i
	}
	return len(data)
}

// describe writes a problem as one line: its line, if it has one, its message and its code.
func describe(p Problem) string {
	if p.Line == 0 {
		return fmt.Sprintf("%s [%s]", p.Message, p.Code)
	}
	return fmt.Sprintf("line %d: %s [%s]", p.Line, p.Message, p.Code)
}

// plural writes n and a noun: "1 problem", "2 problems".
func plural(n int, noun string) string {
	if n == 1 {
		return "1 " + noun
	}
	return fmt.Sprintf("%d %ss", n, noun)
}
