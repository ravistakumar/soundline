package claims

import (
	"cmp"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

// byteOrderMark is skipped at the start of a file.
const byteOrderMark = "\uFEFF"

// blockIndent starts every line of a block.
const blockIndent = "    "

// Load reads and parses the CLAIMS file at path. When the file cannot be read, it returns a
// single problem with CodeRead and a nil File.
func Load(path string) (*File, []Problem) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, []Problem{{Code: CodeRead, Message: readMessage(path, err)}}
	}
	return Parse(path, data)
}

// readMessage says why the file at path could not be read, and what to do. It names no path:
// whoever prints the problem names the file.
func readMessage(path string, err error) string {
	if info, serr := os.Stat(path); serr == nil && info.IsDir() {
		return "the path names a folder, not a file; give the path of the CLAIMS file in it"
	}
	switch {
	case errors.Is(err, fs.ErrNotExist):
		return "the file does not exist; give the path of a CLAIMS file, or write one with soundline init"
	case errors.Is(err, fs.ErrPermission):
		return "the file cannot be read: permission denied; make it readable"
	}
	var pathErr *fs.PathError
	if errors.As(err, &pathErr) {
		err = pathErr.Err
	}
	return fmt.Sprintf("the file cannot be read: %v; check the path", err)
}

// Parse parses data as the CLAIMS file at path. path sets File.Path and File.Name, and File.Dir is
// the absolute path of its folder; the file itself is not read. Parse returns every problem it
// finds, in line order, and never stops at the first. Messages name no path: whoever prints a
// problem names the file. The File is never nil.
func Parse(path string, data []byte) (*File, []Problem) {
	p := parse(data, filepath.Base(path))
	p.file.Path = path
	p.file.Name = filepath.Base(path)
	p.file.Dir = absDir(path)
	return p.file, p.problems
}

// absDir returns the absolute path of the folder that holds path, or the folder as given when
// the working folder cannot be found.
func absDir(path string) string {
	dir := filepath.Dir(path)
	if abs, err := filepath.Abs(dir); err == nil {
		return abs
	}
	return dir
}

// parser reads a CLAIMS file in one pass. It collects the keys above the first heading and the
// keys of each entry, and checks an entry once the next heading, or the end of the file, shows
// that all its keys are known.
type parser struct {
	name     string // the file's base name, to refuse a page that names it; "" when not known
	file     *File
	problems []Problem
	lines    []string // the file's lines without their line breaks; line n is lines[n-1]

	fileFields []*field          // the keys above the first heading
	entries    []*entryFields    // every heading, in file order, whether it could be read or not
	cur        *entryFields      // the entry being read; nil above the first heading
	names      map[string]*Entry // the entry that first used each ID or test name

	// commentEndedBlock is true from a # line at the left edge that ended a block, through the
	// comments and blank lines below it, so that an indented line there is reported for what it
	// is: a line of a block that the comment ended.
	commentEndedBlock bool
}

// field is a key and its value, as written.
type field struct {
	key     string
	line    int         // the line of the key
	last    int         // the last line of its block, or the line of the key
	isBlock bool        // the key stands alone on its line, so its value is the block below it
	value   string      // a one-line value, without the white space at its end
	block   []blockLine // a block's lines without their indentation, and without blank lines at either end

	// broken is true for a known key on a line that was refused, such as "level:tested": the key
	// counts as given, so that it is not also reported missing, but its value is not read.
	broken bool
}

// blockLine is a line of a block, or a word of one, with its line number.
type blockLine struct {
	line int
	text string
}

// entryFields is a heading and the keys below it.
type entryFields struct {
	entry  *Entry // nil when the heading could not be read; its keys are then not checked
	fields []*field
}

// first returns the first of the entry's keys named key that could be read, or nil.
func (ef *entryFields) first(key string) *field {
	for _, f := range ef.fields {
		if f.key == key && !f.broken {
			return f
		}
	}
	return nil
}

// oneLine returns the value of a key that holds one line of text: the value as written, or the
// lines of its block without the white space around them, joined with spaces.
func (f *field) oneLine() string {
	if !f.isBlock {
		return f.value
	}
	var parts []string
	for _, l := range f.block {
		if t := strings.TrimSpace(l.text); t != "" {
			parts = append(parts, t)
		}
	}
	return strings.Join(parts, " ")
}

// manyLines returns the value of a key that may hold lines: the value as written, or the lines of
// its block joined with line breaks.
func (f *field) manyLines() string {
	if !f.isBlock {
		return f.value
	}
	lines := make([]string, len(f.block))
	for i, l := range f.block {
		lines[i] = l.text
	}
	return strings.Join(lines, "\n")
}

