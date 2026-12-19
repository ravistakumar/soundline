package digest

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// knownAnswer is the digest of the tree that makeTree builds, computed outside Go from the byte
// stream the algorithm documents (docs/checks.md and SPEC section 6, "Digest"):
//
//	printf 'file\000a.txt\0006\000alpha\nfile\000x-y.txt\0005\000dash\nfile\000x.txt\0004\000dot\nlink\000x/link\0008\000../a.txtfile\000x/z.txt\0006\000slash\n' | shasum -a 256
const knownAnswer = "sha256:69e4ff9824d1b93c34d3e1155832d50f95072152017080a3eee73e7796324e5c"

// knownStream is the same byte stream, written out entry by entry, sorted by path in byte order:
// "x-y.txt" (0x2d) and "x.txt" (0x2e) come before "x/..." (0x2f), which a walk folder by folder
// would not give.
var knownStream = "" +
	"file\x00a.txt\x006\x00alpha\n" +
	"file\x00x-y.txt\x005\x00dash\n" +
	"file\x00x.txt\x004\x00dot\n" +
	"link\x00x/link\x008\x00../a.txt" +
	"file\x00x/z.txt\x006\x00slash\n"

// makeTree builds the known tree in a new folder and returns the folder. Besides the counted
// entries it holds .git folders and a .git file, which are skipped, and an empty folder.
func makeTree(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	write(t, dir, "a.txt", "alpha\n")
	write(t, dir, "x-y.txt", "dash\n")
	write(t, dir, "x.txt", "dot\n")
	write(t, dir, "x/z.txt", "slash\n")
	symlink(t, dir, "../a.txt", "x/link")
	write(t, dir, ".git/HEAD", "ref: refs/heads/main\n")
	write(t, dir, "x/.git/config", "[core]\n")
	write(t, dir, "x/sub/.git", "gitdir: ../../.git/modules/sub\n")
	if err := os.MkdirAll(filepath.Join(dir, "x", "empty"), 0o755); err != nil {
		t.Fatal(err)
	}
	return dir
}

