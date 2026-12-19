package check

import (
	"testing"
	"time"

	"github.com/ravistakumar/soundline/internal/claims"
)

// TestCountCommand covers what a count's command must do: exit 0 and print one whole number.
func TestCountCommand(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, "README.md", "The package has 42 tests.\n")
	tests := []struct {
		name    string
		script  string
		timeout time.Duration
		code    string
		says    []string
	}{
		{"not a number", "echo forty-two", 0, CodeCountOutput, []string{`printed "forty-two"`, "not one whole number"}},
		{"a decimal", "echo 83.4", 0, CodeCountOutput, []string{`printed "83.4"`}},
		{"commas", "echo 1,234", 0, CodeCountOutput, []string{`printed "1,234"`}},
		{"two numbers", "echo 41; echo 42", 0, CodeCountOutput, []string{"not one whole number"}},
		{"a negative number", "echo -42", 0, CodeCountOutput, []string{`printed "-42"`}},
		{"nothing", "true", 0, CodeCountOutput, []string{"printed nothing"}},
		{"fails", "echo 42; exit 1", 0, CodeCountOutput, []string{"exited 1"}},
		{"stopped by a signal", "echo 42; kill -KILL $$", 0, CodeCountOutput, []string{"signal SIGKILL"}},
		{"not found", "soundline-test-no-such-command", 0, CodeCannotRun, []string{"127"}},
		{"timeout", "sleep 30", 300 * time.Millisecond, CodeTimeout, []string{"300ms"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			e := count("tests", tt.script, in("README.md", "{} tests"))
			e.Timeout = tt.timeout
			r := only(t, check(t, newFile(dir, e)))
			wantResult(t, r, tt.code, tt.says...)
			if r.Where != "CLAIMS:13" {
				t.Errorf("where %q, want the run key's line", r.Where)
			}
		})
	}
}

// TestCountPlaces covers the numbers in the documents.
func TestCountPlaces(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, "README.md", "# wordcount\n\nThe package has 42 tests.\n")
	write(t, dir, "docs/wrapped.md", "The package has\n42\n    tests, in\nall.\n")
	write(t, dir, "docs/big.md", "There are 1,234 tests here.\n")
	write(t, dir, "docs/stale.md", "Line one.\nThe package has 41 tests.\nAnd 42 tests later.\n")
	write(t, dir, "docs/huge.md", "There are 18,446,744,073,709,551,616 tests.\n") // 1<<64
	tests := []struct {
		name   string
		script string
		in     []claims.Place
		code   string
		says   string
		where  string
		detail string
	}{
		{name: "matches", script: "echo 42", in: []claims.Place{in("README.md", "{} tests")},
			says: "README.md says 42, as the command prints", where: "CLAIMS:13"},
		{name: "spaces and line breaks around the number", script: `printf '  42 \n\n'`,
			in: []claims.Place{in("README.md", "{} tests")}, says: "README.md says 42"},
		{name: "standard error is not read", script: "echo 42; echo 'warning: slow disk' >&2",
			in: []claims.Place{in("README.md", "{} tests")}, says: "README.md says 42"},
		{name: "a sentence that wraps", script: "echo 42", in: []claims.Place{in("docs/wrapped.md", "has {} tests, in all")},
			says: "docs/wrapped.md says 42"},
		{name: "commas in the document", script: "echo 1234", in: []claims.Place{in("docs/big.md", "{} tests")},
			says: "docs/big.md says 1234"},
		{name: "several places", script: "echo 42",
			in:   []claims.Place{in("README.md", "{} tests"), in("docs/wrapped.md", "{} tests")},
			says: "2 places say 42, as the command prints"},
		{name: "leading zeros", script: "echo 0042", in: []claims.Place{in("README.md", "{} tests")},
			says: "README.md says 42, as the command prints"},
		{name: "a number past 64 bits", script: "echo 18446744073709551616", in: []claims.Place{in("docs/huge.md", "{} tests")},
			says: "docs/huge.md says 18446744073709551616, as the command prints"},
		{name: "numbers past 64 bits are compared exactly", script: "echo 18446744073709551615",
			in: []claims.Place{in("docs/huge.md", "{} tests")}, code: CodeCountMismatch,
			says: "docs/huge.md:1 says 18,446,744,073,709,551,616, but the command prints 18446744073709551615"},
		{name: "mismatch", script: "echo 43", in: []claims.Place{in("README.md", "{} tests")},
			code: CodeCountMismatch, says: "README.md:3 says 42, but the command prints 43", where: "README.md:3",
			detail: "README.md:3: says 42, but the command prints 43"},
		{name: "every number found must equal", script: "echo 42", in: []claims.Place{in("docs/stale.md", "{} tests")},
			code: CodeCountMismatch, says: "docs/stale.md:2 says 41", where: "docs/stale.md:2",
			detail: "docs/stale.md:2: says 41, but the command prints 42"},
		{name: "document missing", script: "echo 42", in: []claims.Place{in("MISSING.md", "{} tests")},
			code: CodeCountMissing, says: "MISSING.md does not exist", where: "CLAIMS:14",
			detail: "CLAIMS:14: MISSING.md does not exist"},
		{name: "text missing", script: "echo 42", in: []claims.Place{in("README.md", "{} test functions")},
			code: CodeCountMissing, says: `"{} test functions" does not occur in README.md`, where: "CLAIMS:14"},
		{name: "first problem gives the code, every problem is listed", script: "echo 42",
			in:   []claims.Place{in("README.md", "{} tests"), in("README.md", "{} benchmarks"), in("docs/stale.md", "{} tests")},
			code: CodeCountMissing, says: `"{} benchmarks" does not occur in README.md`, where: "CLAIMS:15",
			detail: "CLAIMS:15: \"{} benchmarks\" does not occur in README.md\ndocs/stale.md:2: says 41, but the command prints 42"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := only(t, check(t, newFile(dir, count("tests", tt.script, tt.in...))))
			wantResult(t, r, tt.code, tt.says)
			if tt.where != "" && r.Where != tt.where {
				t.Errorf("where %q, want %q", r.Where, tt.where)
			}
			if tt.code != "" && r.Detail != tt.detail && tt.detail != "" {
				t.Errorf("detail:\n%s\nwant:\n%s", r.Detail, tt.detail)
			}
		})
	}
}