// wordsOf appends the parts of s that are separated by white space, each with line.
func wordsOf(out []blockLine, line int, s string) []blockLine {
	for _, w := range strings.Fields(s) {
		out = append(out, blockLine{line, w})
	}
	return out
}

// parse parses data as a CLAIMS file whose base name is name.
func parse(data []byte, name string) *parser {
	p := &parser{name: name, file: &File{Timeout: DefaultTimeout}, names: map[string]*Entry{}}
	p.lines = splitLines(strings.TrimPrefix(string(data), byteOrderMark))
	p.checkBytes()
	for i := 0; i < len(p.lines); {
		i = p.readLine(i)
	}
	p.endEntry()
	p.checkFileKeys()
	p.checkWhole()
	slices.SortStableFunc(p.problems, func(a, b Problem) int { return cmp.Compare(a.Line, b.Line) })
	return p
}

// splitLines splits s into lines. A line break at the end of s ends its last line; it does not
// start another.
func splitLines(s string) []string {
	if s == "" {
		return nil
	}
	return strings.Split(strings.TrimSuffix(s, "\n"), "\n")
}

func (p *parser) problem(line int, code, message string) {
	p.problems = append(p.problems, Problem{Line: line, Code: code, Message: message})
}

// checkBytes reports the first line that holds a carriage return and the first line that is not
// UTF-8. Each is reported once: both come from how the whole file was saved. A carriage return at
// the end of a line is then dropped, so that the rest of the file can still be read. Then it
// reports characters that cannot be seen or that hide what a line says (see checkCharacters).
// A line gets at most one of these problems.
func (p *parser) checkBytes() {
	sawCR, sawBadUTF8 := false, false
	for i, s := range p.lines {
		reported := false
		if !sawCR && strings.IndexByte(s, '\r') >= 0 {
			sawCR, reported = true, true
			p.problem(i+1, CodeLine, "the line holds a carriage return; save the file with LF line ends")
		}
		if !sawBadUTF8 && !utf8.ValidString(s) {
			sawBadUTF8 = true
			if !reported {
				p.problem(i+1, CodeLine, "the line holds bytes that are not UTF-8; save the file as UTF-8")
			}
			reported = true
		}
		p.lines[i] = p.checkCharacters(i+1, strings.TrimSuffix(s, "\r"), reported)
	}
}

// readLine reads the line at index i, and the block below it if it starts one, and returns the
// index of the next line to read.
func (p *parser) readLine(i int) int {
	n, s := i+1, p.lines[i]
	switch {
	case isBlank(s) || s[0] == '#':
		return i + 1
	case s[0] == ' ' || s[0] == '\t':
		p.indented(n, s)
		return i + 1
	case strings.HasPrefix(s, "=="):
		p.commentEndedBlock = false
		p.heading(n, s)
		return i + 1
	}
	p.commentEndedBlock = false
	f := p.keyLine(n, s)
	if f == nil {
		return i + 1
	}
	next := i + 1
	if f.isBlock {
		next = p.readBlock(f, next)
		p.commentEndedBlock = next < len(p.lines) && strings.HasPrefix(p.lines[next], "#")
	}
	if p.cur == nil {
		p.fileFields = append(p.fileFields, f)
	} else {
		p.cur.fields = append(p.cur.fields, f)
	}
	return next
}

// isBlank reports whether s holds nothing but spaces and tabs.
func isBlank(s string) bool { return strings.Trim(s, " \t") == "" }

// indented reports an indented line where no block is open.
func (p *parser) indented(n int, s string) {
	switch {
	case p.commentEndedBlock:
		p.problem(n, CodeLine, "the line is indented, but the # line above it, at the left edge, ended the block; indent that comment by four spaces to keep the block open")
	case s[0] == '\t':
		p.problem(n, CodeLine, "the line starts with a tab; start keys and headings at the left edge, and indent block lines with four spaces")
	default:
		p.problem(n, CodeLine, `the line is indented, but no block is open above it; remove the indentation, or start a block with "key:" alone on the line above`)
	}
}

