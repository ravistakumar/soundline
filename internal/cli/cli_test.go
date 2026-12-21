package cli

import (
	"bufio"
	"bytes"
	"encoding/json"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/ravistakumar/soundline/internal/claims"
	"github.com/ravistakumar/soundline/internal/page"
)

type result struct {
	code           int
	stdout, stderr string
}

// run runs the command line args.
func run(t *testing.T, args ...string) result {
	t.Helper()
	var out, errOut bytes.Buffer
	code := Main(args, &out, &errOut)
	return result{code, out.String(), errOut.String()}
}

// fixture copies testdata/cli/check/NAME into a new folder and returns the folder, so that the
// commands may write in it.
func fixture(t *testing.T, name string) string {
	t.Helper()
	dir := filepath.Join(t.TempDir(), name)
	copyDir(t, filepath.Join("..", "..", "testdata", "cli", "check", name), dir)
	return dir
}

func copyDir(t *testing.T, from, to string) {
	t.Helper()
	err := filepath.WalkDir(from, func(p string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(from, p)
		dst := filepath.Join(to, rel)
		info, err := d.Info()
		if err != nil {
			return err
		}
		switch {
		case d.IsDir():
			return os.MkdirAll(dst, 0o755)
		case info.Mode()&os.ModeSymlink != 0:
			target, err := os.Readlink(p)
			if err != nil {
				return err
			}
			return os.Symlink(target, dst)
		case info.Mode().IsRegular():
			data, err := os.ReadFile(p)
			if err != nil {
				return err
			}
			return os.WriteFile(dst, data, info.Mode().Perm())
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

// finalLine returns the last line of s.
func finalLine(s string) string {
	lines := strings.Split(strings.TrimRight(s, "\n"), "\n")
	return lines[len(lines)-1]
}

func TestNoCommand(t *testing.T) {
	r := run(t)
	if r.code != 2 || r.stdout != "" || strings.Count(r.stderr, "\n") != 1 || !strings.Contains(r.stderr, "soundline help") {
		t.Errorf("no command: %+v", r)
	}
}

func TestUnknownCommand(t *testing.T) {
	r := run(t, "frob")
	if r.code != 2 || r.stdout != "" || r.stderr != "soundline: frob is not a command; run soundline help\n" {
		t.Errorf("unknown command: %+v", r)
	}
	r = run(t, "--json")
	if r.code != 2 || r.stderr != "soundline: --json is not a command; run soundline help\n" {
		t.Errorf("a flag for a command: %+v", r)
	}
}

func TestUnknownFlag(t *testing.T) {
	for _, c := range commands {
		if c.name == "help" {
			continue
		}
		r := run(t, c.name, "--frob")
		want := "soundline: " + c.name + ": --frob is not a flag of " + c.name + "; run soundline help " + c.name + "\n"
		if r.code != 2 || r.stdout != "" || r.stderr != want {
			t.Errorf("%s --frob: code %d, stdout %q, stderr %q; want 2 and %q", c.name, r.code, r.stdout, r.stderr, want)
		}
	}
	r := run(t, "check", "--file")
	if r.code != 2 || r.stderr != "soundline: check: give --file a value; run soundline help check\n" {
		t.Errorf("check --file without a value: %+v", r)
	}
}

func TestOperandsWhereNoneAreTaken(t *testing.T) {
	for _, name := range []string{"check", "lint", "page", "list", "init", "version"} {
		r := run(t, name, "extra")
		if r.code != 2 || r.stdout != "" || strings.Count(r.stderr, "\n") != 1 || !strings.Contains(r.stderr, "extra") {
			t.Errorf("%s extra: %+v", name, r)
		}
	}
	r := run(t, "check", "--only", "")
	if r.code != 2 || !strings.Contains(r.stderr, "--only") {
		t.Errorf("check --only '': %+v", r)
	}
	r = run(t, "stamp")
	if r.code != 2 || r.stdout != "" || !strings.Contains(r.stderr, "name the read claims") {
		t.Errorf("stamp without an ID: %+v", r)
	}
}

func TestHelp(t *testing.T) {
	r := run(t, "help")
	if r.code != 0 || r.stderr != "" {
		t.Fatalf("help: %+v", r)
	}
	for _, c := range commands {
		if want := strings.TrimSpace("soundline " + c.name + " " + c.usage); !strings.Contains(r.stdout, "  "+want+"\n") {
			t.Errorf("help lacks %q:\n%s", want, r.stdout)
		}
	}
	for _, args := range [][]string{{"--help"}, {"-h"}, {"help", "--help"}} {
		if again := run(t, args...); again.code != 0 || again.stdout != r.stdout {
			t.Errorf("%v differs from help: %+v", args, again)
		}
	}
	// What the help says of exit status 2 is what the commands do with a CLAIMS that cannot be read.
	const status2 = "Exit status 2 means that a command could not do its work: for example, the command line is wrong, a file could not be written, check was interrupted, or CLAIMS has problems or cannot be read. Only lint exits 1 when CLAIMS has problems or cannot be read."
	if !strings.Contains(strings.Join(strings.Fields(r.stdout), " "), status2) {
		t.Errorf("help lacks %q:\n%s", status2, r.stdout)
	}
	missing := filepath.Join(t.TempDir(), "CLAIMS")
	for name, want := range map[string]int{"lint": 1, "check": 2, "page": 2, "list": 2} {
		if r := run(t, name, "--file", missing); r.code != want {
			t.Errorf("%s --file on a missing file: exit %d, want %d", name, r.code, want)
		}
	}
	check := run(t, "help", "check")
	for _, want := range []string{"soundline check [--file PATH] [--only ID,...] [--json] [--summary PATH]\n", "--file PATH", "--only ID,...", "--json", "--summary PATH"} {
		if !strings.Contains(check.stdout, want) {
			t.Errorf("help check lacks %q:\n%s", want, check.stdout)
		}
	}
	if h := run(t, "check", "-h"); h.code != 0 || h.stdout != check.stdout {
		t.Errorf("check -h differs from help check: %+v", h)
	}
	if r := run(t, "help", "nosuch"); r.code != 2 || r.stdout != "" || !strings.Contains(r.stderr, "nosuch") {
		t.Errorf("help nosuch: %+v", r)
	}
	if r := run(t, "help", "a", "b"); r.code != 2 {
		t.Errorf("help a b: %+v", r)
	}
	pages := []string{r.stdout}
	for _, c := range commands {
		h := run(t, "help", c.name)
		if h.code != 0 || h.stderr != "" || !strings.HasPrefix(h.stdout, strings.TrimSpace("soundline "+c.name+" "+c.usage)+"\n") {
			t.Errorf("help %s: %+v", c.name, h)
		}
		pages = append(pages, h.stdout)
	}
	for _, page := range pages {
		for _, line := range strings.Split(page, "\n") {
			if len(line) > 100 || strings.HasSuffix(line, " ") {
				t.Errorf("a help line is longer than 100 characters or ends with a space: %q", line)
			}
		}
	}
	if !strings.Contains(check.stdout, "--file PATH     check the CLAIMS file at PATH (default CLAIMS)\n") {
		t.Errorf("help check does not give the default of --file:\n%s", check.stdout)
	}
}

func TestVersion(t *testing.T) {
	for _, args := range [][]string{{"version"}, {"--version"}} {
		r := run(t, args...)
		if r.code != 0 || r.stderr != "" || !regexp.MustCompile(`^soundline \S+\n$`).MatchString(r.stdout) {
			t.Errorf("%v: %+v", args, r)
		}
	}
}

func TestInit(t *testing.T) {
	head := initHead
	noCommand := head + "# Replace exit 1 with the command that runs the tests.\nrun: exit 1\n"
	tests := []struct {
		name  string
		files map[string]string
		want  string
	}{
		{"go", map[string]string{"go.mod": "module example.com/x\n", "package.json": "{}"},
			head + "run: go test ./...\n\n== suite go\nrun: go test -json ./...\nformat: go-test-json\n"},
		{"node", map[string]string{"package.json": "{}", "Makefile": "test:\n\ttrue\n"}, head + "run: npm test\n"},
		{"make", map[string]string{"Makefile": "build:\n\ttrue\n\ntest: build\n\ttrue\n"}, head + "run: make test\n"},
		{"make with a double-colon rule", map[string]string{"Makefile": "test::\n\ttrue\n"}, head + "run: make test\n"},
		{"make without a test target", map[string]string{"Makefile": "build:\n\ttrue\ntest := 1\ntesting:\n\ttrue\n"}, noCommand},
		{"GNUmakefile first", map[string]string{"GNUmakefile": "all:\n\ttrue\n", "Makefile": "test:\n\ttrue\n"}, noCommand},
		{"nothing", nil, noCommand},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			for name, data := range tt.files {
				if err := os.WriteFile(filepath.Join(dir, name), []byte(data), 0o644); err != nil {
					t.Fatal(err)
				}
			}
			file := filepath.Join(dir, "CLAIMS")
			r := run(t, "init", "--file", file)
			if r.code != 0 || r.stderr != "" {
				t.Fatalf("init: %+v", r)
			}
			got, err := os.ReadFile(file)
			if err != nil {
				t.Fatal(err)
			}
			if string(got) != tt.want {
				t.Errorf("init wrote:\n%s\nwant:\n%s", got, tt.want)
			}
			next := "next: soundline page --file " + file + ", then soundline check --file " + file
			if tt.want == noCommand {
				next = "next: put your test command in " + file + ", then soundline page --file " + file + ", then soundline check --file " + file
			}
			lines := strings.Split(strings.TrimSuffix(r.stdout, "\n"), "\n")
			if len(lines) != 2 || !strings.HasPrefix(lines[0], "soundline: init: wrote "+file+": the claim tests-pass") ||
				lines[1] != next {
				t.Errorf("init printed:\n%s", r.stdout)
			}
			if f, problems := claims.Parse(file, got); len(problems) > 0 || f.Lookup("tests-pass") == nil {
				t.Errorf("the file init wrote has problems: %+v", problems)
			}
		})
	}

	t.Run("refuses to write over a file", func(t *testing.T) {
		file := filepath.Join(t.TempDir(), "CLAIMS")
		if err := os.WriteFile(file, []byte("mine\n"), 0o600); err != nil {
			t.Fatal(err)
		}
		r := run(t, "init", "--file", file)
		if r.code != 2 || r.stdout != "" || !strings.Contains(r.stderr, "never writes over a file") {
			t.Errorf("init over a file: %+v", r)
		}
		if got, _ := os.ReadFile(file); string(got) != "mine\n" {
			t.Errorf("init changed the file: %q", got)
		}
	})

	t.Run("CLAIMS in the current folder by default", func(t *testing.T) {
		dir := t.TempDir()
		t.Chdir(dir)
		r := run(t, "init")
		if r.code != 0 || !strings.HasPrefix(r.stdout, "soundline: init: wrote CLAIMS: ") || !strings.HasSuffix(r.stdout, "\nnext: put your test command in CLAIMS, then soundline page, then soundline check\n") {
			t.Errorf("init: %+v", r)
		}
		if _, err := os.Stat(filepath.Join(dir, "CLAIMS")); err != nil {
			t.Error(err)
		}
		if r := run(t, "init"); r.code != 2 {
			t.Errorf("a second init: %+v", r)
		}

		// With a test command found, the next step is the page.
		dir = t.TempDir()
		t.Chdir(dir)
		writeFile(t, filepath.Join(dir, "package.json"), "{}")
		r = run(t, "init")
		if r.code != 0 || !strings.HasPrefix(r.stdout, "soundline: init: wrote CLAIMS: ") || !strings.HasSuffix(r.stdout, "\nnext: soundline page, then soundline check\n") {
			t.Errorf("init with a test command: %+v", r)
		}
	})
}

// TestExitStatuses runs every command in the cases that give each of its exit statuses.
func TestExitStatuses(t *testing.T) {
	tests := []struct {
		name    string
		fixture string                       // testdata/cli/check/NAME, copied; "" for an empty folder
		prep    func(t *testing.T, d string) // runs in the copy before the command
		args    func(d string) []string
		code    int
	}{
		{"check: every check held", "green", stampAndPage, args("check"), 0},
		{"check: a check failed", "failing", nil, args("check"), 1},
		{"check: no check ran", "assumed-only", nil, args("check"), 1},
		{"check: an unknown ID", "failing", nil, args("check", "--only", "nosuch"), 1},
		{"check: the entries named", "failing", nil, args("check", "--only", "fine"), 0},
		{"check: problems", "problems", nil, args("check"), 2},
		{"check: no file", "", nil, args("check"), 2},
		{"check: a summary that cannot be written", "failing", nil, func(d string) []string {
			return []string{"check", "--file", filepath.Join(d, "CLAIMS"), "--summary", filepath.Join(d, "no", "such", "folder.md")}
		}, 2},
		{"lint: no problem", "green", nil, args("lint"), 0},
		{"lint: problems", "problems", nil, args("lint"), 1},
		{"lint: no file", "", nil, args("lint"), 1},
		{"page: to standard output", "failing", nil, args("page"), 0},
		{"page: written", "green", nil, args("page"), 0},
		{"page --check: current", "green", stampAndPage, args("page", "--check"), 0},
		{"page --check: missing", "green", nil, args("page", "--check"), 1},
		{"page --check: no page to compare", "failing", nil, args("page", "--check"), 2},
		{"page: problems", "problems", nil, args("page"), 2},
		{"page: no file", "", nil, args("page"), 2},
		{"list", "green", nil, args("list"), 0},
		{"list: problems", "problems", nil, args("list"), 2},
		{"stamp: a read claim", "green", nil, args("stamp", "quotes"), 0},
		{"stamp: files missing", "green", func(t *testing.T, d string) { remove(t, d, "widgets.sh") }, args("stamp", "quotes"), 1},
		{"stamp: an unknown ID", "green", nil, args("stamp", "nosuch"), 2},
		{"stamp: a tested claim", "green", nil, args("stamp", "says-hello"), 2},
		{"stamp: a limit", "green", nil, args("stamp", "no-tabs"), 2},
		{"stamp: problems", "problems", nil, args("stamp", "bad-level"), 2},
		{"stamp: no file", "", nil, args("stamp", "x"), 2},
		{"init: a new file", "", nil, args("init"), 0},
		{"init: the file exists", "green", nil, args("init"), 2},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			if tt.fixture != "" {
				dir = fixture(t, tt.fixture)
			}
			if tt.prep != nil {
				tt.prep(t, dir)
			}
			r := run(t, tt.args(dir)...)
			if r.code != tt.code {
				t.Errorf("exit %d, want %d\nstdout:\n%s\nstderr:\n%s", r.code, tt.code, r.stdout, r.stderr)
			}
		})
	}
}

