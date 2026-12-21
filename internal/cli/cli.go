// Package cli is soundline's command line: the commands, their flags, what they print and their
// exit statuses.
package cli

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/ravistakumar/soundline/internal/claims"
)

// Exit statuses. Each command's comment says which of them it uses.
const (
	exitOK = 0
	// A check failed; lint found problems or could not read CLAIMS; the page is stale; a file to
	// stamp is missing.
	exitFailed = 1
	// The command line is wrong; for every command but lint, CLAIMS has problems or cannot be read;
	// another file could not be read or written; check was stopped.
	exitUsage = 2
)

// defaultFile is the CLAIMS file the commands read when --file is not given.
const defaultFile = "CLAIMS"

// env is where a command writes.
type env struct {
	stdout, stderr io.Writer
}

type command struct {
	name  string
	usage string // the flags and operands, after "soundline NAME"
	about string // what it does and its exit statuses, in a sentence or two
	run   func(e *env, args []string) int
}

var commands []command

func init() {
	commands = []command{
		{"check", "[--file PATH] [--only ID,...] [--json] [--summary PATH]",
			"Run every check. Exit 0 when every check held, 1 when one failed, 2 when CLAIMS has problems, the command line is wrong, or check was stopped.", checkCmd},
		{"lint", "[--file PATH] [--json]",
			"Report every problem in the file, and run nothing. Exit 0 when it has none, 1 when it has any.", lintCmd},
		{"page", "[--file PATH] [--out PATH] [--check]",
			"Write the page that says what a green build means, from CLAIMS alone: to --out, else to the file's page, else to standard output. With --check, write nothing, and exit 1 when the page is missing or out of date.", pageCmd},
		{"list", "[--file PATH] [--json]",
			"List the entries: kind, ID, level or format, and what each says.", listCmd},
		{"stamp", "[--file PATH] ID...",
			"Record the digest of the files of each read claim named, once a person has read them: check fails when any of them changes. Exit 1 when a file is missing.", stampCmd},
		{"init", "[--file PATH]",
			"Write a first CLAIMS file, never over an existing one.", initCmd},
		{"version", "", "Print the version.", versionCmd},
		{"help", "[COMMAND]", "Print this help, or a command's.", helpCmd},
	}
}

// Main runs the command line args (without the program's name) and returns the exit status.
func Main(args []string, stdout, stderr io.Writer) int {
	e := &env{stdout: stdout, stderr: stderr}
	if len(args) == 0 {
		fmt.Fprintln(stderr, "soundline: name a command, such as soundline check; run soundline help for the list")
		return exitUsage
	}
	switch args[0] {
	case "-h", "-help", "--help":
		return helpCmd(e, args[1:])
	case "-version", "--version":
		return versionCmd(e, args[1:])
	}
	for _, c := range commands {
		if c.name == args[0] {
			return c.run(e, args[1:])
		}
	}
	fmt.Fprintf(stderr, "soundline: %s is not a command; run soundline help\n", shown(args[0]))
	return exitUsage
}

// helpCmd prints the help, or one command's. Exit: 0; 2 when COMMAND is not a command.
func helpCmd(e *env, args []string) int {
	switch len(args) {
	case 0:
		writeHelp(e.stdout)
		return exitOK
	case 1:
		switch args[0] {
		case "-h", "-help", "--help":
			writeHelp(e.stdout)
			return exitOK
		case "help":
			e.commandHelp("help", newFlags("help"))
			return exitOK
		}
		for _, c := range commands {
			if c.name == args[0] {
				return c.run(e, []string{"-h"})
			}
		}
		return e.usage("help", "%s is not a command; run soundline help", shown(args[0]))
	}
	return e.usage("help", "name one command, as in soundline help check")
}

func writeHelp(w io.Writer) {
	fmt.Fprint(w, wrap("soundline checks the claims a repository makes in its CLAIMS file: every claim's command passes, every stated limit still fails for the named reason, every number in the documents equals what its command prints, and every skipped test has a reason. It also writes the page that says what a green build means.", ""))
	fmt.Fprint(w, "\n\nUsage:\n")
	for _, c := range commands {
		fmt.Fprintf(w, "  %s\n%s\n", strings.TrimSpace("soundline "+c.name+" "+c.usage), wrap(c.about, "      "))
	}
	fmt.Fprint(w, "\n"+wrap("--file defaults to CLAIMS in the current folder. Flags may come before or after operands. Only check runs the commands in CLAIMS. Exit status 2 means that a command could not do its work: for example, the command line is wrong, a file could not be written, check was interrupted, or CLAIMS has problems or cannot be read. Only lint exits 1 when CLAIMS has problems or cannot be read.", "")+"\n")
	fmt.Fprint(w, "\nThe format: https://github.com/ravistakumar/soundline/blob/main/docs/format.md\n")
}