// keyLine reads "key: value", or "key:" alone, which starts a block. White space at the end of
// the line is not part of the value, so "key: " with nothing after it starts a block too; with no
// block below it, its value is empty. keyLine reports any other line. For a known key written
// wrong it returns a broken field, which counts as given; for any other line, nil.
func (p *parser) keyLine(n int, s string) *field {
	s = strings.TrimRight(s, " \t")
	key, rest, found := strings.Cut(s, ":")
	switch {
	case found && isKeyName(key) && rest == "":
		return &field{key: key, line: n, last: n, isBlock: true}
	case found && isKeyName(key) && rest[0] == ' ':
		return &field{key: key, line: n, last: n, value: rest[1:]}
	case found && isKnownKey(key):
		p.problem(n, CodeLine, fmt.Sprintf("there is no space after %q; write %s", key+":", quote(key+": "+strings.TrimLeft(rest, " \t"))))
		return &field{key: key, line: n, last: n, broken: true}
	case found && isKnownKey(strings.ToLower(key)):
		p.problem(n, CodeLine, fmt.Sprintf("%s is not a key, as keys are in lower case; write %q", quote(key), strings.ToLower(key)+":"))
		return &field{key: strings.ToLower(key), line: n, last: n, broken: true, isBlock: rest == ""}
	default:
		p.problem(n, CodeLine, `the line is not a key, a heading, a block line or a comment; write "key: value", "key:" above a block, "== KIND NAME" or "# comment"`)
	}
	return nil
}

// isKeyName reports whether s can be a key: a lower-case letter, then lower-case letters and
// hyphens.
func isKeyName(s string) bool {
	if s == "" || s[0] < 'a' || s[0] > 'z' {
		return false
	}
	for i := 1; i < len(s); i++ {
		if c := s[i]; (c < 'a' || c > 'z') && c != '-' {
			return false
		}
	}
	return true
}

// readBlock reads the block that starts at index i into f, and returns the index of the first line
// after it. A block line is indented by four spaces, which are removed; any more indentation is
// kept. A line indented by fewer spaces, or with a tab, is reported, and kept without its
// indentation. The block ends at the first line that is neither blank nor indented. Blank lines
// are kept inside it and dropped at either end.
func (p *parser) readBlock(f *field, i int) int {
	for ; i < len(p.lines); i++ {
		n, s := i+1, p.lines[i]
		if isBlank(s) {
			if len(f.block) > 0 {
				f.block = append(f.block, blockLine{n, ""})
			}
			continue
		}
		if s[0] != ' ' && s[0] != '\t' {
			break
		}
		text, ok := strings.CutPrefix(s, blockIndent)
		if !ok {
			text = strings.TrimLeft(s, " \t")
			lead := s[:len(s)-len(text)]
			if strings.Contains(lead, "\t") {
				p.problem(n, CodeLine, "the block line is indented with a tab; indent it with four spaces")
			} else {
				p.problem(n, CodeLine, fmt.Sprintf("the block line is indented by %d spaces; indent it by four", len(lead)))
			}
		}
		f.block = append(f.block, blockLine{n, strings.TrimRight(text, " \t")})
		f.last = n
	}
	for len(f.block) > 0 && f.block[len(f.block)-1].text == "" {
		f.block = f.block[:len(f.block)-1]
	}
	return i
}

// heading starts an entry: "== KIND NAME". The entry above it is then complete, so it is checked.
func (p *parser) heading(n int, s string) {
	p.endEntry()
	ef := &entryFields{}
	p.entries = append(p.entries, ef)
	p.cur = ef
	rest, ok := strings.CutPrefix(s, "== ")
	switch {
	case strings.TrimSpace(s[2:]) == "":
		p.problem(n, CodeEntry, `the heading has no kind and no name; write "== KIND NAME", such as "== claim tests-pass"`)
		return
	case !ok || rest[0] == ' ' || rest[0] == '\t':
		p.problem(n, CodeEntry, `the heading is not "== KIND NAME"; write two equals signs, one space, the kind, one space and the name`)
		return
	}
	word, name, _ := strings.Cut(rest, " ")
	kind := Kind(word)
	if _, known := kindKeys[kind]; !known {
		p.problem(n, CodeEntry, fmt.Sprintf("%s is not a kind of entry; use %s", quote(word), orList(kinds)))
		return
	}
	e := &Entry{Kind: kind, ID: strings.TrimSpace(name), Line: n}
	ef.entry = e
	p.file.Entries = append(p.file.Entries, e)
	p.checkName(e)
}

