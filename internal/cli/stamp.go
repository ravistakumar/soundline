package cli

import (
	"bytes"
	"errors"
	"fmt"
	"os"

	"github.com/ravistakumar/soundline/internal/claims"
	"github.com/ravistakumar/soundline/internal/digest"
)

// stampCmd sets the digest of the files of each read claim it names, and runs nothing. Each ID
// must be a read claim; nothing is written unless every one can be stamped.
// Exit: 0 stamped; 1 a file to stamp is missing; 2 the file has problems, the command line is
// wrong, an ID is not a read claim, or a file could not be read or written.
func stampCmd(e *env, args []string) int {
	fs := newFlags("stamp")
	file := fs.String("file", defaultFile, "stamp claims of the CLAIMS file at `PATH`")
	ids, code, done := e.parseOrRefuse("stamp", fs, args)
	if done {
		return code
	}
	if len(ids) == 0 {
		return e.usage("stamp", "name the read claims to stamp, as in soundline stamp ID; soundline list shows them")
	}
	f := load(e.stderr, *file, "nothing was stamped")
	if f == nil {
		return exitUsage
	}
	// SetDigest edits these bytes, so that the rest of the file stays as it is.
	data, err := os.ReadFile(*file)
	if err != nil {
		return e.fail("stamp: cannot read %s: %v", *file, cause(err))
	}

	// Every ID must be a read claim before any digest is computed.
	var claimsToStamp []*claims.Entry
	seen := map[string]bool{}
	for _, id := range ids {
		if seen[id] {
			continue
		}
		seen[id] = true
		en := f.Lookup(id)
		switch {
		case en == nil:
			return e.usage("stamp", "%s has no entry %s; soundline list%s shows the IDs", *file, shown(id), fileFlag(*file))
		case en.Kind != claims.KindClaim:
			return e.usage("stamp", "%s is a %s, not a claim; only read claims are stamped", shown(id), en.Kind)
		case en.Level != claims.LevelRead:
			return e.usage("stamp", "%s is a %s claim, not a read claim; only read claims are stamped", shown(id), en.Level)
		}
		claimsToStamp = append(claimsToStamp, en)
	}

	digests := make([]string, len(claimsToStamp))
	missing := false
	for i, en := range claimsToStamp {
		d, err := digest.Files(f.Dir, en.Files)
		var gone *digest.MissingError
		switch {
		case errors.As(err, &gone):
			fmt.Fprintf(e.stderr, "soundline: stamp: %s names %s, which does not exist; fix its files, then stamp it\n", en.ID, gone.Path)
			missing = true
		case err != nil:
			return e.fail("stamp: %s: %v", en.ID, err)
		}
		digests[i] = d
	}
	if missing {
		fmt.Fprintln(e.stderr, "soundline: stamp: nothing was stamped")
		return exitFailed
	}

	updated := data
	for i, en := range claimsToStamp {
		if updated, err = claims.SetDigest(updated, en.ID, digests[i]); err != nil {
			return e.fail("stamp: %s: %v", en.ID, err)
		}
	}
	if !bytes.Equal(updated, data) {
		if err := writeReplacing(*file, updated); err != nil {
			return e.fail("stamp: cannot write %s: %v", *file, cause(err))
		}
	}
	for i, en := range claimsToStamp {
		fmt.Fprintf(e.stdout, "stamped %s: %s\n", en.ID, digests[i])
	}
	fmt.Fprintln(e.stdout, "Stamp only after the files were read: check fails when any of them changes.")
	return exitOK
}