// args returns the command line for command with --file naming the CLAIMS file in the folder.
func args(command string, more ...string) func(d string) []string {
	return func(d string) []string {
		return append([]string{command, "--file", filepath.Join(d, "CLAIMS")}, more...)
	}
}

// stampAndPage stamps the read claim of the green fixture and writes its page, so that every
// check of it holds.
func stampAndPage(t *testing.T, dir string) {
	t.Helper()
	file := filepath.Join(dir, "CLAIMS")
	if r := run(t, "stamp", "--file", file, "quotes"); r.code != 0 {
		t.Fatalf("stamp: %+v", r)
	}
	if r := run(t, "page", "--file", file); r.code != 0 {
		t.Fatalf("page: %+v", r)
	}
}

func remove(t *testing.T, dir, name string) {
	t.Helper()
	if err := os.Remove(filepath.Join(dir, name)); err != nil {
		t.Fatal(err)
	}
}

// TestCheckGreen runs the whole green fixture: stamp, page, then check.
func TestCheckGreen(t *testing.T) {
	dir := fixture(t, "green")
	stampAndPage(t, dir)
	r := run(t, "check", "--file", filepath.Join(dir, "CLAIMS"))
	if r.code != 0 || r.stderr != "" {
		t.Fatalf("check: %+v", r)
	}
	var got []string
	for _, line := range strings.Split(strings.TrimSuffix(r.stdout, "\n"), "\n") {
		if kind, id, ok := strings.Cut(line, ":"); ok && strings.HasPrefix(line, "ok    ") {
			got = append(got, strings.TrimPrefix(kind, "ok    ")+id[:0])
		}
	}
	want := []string{
		"claim says-hello", "claim quotes", "claim why-shell", "limit no-tabs", "count widgets",
		"suite tests", "skip test_printer", "trusted CLAIMS", "trusted widgets.sh",
		"limits-doc README.md#limits", "page GREEN.md",
	}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("the results, in order:\n%s\nwant:\n%s\nstdout:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"), r.stdout)
	}
	if last := finalLine(r.stdout); last != "soundline: ok: all 11 checks held; 1 assumed claim is not checked" {
		t.Errorf("last line: %q", last)
	}
}

