package cli

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/ravistakumar/soundline/internal/page"
)

// pageCmd writes the page from CLAIMS alone, and runs nothing. It writes to --out, else to the
// file's page, else to standard output, and writes a file only when its bytes differ, so that the
// file's time is kept. With --check it writes nothing.
// Exit: 0 written or current; 1 with --check, the page is missing or out of date; 2 the file has
// problems, the command line is wrong, or the page could not be read or written.
func pageCmd(e *env, args []string) int {
	flags := newFlags("page")
	file := flags.String("file", defaultFile, "write the page of the CLAIMS file at `PATH`")
	out := flags.String("out", "", "write the page to `PATH` instead; - is standard output")
	stale := flags.Bool("check", false, "write nothing, and exit 1 when the page is missing or out of date")
	ops, code, done := e.parseOrRefuse("page", flags, args)
	if done {
		return code
	}
	if code, done := e.noOperands("page", ops); done {
		return code
	}
	f := load(e.stderr, *file, "nothing was written")
	if f == nil {
		return exitUsage
	}
	data := page.Render(f)

	// A path typed with --out is the user's. The page that CLAIMS names must stay inside the
	// folder of CLAIMS.
	target := *out
	if target == "" && f.Page != "" {
		var err error
		if target, err = pagePath(*file, f.Page); err != nil {
			return e.fail("page: %v", err)
		}
	}
	toStdout := target == "" || target == "-"
	if *stale {
		if toStdout {
			return e.usage("page", "--check needs a page to compare: set page in %s, or name one with --out", *file)
		}
		again := "soundline page" + fileFlag(*file)
		if *out != "" {
			again += " --out " + shellArg(*out)
		}
		old, err := os.ReadFile(target)
		switch {
		case errors.Is(err, fs.ErrNotExist):
			fmt.Fprintf(e.stdout, "soundline: page: %s is missing; run %s\n", target, again)
			return exitFailed
		case err != nil:
			return e.fail("page: cannot read %s: %v", target, cause(err))
		case !bytes.Equal(old, data):
			fmt.Fprintf(e.stdout, "soundline: page: %s is out of date; run %s\n", target, again)
			return exitFailed
		}
		fmt.Fprintf(e.stdout, "soundline: page: %s is current\n", target)
		return exitOK
	}
	if toStdout {
		if _, err := e.stdout.Write(data); err != nil {
			return e.fail("page: cannot write the page: %v", err)
		}
		return exitOK
	}
	if old, err := os.ReadFile(target); err == nil && bytes.Equal(old, data) {
		fmt.Fprintf(e.stdout, "soundline: page: %s is current; nothing was written\n", target)
		return exitOK
	}
	if err := writeReplacing(target, data); err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return e.fail("page: cannot write %s: the folder %s does not exist; make it first", target, filepath.Dir(target))
		}
		return e.fail("page: cannot write %s: %v", target, cause(err))
	}
	fmt.Fprintf(e.stdout, "soundline: page: wrote %s\n", target)
	return exitOK
}

// pagePath returns the path of page, the page that the CLAIMS file at file names. page writes
// only inside the folder of CLAIMS, so pagePath refuses a page that is a symbolic link, wherever
// it points, and a page whose folder, with every link resolved, is not inside the folder of
// CLAIMS, with every link resolved.
func pagePath(file, page string) (string, error) {
	dir := filepath.Dir(file)
	target := filepath.Join(dir, filepath.FromSlash(page))
	if info, err := os.Lstat(target); err == nil && info.Mode()&fs.ModeSymlink != 0 {
		return "", fmt.Errorf("%s is a symbolic link, and page writes only a file of its own; delete the link, or set page in %s to another path", target, file)
	}
	// Both are made absolute before their links are resolved, so that a link whose target is a
	// full path compares with a folder given as a relative one.
	absDir, err := filepath.Abs(dir)
	if err != nil {
		return "", err
	}
	root, err := filepath.EvalSymlinks(absDir)
	if err != nil {
		return "", err
	}
	folder, err := resolve(filepath.Join(absDir, filepath.Dir(filepath.FromSlash(page))))
	if err != nil {
		return "", err
	}
	if !inside(root, folder) {
		return "", fmt.Errorf("the folder of %s is outside the folder of %s once links are resolved; set page in %s to a path inside it", target, file, file)
	}
	return target, nil
}

// resolve returns dir with every link resolved. When dir does not exist, it resolves the nearest
// folder above it that does, and joins the rest.
func resolve(dir string) (string, error) {
	rest := ""
	for {
		r, err := filepath.EvalSymlinks(dir)
		if err == nil {
			return filepath.Join(r, rest), nil
		}
		parent := filepath.Dir(dir)
		if !errors.Is(err, fs.ErrNotExist) || parent == dir {
			return "", err
		}
		rest = filepath.Join(filepath.Base(dir), rest)
		dir = parent
	}
}

// inside reports whether path is root or below it; both have their links resolved.
func inside(root, path string) bool {
	rel, err := filepath.Rel(root, path)
	return err == nil && !filepath.IsAbs(rel) && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))
}
