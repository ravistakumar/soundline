package check

import (
	"strings"
	"testing"
	"time"
)

// TestLimitCannotDisappear checks promise P2: a limit whose case passes fails the build, and so
// does a case that fails for another reason than the one the limit names.
func TestLimitCannotDisappear(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, "not-executable.sh", "#!/bin/sh\nexit 1\n")
	tests := []struct {
		name      string
		script    string
		exit      int
		failsWith []string
		timeout   time.Duration
		code      string
		says      []string
		detail    string
	}{
		{name: "still fails", script: "echo 'tabs are not separators'; exit 1",
			failsWith: []string{"tabs are not separators"}, says: []string{`still fails, with "tabs are not separators"`}},
		{name: "still fails with its exit status", script: "echo 'no such flag' >&2; exit 2", exit: 2,
			failsWith: []string{"no such flag"}, says: []string{`still fails, with "no such flag"`}},
		{name: "exit may be above 125 when set", script: "echo 'out of memory'; exit 137", exit: 137,
			failsWith: []string{"out of memory"}},
		{name: "every text must occur", script: "echo 'first reason'; echo 'second reason' >&2; exit 1",
			failsWith: []string{"first reason", "second reason"}},
		{name: "case passes", script: "echo 'tabs are separators now'", failsWith: []string{"tabs are not separators"},
			code: CodeLimitPassed, says: []string{"the case passed", "the limit no longer holds", "delete the limit and its case"}},
		{name: "case passes and prints the text", script: "echo 'tabs are not separators'; exit 0",
			failsWith: []string{"tabs are not separators"}, code: CodeLimitPassed},
		{name: "output lacks the text", script: "echo 'panic: index out of range'; exit 1",
			failsWith: []string{"tabs are not separators"}, code: CodeLimitReason,
			says: []string{`"tabs are not separators"`}, detail: "panic: index out of range"},
		{name: "output lacks one of the texts", script: "echo 'first reason'; exit 1",
			failsWith: []string{"first reason", "second reason"}, code: CodeLimitReason, says: []string{`"second reason"`}},
		{name: "wrong exit status", script: "echo 'tabs are not separators'; exit 1", exit: 3,
			failsWith: []string{"tabs are not separators"}, code: CodeLimitReason, says: []string{"exited 1, not 3"}},
		{name: "status above 125 by default", script: "echo 'tabs are not separators'; exit 130",
			failsWith: []string{"tabs are not separators"}, code: CodeLimitReason, says: []string{"exited 130", "1 to 125"}},
		{name: "not found", script: "soundline-test-no-such-command", failsWith: []string{"not found"},
			code: CodeCannotRun, says: []string{"127"}},
		{name: "not executable", script: "./not-executable.sh", failsWith: []string{"denied"},
			code: CodeCannotRun, says: []string{"126"}},
		{name: "stopped by a signal", script: "echo 'tabs are not separators'; kill -KILL $$",
			failsWith: []string{"tabs are not separators"}, code: CodeLimitReason, says: []string{"signal SIGKILL"}},
		{name: "timeout", script: "echo 'tabs are not separators'; sleep 30", timeout: 300 * time.Millisecond,
			failsWith: []string{"tabs are not separators"}, code: CodeTimeout, says: []string{"300ms"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			e := limit("tabs", "A tab does not separate words.", tt.script, tt.exit, tt.failsWith...)
			e.Timeout = tt.timeout
			r := only(t, check(t, newFile(dir, e)))
			wantResult(t, r, tt.code, tt.says...)
			if r.Kind != "limit" || r.ID != "tabs" || r.Where != "CLAIMS:13" {
				t.Errorf("kind %q, ID %q, where %q; want limit, tabs, CLAIMS:13", r.Kind, r.ID, r.Where)
			}
			switch {
			case tt.code == CodeLimitPassed && r.Detail != "":
				t.Errorf("detail %q, want none for a case that passed", r.Detail)
			case tt.detail != "" && !strings.Contains(r.Detail, tt.detail):
				t.Errorf("detail %q lacks %q", r.Detail, tt.detail)
			}
		})
	}
}