// TestCheckLastLineAgrees runs check over every check fixture there is, soundline's own and the
// command line's: its last line, and the ok of --json, always agree with its exit status.
func TestCheckLastLineAgrees(t *testing.T) {
	var dirs []string
	for _, root := range []string{filepath.Join("..", "..", "testdata", "cli", "check"), filepath.Join("..", "..", "testdata", "check")} {
		_ = filepath.WalkDir(root, func(p string, d os.DirEntry, err error) error {
			if err == nil && !d.IsDir() && d.Name() == "CLAIMS" {
				dirs = append(dirs, filepath.Dir(p))
			}
			return nil
		})
	}
	if len(dirs) < 5 {
		t.Fatalf("found %d fixtures, want at least the 5 in testdata/cli/check", len(dirs))
	}
	for _, src := range dirs {
		t.Run(src, func(t *testing.T) {
			dir := filepath.Join(t.TempDir(), "f")
			copyDir(t, src, dir)
			file := filepath.Join(dir, "CLAIMS")
			r := run(t, "check", "--file", file)
			last := finalLine(r.stdout)
			if (r.code == 0) != strings.HasPrefix(last, "soundline: ok: ") || (r.code != 0) != strings.HasPrefix(last, "soundline: FAILED: ") {
				t.Errorf("exit %d with the last line %q", r.code, last)
			}
			if r.code < 0 || r.code > 2 {
				t.Errorf("exit %d is not 0, 1 or 2", r.code)
			}
			j := run(t, "check", "--json", "--file", file)
			var got struct {
				OK *bool `json:"ok"`
			}
			if err := json.Unmarshal([]byte(j.stdout), &got); err != nil || got.OK == nil {
				t.Fatalf("check --json printed no JSON with ok (%v):\n%s", err, j.stdout)
			}
			if *got.OK != (j.code == 0) {
				t.Errorf("check --json exited %d with ok %v", j.code, *got.OK)
			}
		})
	}
}

