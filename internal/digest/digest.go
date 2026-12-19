// Package digest computes the digest of the files a read claim names (docs/format.md, "claim").
//
// The digest covers every regular file and symbolic link under the named paths. A named file
// stands for itself; a named folder for everything below it, except anything named .git; other
// kinds of file (devices, sockets, pipes) are left out. A symbolic link is not followed: it counts
// as a link whose content is its target. The entries are sorted by their slash-separated path
// relative to the folder, in byte order, and each is counted once. For each entry, in that order,
// the stream holds the bytes "file" or "link", NUL, the path, NUL, the length of the content in
// decimal, NUL, and the content. The digest is "sha256:" and the lower-case hex SHA-256 of the
// stream.
package digest

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"hash"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"syscall"
)

// MissingError is the error Files returns when a named path does not exist.
type MissingError struct {
	Path string // as named
}

func (e *MissingError) Error() string { return e.Path + " does not exist" }

// The two kinds of entry, as they are written in the stream.
const (
	kindFile = "file"
	kindLink = "link"
)

// Files returns the digest of paths, which are relative to dir and slash-separated: "sha256:"
// and 64 lower-case hex digits. A folder stands for every file below it, except anything named
// .git; a symbolic link stands for the path it points to and is not followed. When a path does
// not exist the error is a *MissingError; other errors name the path that could not be read.
func Files(dir string, paths []string) (string, error) {
	entries := make(map[string]string) // slash-separated path -> kind
	for _, named := range paths {
		if err := collect(dir, named, entries); err != nil {
			return "", err
		}
	}
	names := make([]string, 0, len(entries))
	for name := range entries {
		names = append(names, name)
	}
	sort.Strings(names) // byte order
	h := sha256.New()
	for _, name := range names {
		if err := writeEntry(h, dir, name, entries[name]); err != nil {
			return "", err
		}
	}
	return "sha256:" + hex.EncodeToString(h.Sum(nil)), nil
}

// collect adds the entries that the named path stands for.
func collect(dir, named string, entries map[string]string) error {
	rel := path.Clean(named)
	if named == "" || path.IsAbs(rel) || rel == ".." || strings.HasPrefix(rel, "../") {
		return fmt.Errorf("%q is not a path inside the folder", named)
	}
	full := filepath.Join(dir, filepath.FromSlash(rel))
	var info fs.FileInfo
	var err error
	if rel == "." {
		// The folder itself, however it was reached (it may be a link to a folder).
		info, err = os.Stat(full)
	} else {
		info, err = os.Lstat(full)
	}
	if err != nil {
		if notExist(err) {
			return &MissingError{Path: named}
		}
		return readError(rel, err)
	}
	switch mode := info.Mode(); {
	case mode&fs.ModeSymlink != 0:
		entries[rel] = kindLink
	case mode.IsRegular():
		entries[rel] = kindFile
	case mode.IsDir():
		return walk(full, rel, entries)
	}
	return nil
}

// walk adds every file and link below the folder full, whose slash-separated path is rel.
func walk(full, rel string, entries map[string]string) error {
	list, err := os.ReadDir(full)
	if err != nil {
		return readError(rel, err)
	}
	for _, e := range list {
		name := e.Name()
		if name == ".git" {
			continue
		}
		childRel := path.Join(rel, name)
		switch t := e.Type(); {
		case t&fs.ModeSymlink != 0:
			entries[childRel] = kindLink
		case t.IsDir():
			if err := walk(filepath.Join(full, name), childRel, entries); err != nil {
				return err
			}
		case t.IsRegular():
			entries[childRel] = kindFile
		}
	}
	return nil
}

// writeEntry writes one entry of the stream: kind, NUL, path, NUL, length, NUL, content.
func writeEntry(h hash.Hash, dir, rel, kind string) error {
	full := filepath.Join(dir, filepath.FromSlash(rel))
	if kind == kindLink {
		target, err := os.Readlink(full)
		if err != nil {
			return readError(rel, err)
		}
		writeHeader(h, kind, rel, int64(len(target)))
		_, _ = io.WriteString(h, target)
		return nil
	}
	f, err := os.Open(full)
	if err != nil {
		return readError(rel, err)
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		return readError(rel, err)
	}
	if !info.Mode().IsRegular() {
		return changedError(rel)
	}
	size := info.Size()
	writeHeader(h, kind, rel, size)
	if _, err := io.CopyN(h, f, size); err != nil {
		if errors.Is(err, io.EOF) {
			return changedError(rel)
		}
		return readError(rel, err)
	}
	// The length is already in the stream: a file that grew while it was read is an error, not a
	// digest of part of it.
	var one [1]byte
	if n, _ := f.Read(one[:]); n > 0 {
		return changedError(rel)
	}
	return nil
}

func writeHeader(h hash.Hash, kind, rel string, size int64) {
	_, _ = io.WriteString(h, kind+"\x00"+rel+"\x00"+strconv.FormatInt(size, 10)+"\x00")
}

// notExist reports whether err says that a path does not exist, including a path that goes
// through a file as if it were a folder ("a.txt/b").
func notExist(err error) bool {
	return errors.Is(err, fs.ErrNotExist) || errors.Is(err, syscall.ENOTDIR)
}

// readError names the slash-separated path that could not be read, without the absolute path
// that the os package puts in its errors.
func readError(rel string, err error) error {
	var pe *fs.PathError
	if errors.As(err, &pe) {
		err = pe.Err
	}
	return fmt.Errorf("%s could not be read: %w", rel, err)
}

func changedError(rel string) error {
	return fmt.Errorf("%s changed while it was being read", rel)
}
