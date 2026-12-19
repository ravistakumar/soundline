package cli

import (
	"fmt"
	"strings"
	"text/tabwriter"

	"github.com/ravistakumar/soundline/internal/claims"
)

// listCmd lists the entries, and runs nothing. Exit: 0; 2 the file has problems or the command
// line is wrong.
func listCmd(e *env, args []string) int {
	fs := newFlags("list")
	file := fs.String("file", defaultFile, "list the entries of the CLAIMS file at `PATH`")
	asJSON := fs.Bool("json", false, "print the entries as one JSON array, and nothing else")
	ops, code, done := e.parseOrRefuse("list", fs, args)
	if done {
		return code
	}
	if code, done := e.noOperands("list", ops); done {
		return code
	}
	f := load(e.stderr, *file, "nothing was listed")
	if f == nil {
		return exitUsage
	}
	if *asJSON {
		out := make([]jsonEntry, 0, len(f.Entries))
		for _, en := range f.Entries {
			out = append(out, entryJSON(en))
		}
		writeJSON(e.stdout, out)
		return exitOK
	}
	tw := tabwriter.NewWriter(e.stdout, 0, 0, 2, ' ', 0)
	for _, en := range f.Entries {
		var what, text string
		switch en.Kind {
		case claims.KindClaim:
			what, text = string(en.Level), en.Says
		case claims.KindSuite:
			what, text = string(en.Format), firstLine(en.Run)
		case claims.KindSkip:
			text = en.Because
			if en.Optional {
				what = "optional"
			}
		default:
			text = en.Says
		}
		fmt.Fprintf(tw, "%s\t%s\t%s\t%s\n", en.Kind, oneLine(en.ID), what, oneLine(text))
	}
	_ = tw.Flush()
	return exitOK
}

// firstLine returns the first line of s that is not blank, trimmed.
func firstLine(s string) string {
	for _, l := range strings.Split(s, "\n") {
		if l = strings.TrimSpace(l); l != "" {
			return l
		}
	}
	return ""
}

// oneLine returns s with each tab or line break turned into a space, so that it stays in its
// column.
func oneLine(s string) string {
	return strings.NewReplacer("\t", " ", "\n", " ").Replace(s)
}

type jsonEntry struct {
	Kind       string      `json:"kind"`
	ID         string      `json:"id"`
	Line       int         `json:"line"`
	Level      string      `json:"level"`
	Format     string      `json:"format"`
	Says       string      `json:"says"`
	Because    string      `json:"because"`
	Optional   bool        `json:"optional"`
	Run        string      `json:"run"`
	RunLine    int         `json:"run_line"`
	PassesWith []string    `json:"passes_with"`
	FailsWith  []string    `json:"fails_with"`
	Exit       int         `json:"exit"`
	Files      []string    `json:"files"`
	Digest     string      `json:"digest"`
	By         string      `json:"by"`
	Argument   string      `json:"argument"`
	In         []jsonPlace `json:"in"`
	Report     string      `json:"report"`
	Note       string      `json:"note"`
}

type jsonPlace struct {
	Path string `json:"path"`
	Text string `json:"text"`
	Line int    `json:"line"`
}

// entryJSON returns an entry as list --json prints it: every key, whatever the kind, with "",
// 0, false or [] when the entry does not set it.
func entryJSON(e *claims.Entry) jsonEntry {
	j := jsonEntry{
		Kind: string(e.Kind), ID: e.ID, Line: e.Line, Level: string(e.Level), Format: string(e.Format),
		Says: e.Says, Because: e.Because, Optional: e.Optional, Run: e.Run, RunLine: e.RunLine,
		PassesWith: nonNil(e.PassesWith), FailsWith: nonNil(e.FailsWith), Exit: e.Exit,
		Files: nonNil(e.Files), Digest: e.Digest, By: e.By, In: []jsonPlace{}, Report: e.Report, Note: e.Note,
	}
	if e.Argument != nil {
		j.Argument = e.Argument.String()
	}
	for _, p := range e.In {
		j.In = append(j.In, jsonPlace{p.Path, p.Text, p.Line})
	}
	return j
}

func nonNil(s []string) []string {
	if s == nil {
		return []string{}
	}
	return s
}