// TestCheckStreams shows that check prints each result as soon as it is known: the second
// claim's command waits until the test has read the first result's line.
func TestCheckStreams(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "CLAIMS")
	data := "format: 1\n\n== claim first\nsays: The first claim.\nlevel: tested\nrun: true\n\n" +
		"== claim second\nsays: The second claim waits for the test.\nlevel: tested\n" +
		"run: i=0; while [ ! -e seen ]; do i=$((i+1)); [ $i -gt 200 ] && exit 1; sleep 0.05; done\n"
	if err := os.WriteFile(file, []byte(data), 0o644); err != nil {
		t.Fatal(err)
	}
	pr, pw := io.Pipe()
	done := make(chan int, 1)
	var errOut bytes.Buffer
	// When the test stops early, closing the reader lets check finish.
	defer pr.Close()
	go func() {
		defer pw.Close()
		done <- Main([]string{"check", "--file", file}, pw, &errOut)
	}()
	lines := bufio.NewReader(pr)
	first, err := lines.ReadString('\n')
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(first, "ok    claim first: ") {
		t.Fatalf("first line: %q", first)
	}
	if err := os.WriteFile(filepath.Join(dir, "seen"), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	rest, _ := io.ReadAll(lines)
	if code := <-done; code != 0 {
		t.Errorf("exit %d\n%s%s\n%s", code, first, rest, errOut.String())
	}
	if !strings.HasPrefix(string(rest), "ok    claim second: ") || finalLine(string(rest)) != "soundline: ok: all 2 checks held" {
		t.Errorf("the rest:\n%s", rest)
	}
}

func TestCheckJSON(t *testing.T) {
	dir := fixture(t, "failing")
	r := run(t, "check", "--json", "--file", filepath.Join(dir, "CLAIMS"))
	if r.code != 1 || r.stderr != "" {
		t.Fatalf("check --json: %+v", r)
	}
	got := oneJSONObject(t, r.stdout)
	hasKeys(t, "report", got, reportKeys)
	if got["ok"] != false || got["checks"] != float64(3) || got["failed"] != float64(2) || got["partial"] != false {
		t.Errorf("check --json: %s", r.stdout)
	}
	for _, res := range got["results"].([]any) {
		hasKeys(t, "result", res.(map[string]any), resultKeys)
	}
	if ps, ok := got["problems"].([]any); !ok || len(ps) != 0 {
		t.Errorf("problems: %v", got["problems"])
	}

	dir = fixture(t, "problems")
	r = run(t, "check", "--json", "--file", filepath.Join(dir, "CLAIMS"))
	got = oneJSONObject(t, r.stdout)
	hasKeys(t, "report", got, reportKeys)
	if r.code != 2 || got["ok"] != false || len(got["results"].([]any)) != 0 || len(got["problems"].([]any)) == 0 {
		t.Errorf("check --json of a file with problems: exit %d\n%s", r.code, r.stdout)
	}
	for _, p := range got["problems"].([]any) {
		hasKeys(t, "problem", p.(map[string]any), problemKeys)
	}
}

// oneJSONObject returns s, which must be one JSON object and nothing else.
func oneJSONObject(t *testing.T, s string) map[string]any {
	t.Helper()
	dec := json.NewDecoder(strings.NewReader(s))
	var got map[string]any
	if err := dec.Decode(&got); err != nil {
		t.Fatalf("not a JSON object: %v\n%s", err, s)
	}
	if rest, _ := io.ReadAll(dec.Buffered()); strings.TrimSpace(string(rest)) != "" || dec.More() {
		t.Fatalf("more than one JSON object:\n%s", s)
	}
	return got
}

func TestCheckSummary(t *testing.T) {
	dir := fixture(t, "failing")
	sum := filepath.Join(dir, "summary.md")
	for range 2 {
		if r := run(t, "check", "--summary", sum, "--file", filepath.Join(dir, "CLAIMS")); r.code != 1 {
			t.Fatalf("check: %+v", r)
		}
	}
	got, err := os.ReadFile(sum)
	if err != nil {
		t.Fatal(err)
	}
	block := "### soundline: FAILED: 2 of 3 checks failed\n\n| Kind | ID | Code | Message |\n| --- | --- | --- | --- |\n"
	if strings.Count(string(got), block) != 2 || !strings.Contains(string(got), "| claim | exits-1 | E-CLAIM-FAILED | ") ||
		!strings.Contains(string(got), "| limit | passes-now | E-LIMIT-PASSED | ") {
		t.Errorf("the summary after two runs:\n%s", got)
	}

	green := fixture(t, "green")
	stampAndPage(t, green)
	sum = filepath.Join(green, "summary.md")
	if r := run(t, "check", "--file", filepath.Join(green, "CLAIMS"), "--summary", sum); r.code != 0 {
		t.Fatalf("check: %+v", r)
	}
	if got, _ := os.ReadFile(sum); string(got) != "### soundline: ok: all 11 checks held; 1 assumed claim is not checked\n" {
		t.Errorf("the summary of a green run: %q", got)
	}
}

