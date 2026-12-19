// Package claims reads a CLAIMS file and checks its syntax, without running anything. The format
// is described in docs/format.md, which is binding: where this package and that page disagree, the
// page wins and this package is wrong.
package claims

import "time"

// FormatVersion is the only value of the format key that this package reads.
const FormatVersion = 1

// DefaultTimeout is how long a command may run when neither the file nor its entry says.
const DefaultTimeout = 10 * time.Minute

// MaxIDLen is the longest ID, in bytes.
const MaxIDLen = 48

// Kind is an entry's kind: the word after "==" in its heading.
type Kind string

// The kinds of entry.
const (
	KindClaim Kind = "claim"
	KindLimit Kind = "limit"
	KindCount Kind = "count"
	KindSuite Kind = "suite"
	KindSkip  Kind = "skip"
)

// Level is a claim's level of evidence.
type Level string

// The levels of evidence.
const (
	LevelProved  Level = "proved"
	LevelTested  Level = "tested"
	LevelRead    Level = "read"
	LevelArgued  Level = "argued"
	LevelAssumed Level = "assumed"
)

// Levels lists the levels from strongest to weakest, the order the page uses.
var Levels = []Level{LevelProved, LevelTested, LevelRead, LevelArgued, LevelAssumed}

// Runs reports whether a claim at this level has a command.
func (l Level) Runs() bool { return l == LevelProved || l == LevelTested }

// SuiteFormat says how a suite's results are read.
type SuiteFormat string

// The suite formats.
const (
	FormatGoTestJSON SuiteFormat = "go-test-json"
	FormatJUnitXML   SuiteFormat = "junit-xml"
	FormatLines      SuiteFormat = "lines"
)

// File is a parsed CLAIMS file.
//
// Parse returns a File even when it finds problems, so that lint can report all of them, but a
// File with problems is only partly filled in: nothing may be run, checked or written from it.
type File struct {
	// Path is the file's path as it was given. Name is its base name, which the page shows.
	Path string
	Name string
	// Dir is the absolute path of the folder that holds the file. Commands run there, and
	// every relative path in the file is relative to it.
	Dir string

	Format      int
	Title       string        // "" when not set
	Page        string        // relative, slash-separated; "" when not set
	PageLine    int           // the line of the page key; 0 when not set
	Timeout     time.Duration // DefaultTimeout when not set
	Trusted     []string      // relative, slash-separated, in file order
	TrustedLine int           // the line of the trusted key; 0 when not set
	LimitsDoc   *DocRef       // nil when not set

	// Entries are in file order.
	Entries []*Entry
}

// DocRef names a Markdown file and, optionally, a heading in it.
type DocRef struct {
	Path   string // relative, slash-separated
	Anchor string // "" when none; otherwise as written after "#"
	Line   int    // the line of the key that names it
}

// String returns "PATH" or "PATH#ANCHOR".
func (d *DocRef) String() string {
	if d.Anchor == "" {
		return d.Path
	}
	return d.Path + "#" + d.Anchor
}

// Entry is one entry. Which fields are set depends on Kind, and for a claim on Level; Parse
// reports a problem for every required field that is missing and every field that is not
// allowed, so a File without problems has exactly the fields docs/format.md allows.
type Entry struct {
	Kind Kind
	// ID is the ID of a claim, limit, count or suite, and the test's name for a skip.
	ID   string
	Line int // the line of the heading, counted from 1

	Note string // any kind; "" when not set

	// Says is set for claims, limits and counts.
	Says string

	// Claims.
	Level      Level
	PassesWith []string // proved and tested; may be empty
	Files      []string // read: relative, slash-separated files and folders, in file order
	Digest     string   // read: "sha256:" and 64 lower-case hex digits, or "" before the first stamp
	By         string   // read; "" when not set
	Argument   *DocRef  // argued

	// Run is the shell script of a proved or tested claim, a limit, a count or a suite: a
	// value as written, or a block's lines joined with "\n". RunLine is the line of its key.
	Run     string
	RunLine int
	// Timeout is 0 when the entry does not set one; see File.TimeoutFor.
	Timeout time.Duration

	// Limits.
	FailsWith []string // at least one
	Exit      int      // 0 when not set: any status from 1 to 125 is right

	// Counts.
	In []Place // at least one

	// Suites.
	Format SuiteFormat
	Report string // junit-xml: relative, slash-separated; "" when the XML is on standard output

	// Skips.
	Because  string
	Optional bool
}

// Place is one in value of a count.
type Place struct {
	Path string // the document, relative and slash-separated
	Text string // holds "{}" exactly once
	Line int    // the line of the in key in the CLAIMS file
}

// Problem is something wrong in a CLAIMS file, found without running anything.
type Problem struct {
	Line    int    // the line it concerns, from 1; 0 for the file as a whole
	Code    string // one of the codes in codes.go
	Message string // what is wrong and what to do, in one line
}

// TimeoutFor returns how long e's command may run: its own timeout, or the file's.
func (f *File) TimeoutFor(e *Entry) time.Duration {
	if e.Timeout > 0 {
		return e.Timeout
	}
	if f.Timeout > 0 {
		return f.Timeout
	}
	return DefaultTimeout
}

// Lookup returns the entry whose ID (or, for a skip, test name) is id, or nil.
func (f *File) Lookup(id string) *Entry {
	for _, e := range f.Entries {
		if e.ID == id {
			return e
		}
	}
	return nil
}

// Of returns the entries of one kind, in file order.
func (f *File) Of(k Kind) []*Entry {
	var out []*Entry
	for _, e := range f.Entries {
		if e.Kind == k {
			out = append(out, e)
		}
	}
	return out
}
