package claims

import (
	"fmt"
	"slices"
)

// endEntry checks the entry being read, now that all its keys are known, and fills it in.
func (p *parser) endEntry() {
	ef := p.cur
	p.cur = nil
	if ef == nil || ef.entry == nil {
		return
	}
	e := ef.entry
	// A claim's level decides which keys it takes, and a suite's format whether it takes report,
	// so those are read first. A key given twice counts with its first value.
	levelKnown, formatKnown := false, false
	if f := ef.first("level"); f != nil && e.Kind == KindClaim && slices.Contains(Levels, Level(f.oneLine())) {
		e.Level, levelKnown = Level(f.oneLine()), true
	}
	if f := ef.first("format"); f != nil && e.Kind == KindSuite && slices.Contains(suiteFormats, SuiteFormat(f.oneLine())) {
		e.Format, formatKnown = SuiteFormat(f.oneLine()), true
	}
	first := map[string]int{}
	for _, f := range ef.fields {
		if f.broken { // already reported; it counts as given
			if _, given := first[f.key]; !given {
				first[f.key] = f.line
			}
			continue
		}
		if !p.takes(e, f, levelKnown, formatKnown) {
			continue
		}
		if line, twice := first[f.key]; twice && !repeatable[f.key] {
			p.problem(f.line, CodeKey, fmt.Sprintf("%s is given twice in this entry; keep one (the first is at line %d)", f.key, line))
			continue
		} else if !twice {
			first[f.key] = f.line
		}
		p.entryValue(e, f)
	}
	for _, r := range requirements(e, levelKnown) {
		if _, ok := first[r.key]; !ok {
			p.problem(e.Line, CodeKey, r.message)
		}
	}
}

// takes reports whether e takes the key f, and reports the key when it does not.
func (p *parser) takes(e *Entry, f *field, levelKnown, formatKnown bool) bool {
	if !slices.Contains(kindKeys[e.Kind], f.key) {
		p.problem(f.line, CodeKey, notTaken(e.Kind, f.key))
		return false
	}
	if levels, ok := levelKeys[f.key]; ok && e.Kind == KindClaim && levelKnown && !slices.Contains(levels, e.Level) {
		p.problem(f.line, CodeKey, fmt.Sprintf("level %s does not take %s; remove it, or use level %s", e.Level, f.key, orList(levels)))
		return false
	}
	if f.key == "report" && formatKnown && e.Format != FormatJUnitXML {
		p.problem(f.line, CodeKey, fmt.Sprintf("format %s does not take report; remove it, as only a junit-xml suite reads a report file", e.Format))
		return false
	}
	return true
}

// entryValue checks the value of one of e's keys, and sets it.
func (p *parser) entryValue(e *Entry, f *field) {
	if multiline[f.key] {
		v := f.manyLines()
		if noValue(v) {
			p.emptyValue(f)
			return
		}
		switch f.key {
		case "run":
			if onlyComments(v) {
				p.problem(f.line, CodeValue, "run holds only comments, so it runs nothing; write the command, or take out the #")
				return
			}
			e.Run, e.RunLine = v, f.line
		case "passes-with":
			e.PassesWith = append(e.PassesWith, v)
		case "fails-with":
			e.FailsWith = append(e.FailsWith, v)
		}
		return
	}
	v := f.oneLine()
	if noValue(v) {
		p.emptyValue(f)
		return
	}
	switch f.key {
	case "says":
		e.Says = v
	case "note":
		e.Note = v
	case "by":
		e.By = v
	case "level": // set by endEntry when it is a level
		if !slices.Contains(Levels, Level(v)) {
			p.problem(f.line, CodeValue, fmt.Sprintf("level %s is not a level; use %s", quote(v), orList(Levels)))
		}
	case "format": // set by endEntry when it is a format
		if !slices.Contains(suiteFormats, SuiteFormat(v)) {
			p.problem(f.line, CodeValue, fmt.Sprintf("format %s is not a format of a suite; use %s", quote(v), orList(suiteFormats)))
		}
	case "files":
		e.Files = p.paths(f, true)
	case "digest":
		if !validDigest(v) {
			p.problem(f.line, CodeValue, fmt.Sprintf(`digest %s is not "sha256:" and 64 lower-case hex digits; remove it, and let soundline stamp write it once the files were read`, quote(v)))
			return
		}
		e.Digest = v
	case "argument":
		e.Argument = p.docRef(f, v, false)
	case "timeout":
		e.Timeout, _ = p.timeout(f.line, v)
	case "exit":
		n, msg := parseExit(v)
		if msg != "" {
			p.problem(f.line, CodeValue, msg)
			return
		}
		e.Exit = n
	case "in":
		if pl, ok := p.place(f, v); ok {
			e.In = append(e.In, pl)
		}
	case "report":
		e.Report, _ = p.path(f.line, v, false)
	case "because":
		e.Because = v
		if !isReason(v) {
			p.problem(f.line, CodeReason, fmt.Sprintf("%s is not a reason; say why the test cannot run here and what would let it run, in three words or more", quote(v)))
		}
	case "optional":
		switch v {
		case "yes":
			e.Optional = true
		case "no":
			e.Optional = false
		default:
			p.problem(f.line, CodeValue, fmt.Sprintf("optional %s is not yes or no; write optional: yes, or leave it out", quote(v)))
		}
	}
}
