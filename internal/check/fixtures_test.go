package check

import (
	"context"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/ravistakumar/soundline/internal/claims"
)

// TestFixtures checks each folder under testdata/check: a CLAIMS file with the documents and
// scripts it needs, and a file named want with one line per result it must give, "KIND ID: ok" or
// "KIND ID: CODE", in order, followed by " @ WHERE" when the result's Where must match too. Each runs in a copy of its folder, so that what the commands write
// stays out of the repository.
func TestFixtures(t *testing.T) {
	paths, err := filepath.Glob(filepath.Join("..", "..", "testdata", "check", "*", "CLAIMS"))
	if err != nil {
		t.Fatal(err)
	}
	if len(paths) == 0 {
		t.Fatal("no fixture under testdata/check")
	}
	for _, path := range paths {
		src := filepath.Dir(path)
		t.Run(filepath.Base(src), func(t *testing.T) {
			data, err := os.ReadFile(filepath.Join(src, "want"))
			if err != nil {
				t.Fatal(err)
			}
			want := strings.Split(strings.TrimSuffix(string(data), "\n"), "\n")

			dir := t.TempDir()
			copyTree(t, src, dir)
			f, problems := claims.Load(filepath.Join(dir, "CLAIMS"))
			for _, p := range problems {
				t.Errorf("CLAIMS:%d: %s [%s]", p.Line, p.Message, p.Code)
			}
			if t.Failed() {
				t.FailNow()
			}
			rep := Run(context.Background(), f, Options{})
			// A want line may end with " @ WHERE"; then the result's Where must match too.
			var got []string
			for i, r := range rep.Results {
				g := line(r)
				if i < len(want) && strings.Contains(want[i], " @ ") {
					g += " @ " + r.Where
				}
				got = append(got, g)
			}
			if !slices.Equal(got, want) {
				t.Errorf("results:\n  %s\nwant:\n  %s", strings.Join(got, "\n  "), strings.Join(want, "\n  "))
			}
		})
	}
}

// copyTree copies the files and folders below src to dst, keeping each file's permissions.
func copyTree(t *testing.T, src, dst string) {
	t.Helper()
	err := filepath.WalkDir(src, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(src, path)
		if err != nil {
			return err
		}
		target := filepath.Join(dst, rel)
		if d.IsDir() {
			return os.MkdirAll(target, 0o755)
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		return os.WriteFile(target, data, info.Mode().Perm())
	})
	if err != nil {
		t.Fatal(err)
	}
}