func TestCheckOnly(t *testing.T) {
	dir := fixture(t, "failing")
	file := filepath.Join(dir, "CLAIMS")
	r := run(t, "check", "--file", file, "--only", "fine")
	if r.code != 0 || finalLine(r.stdout) != "soundline: ok: 1 check held (only the entries named by --only)" {
		t.Errorf("--only fine: %+v", r)
	}
	r = run(t, "check", "--only", "fine,exits-1", "--file", file)
	if r.code != 1 || finalLine(r.stdout) != "soundline: FAILED: 1 of 2 checks failed (only the entries named by --only)" {
		t.Errorf("--only fine,exits-1: %+v", r)
	}
	r = run(t, "check", "--only", "fine", "--only", "exits-1", "--file", file)
	if r.code != 1 || finalLine(r.stdout) != "soundline: FAILED: 1 of 2 checks failed (only the entries named by --only)" {
		t.Errorf("--only twice: %+v", r)
	}
	r = run(t, "check", "--file", file, "--only", "nosuch")
	if r.code != 1 || !strings.Contains(r.stdout, "[E-UNKNOWN-ID]") {
		t.Errorf("--only nosuch: %+v", r)
	}

	// The last line counts only the assumed claims that --only names.
	green := fixture(t, "green")
	stampAndPage(t, green)
	file = filepath.Join(green, "CLAIMS")
	r = run(t, "check", "--file", file, "--only", "says-hello")
	if r.code != 0 || finalLine(r.stdout) != "soundline: ok: 1 check held (only the entries named by --only)" {
		t.Errorf("--only says-hello: %+v", r)
	}
	r = run(t, "check", "--file", file, "--only", "posix")
	if r.code != 1 || finalLine(r.stdout) != "soundline: FAILED: no check ran; 1 assumed claim is not checked (only the entries named by --only)" {
		t.Errorf("--only posix, an assumed claim: %+v", r)
	}
	j := oneJSONObject(t, run(t, "check", "--json", "--file", file, "--only", "says-hello,posix").stdout)
	if j["assumed"] != float64(1) || j["partial"] != true || j["ok"] != true {
		t.Errorf("--json --only says-hello,posix: %v", j)
	}
}

func TestCheckProblems(t *testing.T) {
	dir := fixture(t, "problems")
	file := filepath.Join(dir, "CLAIMS")
	r := run(t, "check", "--file", file)
	lines := strings.Split(strings.TrimSuffix(r.stdout, "\n"), "\n")
	if r.code != 2 || len(lines) < 2 {
		t.Fatalf("check of a file with problems: %+v", r)
	}
	for _, line := range lines[:len(lines)-1] {
		if !regexp.MustCompile(`^` + regexp.QuoteMeta(file) + `:\d+: .+ \[E-FILE-[A-Z-]+\]$`).MatchString(line) {
			t.Errorf("not a problem line: %q", line)
		}
	}
	if want := "soundline: FAILED: " + file + " has " + plural(len(lines)-1, "problem") + "; nothing was run"; lines[len(lines)-1] != want {
		t.Errorf("last line %q, want %q", lines[len(lines)-1], want)
	}
	if _, err := os.Stat(filepath.Join(dir, "ran-anyway")); err == nil {
		t.Error("check ran a command of a file with problems")
	}

	missing := filepath.Join(dir, "nosuch")
	r = run(t, "check", "--file", missing)
	if r.code != 2 || !strings.HasPrefix(r.stdout, missing+": ") || !strings.Contains(r.stdout, "[E-FILE-READ]") ||
		finalLine(r.stdout) != "soundline: FAILED: "+missing+" has 1 problem; nothing was run" {
		t.Errorf("check of a missing file: %+v", r)
	}
}

func TestLint(t *testing.T) {
	file := filepath.Join(fixture(t, "green"), "CLAIMS")
	r := run(t, "lint", "--file", file)
	if r.code != 0 || r.stdout != "soundline: lint: "+file+": 0 problems; 4 claims, 1 limit, 1 count, 1 suite and 1 skip\n" {
		t.Errorf("lint: %+v", r)
	}
	r = run(t, "lint", "--json", "--file", file)
	got := oneJSONObject(t, r.stdout)
	hasKeys(t, "lint report", got, []string{"file", "ok", "problems", "claims", "limits", "counts", "suites", "skips"})
	if r.code != 0 || got["ok"] != true || got["claims"] != float64(4) || !strings.Contains(r.stdout, `"problems": []`) {
		t.Errorf("lint --json: %+v", r)
	}

	file = filepath.Join(fixture(t, "problems"), "CLAIMS")
	r = run(t, "lint", "--file", file)
	lines := strings.Split(strings.TrimSuffix(r.stdout, "\n"), "\n")
	if want := "soundline: lint: " + file + ": " + plural(len(lines)-1, "problem"); r.code != 1 || len(lines) < 2 || lines[len(lines)-1] != want {
		t.Errorf("lint of a file with problems: %+v (want the last line %q)", r, want)
	}
	r = run(t, "lint", "--json", "--file", file)
	if got := oneJSONObject(t, r.stdout); r.code != 1 || got["ok"] != false || len(got["problems"].([]any)) != len(lines)-1 {
		t.Errorf("lint --json of a file with problems: %+v", r)
	}
}

