package claims

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

var (
	digestA = "sha256:" + strings.Repeat("a", 64)
	digestB = "sha256:" + strings.Repeat("b", 64)
)

func TestSetDigest(t *testing.T) {
	tests := []struct {
		name, in, id, digest, want string
	}{
		{
			name: "replace the digest line",
			in: "format: 1\n\n== claim read-parser\nsays: The parser was read.\nlevel: read\nfiles: parse.go\n" +
				"digest: " + digestA + "\nby: a reviewer\n",
			id: "read-parser", digest: digestB,
			want: "format: 1\n\n== claim read-parser\nsays: The parser was read.\nlevel: read\nfiles: parse.go\n" +
				"digest: " + digestB + "\nby: a reviewer\n",
		},
		{
			name: "insert after a one-line files key, keeping comments and other entries",
			in: "format: 1\n\n# The parser.\n== claim read-parser\nsays: The parser was read.\nlevel: read\n" +
				"files: parse.go lint.go\nby: a reviewer\n\n# The tests.\n== claim tests-pass\nsays: The tests pass.\n" +
				"level: tested\nrun: go test ./...\n",
			id: "read-parser", digest: digestA,
			want: "format: 1\n\n# The parser.\n== claim read-parser\nsays: The parser was read.\nlevel: read\n" +
				"files: parse.go lint.go\ndigest: " + digestA + "\nby: a reviewer\n\n# The tests.\n== claim tests-pass\n" +
				"says: The tests pass.\nlevel: tested\nrun: go test ./...\n",
		},
		{
			name: "insert after the last line of a files block",
			in: "format: 1\n\n== claim read-sources\nsays: The sources were read.\nlevel: read\nfiles:\n" +
				"    main.go\n\n    internal/\n\n# A comment after the block.\nby: a reviewer\n",
			id: "read-sources", digest: digestA,
			want: "format: 1\n\n== claim read-sources\nsays: The sources were read.\nlevel: read\nfiles:\n" +
				"    main.go\n\n    internal/\ndigest: " + digestA + "\n\n# A comment after the block.\nby: a reviewer\n",
		},
		{
			name: "insert at the end of a file without a last line break",
			in:   "format: 1\n\n== claim read-parser\nsays: The parser was read.\nlevel: read\nfiles: parse.go",
			id:   "read-parser", digest: digestA,
			want: "format: 1\n\n== claim read-parser\nsays: The parser was read.\nlevel: read\nfiles: parse.go\n" +
				"digest: " + digestA,
		},
		{
			name: "replace the last line of a file without a last line break",
			in: "format: 1\n\n== claim read-parser\nsays: The parser was read.\nlevel: read\nfiles: parse.go\n" +
				"digest: " + digestA,
			id: "read-parser", digest: digestB,
			want: "format: 1\n\n== claim read-parser\nsays: The parser was read.\nlevel: read\nfiles: parse.go\n" +
				"digest: " + digestB,
		},
		{
			name: "replace a digest given as a block",
			in: "format: 1\n\n== claim read-parser\nsays: The parser was read.\nlevel: read\nfiles: parse.go\n" +
				"digest:\n    " + digestA + "\n\nby: a reviewer\n",
			id: "read-parser", digest: digestB,
			want: "format: 1\n\n== claim read-parser\nsays: The parser was read.\nlevel: read\nfiles: parse.go\n" +
				"digest: " + digestB + "\n\nby: a reviewer\n",
		},
		{
			name: "keep a byte order mark",
			in:   "\uFEFFformat: 1\n\n== claim read-parser\nsays: The parser was read.\nlevel: read\nfiles: parse.go\n",
			id:   "read-parser", digest: digestA,
			want: "\uFEFFformat: 1\n\n== claim read-parser\nsays: The parser was read.\nlevel: read\nfiles: parse.go\n" +
				"digest: " + digestA + "\n",
		},
		{
			name: "set the claim named, not another read claim",
			in: "format: 1\n\n== claim first\nsays: One.\nlevel: read\nfiles: a.go\n\n== claim second\nsays: Two.\n" +
				"level: read\nfiles: b.go\ndigest: " + digestA + "\n",
			id: "first", digest: digestB,
			want: "format: 1\n\n== claim first\nsays: One.\nlevel: read\nfiles: a.go\ndigest: " + digestB +
				"\n\n== claim second\nsays: Two.\nlevel: read\nfiles: b.go\ndigest: " + digestA + "\n",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			in := []byte(tt.in)
			got, err := SetDigest(in, tt.id, tt.digest)
			if err != nil {
				t.Fatal(err)
			}
			if string(got) != tt.want {
				t.Errorf("got\n%q\nwant\n%q", got, tt.want)
			}
			if string(in) != tt.in {
				t.Errorf("SetDigest changed its input")
			}
			f, problems := Parse("CLAIMS", got)
			if len(problems) != 0 {
				t.Fatalf("the result has problems: %v", problems)
			}
			if e := f.Lookup(tt.id); e == nil || e.Digest != tt.digest {
				t.Errorf("the result's claim: %s", show(e))
			}
		})
	}
}

