// Package page writes the page that says what a green build means, from a CLAIMS file alone.
package page

import (
	"fmt"
	"strings"

	"github.com/ravistakumar/soundline/internal/claims"
)

// Render returns the page for f, which must have been parsed without problems. It reads no file
// and runs nothing, so the same f always gives the same bytes on every machine: Markdown with LF
// line ends, ending with one line break.
//
// Nothing on the page comes from the machine: it names the CLAIMS file by its base name, and
// every link is relative to the folder of the page that CLAIMS names (or to the folder of CLAIMS
// when it names none), whatever folder the page is written to.
func Render(f *claims.File) []byte {
	r := &renderer{f: f, name: f.Name, dir: "."}
	if r.name == "" {
		r.name = "CLAIMS"
	}
	if f.Page != "" {
		r.dir = parent(f.Page)
	}
	r.header()
	r.limits()
	r.claims()
	r.numbers()
	r.skips()
	r.notShown()
	r.trust()
	return []byte(strings.TrimRight(r.b.String(), "\n") + "\n")
}

type renderer struct {
	f    *claims.File
	name string // the CLAIMS file's base name
	dir  string // the page's folder, relative to the folder of CLAIMS: links start there
	b    strings.Builder
}

// block adds one block of lines (a heading, a paragraph, a list or a table) and a blank line.
func (r *renderer) block(lines ...string) {
	for _, l := range lines {
		r.b.WriteString(l)
		r.b.WriteByte('\n')
	}
	r.b.WriteByte('\n')
}

func (r *renderer) header() {
	title := "# What a green build means"
	if r.f.Title != "" {
		title += " in " + strings.ReplaceAll(prose(r.f.Title, false), "#", `\#`)
	}
	r.block(title)
	// A name that could end the comment early is left out of it.
	name := r.name
	if strings.Contains(name, "--") || strings.ContainsAny(name, "<>") {
		name = "CLAIMS"
	}
	r.block(fmt.Sprintf("<!-- Written by soundline page from %s. Do not edit: change %s, then run soundline page. -->", name, name))

	all := r.f.Of(claims.KindClaim)
	run := 0
	for _, e := range all {
		if e.Level.Runs() {
			run++
		}
	}
	s := fmt.Sprintf("When `soundline check` passes, every check on this page held on that run: %s, of which %d %s checked by a command, %s, %s and %s. Anything not on this page is not claimed.",
		count(len(all), "claim", "claims"), run, isAre(run),
		count(len(r.f.Of(claims.KindLimit)), "limit", "limits"),
		count(len(r.f.Of(claims.KindCount)), "number in the documents", "numbers in the documents"),
		count(len(r.f.Of(claims.KindSkip)), "skipped test", "skipped tests"))
	if r.f.Page != "" {
		s += " `soundline check` also fails when this page is out of date."
	}
	r.block(wrap(s, "", ""))
}

func (r *renderer) limits() {
	r.block("## Limits")
	limits := r.f.Of(claims.KindLimit)
	if len(limits) == 0 {
		r.block(prose(r.name, false) + " states no limits.")
	} else {
		r.block(wrap("Each of these has a case that must still fail, for the reason given. When a case passes, the build fails until its limit is deleted.", "", ""))
		var items []string
		for _, e := range limits {
			item := "- **" + e.ID + "**: " + sentence(prose(e.Says, false)) + " The case " + r.command(e, false) +
				" fails with " + andList(quoted(e.FailsWith, false))
			if e.Exit != 0 {
				item += fmt.Sprintf(" and exits with status %d", e.Exit)
			}
			items = append(items, join(item+".", prose(e.Note, false)))
		}
		r.block(items...)
	}
	if d := r.f.LimitsDoc; d != nil {
		r.block(link(r.dir, d.Path, d.Anchor, false) + " lists the same limits, and `soundline check` fails when the two lists differ.")
	}
}