func write(t *testing.T, dir, name, content string) {
	t.Helper()
	p := filepath.Join(dir, filepath.FromSlash(name))
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func symlink(t *testing.T, dir, target, name string) {
	t.Helper()
	p := filepath.Join(dir, filepath.FromSlash(name))
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(target, p); err != nil {
		t.Skipf("cannot make a symbolic link here: %v", err)
	}
}

func remove(t *testing.T, dir, name string) {
	t.Helper()
	if err := os.Remove(filepath.Join(dir, filepath.FromSlash(name))); err != nil {
		t.Fatal(err)
	}
}

func mustFiles(t *testing.T, dir string, paths ...string) string {
	t.Helper()
	d, err := Files(dir, paths)
	if err != nil {
		t.Fatalf("Files(%q): %v", paths, err)
	}
	return d
}

func TestKnownAnswer(t *testing.T) {
	sum := sha256.Sum256([]byte(knownStream))
	if got := "sha256:" + hex.EncodeToString(sum[:]); got != knownAnswer {
		t.Fatalf("the test's own stream hashes to %s, not the shasum value %s", got, knownAnswer)
	}
	dir := makeTree(t)
	if got := mustFiles(t, dir, "x", "a.txt", "x.txt", "x-y.txt"); got != knownAnswer {
		t.Errorf("Files = %s, want %s", got, knownAnswer)
	}
	// "." names the whole folder: the same entries, as the .git folders are skipped.
	if got := mustFiles(t, dir, "."); got != knownAnswer {
		t.Errorf(`Files(".") = %s, want %s`, got, knownAnswer)
	}
}

func TestFormat(t *testing.T) {
	d := mustFiles(t, makeTree(t), ".")
	hexPart, ok := strings.CutPrefix(d, "sha256:")
	if !ok || len(hexPart) != 64 || strings.ToLower(hexPart) != hexPart {
		t.Errorf("digest %q is not sha256: and 64 lower-case hex digits", d)
	}
	if _, err := hex.DecodeString(hexPart); err != nil {
		t.Errorf("digest %q: %v", d, err)
	}
}

func TestOrderOfPathsDoesNotMatter(t *testing.T) {
	dir := makeTree(t)
	a := mustFiles(t, dir, "a.txt", "x", "x.txt", "x-y.txt")
	b := mustFiles(t, dir, "x-y.txt", "x.txt", "x", "a.txt")
	if a != b {
		t.Errorf("order changed the digest: %s and %s", a, b)
	}
}

func TestEachFileCountsOnce(t *testing.T) {
	dir := makeTree(t)
	want := mustFiles(t, dir, "x", "a.txt")
	for _, paths := range [][]string{
		{"x", "a.txt", "a.txt"},             // named twice
		{"x", "x/z.txt", "a.txt"},           // inside a named folder
		{"x/link", "x", "a.txt", "x/z.txt"}, // a link named and inside a named folder
		{"./x/", "a.txt", "x/../a.txt"},     // written another way
	} {
		if got := mustFiles(t, dir, paths...); got != want {
			t.Errorf("Files(%q) = %s, want %s as for [x a.txt]", paths, got, want)
		}
	}
	// The whole folder holds every file once, however many other paths name them again.
	all := mustFiles(t, dir, ".")
	if got := mustFiles(t, dir, ".", "x", "a.txt", "x/z.txt"); got != all {
		t.Errorf("naming files inside . changed the digest: %s, want %s", got, all)
	}
}

func TestChangesChangeTheDigest(t *testing.T) {
	changes := []struct {
		name   string
		change func(t *testing.T, dir string)
	}{
		{"an edit", func(t *testing.T, dir string) { write(t, dir, "x/z.txt", "slash!\n") }},
		{"an edit that keeps the length", func(t *testing.T, dir string) { write(t, dir, "x/z.txt", "SLASH\n") }},
		{"a rename", func(t *testing.T, dir string) {
			if err := os.Rename(filepath.Join(dir, "x", "z.txt"), filepath.Join(dir, "x", "y.txt")); err != nil {
				t.Fatal(err)
			}
		}},
		{"a new file", func(t *testing.T, dir string) { write(t, dir, "x/new.txt", "") }},
		{"a new file in a new folder", func(t *testing.T, dir string) { write(t, dir, "x/empty/new.txt", "new\n") }},
		{"a deleted file", func(t *testing.T, dir string) { remove(t, dir, "x/z.txt") }},
		{"a changed link", func(t *testing.T, dir string) {
			remove(t, dir, "x/link")
			symlink(t, dir, "../x.txt", "x/link")
		}},
		{"a link turned into a file with its target's text", func(t *testing.T, dir string) {
			remove(t, dir, "x/link")
			write(t, dir, "x/link", "../a.txt")
		}},
	}
	for _, c := range changes {
		t.Run(c.name, func(t *testing.T) {
			dir := makeTree(t)
			before := mustFiles(t, dir, "x", "a.txt")
			c.change(t, dir)
			if after := mustFiles(t, dir, "x", "a.txt"); after == before {
				t.Errorf("the digest did not change: %s", after)
			}
		})
	}
}

func TestGitIsSkipped(t *testing.T) {
	dir := makeTree(t)
	before := mustFiles(t, dir, ".")
	write(t, dir, ".git/HEAD", "ref: refs/heads/other\n")
	write(t, dir, "x/.git/index", "changed\n")
	write(t, dir, "x/sub/.git", "gitdir: somewhere else\n")
	write(t, dir, "x/deeper/.git/HEAD", "new\n")
	if after := mustFiles(t, dir, "."); after != before {
		t.Errorf("a change inside .git changed the digest: %s, want %s", after, before)
	}
}

// The .git rule applies below a named folder only: a path named in files is digested as named,
// even inside .git or .git itself.
func TestNamedGitPathsAreDigested(t *testing.T) {
	dir := makeTree(t)
	entry := func(rel, content string) string {
		return "file\x00" + rel + "\x00" + strconv.Itoa(len(content)) + "\x00" + content
	}
	head := entry(".git/HEAD", "ref: refs/heads/main\n")
	for _, c := range []struct {
		paths  []string
		stream string
	}{
		{[]string{".git/HEAD"}, head},
		{[]string{".git"}, head},
		{[]string{"x/sub/.git"}, entry("x/sub/.git", "gitdir: ../../.git/modules/sub\n")},
		{[]string{"x/.git", "a.txt"}, entry("a.txt", "alpha\n") + entry("x/.git/config", "[core]\n")},
	} {
		sum := sha256.Sum256([]byte(c.stream))
		if got, want := mustFiles(t, dir, c.paths...), "sha256:"+hex.EncodeToString(sum[:]); got != want {
			t.Errorf("Files(%q) = %s, want %s", c.paths, got, want)
		}
	}
}

func TestLinkIsNotFollowed(t *testing.T) {
	dir := makeTree(t)
	symlink(t, dir, "x", "to-x")
	symlink(t, dir, "missing.txt", "broken")
	got := mustFiles(t, dir, "to-x", "broken")
	stream := "link\x00broken\x0011\x00missing.txt" + "link\x00to-x\x001\x00x"
	sum := sha256.Sum256([]byte(stream))
	if want := "sha256:" + hex.EncodeToString(sum[:]); got != want {
		t.Errorf("Files(to-x, broken) = %s, want %s (each link once, by its target)", got, want)
	}
	// Changing what the link points to, but not the link, leaves the digest as it was.
	write(t, dir, "x/z.txt", "changed\n")
	if again := mustFiles(t, dir, "to-x", "broken"); again != got {
		t.Errorf("a change behind a link changed the digest: %s, want %s", again, got)
	}
}

// emptyDigest is the digest of no bytes: shasum -a 256 </dev/null.
const emptyDigest = "sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"

func TestEmptyFolder(t *testing.T) {
	dir := makeTree(t)
	if got := mustFiles(t, dir, "x/empty"); got != emptyDigest {
		t.Errorf("Files(empty folder) = %s, want the digest of no bytes %s", got, emptyDigest)
	}
	if got := mustFiles(t, dir); got != emptyDigest {
		t.Errorf("Files(no paths) = %s, want the digest of no bytes %s", got, emptyDigest)
	}
}

func TestFolderReachedThroughALink(t *testing.T) {
	// The CLAIMS folder may be reached through a symbolic link; "." still means its contents.
	dir := makeTree(t)
	via := filepath.Join(t.TempDir(), "via")
	if err := os.Symlink(dir, via); err != nil {
		t.Skipf("cannot make a symbolic link here: %v", err)
	}
	if got := mustFiles(t, via, "."); got != knownAnswer {
		t.Errorf(`Files(link, ".") = %s, want %s`, got, knownAnswer)
	}
	if got := mustFiles(t, via, "x", "a.txt", "x.txt", "x-y.txt"); got != knownAnswer {
		t.Errorf("Files(link, ...) = %s, want %s", got, knownAnswer)
	}
}

func TestMissingPath(t *testing.T) {
	dir := makeTree(t)
	for _, name := range []string{"nope.txt", "x/nope/deeper.txt", "a.txt/below", "./nope/"} {
		_, err := Files(dir, []string{"a.txt", name, "x"})
		var missing *MissingError
		if !errors.As(err, &missing) {
			t.Errorf("Files(%q): error %v, want a *MissingError", name, err)
			continue
		}
		if missing.Path != name {
			t.Errorf("Files(%q): MissingError.Path = %q, want the path as named", name, missing.Path)
		}
		if msg := err.Error(); msg != name+" does not exist" {
			t.Errorf("Files(%q): message %q", name, msg)
		}
	}
}

func TestPathOutsideTheFolder(t *testing.T) {
	dir := makeTree(t)
	for _, name := range []string{"../a.txt", "x/../../a.txt", "/etc/hosts", ""} {
		_, err := Files(dir, []string{name})
		if err == nil {
			t.Errorf("Files(%q): no error, want one for a path outside the folder", name)
			continue
		}
		var missing *MissingError
		if errors.As(err, &missing) {
			t.Errorf("Files(%q): a *MissingError, want another error", name)
		}
	}
}

func TestUnreadableFile(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root can read any file")
	}
	dir := makeTree(t)
	p := filepath.Join(dir, "x", "z.txt")
	if err := os.Chmod(p, 0); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(p, 0o644) })
	_, err := Files(dir, []string{"x"})
	if err == nil {
		t.Fatal("no error for a file that cannot be read")
	}
	var missing *MissingError
	if errors.As(err, &missing) {
		t.Errorf("a *MissingError for a file that exists: %v", err)
	}
	msg := err.Error()
	if !strings.Contains(msg, "x/z.txt") {
		t.Errorf("message %q does not name x/z.txt", msg)
	}
	if strings.Contains(msg, dir) {
		t.Errorf("message %q holds the folder's absolute path", msg)
	}
	if !errors.Is(err, os.ErrPermission) {
		t.Errorf("error %v does not wrap the permission error", err)
	}
}
