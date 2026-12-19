package claims

import (
	"fmt"
	"slices"
)

// fileKeys are the keys above the first heading, in the order docs/format.md lists them.
var fileKeys = []string{"format", "title", "page", "timeout", "trusted", "limits-doc"}

// kinds lists the kinds of entry in the order docs/format.md lists them.
var kinds = []Kind{KindClaim, KindLimit, KindCount, KindSuite, KindSkip}

// kindKeys lists the keys each kind of entry takes, in the order docs/format.md lists them.
var kindKeys = map[Kind][]string{
	KindClaim: {"says", "level", "run", "passes-with", "files", "digest", "by", "argument", "timeout", "note"},
	KindLimit: {"says", "run", "fails-with", "exit", "timeout", "note"},
	KindCount: {"says", "run", "in", "timeout", "note"},
	KindSuite: {"run", "format", "report", "timeout", "note"},
	KindSkip:  {"because", "optional", "note"},
}

// levelKeys lists, for each key of a claim that depends on its level, the levels that take it.
var levelKeys = map[string][]Level{
	"run":         {LevelProved, LevelTested},
	"passes-with": {LevelProved, LevelTested},
	"timeout":     {LevelProved, LevelTested},
	"files":       {LevelRead},
	"digest":      {LevelRead},
	"by":          {LevelRead},
	"argument":    {LevelArgued},
}

// suiteFormats lists the ways a suite's results are read.
var suiteFormats = []SuiteFormat{FormatGoTestJSON, FormatJUnitXML, FormatLines}

// repeatable keys may appear more than once in an entry; every other key may appear once.
var repeatable = map[string]bool{"passes-with": true, "fails-with": true, "in": true}

// multiline keys keep the lines of a block as they are, joined with line breaks. Every other key
// holds one line of text: the lines of its block are joined with spaces.
var multiline = map[string]bool{"run": true, "passes-with": true, "fails-with": true}

// exampleIDs are shown in messages about a heading without an ID.
var exampleIDs = map[Kind]string{KindClaim: "tests-pass", KindLimit: "no-windows", KindCount: "tests", KindSuite: "go"}

func isFileKey(key string) bool { return slices.Contains(fileKeys, key) }

// isEntryKey reports whether some kind of entry takes key.
func isEntryKey(key string) bool {
	for _, keys := range kindKeys {
		if slices.Contains(keys, key) {
			return true
		}
	}
	return false
}

func isKnownKey(key string) bool { return isFileKey(key) || isEntryKey(key) }

// requirement is a key that an entry needs, and the message for when it is missing.
type requirement struct {
	key, message string
}

// requirements returns the keys that e needs. What a claim needs depends on its level, so when the
// level is not known, only the keys that every claim needs are returned.
func requirements(e *Entry, levelKnown bool) []requirement {
	switch e.Kind {
	case KindClaim:
		r := []requirement{
			{"says", `the claim has no says; add "says:" with the claim in one sentence`},
			{"level", `the claim has no level; add "level:" with proved, tested, read, argued or assumed`},
		}
		if !levelKnown {
			return r
		}
		switch e.Level {
		case LevelProved, LevelTested:
			r = append(r, requirement{"run", fmt.Sprintf(`a claim at level %s needs run; add "run:" with the command that checks it`, e.Level)})
		case LevelRead:
			r = append(r, requirement{"files", `a claim at level read needs files; add "files:" with the files and folders that were read`})
		case LevelArgued:
			r = append(r, requirement{"argument", `a claim at level argued needs argument; add "argument:" with the FILE or FILE#ANCHOR where the argument is written`})
		}
		return r
	case KindLimit:
		return []requirement{
			{"says", `the limit has no says; add "says:" with the limit in one sentence`},
			{"run", `the limit has no run; add "run:" with its case, a command that must fail`},
			{"fails-with", `the limit has no fails-with; add "fails-with:" with text that the case's output must contain`},
		}
	case KindCount:
		return []requirement{
			{"says", `the count has no says; add "says:" with what is counted`},
			{"run", `the count has no run; add "run:" with a command that prints the number`},
			{"in", `the count has no in; add "in:" with FILE: TEXT, where {} in TEXT stands for the number`},
		}
	case KindSuite:
		return []requirement{
			{"run", `the suite has no run; add "run:" with the command that runs the tests`},
			{"format", `the suite has no format; add "format:" with go-test-json, junit-xml or lines`},
		}
	case KindSkip:
		return []requirement{
			{"because", `the skip has no because; add "because:" with why the test cannot run here and what would let it run`},
		}
	}
	return nil
}

// notTaken says what is wrong with a key that an entry of kind k does not take, and what to do.
func notTaken(k Kind, key string) string {
	takes := fmt.Sprintf("a %s takes %s", k, andList(kindKeys[k]))
	switch {
	case !isKnownKey(key):
		return fmt.Sprintf("%s is not a key; %s", quote(key), takes)
	case !isEntryKey(key):
		return fmt.Sprintf("%s is a file key; move it above the first heading", key)
	case key == "format":
		return fmt.Sprintf("a %s does not take format; if it is the file's format, move it above the first heading", k)
	}
	return fmt.Sprintf("a %s does not take %s; %s", k, key, takes)
}