// levels says, for each level, the heading and what it means and what check does about it.
var levels = map[claims.Level]struct{ heading, text string }{
	claims.LevelProved:  {"Proved", "A machine-checked proof shows each of these: `soundline check` runs its command, which must exit 0 and print any text shown."},
	claims.LevelTested:  {"Tested", "Tests show each of these: `soundline check` runs its command, which must exit 0 and print any text shown."},
	claims.LevelRead:    {"Read", "A person read the files and judged each of these true: `soundline check` fails when any of the files has changed since then."},
	claims.LevelArgued:  {"Argued", "An argument in prose supports each of these, and no test does: `soundline check` checks only that the argument's file and heading exist."},
	claims.LevelAssumed: {"Assumed", "Each of these is taken as given: `soundline check` does not check it."},
}

func (r *renderer) claims() {
	r.block("## Claims")
	for _, lv := range claims.Levels {
		var rows []string
		for _, e := range r.f.Of(claims.KindClaim) {
			if e.Level != lv {
				continue
			}
			says := join(prose(e.Says, true), prose(e.Note, true))
			switch lv {
			case claims.LevelProved, claims.LevelTested:
				by := r.command(e, true)
				if len(e.PassesWith) > 0 {
					by += ", which must print " + andList(codes(e.PassesWith, true))
				}
				rows = append(rows, row(e.ID, says, by))
			case claims.LevelRead:
				var files []string
				for _, p := range e.Files {
					files = append(files, link(r.dir, p, "", true))
				}
				read := strings.Join(files, ", ")
				if e.By != "" {
					read += "; read by " + prose(e.By, true)
				}
				rows = append(rows, row(e.ID, says, read))
			case claims.LevelArgued:
				arg := ""
				if e.Argument != nil {
					arg = link(r.dir, e.Argument.Path, e.Argument.Anchor, true)
				}
				rows = append(rows, row(e.ID, says, arg))
			default:
				rows = append(rows, row(e.ID, says))
			}
		}
		if len(rows) == 0 {
			continue
		}
		r.block("### " + levels[lv].heading)
		r.block(wrap(levels[lv].text, "", ""))
		switch lv {
		case claims.LevelProved, claims.LevelTested:
			r.block(append([]string{"| ID | Claim | Checked by |", "| --- | --- | --- |"}, rows...)...)
		case claims.LevelRead:
			r.block(append([]string{"| ID | Claim | Files read |", "| --- | --- | --- |"}, rows...)...)
		case claims.LevelArgued:
			r.block(append([]string{"| ID | Claim | Argument |", "| --- | --- | --- |"}, rows...)...)
		default:
			r.block(append([]string{"| ID | Claim |", "| --- | --- |"}, rows...)...)
		}
	}
}

func (r *renderer) numbers() {
	counts := r.f.Of(claims.KindCount)
	if len(counts) == 0 {
		return
	}
	r.block("## Numbers in the documents")
	r.block(wrap("Each of these numbers is written in a document, and a command prints it. `soundline check` runs the command and fails when the document says another number.", "", ""))
	rows := []string{"| ID | What is counted | Command | Written in |", "| --- | --- | --- | --- |"}
	for _, e := range counts {
		var places []string
		for _, p := range e.In {
			places = append(places, text(p.Text, true)+" in "+link(r.dir, p.Path, "", true))
		}
		rows = append(rows, row(e.ID, join(prose(e.Says, true), prose(e.Note, true)), r.command(e, true), strings.Join(places, "; ")))
	}
	r.block(rows...)
}

func (r *renderer) skips() {
	suites := r.f.Of(claims.KindSuite)
	if len(suites) == 0 {
		return
	}
	r.block("## Skipped tests")
	skips := r.f.Of(claims.KindSkip)
	if len(skips) == 0 {
		r.block(wrap("No test is skipped: `soundline check` fails when a suite skips a test.", "", ""))
	} else {
		r.block(wrap("Each of these tests is skipped, for the reason given. `soundline check` fails when a suite skips a test that is not listed here, or does not skip one listed for every run.", "", ""))
		rows := []string{"| Test | Why it is skipped | Skipped on |", "| --- | --- | --- |"}
		for _, e := range skips {
			on := "every run"
			if e.Optional {
				on = "some runs"
			}
			rows = append(rows, row(code(flat(e.ID), true), join(prose(e.Because, true), prose(e.Note, true)), on))
		}
		r.block(rows...)
	}
	var from []string
	for _, e := range suites {
		span, where := r.commandParts(e, false)
		if where != "" {
			span += ", " + where
		}
		from = append(from, "suite "+e.ID+" ("+span+")")
	}
	whose := "whose command must exit 0"
	if len(suites) > 1 {
		whose = "whose commands must exit 0"
	}
	r.block("Read from: " + andList(from) + ", " + whose + ".")
}

