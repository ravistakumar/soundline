package cli

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ravistakumar/soundline/internal/claims"
)

// TestCheckJSONSummaryFails: with --json and --summary, the summary is written before the JSON,
// so that when it cannot be written the JSON says ok false and check exits 2.
func TestCheckJSONSummaryFails(t *testing.T) {
	saved := appendSummaryTo
	t.Cleanup(func() { appendSummaryTo = saved })
	appendSummaryTo = func(*os.File, string) error { return errors.New("disk full") }

	green := fixture(t, "green")
	stampAndPage(t, green)
	file := filepath.Join(green, "CLAIMS")
	sum := filepath.Join(green, "summary.md")

	r := run(t, "check", "--json", "--summary", sum, "--file", file)
	got := oneJSONObject(t, r.stdout)
	if r.code != 2 || got["ok"] != false {
		t.Errorf("check --json with a summary that cannot be written: exit %d, ok %v", r.code, got["ok"])
	}
	if !strings.HasPrefix(r.stderr, "soundline: check: cannot append to the summary ") {
		t.Errorf("stderr %q", r.stderr)
	}

	r = run(t, "check", "--summary", sum, "--file", file)
	if r.code != 2 || strings.Contains(r.stdout, "soundline: ok:") ||
		finalLine(r.stdout) != "soundline: FAILED: the summary could not be written" {
		t.Errorf("check with a summary that cannot be written: exit %d\n%s", r.code, r.stdout)
	}

	// A file with problems: the JSON still says ok false, and the exit status stays 2.
	r = run(t, "check", "--json", "--summary", sum, "--file", filepath.Join(fixture(t, "problems"), "CLAIMS"))
	if got := oneJSONObject(t, r.stdout); r.code != 2 || got["ok"] != false {
		t.Errorf("check --json of a file with problems: exit %d, ok %v", r.code, got["ok"])
	}
}

// TestLoadWithoutProblems: when the parser gives no file and no problem, every command reports a
// problem of its own, in text and in JSON, rather than running on nothing or saying nothing.
func TestLoadWithoutProblems(t *testing.T) {
	saved := loadClaims
	t.Cleanup(func() { loadClaims = saved })
	loadClaims = func(string) (*claims.File, []claims.Problem) { return nil, nil }

	dir := t.TempDir()
	file := filepath.Join(dir, "CLAIMS")
	writeFile(t, file, "format: 1\n")
	want := file + ": the file could not be read [" + string(claims.CodeRead) + "]"

	for _, tt := range []struct {
		args   []string
		stderr bool
	}{
		{[]string{"check"}, false},
		{[]string{"lint"}, false},
		{[]string{"page", "--out", "-"}, true},
		{[]string{"list"}, true},
	} {
		r := run(t, append(tt.args, "--file", file)...)
		where := r.stdout
		if tt.stderr {
			where = r.stderr
		}
		if r.code == 0 || !strings.Contains(where, want+"\n") || !strings.Contains(where, ": 1 problem") && !strings.Contains(where, "has 1 problem") {
			t.Errorf("%v: exit %d\nstdout %q\nstderr %q", tt.args, r.code, r.stdout, r.stderr)
		}
	}
	for _, args := range [][]string{{"check", "--json"}, {"lint", "--json"}} {
		r := run(t, append(args, "--file", file)...)
		got := oneJSONObject(t, r.stdout)
		ps, _ := got["problems"].([]any)
		if r.code == 0 || got["ok"] != false || len(ps) != 1 || ps[0].(map[string]any)["code"] != string(claims.CodeRead) {
			t.Errorf("%v: exit %d\n%s", args, r.code, r.stdout)
		}
	}
}

// TestWriteReplacing: a file is written whole or not at all, keeps its mode, and leaves no
// temporary file behind.
func TestWriteReplacing(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "CLAIMS")
	writeFile(t, path, "old\n")
	if err := os.Chmod(path, 0o640); err != nil {
		t.Fatal(err)
	}
	if err := writeReplacing(path, []byte("new\n")); err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if readFile(t, path) != "new\n" || info.Mode().Perm() != 0o640 {
		t.Errorf("after the write: %q, mode %v", readFile(t, path), info.Mode().Perm())
	}

	newFile := filepath.Join(dir, "GREEN.md")
	if err := writeReplacing(newFile, []byte("page\n")); err != nil {
		t.Fatal(err)
	}
	if info, err := os.Stat(newFile); err != nil || info.Mode().Perm() != 0o644 {
		t.Errorf("a new file: %v, %v", info, err)
	}

	// Through a link, the file it points to is written and the link stays.
	target := filepath.Join(dir, "target.md")
	writeFile(t, target, "old\n")
	link := filepath.Join(dir, "link.md")
	symlink(t, "target.md", link)
	if err := writeReplacing(link, []byte("through\n")); err != nil {
		t.Fatal(err)
	}
	if info, err := os.Lstat(link); err != nil || info.Mode()&os.ModeSymlink == 0 || readFile(t, target) != "through\n" {
		t.Errorf("through a link: %v %v %q", info, err, readFile(t, target))
	}

	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, e := range entries {
		names = append(names, e.Name())
	}
	if strings.Join(names, " ") != "CLAIMS GREEN.md link.md target.md" {
		t.Errorf("files left in the folder: %v", names)
	}
}

// TestWriteReplacingReadOnlyFolder: when the folder cannot be written, the write fails and the file
// stays as it was.
func TestWriteReplacingReadOnlyFolder(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root can write into a read-only folder")
	}
	ro := filepath.Join(t.TempDir(), "ro")
	mkdir(t, ro)
	kept := filepath.Join(ro, "CLAIMS")
	writeFile(t, kept, "kept\n")
	if err := os.Chmod(ro, 0o555); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.Chmod(ro, 0o755) })
	if err := writeReplacing(kept, []byte("lost\n")); err == nil {
		t.Error("a write into a folder that cannot be written did not fail")
	}
	if readFile(t, kept) != "kept\n" {
		t.Errorf("the file after a failed write: %q", readFile(t, kept))
	}
}

// TestFlagValueDashDash: a flag's value may be "--"; a "--" where a flag could stand ends the flags.
func TestFlagValueDashDash(t *testing.T) {
	fs := newFlags("x")
	file := fs.String("file", "", "")
	ops, err := parse(fs, []string{"--file", "--", "a", "--", "-b"})
	if err != nil || *file != "--" || strings.Join(ops, " ") != "a -b" {
		t.Errorf("--file -- a -- -b: file %q, operands %q, %v", *file, ops, err)
	}
	fs = newFlags("x")
	file = fs.String("file", "", "")
	ops, err = parse(fs, []string{"a", "--", "--file", "b"})
	if err != nil || *file != "" || strings.Join(ops, " ") != "a --file b" {
		t.Errorf("a -- --file b: file %q, operands %q, %v", *file, ops, err)
	}
	fs = newFlags("x")
	json := fs.Bool("json", false, "")
	ops, err = parse(fs, []string{"--json", "--", "--json"})
	if err != nil || !*json || strings.Join(ops, " ") != "--json" {
		t.Errorf("--json -- --json: json %v, operands %q, %v", *json, ops, err)
	}
}