// checkName checks the ID of an entry, or the test name of a skip, and that no entry above it
// uses the same one.
func (p *parser) checkName(e *Entry) {
	switch {
	case e.ID == "" && e.Kind == KindSkip:
		p.problem(e.Line, CodeEntry, `the skip has no test name; write "== skip TEST", with the name of the skipped test`)
		return
	case e.ID == "":
		p.problem(e.Line, CodeEntry, fmt.Sprintf("the %s has no ID; write %q, such as %q", e.Kind, "== "+string(e.Kind)+" ID", "== "+string(e.Kind)+" "+exampleIDs[e.Kind]))
		return
	case e.Kind == KindSkip && strings.IndexFunc(e.ID, unicode.IsControl) >= 0:
		p.problem(e.Line, CodeID, fmt.Sprintf("the test name %s holds a control character; write the name as the test runner prints it", quote(e.ID)))
		return
	case e.Kind != KindSkip && idShape(e.ID) && len(e.ID) > MaxIDLen:
		p.problem(e.Line, CodeID, fmt.Sprintf("the ID %s is %d bytes long; shorten it to %d bytes or fewer", quote(e.ID), len(e.ID), MaxIDLen))
		return
	case e.Kind != KindSkip && !idShape(e.ID):
		p.problem(e.Line, CodeID, fmt.Sprintf("%s is not an ID; use lower-case letters and digits in words joined by single hyphens, such as %q", quote(e.ID), exampleIDs[e.Kind]))
		return
	}
	if first, used := p.names[e.ID]; used {
		if first.Kind == KindSkip && e.Kind == KindSkip {
			p.problem(e.Line, CodeID, fmt.Sprintf("the test %s already has a skip at line %d; remove one of them", quote(e.ID), first.Line))
		} else {
			p.problem(e.Line, CodeID, fmt.Sprintf("%s is already used at line %d; rename one of them, as IDs and test names are unique in the file", quote(e.ID), first.Line))
		}
		return
	}
	p.names[e.ID] = e
}

// checkFileKeys checks the keys above the first heading, and fills in the file.
func (p *parser) checkFileKeys() {
	first := map[string]int{}
	for _, f := range p.fileFields {
		if f.broken { // already reported; it counts as given
			if _, given := first[f.key]; !given && isFileKey(f.key) {
				first[f.key] = f.line
			}
			continue
		}
		switch {
		case !isKnownKey(f.key):
			p.problem(f.line, CodeKey, fmt.Sprintf("%s is not a key; above the first heading, use %s", quote(f.key), orList(fileKeys)))
			continue
		case !isFileKey(f.key):
			p.problem(f.line, CodeKey, fmt.Sprintf(`%s is a key of an entry, but no heading is above it; put it below a heading such as "== claim ID"`, f.key))
			continue
		}
		if line, twice := first[f.key]; twice {
			p.problem(f.line, CodeKey, fmt.Sprintf("%s is given twice; keep one (the first is at line %d)", f.key, line))
			continue
		}
		first[f.key] = f.line
		p.fileValue(f)
	}
	if _, ok := first["format"]; !ok {
		p.problem(0, CodeFormat, `the file has no format key; add "format: 1" above the first heading`)
	}
}

// fileValue checks the value of a file key, and sets it.
func (p *parser) fileValue(f *field) {
	v := f.oneLine()
	switch {
	case f.key == "format" && noValue(v):
		p.problem(f.line, CodeFormat, "format has no value; write format: 1")
		return
	case f.key == "format" && v != strconv.Itoa(FormatVersion):
		p.problem(f.line, CodeFormat, fmt.Sprintf("format %s is not one this soundline reads; write format: 1", quote(v)))
		return
	case f.key == "format":
		p.file.Format = FormatVersion
		return
	case noValue(v):
		p.emptyValue(f)
		return
	}
	switch f.key {
	case "title":
		p.file.Title = v
	case "page":
		if page, ok := p.path(f.line, v, false); ok && p.pageOK(f.line, page) {
			p.file.Page, p.file.PageLine = page, f.line
		}
	case "timeout":
		if d, ok := p.timeout(f.line, v); ok {
			p.file.Timeout = d
		}
	case "trusted":
		p.file.Trusted, p.file.TrustedLine = p.paths(f, true), f.line
	case "limits-doc":
		p.file.LimitsDoc = p.docRef(f, v, true)
	}
}

// pageOK reports whether page, a clean path, may be written by soundline page, and reports it
// when it may not: the CLAIMS file itself, or a file in .git.
func (p *parser) pageOK(line int, page string) bool {
	top, _, _ := strings.Cut(page, "/")
	switch {
	case p.name != "" && strings.EqualFold(page, p.name):
		p.problem(line, CodePath, fmt.Sprintf("page %s is this CLAIMS file, which soundline page would write over; name another file, such as GREEN.md", quote(page)))
	case strings.EqualFold(top, ".git"):
		p.problem(line, CodePath, fmt.Sprintf("page %s is in .git, which belongs to git; name a file outside it, such as GREEN.md", quote(page)))
	default:
		return true
	}
	return false
}