// commandHelp prints the help of command name, whose flags are fs.
func (e *env) commandHelp(name string, fs *flag.FlagSet) {
	for _, c := range commands {
		if c.name == name {
			fmt.Fprintf(e.stdout, "%s\n%s\n", strings.TrimSpace("soundline "+c.name+" "+c.usage), wrap(c.about, "    "))
		}
	}
	var lines [][2]string
	width := 0
	fs.VisitAll(func(f *flag.Flag) {
		arg, usage := flag.UnquoteUsage(f)
		left := "--" + f.Name
		if arg != "" {
			left += " " + arg
		}
		if f.DefValue != "" && f.DefValue != "false" {
			usage += " (default " + f.DefValue + ")"
		}
		lines = append(lines, [2]string{left, usage})
		width = max(width, len(left))
	})
	if len(lines) > 0 {
		fmt.Fprintln(e.stdout)
	}
	for _, l := range lines {
		fmt.Fprintf(e.stdout, "  %-*s  %s\n", width, l[0], l[1])
	}
}

// wrap breaks s into lines of at most 100 characters at spaces, each starting with indent.
func wrap(s, indent string) string {
	var lines []string
	line := ""
	for _, w := range strings.Fields(s) {
		if line != "" && len(indent)+len(line)+1+len(w) > 100 {
			lines = append(lines, indent+line)
			line = ""
		}
		if line != "" {
			line += " "
		}
		line += w
	}
	return strings.Join(append(lines, indent+line), "\n")
}

// usage writes a refusal of the command line for command name and returns exitUsage. Like every
// error line, it starts with "soundline: ".
func (e *env) usage(name, format string, args ...any) int {
	fmt.Fprintf(e.stderr, "soundline: %s: %s\n", name, fmt.Sprintf(format, args...))
	return exitUsage
}

// fail writes an error that is neither a result nor a problem (a file that cannot be written, and
// so on) and returns exitUsage.
func (e *env) fail(format string, args ...any) int {
	fmt.Fprintf(e.stderr, "soundline: %s\n", fmt.Sprintf(format, args...))
	return exitUsage
}

