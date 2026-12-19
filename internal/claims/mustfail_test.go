package claims

import (
	"cmp"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// want is a problem that a must-fail file must report: its code and its line.
type want struct {
	code string
	line int
}

func (w want) String() string { return fmt.Sprintf("%s %d", w.code, w.line) }

func compareWants(a, b want) int {
	return cmp.Or(cmp.Compare(a.line, b.line), cmp.Compare(a.code, b.code))
}

// mustFailPaths returns every must-fail fixture: each file NAME.claims, and each folder NAME.dir,
// which Load cannot read. A loop over must-fail/*.claims sees only files.
func mustFailPaths(t *testing.T) []string {
	t.Helper()
	files, err := filepath.Glob(filepath.Join(mustFailDir, "*.claims"))
	if err != nil || len(files) == 0 {
		t.Fatalf("no files in %s (%v)", mustFailDir, err)
	}
	folders, _ := filepath.Glob(filepath.Join(mustFailDir, "*.dir"))
	return append(files, folders...)
}

// readWants reads the "# want: CODE LINE" lines at the top of a must-fail file. A fixture that
// is a folder keeps its want lines in a file named want inside it.
func readWants(t *testing.T, path string) []want {
	t.Helper()
	if info, err := os.Stat(path); err == nil && info.IsDir() {
		path = filepath.Join(path, "want")
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var wants []want
	for _, line := range strings.Split(string(data), "\n") {
		rest, ok := strings.CutPrefix(strings.TrimSuffix(line, "\r"), "# want: ")
		if !ok {
			break
		}
		code, n, _ := strings.Cut(rest, " ")
		num, err := strconv.Atoi(n)
		if err != nil || !slices.Contains(Codes, code) {
			t.Fatalf("%s: bad want line %q", path, line)
		}
		wants = append(wants, want{code, num})
	}
	if len(wants) == 0 {
		t.Fatalf("%s: the first line is not a want line", path)
	}
	slices.SortFunc(wants, compareWants)
	return wants
}

func TestMustFailFiles(t *testing.T) {
	for _, path := range mustFailPaths(t) {
		t.Run(filepath.Base(path), func(t *testing.T) {
			wants := readWants(t, path)
			f, problems := Load(path)
			var got []want
			for i, p := range problems {
				got = append(got, want{p.Code, p.Line})
				if i > 0 && p.Line < problems[i-1].Line {
					t.Errorf("problems are not in line order: %v", problems)
				}
			}
			slices.SortFunc(got, compareWants)
			if !slices.Equal(got, wants) {
				t.Errorf("got %v, want %v; the problems:\n%s", got, wants, problemList(problems))
			}
			if f == nil && !(len(problems) == 1 && problems[0].Code == CodeRead) {
				t.Errorf("Load returned a nil File for a file it read")
			}
		})
	}
}

func TestEveryCodeHasAMustFailFile(t *testing.T) {
	covered := map[string]bool{}
	for _, path := range mustFailPaths(t) {
		for _, w := range readWants(t, path) {
			covered[w.code] = true
		}
	}
	for _, code := range Codes {
		if !covered[code] {
			t.Errorf("no file in %s wants %s", mustFailDir, code)
		}
	}
}

// Each message is one line that says what is wrong, then what to do, and names no folder of the
// machine it runs on: only the file's own text.
func TestProblemMessages(t *testing.T) {
	home, _ := os.UserHomeDir()
	for _, path := range mustFailPaths(t) {
		abs, err := filepath.Abs(path)
		if err != nil {
			t.Fatal(err)
		}
		_, problems := Load(abs)
		for _, p := range problems {
			m := p.Message
			switch {
			case m == "" || strings.ContainsAny(m, "\r\n"):
				t.Errorf("%s: %s: message is not one line: %q", path, p.Code, m)
			case !strings.Contains(m, "; "):
				t.Errorf("%s: %s: message does not say what is wrong, then what to do: %q", path, p.Code, m)
			case strings.Contains(m, filepath.Dir(abs)) || home != "" && strings.Contains(m, home):
				t.Errorf("%s: %s: message names a folder of this machine: %q", path, p.Code, m)
			case !slices.Contains(Codes, p.Code):
				t.Errorf("%s: unknown code %q", path, p.Code)
			}
		}
	}
}

// A line that is not what it should be gets the message for the mistake it most likely holds.
func TestMessagesNameTheMistake(t *testing.T) {
	const top = "format: 1\n\n== claim ok\nsays: The tests pass.\nlevel: tested\n"
	tests := []struct {
		name, body string
		line       int
		says       string
	}{
		{"no space after a key", "run: go test ./...\nnote:A note.\n", 7, `there is no space after "note:"; write "note: A note."`},
		{"a key in upper case", "run: go test ./...\nNote: A note.\n", 7, `"Note" is not a key, as keys are in lower case; write "note:"`},
		{"a web address", "run: go test ./...\nhttps://example.com/docs\n", 7, "the line is not a key, a heading"},
		{"an indented key", "run: go test ./...\n    note: A note.\n", 7, "no block is open above it"},
		{"a comment that ended a block", "run:\n    go vet ./...\n# The tests.\n    go test ./...\n", 9, "the # line above it, at the left edge, ended the block"},
		{"a hidden character", "run: go test \u202e./...\n", 6, "U+202E (right-to-left override)"},
		{"a control character", "run: go test ./...\nnote: a\x1bb\n", 7, "U+001B (escape)"},
		{"an invisible first character", "\u200brun: go test ./...\n", 6, "starts with U+200B (zero width space)"},
		{"a second byte order mark", "\ufeffrun: go test ./...\n", 6, "starts with U+FEFF (byte order mark)"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, problems := Parse("CLAIMS", []byte(top+tt.body))
			if len(problems) != 1 || problems[0].Line != tt.line || problems[0].Code != CodeLine ||
				!strings.Contains(problems[0].Message, tt.says) {
				t.Errorf("got\n%swant one E-FILE-LINE at line %d that says %q", problemList(problems), tt.line, tt.says)
			}
		})
	}
}

// The messages of the rulings say why, in the words the rulings give.
func TestValueMessages(t *testing.T) {
	const top = "format: 1\n\n== claim ok\nsays: The tests pass.\nlevel: tested\n"
	tests := []struct {
		name, body string
		line       int
		says       string
	}{
		{"a run of comments", "run: # go test ./...\n", 6, "run holds only comments, so it runs nothing; write the command, or take out the #"},
		{"exit 127", "run: true\n\n== limit l\nsays: s.\nrun: false\nfails-with: x\nexit: 127\n", 12,
			"exit 127 is the shell's status for a command it could not run, so check reports E-CANNOT-RUN and the limit could never hold; use another status"},
		{"exit 126", "run: true\n\n== limit l\nsays: s.\nrun: false\nfails-with: x\nexit: 126\n", 12,
			"exit 126 is the shell's status for a command it could not run, so check reports E-CANNOT-RUN and the limit could never hold; use another status"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, problems := Parse("CLAIMS", []byte(top+tt.body))
			if len(problems) != 1 || problems[0].Line != tt.line || problems[0].Code != CodeValue ||
				!strings.Contains(problems[0].Message, tt.says) {
				t.Errorf("got\n%swant one E-FILE-VALUE at line %d that says %q", problemList(problems), tt.line, tt.says)
			}
		})
	}
}

func problemList(problems []Problem) string {
	var b strings.Builder
	for _, p := range problems {
		fmt.Fprintf(&b, "\t%d: %s [%s]\n", p.Line, p.Message, p.Code)
	}
	return b.String()
}