func TestSetDigestErrors(t *testing.T) {
	file := "format: 1\n\n== claim read-parser\nsays: The parser was read.\nlevel: read\nfiles: parse.go\n\n" +
		"== claim tests-pass\nsays: The tests pass.\nlevel: tested\nrun: go test ./...\n\n" +
		"== limit no-tabs\nsays: A tab does not separate words.\nrun: go test -tags limits ./...\n" +
		"fails-with: tabs are not separators\n"
	tests := []struct {
		name, in, id, digest, wantErr string
	}{
		{"an unknown ID", file, "no-such-claim", digestA, `no entry has the ID "no-such-claim"`},
		{"a claim not at level read", file, "tests-pass", digestA, "level tested"},
		{"a limit", file, "no-tabs", digestA, "is a limit"},
		{"a digest that is not one", file, "read-parser", "sha256:ABC", "is not a digest"},
		{"a file with problems", file + "colour: green\n", "read-parser", digestA, "1 problem"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := SetDigest([]byte(tt.in), tt.id, tt.digest)
			if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
				t.Errorf("error %v, want one that holds %q", err, tt.wantErr)
			}
			if got != nil {
				t.Errorf("SetDigest returned data with its error: %q", got)
			}
		})
	}
}

// Stamping the read claims of every valid fixture, one after the other, changes nothing but their
// digest lines.
func TestSetDigestOnFixtures(t *testing.T) {
	for _, name := range []string{"every-kind.claims", "blocks.claims", "paths.claims"} {
		f := loadOK(t, name)
		data := readFile(t, filepath.Join(okDir, name))
		out := data
		for _, e := range f.Of(KindClaim) {
			if e.Level != LevelRead {
				continue
			}
			var err error
			if out, err = SetDigest(out, e.ID, digestB); err != nil {
				t.Fatalf("%s: %v", name, err)
			}
		}
		g, problems := Parse(name, out)
		if len(problems) != 0 {
			t.Fatalf("%s: problems after SetDigest: %v", name, problems)
		}
		for i, e := range g.Entries {
			if e.Kind == KindClaim && e.Level == LevelRead {
				if e.Digest != digestB {
					t.Errorf("%s: %s has digest %q", name, e.ID, e.Digest)
				}
				continue
			}
			if !sameEntryApartFromLines(e, f.Entries[i]) {
				t.Errorf("%s: entry %s changed:\n got %s\nwant %s", name, e.ID, show(e), show(f.Entries[i]))
			}
		}
		if removed := dropDigestLines(out); !bytes.Equal(removed, dropDigestLines(data)) {
			t.Errorf("%s: SetDigest changed more than digest lines:\n%s", name, out)
		}
	}
}

func readFile(t *testing.T, path string) []byte {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

// sameEntryApartFromLines compares two entries without the line numbers, which move when a line
// is inserted above them.
func sameEntryApartFromLines(a, b *Entry) bool {
	x, y := *a, *b
	x.Line, y.Line, x.RunLine, y.RunLine = 0, 0, 0, 0
	x.In, y.In = withoutLines(x.In), withoutLines(y.In)
	if x.Argument != nil {
		r := *x.Argument
		r.Line = 0
		x.Argument = &r
	}
	if y.Argument != nil {
		r := *y.Argument
		r.Line = 0
		y.Argument = &r
	}
	return show(x) == show(y)
}

func withoutLines(places []Place) []Place {
	var out []Place
	for _, p := range places {
		p.Line = 0
		out = append(out, p)
	}
	return out
}

// dropDigestLines returns data without its digest lines.
func dropDigestLines(data []byte) []byte {
	var out [][]byte
	for _, line := range bytes.SplitAfter(data, []byte("\n")) {
		if !bytes.HasPrefix(line, []byte("digest: ")) {
			out = append(out, line)
		}
	}
	return bytes.Join(out, nil)
}
