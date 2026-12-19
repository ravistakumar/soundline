package cli

import (
	"fmt"

	"github.com/ravistakumar/soundline/internal/claims"
)

// lintCmd checks the file's syntax and runs nothing. Exit: 0 no problem; 1 problems, or the file
// cannot be read; 2 the command line is wrong.
func lintCmd(e *env, args []string) int {
	fs := newFlags("lint")
	file := fs.String("file", defaultFile, "lint the CLAIMS file at `PATH`")
	asJSON := fs.Bool("json", false, "print the problems as one JSON object, and nothing else")
	ops, code, done := e.parseOrRefuse("lint", fs, args)
	if done {
		return code
	}
	if code, done := e.noOperands("lint", ops); done {
		return code
	}
	f, problems := loadFile(*file)
	n := countEntries(f)
	if *asJSON {
		writeJSON(e.stdout, jsonLint{
			File: *file, OK: len(problems) == 0, Problems: jsonProblems(problems),
			Claims: n[claims.KindClaim], Limits: n[claims.KindLimit], Counts: n[claims.KindCount],
			Suites: n[claims.KindSuite], Skips: n[claims.KindSkip],
		})
	} else {
		for _, p := range problems {
			writeProblem(e.stdout, *file, p)
		}
		if len(problems) > 0 {
			fmt.Fprintf(e.stdout, "soundline: lint: %s: %s\n", *file, plural(len(problems), "problem"))
		} else {
			fmt.Fprintf(e.stdout, "soundline: lint: %s: 0 problems; %s, %s, %s, %s and %s\n", *file,
				plural(n[claims.KindClaim], "claim"), plural(n[claims.KindLimit], "limit"),
				plural(n[claims.KindCount], "count"), plural(n[claims.KindSuite], "suite"),
				plural(n[claims.KindSkip], "skip"))
		}
	}
	if len(problems) > 0 {
		return exitFailed
	}
	return exitOK
}

type jsonLint struct {
	File     string        `json:"file"`
	OK       bool          `json:"ok"`
	Problems []jsonProblem `json:"problems"`
	Claims   int           `json:"claims"`
	Limits   int           `json:"limits"`
	Counts   int           `json:"counts"`
	Suites   int           `json:"suites"`
	Skips    int           `json:"skips"`
}

// countEntries returns how many entries of each kind f has; f may be nil.
func countEntries(f *claims.File) map[claims.Kind]int {
	n := map[claims.Kind]int{}
	if f != nil {
		for _, e := range f.Entries {
			n[e.Kind]++
		}
	}
	return n
}