func TestPage(t *testing.T) {
	dir := fixture(t, "green")
	file := filepath.Join(dir, "CLAIMS")
	green := filepath.Join(dir, "GREEN.md")
	r := run(t, "page", "--file", file)
	if r.code != 0 || r.stdout != "soundline: page: wrote "+green+"\n" {
		t.Fatalf("page: %+v", r)
	}
	data, _ := os.ReadFile(file)
	f, _ := claims.Parse(file, data)
	written, _ := os.ReadFile(green)
	if !bytes.Equal(written, page.Render(f)) {
		t.Error("page wrote other bytes than page.Render gives")
	}

	// A page that is current is not written again, so its time is kept.
	old := time.Date(2001, 2, 3, 4, 5, 6, 0, time.UTC)
	if err := os.Chtimes(green, old, old); err != nil {
		t.Fatal(err)
	}
	r = run(t, "page", "--file", file)
	if r.code != 0 || r.stdout != "soundline: page: "+green+" is current; nothing was written\n" {
		t.Errorf("page again: %+v", r)
	}
	if info, _ := os.Stat(green); !info.ModTime().Equal(old) {
		t.Errorf("page wrote a page that was current: its time is now %v", info.ModTime())
	}

	r = run(t, "page", "--check", "--file", file)
	if r.code != 0 || r.stdout != "soundline: page: "+green+" is current\n" {
		t.Errorf("page --check: %+v", r)
	}
	if err := os.WriteFile(green, append(written, "edited\n"...), 0o644); err != nil {
		t.Fatal(err)
	}
	r = run(t, "page", "--check", "--file", file)
	if r.code != 1 || r.stdout != "soundline: page: "+green+" is out of date; run soundline page --file "+file+"\n" {
		t.Errorf("page --check of an edited page: %+v", r)
	}
	if got, _ := os.ReadFile(green); !bytes.Equal(got, append(written, "edited\n"...)) {
		t.Error("page --check wrote the page")
	}
	remove(t, dir, "GREEN.md")
	r = run(t, "page", "--file", file, "--check")
	if r.code != 1 || !strings.Contains(r.stdout, green+" is missing; run soundline page --file") {
		t.Errorf("page --check of a missing page: %+v", r)
	}

	r = run(t, "page", "--file", file, "--out", "-")
	if r.code != 0 || r.stdout != string(written) {
		t.Errorf("page --out -: %+v", r)
	}
	other := filepath.Join(t.TempDir(), "other.md")
	r = run(t, "page", "--file", file, "--out", other)
	if got, _ := os.ReadFile(other); r.code != 0 || r.stdout != "soundline: page: wrote "+other+"\n" || !bytes.Equal(got, written) {
		t.Errorf("page --out FILE: %+v", r)
	}
	r = run(t, "page", "--file", file, "--out", other, "--check")
	if r.code != 0 {
		t.Errorf("page --out FILE --check: %+v", r)
	}
	if _, err := os.Stat(green); err == nil {
		t.Error("page --out wrote the page that CLAIMS names too")
	}

	// Without page in CLAIMS, the page goes to standard output.
	failing := filepath.Join(fixture(t, "failing"), "CLAIMS")
	r = run(t, "page", "--file", failing)
	if r.code != 0 || !strings.HasPrefix(r.stdout, "# What a green build means\n") {
		t.Errorf("page without a page key: %+v", r)
	}
	r = run(t, "page", "--file", failing, "--check")
	if r.code != 2 || r.stdout != "" || !strings.Contains(r.stderr, "--check needs a page") {
		t.Errorf("page --check without a page: %+v", r)
	}

	// Problems go to standard error, so that a page redirected to a file never holds them.
	problems := filepath.Join(fixture(t, "problems"), "CLAIMS")
	r = run(t, "page", "--file", problems)
	if r.code != 2 || r.stdout != "" || !strings.Contains(r.stderr, "; nothing was written\n") {
		t.Errorf("page of a file with problems: %+v", r)
	}
}

func TestPageWriteError(t *testing.T) {
	dir := fixture(t, "green")
	r := run(t, "page", "--file", filepath.Join(dir, "CLAIMS"), "--out", filepath.Join(dir, "no", "such", "folder.md"))
	if r.code != 2 || r.stdout != "" || !strings.HasPrefix(r.stderr, "soundline: page: cannot write ") || strings.Count(r.stderr, "\n") != 1 {
		t.Errorf("page to a folder that does not exist: %+v", r)
	}
}

