package run

import (
	"bytes"
	"fmt"
	"io"
	"strings"
	"sync"
)

// output collects what a script writes. Standard output and standard error arrive either on one
// pipe, when only the two together are needed, or on two pipes, read by two goroutines.
type output struct {
	mu       sync.Mutex // guards combined and found, which both pipes feed
	combined capture
	found    finder

	// Only the goroutine that reads standard output uses these.
	keepStdout bool
	stdout     prefix
	stream     io.Writer // nil when there is none, or after a Write to it failed
}

func newOutput(c Command) *output {
	return &output{found: newFinder(c.Find), keepStdout: c.KeepStdout, stream: c.Stdout}
}

// separate reports whether standard output must be read apart from standard error.
func (o *output) separate() bool { return o.keepStdout || o.stream != nil }

// both takes bytes written to either stream.
func (o *output) both(p []byte) {
	o.mu.Lock()
	o.combined.write(p)
	o.found.write(p)
	o.mu.Unlock()
}

// stdoutOnly takes bytes written to standard output, when it is read apart.
func (o *output) stdoutOnly(p []byte) {
	o.both(p)
	if o.keepStdout {
		o.stdout.write(p)
	}
	if o.stream != nil {
		if _, err := o.stream.Write(p); err != nil {
			o.stream = nil
		}
	}
}

// result fills in the output fields of a Result. It must be called after every write.
func (o *output) result() Result {
	return Result{
		Output:    o.combined.String(),
		Stdout:    string(o.stdout.buf),
		StdoutCut: o.stdout.cut,
		Found:     o.found.found,
	}
}

// half is how much of the start and of the end of a long output is kept.
const half = MaxOutput / 2

// capture keeps all of a stream up to MaxOutput bytes; of a longer one, the first and the last
// half bytes.
type capture struct {
	head  []byte
	tail  []byte // the bytes after head; trimmed to the last half bytes when it grows past MaxOutput
	total int64
}

func (c *capture) write(p []byte) {
	c.total += int64(len(p))
	if room := half - len(c.head); room > 0 {
		k := min(room, len(p))
		c.head = append(c.head, p[:k]...)
		p = p[k:]
	}
	c.tail = append(c.tail, p...)
	if len(c.tail) > MaxOutput {
		c.tail = append(c.tail[:0:0], c.tail[len(c.tail)-half:]...)
	}
}

// String returns the whole stream when it was at most MaxOutput bytes long. Otherwise it returns
// the first half bytes, a line that says how many bytes were cut, and the last half bytes.
func (c *capture) String() string {
	if c.total <= MaxOutput {
		return string(c.head) + string(c.tail)
	}
	var b strings.Builder
	b.Grow(MaxOutput + 64)
	b.Write(c.head)
	if !bytes.HasSuffix(c.head, []byte("\n")) {
		b.WriteByte('\n')
	}
	fmt.Fprintf(&b, "[soundline cut %d bytes here]\n", c.total-MaxOutput)
	b.Write(c.tail[len(c.tail)-half:])
	return b.String()
}

// prefix keeps the first MaxOutput bytes of a stream.
type prefix struct {
	buf []byte
	cut bool // the stream was longer
}

func (p *prefix) write(b []byte) {
	if room := MaxOutput - len(p.buf); len(b) > room {
		p.cut = true
		b = b[:room]
	}
	p.buf = append(p.buf, b...)
}

// finder looks for texts in a stream that arrives in pieces, so that a text split between two
// pieces is found, and so that no more of the stream is held than the longest text.
type finder struct {
	texts [][]byte
	found []bool
	left  int    // how many texts are not found yet
	keep  int    // the length of the longest text, less one
	carry []byte // the last keep bytes of the stream so far
	edge  []byte // carry and the start of the new piece, where a split text would be
}

func newFinder(texts []string) finder {
	f := finder{found: make([]bool, len(texts)), left: len(texts)}
	for i, t := range texts {
		f.texts = append(f.texts, []byte(t))
		f.keep = max(f.keep, len(t)-1)
		if t == "" {
			f.found[i] = true
			f.left--
		}
	}
	return f
}

func (f *finder) write(p []byte) {
	if f.left == 0 {
		return
	}
	f.edge = append(append(f.edge[:0], f.carry...), p[:min(len(p), f.keep)]...)
	for i, t := range f.texts {
		if !f.found[i] && (bytes.Contains(p, t) || bytes.Contains(f.edge, t)) {
			f.found[i] = true
			f.left--
		}
	}
	if len(p) >= f.keep {
		f.carry = append(f.carry[:0], p[len(p)-f.keep:]...)
		return
	}
	f.carry = append(f.carry, p...)
	if len(f.carry) > f.keep {
		f.carry = append(f.carry[:0], f.carry[len(f.carry)-f.keep:]...)
	}
}