func (r *renderer) notShown() {
	r.block("## What a green build does not show")
	has := map[claims.Level]bool{}
	for _, e := range r.f.Of(claims.KindClaim) {
		has[e.Level] = true
	}
	name := prose(r.name, false)
	items := []string{"How good the tests are. `soundline check` runs each command and reads its exit status and output. It cannot tell a proof from a test, or a good test from a poor one: the level of a claim is the author's word."}
	if has[claims.LevelRead] {
		items = append(items, "That a person really read the files of a read claim, or judged them well. `soundline check` checks only that the files have not changed since the claim was stamped.")
	}
	if has[claims.LevelArgued] {
		items = append(items, "That an argument is sound. For an argued claim, `soundline check` checks only that its file and heading exist.")
	}
	if has[claims.LevelAssumed] {
		items = append(items, "That the assumptions hold. Assumed claims are listed here, but nothing checks them.")
	}
	items = append(items, "That there are no other limits. Only the limits written in "+name+" are checked.")
	if len(r.f.Of(claims.KindCount)) > 0 {
		items = append(items, "That other numbers in the documents are right. Only the places listed under [Numbers in the documents](#numbers-in-the-documents) are checked.")
	} else {
		items = append(items, "That the numbers in the documents are right. "+name+" ties no number to a command.")
	}
	suites := r.f.Of(claims.KindSuite)
	if len(suites) == 0 {
		items = append(items, "Whether any test was skipped. "+name+" names no suite, so soundline reads no test run.")
	}
	for _, e := range suites {
		if e.Format == claims.FormatLines {
			items = append(items, "That a lines suite names every skipped test, or that its tests ran. soundline reads only the names it prints.")
			break
		}
	}
	items = append(items, "That the checks hold on another machine, or on a later run. A green build shows what held on one run, on one machine.")
	for i, s := range items {
		items[i] = wrap(s, "- ", "  ")
	}
	r.block(items...)
}

func (r *renderer) trust() {
	r.block("## To trust a green build, read")
	items := []string{"- " + link(r.dir, r.name, "", false) + ": what each check runs or reads."}
	seen := map[string]bool{r.name: true}
	for _, p := range r.f.Trusted {
		if seen[p] {
			continue
		}
		seen[p] = true
		items = append(items, "- "+link(r.dir, p, "", false))
	}
	r.block(items...)
}

// command returns how the page shows e's command: a code span, and for a block, its first line
// and where the block is.
func (r *renderer) command(e *claims.Entry, cell bool) string {
	span, where := r.commandParts(e, cell)
	if where != "" {
		return span + " (" + where + ")"
	}
	return span
}

// commandParts returns e's command as a code span, and "N lines, CLAIMS line L" when the command
// is a block of more than one line, of which the span shows the first that is not blank.
func (r *renderer) commandParts(e *claims.Entry, cell bool) (span, where string) {
	lines := strings.Split(e.Run, "\n")
	if len(lines) == 1 {
		return code(flat(e.Run), cell), ""
	}
	first := ""
	for _, l := range lines {
		if l = flat(l); l != "" {
			first = l
			break
		}
	}
	return code(first, cell), fmt.Sprintf("%d lines, %s line %d", len(lines), prose(r.name, cell), e.RunLine)
}

// row returns one table row.
func row(cells ...string) string { return "| " + strings.Join(cells, " | ") + " |" }

// text returns s, a text that a command's output or a document must hold, as a code span. A text
// given as a block keeps its line breaks; it shows as its lines in order (see eachLine).
func text(s string, cell bool) string {
	if !strings.Contains(s, "\n") {
		return code(flat(s), cell)
	}
	return eachLine(s, func(line string) string { return code(spaced(line), cell) })
}

func codes(texts []string, cell bool) []string {
	out := make([]string, len(texts))
	for i, s := range texts {
		out[i] = text(s, cell)
	}
	return out
}

