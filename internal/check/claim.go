package check

import (
	"errors"
	"fmt"

	"github.com/ravistakumar/soundline/internal/claims"
	"github.com/ravistakumar/soundline/internal/digest"
	"github.com/ravistakumar/soundline/internal/markdown"
	"github.com/ravistakumar/soundline/internal/run"
)

// checkCommandClaim checks a proved or tested claim: its command must exit 0 and print every
// passes-with text.
func (c *checker) checkCommandClaim(e *claims.Entry) {
	res, ok := c.command(e, run.Command{Find: e.PassesWith})
	if !ok {
		return
	}
	where := c.runWhere(e)
	if !res.Passed() {
		detail := tail(res.Output)
		c.fail(e, where, res, CodeClaimFailed,
			ended(res)+", so the claim does not hold; fix what broke it"+seeOutput(detail), detail)
		return
	}
	if lacks := missing(e.PassesWith, res.Found); len(lacks) > 0 {
		c.fail(e, where, res, CodeClaimOutput,
			"exited 0, but its output lacks "+quoteAll(lacks)+"; make sure the command runs what the claim says", tail(res.Output))
		return
	}
	message := string(e.Level) + ": exited 0"
	if len(e.PassesWith) > 0 {
		message += ", printed " + quote(e.PassesWith[0])
	}
	c.pass(e, where, res, message)
}

// checkReadClaim checks a read claim: its files must still have the digest they had when a
// person read them.
func (c *checker) checkReadClaim(e *claims.Entry) {
	where := c.claimsAt(e.Line)
	got, err := digest.Files(c.f.Dir, e.Files)
	var gone *digest.MissingError
	switch {
	case errors.As(err, &gone):
		c.fail(e, where, run.Result{}, CodeReadMissing, fmt.Sprintf(
			"%s does not exist; restore it, or correct files and have a person read the files again before running soundline stamp %s",
			gone.Path, e.ID), "")
	case err != nil:
		c.fail(e, where, run.Result{}, CodeReadMissing, fmt.Sprintf("%v; fix that, then check again", err), "")
	case e.Digest == "":
		c.fail(e, where, run.Result{}, CodeReadUnstamped, fmt.Sprintf(
			"the files were never stamped; once a person has read them, run soundline stamp %s", e.ID), "")
	case got != e.Digest:
		c.fail(e, where, run.Result{}, CodeReadStale, fmt.Sprintf(
			"the files changed since they were read; read them again, then run soundline stamp %s", e.ID), "")
	default:
		c.pass(e, where, run.Result{}, "read: files unchanged since they were read")
	}
}

// checkArguedClaim checks an argued claim: the file of its argument, and the heading when one is
// named, must exist.
func (c *checker) checkArguedClaim(e *claims.Entry) {
	ref := e.Argument
	if ref == nil {
		// Parse refuses an argued claim without an argument; a File built some other way may
		// still lack one.
		c.fail(e, c.claimsAt(e.Line), run.Result{}, CodeArguedMissing,
			"names no argument; write argument: FILE#ANCHOR, where the argument is written", "")
		return
	}
	where := c.claimsAt(ref.Line)
	if where == "" {
		where = c.claimsAt(e.Line)
	}
	src, err := c.readDoc(ref.Path)
	switch {
	case err != nil:
		c.fail(e, where, run.Result{}, CodeArguedMissing, fmt.Sprintf(
			"%s %v; write the argument there, or correct argument", ref.Path, err), "")
	case ref.Anchor != "" && !markdown.HasAnchor(src, ref.Anchor):
		c.fail(e, where, run.Result{}, CodeArguedMissing, fmt.Sprintf(
			"%s has no heading with the anchor %s; write the argument under such a heading, or correct argument",
			ref.Path, quote(ref.Anchor)), "")
	default:
		c.pass(e, where, run.Result{}, "argued: the argument is in "+ref.String())
	}
}
