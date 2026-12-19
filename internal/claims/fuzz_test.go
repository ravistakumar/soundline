package claims

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"unicode"
)

// FuzzParse checks that Parse never panics and always returns a File, whatever it is given; that
// its problems are well formed and in line order; that a file without problems holds everything
// docs/format.md requires, in the form it requires; and that setting a digest in such a file gives
// a file without problems.
func FuzzParse(f *testing.F) {
	var seeds []string
	for _, dir := range []string{okDir, mustFailDir} {
		paths, err := filepath.Glob(filepath.Join(dir, "*.claims"))
		if err != nil {
			f.Fatal(err)
		}
		seeds = append(seeds, paths...)
	}
	for _, path := range seeds {
		if data, err := os.ReadFile(path); err == nil { // the folder fixture cannot be read
			f.Add(data)
		}
	}
	if page, err := os.ReadFile("../../docs/format.md"); err == nil {
		if example, ok := firstTextBlock(string(page)); ok {
			f.Add([]byte(example))
		}
	}
	// An absolute path, so that Parse need not look up the working folder on every run.
	claimsPath, err := filepath.Abs("CLAIMS")
	if err != nil {
		f.Fatal(err)
	}
	f.Fuzz(func(t *testing.T, data []byte) {
		file, problems := Parse(claimsPath, data)
		if file == nil {
			t.Fatal("Parse returned a nil File")
		}
		lines := len(splitLines(strings.TrimPrefix(string(data), byteOrderMark)))
		for i, p := range problems {
			switch {
			case !slices.Contains(Codes, p.Code):
				t.Fatalf("unknown code %q", p.Code)
			case p.Message == "" || strings.ContainsAny(p.Message, "\r\n"):
				t.Fatalf("message is not one line: %q", p.Message)
			case p.Line < 0 || p.Line > lines:
				t.Fatalf("line %d is outside the file's %d lines", p.Line, lines)
			case i > 0 && p.Line < problems[i-1].Line:
				t.Fatalf("problems are not in line order: %v", problems)
			}
		}
		if len(problems) > 0 {
			return
		}
		checkWellFormed(t, file)
		stamped := 0
		for _, e := range file.Of(KindClaim) {
			if e.Level != LevelRead || stamped == 3 { // three are enough, and keep each run short
				continue
			}
			stamped++
			out, err := SetDigest(data, e.ID, digestA)
			if err != nil {
				t.Fatalf("SetDigest %s: %v", e.ID, err)
			}
			again, problems := Parse(claimsPath, out)
			if len(problems) != 0 {
				t.Fatalf("SetDigest %s gave a file with problems: %v\n%q", e.ID, problems, out)
			}
			if got := again.Lookup(e.ID); got == nil || got.Digest != digestA || len(again.Entries) != len(file.Entries) {
				t.Fatalf("SetDigest %s: the claim is now %s", e.ID, show(got))
			}
		}
	})
}

// checkWellFormed fails when a File without problems lacks something that docs/format.md
// requires, or holds a value in a form that it does not allow.
func checkWellFormed(t *testing.T, f *File) {
	t.Helper()
	if f.Format != FormatVersion || f.Timeout <= 0 || len(f.Of(KindClaim)) == 0 || !optional(f.Title) {
		t.Fatalf("file: %s", show(headOf(f)))
	}
	files, anyPaths := []string{}, f.Trusted // paths that must name a file; paths that may name "."
	if f.Page != "" {
		if f.PageLine == 0 || strings.EqualFold(f.Page, f.Name) || strings.EqualFold(strings.Split(f.Page, "/")[0], ".git") {
			t.Fatalf("page %q at line %d", f.Page, f.PageLine)
		}
		files = append(files, f.Page)
	}
	if len(f.Trusted) > 0 && f.TrustedLine == 0 {
		t.Fatalf("trusted without its line")
	}
	if f.LimitsDoc != nil {
		if f.LimitsDoc.Anchor == "" {
			t.Fatalf("limits-doc without an anchor: %s", show(f.LimitsDoc))
		}
		files = append(files, f.LimitsDoc.Path)
	}
	hasSuite := len(f.Of(KindSuite)) > 0
	seen := map[string]bool{}
	for _, e := range f.Entries {
		ok := !seen[e.ID] && e.Timeout >= 0 && optional(e.Note) && (e.Run == "" || !onlyComments(e.Run))
		seen[e.ID] = true
		switch e.Kind {
		case KindClaim:
			runs, read := e.Level.Runs(), e.Level == LevelRead
			ok = ok && ValidID(e.ID) && has(e.Says) && slices.Contains(Levels, e.Level) &&
				runs == has(e.Run) && (runs || len(e.PassesWith) == 0 && e.Timeout == 0) && all(e.PassesWith, has) &&
				read == (len(e.Files) > 0) && (read || e.Digest == "" && e.By == "") && optional(e.By) &&
				(e.Digest == "" || validDigest(e.Digest)) &&
				(e.Level == LevelArgued) == (e.Argument != nil)
		case KindLimit:
			ok = ok && ValidID(e.ID) && has(e.Says) && has(e.Run) &&
				len(e.FailsWith) > 0 && all(e.FailsWith, has) && 0 <= e.Exit && e.Exit <= 255 && e.Exit != 126 && e.Exit != 127
		case KindCount:
			ok = ok && ValidID(e.ID) && has(e.Says) && has(e.Run) && len(e.In) > 0
			for _, in := range e.In {
				ok = ok && strings.Count(in.Text, "{}") == 1
				files = append(files, in.Path)
			}
		case KindSuite:
			ok = ok && ValidID(e.ID) && has(e.Run) && slices.Contains(suiteFormats, e.Format) &&
				(e.Report == "" || e.Format == FormatJUnitXML)
			if e.Report != "" {
				files = append(files, e.Report)
			}
		case KindSkip:
			ok = ok && e.ID != "" && strings.IndexFunc(e.ID, unicode.IsControl) < 0 &&
				len(strings.Fields(e.Because)) >= 3 && e.Timeout == 0 && hasSuite
		}
		if !ok {
			t.Fatalf("entry: %s", show(e))
		}
		if e.Argument != nil {
			files = append(files, e.Argument.Path)
		}
		anyPaths = append(anyPaths, e.Files...)
	}
	for _, p := range files {
		if c, msg := cleanPath(p, false); msg != "" || c != p {
			t.Fatalf("path %q: %s", p, msg)
		}
	}
	for _, p := range anyPaths {
		if c, msg := cleanPath(p, true); msg != "" || c != p {
			t.Fatalf("path %q: %s", p, msg)
		}
	}
}

// has reports whether s holds more than white space.
func has(s string) bool { return strings.TrimSpace(s) != "" }

// optional reports whether s is not given, or holds more than white space.
func optional(s string) bool { return s == "" || has(s) }

// all reports whether ok holds for every value.
func all(values []string, ok func(string) bool) bool {
	return !slices.ContainsFunc(values, func(v string) bool { return !ok(v) })
}