// newFlags returns a flag set for command name that prints nothing itself.
func newFlags(name string) *flag.FlagSet {
	fs := flag.NewFlagSet(name, flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	fs.Usage = func() {}
	return fs
}

// parse parses args with fs and returns the operands, which may come before, between and after
// the flags. A "--" where a flag could stand ends the flags; a flag's value may be "--".
func parse(fs *flag.FlagSet, args []string) ([]string, error) {
	args, after := splitAtEnd(fs, args)
	var ops []string
	for {
		if err := fs.Parse(args); err != nil {
			return nil, err
		}
		rest := fs.Args()
		if len(rest) == 0 {
			return append(ops, after...), nil
		}
		ops, args = append(ops, rest[0]), rest[1:]
	}
}

// splitAtEnd splits args at the "--" that ends the flags, skipping the value of each flag that
// takes one, and drops that "--".
func splitAtEnd(fs *flag.FlagSet, args []string) (flags, after []string) {
	for i := 0; i < len(args); i++ {
		a := args[i]
		if a == "--" {
			return args[:i], args[i+1:]
		}
		if len(a) < 2 || a[0] != '-' || strings.Contains(a, "=") {
			continue
		}
		f := fs.Lookup(strings.TrimLeft(a, "-"))
		if f == nil {
			continue
		}
		if b, ok := f.Value.(interface{ IsBoolFlag() bool }); ok && b.IsBoolFlag() {
			continue
		}
		i++ // the flag's value
	}
	return args, nil
}

// parseOrRefuse parses args for command name. When done is true, the command must return code at
// once: its help was printed, or the command line was wrong.
func (e *env) parseOrRefuse(name string, fs *flag.FlagSet, args []string) (ops []string, code int, done bool) {
	ops, err := parse(fs, args)
	switch {
	case err == nil:
		return ops, 0, false
	case errors.Is(err, flag.ErrHelp):
		e.commandHelp(name, fs)
		return nil, exitOK, true
	}
	msg := err.Error()
	if f, ok := strings.CutPrefix(msg, "flag provided but not defined: "); ok {
		return nil, e.usage(name, "%s is not a flag of %s; run soundline help %s", "--"+strings.TrimLeft(f, "-"), name, name), true
	}
	if f, ok := strings.CutPrefix(msg, "flag needs an argument: "); ok {
		return nil, e.usage(name, "give %s a value; run soundline help %s", "--"+strings.TrimLeft(f, "-"), name), true
	}
	return nil, e.usage(name, "%s; run soundline help %s", msg, name), true
}

// noOperands refuses the operands of a command that takes none.
func (e *env) noOperands(name string, ops []string) (int, bool) {
	if len(ops) == 0 {
		return 0, false
	}
	return e.usage(name, "%s takes no operand, but got %s; name the CLAIMS file with --file", name, shown(ops[0])), true
}

// isSet reports whether the flag name was given on the command line.
func isSet(fs *flag.FlagSet, name string) bool {
	found := false
	fs.Visit(func(f *flag.Flag) {
		if f.Name == name {
			found = true
		}
	})
	return found
}

// idList is the value of --only: IDs separated by commas, and the flag may be given more than once.
type idList []string

func (l *idList) String() string { return strings.Join(*l, ",") }

func (l *idList) Set(s string) error {
	for _, id := range strings.Split(s, ",") {
		if id = strings.TrimSpace(id); id != "" {
			*l = append(*l, id)
		}
	}
	return nil
}

// writeProblem writes one problem of the CLAIMS file at path: "PATH:LINE: MESSAGE [CODE]", or
// "PATH: MESSAGE [CODE]" for a problem of the whole file.
func writeProblem(w io.Writer, path string, p claims.Problem) {
	if p.Line > 0 {
		fmt.Fprintf(w, "%s:%d: %s [%s]\n", path, p.Line, p.Message, p.Code)
		return
	}
	fmt.Fprintf(w, "%s: %s [%s]\n", path, p.Message, p.Code)
}

// problemsLine is the last line when the CLAIMS file at path has n problems.
func problemsLine(path string, n int, notDone string) string {
	return fmt.Sprintf("soundline: FAILED: %s has %s; %s", path, plural(n, "problem"), notDone)
}

// load reads and parses the CLAIMS file at path. When it has problems, load writes them to w with
// a last line that says what was not done, and returns nil.
func load(w io.Writer, path, notDone string) *claims.File {
	f, problems := loadFile(path)
	if len(problems) == 0 {
		return f
	}
	for _, p := range problems {
		writeProblem(w, path, p)
	}
	fmt.Fprintln(w, problemsLine(path, max(len(problems), 1), notDone))
	return nil
}

func writeJSON(w io.Writer, v any) {
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	_ = enc.Encode(v)
}

type jsonProblem struct {
	Line    int    `json:"line"`
	Code    string `json:"code"`
	Message string `json:"message"`
}

func jsonProblems(ps []claims.Problem) []jsonProblem {
	out := make([]jsonProblem, 0, len(ps))
	for _, p := range ps {
		out = append(out, jsonProblem{p.Line, p.Code, p.Message})
	}
	return out
}

// cause returns the reason of err without the operation and the path that *fs.PathError adds, for
// a message that names the file itself.
func cause(err error) error {
	var pe *fs.PathError
	if errors.As(err, &pe) {
		return pe.Err
	}
	return err
}

// plural returns n followed by noun, with an "s" unless n is 1.
func plural(n int, noun string) string {
	if n == 1 {
		return "1 " + noun
	}
	return strconv.Itoa(n) + " " + noun + "s"
}

func isAre(n int) string {
	if n == 1 {
		return "is"
	}
	return "are"
}

// shown returns s as a message names it: quoted when it is empty or holds a space or a
// character that is not printable.
func shown(s string) string {
	if s == "" || strings.ContainsFunc(s, func(r rune) bool { return r <= ' ' || r == 0x7f || r == '"' }) {
		return strconv.Quote(s)
	}
	return s
}

// shellArg returns s as a word that a shell reads back as s, for the commands that messages
// suggest.
func shellArg(s string) string {
	if s != "" && strings.Trim(s, "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789_./=:@%+-,") == "" {
		return s
	}
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}

// fileFlag returns " --file PATH" when path is not the default, for the commands that messages
// suggest.
func fileFlag(path string) string {
	if path == defaultFile {
		return ""
	}
	return " --file " + shellArg(path)
}

// loadClaims reads and parses a CLAIMS file; tests replace it.
var loadClaims = claims.Load

// loadFile reads and parses the CLAIMS file at path. It returns a file with no problems, or
// problems: when the parser gives neither, the file could not be read.
func loadFile(path string) (*claims.File, []claims.Problem) {
	f, problems := loadClaims(path)
	if f == nil && len(problems) == 0 {
		problems = []claims.Problem{{Code: claims.CodeRead, Message: "the file could not be read"}}
	}
	return f, problems
}

// writeReplacing writes data to the file at path, or, when path is a symbolic link, to the file
// it points to. It writes a new file in the same folder and renames it over the old one, so that
// a failed write leaves the old file whole. The file keeps its mode; a new file gets 0644.
func writeReplacing(path string, data []byte) (err error) {
	if info, err := os.Lstat(path); err == nil && info.Mode()&fs.ModeSymlink != 0 {
		if path, err = filepath.EvalSymlinks(path); err != nil {
			return err
		}
	}
	mode := fs.FileMode(0o644)
	if info, err := os.Stat(path); err == nil {
		mode = info.Mode().Perm()
	}
	tmp, err := os.CreateTemp(filepath.Dir(path), "."+filepath.Base(path)+".soundline-*")
	if err != nil {
		return err
	}
	defer func() {
		if err != nil {
			os.Remove(tmp.Name())
		}
	}()
	if _, err = tmp.Write(data); err != nil {
		tmp.Close()
		return err
	}
	if err = tmp.Chmod(mode); err != nil {
		tmp.Close()
		return err
	}
	if err = tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), path)
}