// quoted returns each text in double quotes, escaped so that it shows as written. A text given as
// a block shows as its lines in order (see eachLine).
func quoted(texts []string, cell bool) []string {
	out := make([]string, len(texts))
	for i, s := range texts {
		out[i] = eachLine(s, func(line string) string { return `"` + literal(line, cell) + `"` })
	}
	return out
}

// eachLine shows s with show. When s has several lines, it shows "the N lines A then B": each
// line shown in order, a blank one as "a blank line", so that a line break in CLAIMS never
// reaches a table row or a list item.
func eachLine(s string, show func(string) string) string {
	lines := strings.Split(s, "\n")
	if len(lines) == 1 {
		return show(s)
	}
	parts := make([]string, len(lines))
	for i, l := range lines {
		if strings.TrimSpace(spaced(l)) == "" {
			parts[i] = "a blank line"
		} else {
			parts[i] = show(l)
		}
	}
	return fmt.Sprintf("the %d lines %s", len(lines), strings.Join(parts, " then "))
}

// code returns s as a code span that shows it exactly: its fence is one backtick longer than the
// longest run of backticks in s. In a table cell, a | is escaped, which GitHub undoes inside the
// span.
func code(s string, cell bool) string {
	fence := strings.Repeat("`", longestRun(s, '`')+1)
	if strings.HasPrefix(s, "`") || strings.HasSuffix(s, "`") || (strings.HasPrefix(s, " ") && strings.HasSuffix(s, " ")) {
		s = " " + s + " "
	}
	if cell {
		s = strings.ReplaceAll(s, "|", `\|`)
	}
	return fence + s + fence
}

// markup holds the characters that Markdown or GitHub would read as markup in running text: an
// escape, emphasis, a link, HTML or an entity, strikethrough, and math.
const markup = "\\*_[]<>&~$"

// prose returns s, plain text from CLAIMS, as Markdown that shows it as written, except that a
// code span (text between matching runs of backticks) stays a code span. Line breaks and other
// control characters become spaces.
func prose(s string, cell bool) string { return escape(flat(s), cell, true) }

// literal returns s as Markdown that shows it exactly as written, backticks included.
func literal(s string, cell bool) string { return escape(flat(s), cell, false) }

func escape(s string, cell, spans bool) string {
	var b strings.Builder
	for i := 0; i < len(s); {
		c := s[i]
		switch {
		case c == '`':
			n := runAt(s, i, '`')
			if j := closer(s, i+n, n); spans && j >= 0 {
				span := s[i : j+n]
				if cell {
					span = strings.ReplaceAll(span, "|", `\|`)
				}
				b.WriteString(span)
				i = j + n
				continue
			}
			b.WriteString(strings.Repeat("\\`", n))
			i += n
			continue
		case c == '_' && i > 0 && i+1 < len(s) && wordByte(s[i-1]) && wordByte(s[i+1]):
			// Inside a word, _ is never emphasis, so names like wordcount_test.go stay readable.
		case strings.IndexByte(markup, c) >= 0 || (cell && c == '|'):
			b.WriteByte('\\')
		}
		b.WriteByte(c)
		i++
	}
	return b.String()
}

// closer returns where the next run of exactly n backticks starts in s, from byte i on, or -1.
func closer(s string, i, n int) int {
	for i < len(s) {
		if s[i] != '`' {
			i++
			continue
		}
		m := runAt(s, i, '`')
		if m == n {
			return i
		}
		i += m
	}
	return -1
}

func runAt(s string, i int, c byte) int {
	n := 0
	for i+n < len(s) && s[i+n] == c {
		n++
	}
	return n
}

func longestRun(s string, c byte) int {
	best := 0
	for i := 0; i < len(s); {
		if s[i] != c {
			i++
			continue
		}
		n := runAt(s, i, c)
		best = max(best, n)
		i += n
	}
	return best
}

// wordByte reports whether c belongs to a word: an ASCII letter or digit, or part of a
// character beyond ASCII.
func wordByte(c byte) bool {
	return c >= 0x80 || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9'
}

// flat returns s on one line: each line break, tab or other control character becomes a space,
// and the spaces around it are trimmed.
func flat(s string) string { return strings.TrimSpace(spaced(s)) }