func TestStamp(t *testing.T) {
	dir := fixture(t, "green")
	file := filepath.Join(dir, "CLAIMS")
	if err := os.Chmod(file, 0o600); err != nil {
		t.Fatal(err)
	}
	before, _ := os.ReadFile(file)
	r := run(t, "stamp", "--file", file, "quotes")
	sha := regexp.MustCompile(`^stamped quotes: (sha256:[0-9a-f]{64})\nStamp only after the files were read: check fails when any of them changes\.\n$`)
	m := sha.FindStringSubmatch(r.stdout)
	if r.code != 0 || r.stderr != "" || m == nil {
		t.Fatalf("stamp: %+v", r)
	}
	after, _ := os.ReadFile(file)
	if want := strings.Replace(string(before), "files: widgets.sh\n", "files: widgets.sh\ndigest: "+m[1]+"\n", 1); string(after) != want {
		t.Errorf("stamp changed more than the digest line:\n%s", after)
	}
	if info, _ := os.Stat(file); info.Mode().Perm() != 0o600 {
		t.Errorf("stamp changed the file's mode to %v", info.Mode().Perm())
	}

	// After an edit, a new stamp replaces the digest line and changes nothing else.
	if err := os.WriteFile(filepath.Join(dir, "widgets.sh"), []byte("#!/bin/sh\necho changed\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	r = run(t, "stamp", "quotes", "--file", file)
	m2 := sha.FindStringSubmatch(r.stdout)
	if r.code != 0 || m2 == nil || m2[1] == m[1] {
		t.Fatalf("stamp after an edit: %+v", r)
	}
	again, _ := os.ReadFile(file)
	if want := strings.Replace(string(after), m[1], m2[1], 1); string(again) != want {
		t.Errorf("the second stamp changed more than the digest:\n%s", again)
	}

	// Stamping what is stamped already leaves the file as it is.
	info, _ := os.Stat(file)
	old := info.ModTime().Add(-time.Hour)
	_ = os.Chtimes(file, old, old)
	if r := run(t, "stamp", "--file", file, "quotes", "quotes"); r.code != 0 || strings.Count(r.stdout, "stamped quotes: ") != 1 {
		t.Errorf("stamp quotes quotes: %+v", r)
	}
	if info, _ := os.Stat(file); !info.ModTime().Equal(old) {
		t.Error("stamp wrote a file it did not change")
	}

	// A missing file: nothing is written, and the exit status is 1.
	remove(t, dir, "widgets.sh")
	r = run(t, "stamp", "--file", file, "quotes")
	if now, _ := os.ReadFile(file); r.code != 1 || r.stdout != "" || !strings.Contains(r.stderr, "widgets.sh") || !bytes.Equal(now, again) {
		t.Errorf("stamp with a missing file: %+v", r)
	}
}

func TestList(t *testing.T) {
	file := filepath.Join(fixture(t, "green"), "CLAIMS")
	r := run(t, "list", "--file", file)
	if r.code != 0 || r.stderr != "" {
		t.Fatalf("list: %+v", r)
	}
	lines := strings.Split(strings.TrimSuffix(r.stdout, "\n"), "\n")
	want := [][]string{
		{"claim", "says-hello", "tested", "The"},
		{"claim", "quotes", "read", "The"},
		{"claim", "why-shell", "argued", "A"},
		{"claim", "posix", "assumed", "/bin/sh"},
		{"limit", "no-tabs", "The"},
		{"count", "widgets", "The"},
		{"suite", "tests", "lines", "printf"},
		{"skip", "test_printer", "It"},
	}
	if len(lines) != len(want) {
		t.Fatalf("list printed %d lines, want %d:\n%s", len(lines), len(want), r.stdout)
	}
	for i, w := range want {
		if got := strings.Fields(lines[i]); len(got) < len(w) || strings.Join(got[:len(w)], " ") != strings.Join(w, " ") {
			t.Errorf("line %d: %q, want it to start with %q", i+1, lines[i], strings.Join(w, " "))
		}
	}
	if !strings.HasSuffix(lines[0], "The tool says hello.") {
		t.Errorf("the says text is not last: %q", lines[0])
	}

	r = run(t, "list", "--json", "--file", file)
	var entries []map[string]any
	if err := json.Unmarshal([]byte(r.stdout), &entries); err != nil || r.code != 0 {
		t.Fatalf("list --json: %v\n%+v", err, r)
	}
	keys := []string{"kind", "id", "line", "level", "format", "says", "because", "optional", "run", "run_line",
		"passes_with", "fails_with", "exit", "files", "digest", "by", "argument", "in", "report", "note"}
	for _, e := range entries {
		hasKeys(t, "entry", e, keys)
	}
	if len(entries) != 8 || entries[0]["id"] != "says-hello" || entries[2]["argument"] != "README.md#why-a-shell-script" {
		t.Errorf("list --json:\n%s", r.stdout)
	}
	if !strings.Contains(r.stdout, `"passes_with": []`) {
		t.Error("an empty list is not written as []")
	}
}

// TestRunsNothing: lint, page, list and stamp run no command. Every command in the fixture
// leaves a file named ran-*; check shows that they do.
func TestRunsNothing(t *testing.T) {
	dir := fixture(t, "runs-nothing")
	file := filepath.Join(dir, "CLAIMS")
	// init reads the Makefile to choose its command, and must not run it.
	writeFile(t, filepath.Join(dir, "Makefile"), "test:\n\ttouch ran-make\n")
	initFile := filepath.Join(dir, "init.claims")
	for _, a := range [][]string{
		{"lint", "--file", file}, {"lint", "--json", "--file", file},
		{"page", "--file", file}, {"page", "--check", "--file", file}, {"page", "--out", "-", "--file", file},
		{"list", "--file", file}, {"list", "--json", "--file", file},
		{"stamp", "--file", file, "read"},
		{"init", "--file", initFile},
		{"version"}, {"--version"},
	} {
		r := run(t, a...)
		if r.code != 0 {
			t.Errorf("%v: %+v", a, r)
		}
	}
	if !strings.Contains(readFile(t, initFile), "run: make test\n") {
		t.Fatalf("init did not choose make test:\n%s", readFile(t, initFile))
	}
	ran, _ := filepath.Glob(filepath.Join(dir, "ran-*"))
	if len(ran) > 0 {
		t.Fatalf("lint, page, list, stamp, init or version ran a command: %v", ran)
	}

	// The same commands do run under check, so the files above would have shown.
	run(t, "check", "--file", file)
	if ran, _ := filepath.Glob(filepath.Join(dir, "ran-*")); len(ran) < 4 {
		t.Errorf("check left %v; the fixture's commands do not leave the files this test looks for", ran)
	}
	if _, err := exec.LookPath("make"); err == nil {
		run(t, "check", "--file", initFile)
		if _, err := os.Stat(filepath.Join(dir, "ran-make")); err != nil {
			t.Errorf("check of the file init wrote did not run make test: %v", err)
		}
	}
}

// TestPageRefusesLinks: page writes only inside the folder of CLAIMS. It refuses a page that is a
// symbolic link, wherever the link points, and a page whose folder, with links resolved, is not
// inside the folder of CLAIMS, with links resolved. A path typed on the command line is the
// user's, and is followed.
func TestPageRefusesLinks(t *testing.T) {
	// setup makes TOP/repo/CLAIMS, whose page is page, and TOP/outside.md.
	setup := func(t *testing.T, page string) (top, repo string) {
		t.Helper()
		top = t.TempDir()
		repo = filepath.Join(top, "repo")
		mkdir(t, repo)
		writeFile(t, filepath.Join(repo, "CLAIMS"), "format: 1\npage: "+page+"\n\n== claim given\nsays: The machine has a clock.\nlevel: assumed\n")
		writeFile(t, filepath.Join(top, "outside.md"), "not a page\n")
		return top, repo
	}
	refused := func(t *testing.T, r result, why string) {
		t.Helper()
		if r.code != 2 || r.stdout != "" || !strings.HasPrefix(r.stderr, "soundline: page: ") ||
			strings.Count(r.stderr, "\n") != 1 || !strings.Contains(r.stderr, why) {
			t.Errorf("want one line on stderr that says %q, and exit 2; got %+v", why, r)
		}
	}

	t.Run("a link to a file outside", func(t *testing.T) {
		top, repo := setup(t, "GREEN.md")
		symlink(t, "../outside.md", filepath.Join(repo, "GREEN.md"))
		for _, args := range [][]string{{"page"}, {"page", "--check"}} {
			refused(t, run(t, append(args, "--file", filepath.Join(repo, "CLAIMS"))...), "is a symbolic link")
		}
		if got := readFile(t, filepath.Join(top, "outside.md")); got != "not a page\n" {
			t.Errorf("page wrote through the link: %q", got)
		}
	})

	t.Run("a link to a file inside", func(t *testing.T) {
		_, repo := setup(t, "GREEN.md")
		writeFile(t, filepath.Join(repo, "real.md"), "old\n")
		symlink(t, "real.md", filepath.Join(repo, "GREEN.md"))
		refused(t, run(t, "page", "--file", filepath.Join(repo, "CLAIMS")), "is a symbolic link")
		if got := readFile(t, filepath.Join(repo, "real.md")); got != "old\n" {
			t.Errorf("page wrote through the link: %q", got)
		}
	})

	t.Run("a folder that is a link to outside", func(t *testing.T) {
		top, repo := setup(t, "docs/GREEN.md")
		mkdir(t, filepath.Join(top, "elsewhere"))
		symlink(t, "../elsewhere", filepath.Join(repo, "docs"))
		for _, args := range [][]string{{"page"}, {"page", "--check"}} {
			refused(t, run(t, append(args, "--file", filepath.Join(repo, "CLAIMS"))...), "outside the folder of")
		}
		if _, err := os.Lstat(filepath.Join(top, "elsewhere", "GREEN.md")); err == nil {
			t.Error("page wrote outside the folder of CLAIMS")
		}
	})

	t.Run("a folder below a link to outside", func(t *testing.T) {
		top, repo := setup(t, "docs/site/GREEN.md")
		mkdir(t, filepath.Join(top, "elsewhere", "site"))
		symlink(t, "../elsewhere", filepath.Join(repo, "docs"))
		refused(t, run(t, "page", "--file", filepath.Join(repo, "CLAIMS")), "outside the folder of")
		if _, err := os.Lstat(filepath.Join(top, "elsewhere", "site", "GREEN.md")); err == nil {
			t.Error("page wrote outside the folder of CLAIMS")
		}
	})

	t.Run("a folder that is a link to inside", func(t *testing.T) {
		_, repo := setup(t, "docs/GREEN.md")
		mkdir(t, filepath.Join(repo, "site"))
		symlink(t, "site", filepath.Join(repo, "docs"))
		if r := run(t, "page", "--file", filepath.Join(repo, "CLAIMS")); r.code != 0 {
			t.Fatalf("page: %+v", r)
		}
		if got := readFile(t, filepath.Join(repo, "site", "GREEN.md")); !strings.HasPrefix(got, "# What a green build means\n") {
			t.Errorf("the page: %q", got)
		}
	})

	t.Run("from the folder of CLAIMS, a folder that is a link by its full path to inside", func(t *testing.T) {
		_, repo := setup(t, "docs/GREEN.md")
		mkdir(t, filepath.Join(repo, "site"))
		symlink(t, filepath.Join(repo, "site"), filepath.Join(repo, "docs"))
		t.Chdir(repo)
		if r := run(t, "page"); r.code != 0 || r.stdout != "soundline: page: wrote "+filepath.Join("docs", "GREEN.md")+"\n" {
			t.Fatalf("page: %+v", r)
		}
		if got := readFile(t, filepath.Join(repo, "site", "GREEN.md")); !strings.HasPrefix(got, "# What a green build means\n") {
			t.Errorf("the page: %q", got)
		}
	})

	t.Run("from the folder of CLAIMS, a folder that is a link by its full path to outside", func(t *testing.T) {
		top, repo := setup(t, "docs/GREEN.md")
		mkdir(t, filepath.Join(top, "elsewhere"))
		symlink(t, filepath.Join(top, "elsewhere"), filepath.Join(repo, "docs"))
		t.Chdir(repo)
		refused(t, run(t, "page"), "outside the folder of")
		if _, err := os.Lstat(filepath.Join(top, "elsewhere", "GREEN.md")); err == nil {
			t.Error("page wrote outside the folder of CLAIMS")
		}
	})

	t.Run("CLAIMS reached through a link to its folder", func(t *testing.T) {
		top, repo := setup(t, "GREEN.md")
		symlink(t, "repo", filepath.Join(top, "via"))
		if r := run(t, "page", "--file", filepath.Join(top, "via", "CLAIMS")); r.code != 0 {
			t.Fatalf("page: %+v", r)
		}
		if got := readFile(t, filepath.Join(repo, "GREEN.md")); !strings.HasPrefix(got, "# What a green build means\n") {
			t.Errorf("the page: %q", got)
		}
	})

	t.Run("--out is the user's, and is followed", func(t *testing.T) {
		top, repo := setup(t, "GREEN.md")
		symlink(t, "../outside.md", filepath.Join(repo, "mine.md"))
		if r := run(t, "page", "--file", filepath.Join(repo, "CLAIMS"), "--out", filepath.Join(repo, "mine.md")); r.code != 0 {
			t.Fatalf("page --out: %+v", r)
		}
		if got := readFile(t, filepath.Join(top, "outside.md")); !strings.HasPrefix(got, "# What a green build means\n") {
			t.Errorf("page --out did not write through the link the user named: %q", got)
		}
	})
}

func mkdir(t *testing.T, dir string) {
	t.Helper()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
}

func writeFile(t *testing.T, path, data string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(data), 0o644); err != nil {
		t.Fatal(err)
	}
}

func readFile(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func symlink(t *testing.T, target, link string) {
	t.Helper()
	if err := os.Symlink(target, link); err != nil {
		t.Fatal(err)
	}
}
