package cli

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"runtime/debug"
)

// initHead starts every CLAIMS file that init writes.
const initHead = `# What this repository claims, and how each claim is checked. The format:
# https://github.com/ravistakumar/soundline/blob/main/docs/format.md
format: 1
page: GREEN.md

== claim tests-pass
says: The tests pass.
level: tested
`

// makeTest matches a Makefile line that starts a rule for the target test.
var makeTest = regexp.MustCompile(`(?m)^test[ \t]*::?(?:[^=:]|$)`)

// initCmd writes a first CLAIMS file, never over an existing one, and runs nothing.
// Exit: 0 written; 2 the file exists, the command line is wrong, or the file could not be written.
func initCmd(e *env, args []string) int {
	flags := newFlags("init")
	file := flags.String("file", defaultFile, "write the new CLAIMS file at `PATH`")
	ops, code, done := e.parseOrRefuse("init", flags, args)
	if done {
		return code
	}
	if code, done := e.noOperands("init", ops); done {
		return code
	}
	content, wrote, found := initContent(filepath.Dir(*file))
	// O_EXCL refuses a file that exists, even a link to nothing, at the moment of writing.
	w, err := os.OpenFile(*file, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if errors.Is(err, fs.ErrExist) {
		return e.usage("init", "%s exists, and init never writes over a file; edit it, or name a new file with --file", *file)
	}
	if err != nil {
		return e.fail("init: cannot write %s: %v", *file, cause(err))
	}
	_, err = w.WriteString(content)
	if cerr := w.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		return e.fail("init: cannot write %s: %v", *file, cause(err))
	}
	fmt.Fprintf(e.stdout, "soundline: init: wrote %s: %s\n", *file, wrote)
	first := ""
	if !found {
		first = fmt.Sprintf("put your test command in %s, then ", *file)
	}
	fmt.Fprintf(e.stdout, "next: %ssoundline page%s, then soundline check%s\n", first, fileFlag(*file), fileFlag(*file))
	return exitOK
}

// initContent returns the CLAIMS file init writes for the project in dir, what it holds in a few
// words, and whether a test command was found. The claim's command is the project's usual way to
// run its tests, or exit 1 when none was found.
func initContent(dir string) (content, wrote string, found bool) {
	switch {
	case isFile(filepath.Join(dir, "go.mod")):
		return initHead + "run: go test ./...\n\n== suite go\nrun: go test -json ./...\nformat: go-test-json\n",
			"the claim tests-pass (go test ./...) and the suite go (go test -json ./...)", true
	case isFile(filepath.Join(dir, "package.json")):
		return initHead + "run: npm test\n", "the claim tests-pass (npm test)", true
	case hasTestTarget(dir):
		return initHead + "run: make test\n", "the claim tests-pass (make test)", true
	}
	return initHead + "# Replace exit 1 with the command that runs the tests.\nrun: exit 1\n",
		"the claim tests-pass, whose command is exit 1: replace it with the command that runs the tests", false
}

// hasTestTarget reports whether the makefile that make reads in dir has a rule for test.
func hasTestTarget(dir string) bool {
	for _, name := range []string{"GNUmakefile", "makefile", "Makefile"} {
		data, err := os.ReadFile(filepath.Join(dir, name))
		if err == nil {
			return makeTest.Match(data)
		}
	}
	return false
}

func isFile(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.Mode().IsRegular()
}

// versionCmd prints the module version from the build information, or dev. Exit: 0; 2 when given
// an operand or a flag.
func versionCmd(e *env, args []string) int {
	flags := newFlags("version")
	ops, code, done := e.parseOrRefuse("version", flags, args)
	if done {
		return code
	}
	if len(ops) > 0 {
		return e.usage("version", "version takes no operand, but got %s", shown(ops[0]))
	}
	v := "dev"
	if bi, ok := debug.ReadBuildInfo(); ok && bi.Main.Version != "" && bi.Main.Version != "(devel)" {
		v = bi.Main.Version
	}
	fmt.Fprintln(e.stdout, "soundline "+v)
	return exitOK
}