// spaced returns s with each control character, such as a tab, turned into a space.
func spaced(s string) string {
	return strings.Map(func(r rune) rune {
		if r < 0x20 || r == 0x7f {
			return ' '
		}
		return r
	}, s)
}

// link returns a Markdown link to p (and its anchor), a slash-separated path relative to the
// folder of CLAIMS. The link text is p as CLAIMS writes it; the target is relative to from, the
// page's folder.
func link(from, p, anchor string, cell bool) string {
	label, target := p, escapeURL(relative(from, p))
	if anchor != "" {
		label += "#" + anchor
		target += "#" + escapeURL(anchor)
	}
	return "[" + literal(label, cell) + "](" + target + ")"
}

// relative returns the path to to from the folder from; both are slash-separated, clean and
// relative to the same folder.
func relative(from, to string) string {
	f, t := segments(from), segments(to)
	i := 0
	for i < len(f) && i < len(t) && f[i] == t[i] {
		i++
	}
	var parts []string
	for range f[i:] {
		parts = append(parts, "..")
	}
	parts = append(parts, t[i:]...)
	if len(parts) == 0 {
		return "."
	}
	return strings.Join(parts, "/")
}

func segments(p string) []string {
	var out []string
	for _, s := range strings.Split(p, "/") {
		if s != "" && s != "." {
			out = append(out, s)
		}
	}
	return out
}

func parent(p string) string {
	if i := strings.LastIndexByte(p, '/'); i > 0 {
		return p[:i]
	}
	return "."
}

// escapeURL percent-encodes every byte of p but letters, digits, "-", ".", "_", "~" and "/", so
// that a link target never holds a space, a parenthesis or a | that would end it early.
func escapeURL(p string) string {
	const hex = "0123456789ABCDEF"
	var b strings.Builder
	for i := 0; i < len(p); i++ {
		c := p[i]
		if c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || strings.IndexByte("-._~/", c) >= 0 {
			b.WriteByte(c)
			continue
		}
		b.WriteByte('%')
		b.WriteByte(hex[c>>4])
		b.WriteByte(hex[c&15])
	}
	return b.String()
}

// wrap breaks s, text that soundline writes itself, at spaces into lines of at most 100
// characters where it can, but never inside a code span or a link's text. first starts the first
// line and rest each line after it. Text from CLAIMS is never wrapped.
func wrap(s, first, rest string) string {
	const width = 100
	var words []string
	for _, w := range strings.Fields(s) {
		if n := len(words); n > 0 && unclosed(words[n-1]) {
			words[n-1] += " " + w
			continue
		}
		words = append(words, w)
	}
	var lines []string
	line, n := first, 0
	for _, w := range words {
		if n > 0 && len([]rune(line))+1+len([]rune(w)) > width {
			lines = append(lines, line)
			line, n = rest, 0
		}
		if n > 0 {
			line += " "
		}
		line += w
		n++
	}
	return strings.Join(append(lines, line), "\n")
}

// unclosed reports whether w opens a code span or a link's text and does not close it.
func unclosed(w string) bool {
	return strings.Count(w, "`")%2 == 1 || strings.Count(w, "[") > strings.Count(w, "]")
}

// sentence returns s ending with a full stop, unless it ends with one already, or with ! or ?.
func sentence(s string) string {
	if s == "" || strings.HasSuffix(s, ".") || strings.HasSuffix(s, "!") || strings.HasSuffix(s, "?") {
		return s
	}
	return s + "."
}

// join returns s and then note, as two sentences; s alone when there is no note.
func join(s, note string) string {
	if note == "" {
		return s
	}
	return sentence(s) + " " + note
}

// andList returns the items as "a", "a and b", or "a, b and c".
func andList(items []string) string {
	switch len(items) {
	case 0:
		return ""
	case 1:
		return items[0]
	}
	return strings.Join(items[:len(items)-1], ", ") + " and " + items[len(items)-1]
}

func count(n int, one, many string) string {
	if n == 1 {
		return "1 " + one
	}
	return fmt.Sprintf("%d %s", n, many)
}

func isAre(n int) string {
	if n == 1 {
		return "is"
	}
	return "are"
}