// checkWhole checks what the file needs as a whole: a claim, and a suite when it has a skip.
func (p *parser) checkWhole() {
	if len(p.file.Of(KindClaim)) == 0 {
		p.problem(0, CodeEmpty, `the file has no claim; add one, such as "== claim tests-pass" with says, level and run`)
	}
	if skips := p.file.Of(KindSkip); len(skips) > 0 && len(p.file.Of(KindSuite)) == 0 {
		p.problem(skips[0].Line, CodeNoSuite, "the file has a skip but no suite; add a suite whose run reports the skipped tests")
	}
}

// noValue reports whether v holds nothing but white space. Such a value is no value: a run of
// a form feed alone, say, would pass without running anything.
func noValue(v string) bool { return strings.TrimSpace(v) == "" }

// emptyValue reports a key without a value: "key:" with no block below it, or a value of nothing
// but white space.
func (p *parser) emptyValue(f *field) {
	p.problem(f.line, CodeValue, fmt.Sprintf("%s has no value; write it after %q, or below it in a block indented by four spaces", f.key, f.key+": "))
}

// path checks a path and returns it cleaned; it reports a path that breaks a rule.
func (p *parser) path(line int, v string, folderOK bool) (string, bool) {
	c, msg := cleanPath(v, folderOK)
	if msg != "" {
		p.problem(line, CodePath, msg)
		return "", false
	}
	return c, true
}

// paths checks the paths in f's value, separated by white space, and returns the good ones
// cleaned. A path in a block is reported at its own line.
func (p *parser) paths(f *field, folderOK bool) []string {
	var words []blockLine
	if !f.isBlock {
		words = wordsOf(nil, f.line, f.value)
	}
	for _, l := range f.block {
		if strings.HasPrefix(strings.TrimLeft(l.text, " \t"), "#") {
			p.problem(l.line, CodeValue, fmt.Sprintf("the block of %s holds a line that starts with #, but comments are not allowed inside a block: it would be read as paths; take the line out, or put the comment above %q", f.key, f.key+":"))
			continue
		}
		words = wordsOf(words, l.line, l.text)
	}
	var out []string
	for _, w := range words {
		if c, ok := p.path(w.line, w.text, folderOK); ok {
			out = append(out, c)
		}
	}
	return out
}

// docRef reads FILE or FILE#ANCHOR; needAnchor says the anchor is required.
func (p *parser) docRef(f *field, v string, needAnchor bool) *DocRef {
	file, anchor, hasAnchor := strings.Cut(v, "#")
	ok := true
	switch {
	case hasAnchor && anchor == "":
		p.problem(f.line, CodeValue, fmt.Sprintf("%s has nothing after #; write FILE#ANCHOR, or leave out the #", quote(v)))
		ok = false
	case needAnchor && !hasAnchor:
		p.problem(f.line, CodeValue, fmt.Sprintf("%s %s names no heading; write FILE#ANCHOR, such as README.md#limits", f.key, quote(v)))
		ok = false
	}
	clean, good := p.path(f.line, file, false)
	if !ok || !good {
		return nil
	}
	return &DocRef{Path: clean, Anchor: anchor, Line: f.line}
}

// place reads the value of an in key: FILE: TEXT, where TEXT holds {} once.
func (p *parser) place(f *field, v string) (Place, bool) {
	file, text, found := strings.Cut(v, ": ")
	if !found {
		p.problem(f.line, CodeValue, fmt.Sprintf(`in %s is not "FILE: TEXT"; write the file, a colon and a space, then the text with {} where the number stands`, quote(v)))
		return Place{}, false
	}
	ok := true
	switch n := strings.Count(text, "{}"); {
	case n == 0:
		p.problem(f.line, CodeValue, fmt.Sprintf("the text %s holds no {}; put {} where the number stands", quote(text)))
		ok = false
	case n > 1:
		p.problem(f.line, CodeValue, fmt.Sprintf("the text %s holds {} %d times; keep one, where the number stands", quote(text), n))
		ok = false
	}
	clean, good := p.path(f.line, file, false)
	if !ok || !good {
		return Place{}, false
	}
	return Place{Path: clean, Text: text, Line: f.line}, true
}

// timeout reads a timeout, and reports one that is not right.
func (p *parser) timeout(line int, v string) (time.Duration, bool) {
	d, msg := parseTimeout(v)
	if msg != "" {
		p.problem(line, CodeValue, msg)
		return 0, false
	}
	return d, true
}
