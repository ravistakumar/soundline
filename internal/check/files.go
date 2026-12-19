package check

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/ravistakumar/soundline/internal/claims"
	"github.com/ravistakumar/soundline/internal/markdown"
)

// checkTrusted checks that each trusted path exists.
func (c *checker) checkTrusted() {
	if len(c.f.Trusted) == 0 {
		return
	}
	where := c.claimsAt(c.f.TrustedLine)
	for _, p := range c.f.Trusted {
		r := Result{Kind: KindTrusted, ID: p, Status: OK, Message: "exists", Where: where}
		if _, err := os.Stat(c.path(p)); err != nil {
			r.Status, r.Code = Failed, CodeTrustedMissing
			r.Message = fmt.Sprintf("%v; restore it, or take it out of trusted if it is gone for good", fileError(err))
		}
		c.add(r)
	}
}

// checkLimitsDoc checks that the list in the limits-doc section names every limit, and nothing
// else: each top-level item begins with the says of exactly one limit, and each limit has exactly
// one item.
func (c *checker) checkLimitsDoc() {
	ref := c.f.LimitsDoc
	if ref == nil {
		return
	}
	r := Result{Kind: KindLimitsDoc, ID: ref.String(), Status: Failed, Code: CodeLimitsDoc, Where: c.claimsAt(ref.Line)}
	src, err := c.readDoc(ref.Path)
	if err != nil {
		r.Message = fmt.Sprintf("%s %v; write the list of limits there, or correct limits-doc", ref.Path, err)
		c.add(r)
		return
	}
	items, ok := markdown.ListItems(src, ref.Anchor)
	if !ok {
		r.Message = fmt.Sprintf("%s has no heading with the anchor %s; add the heading and its list of limits, or correct limits-doc",
			ref.Path, quote(ref.Anchor))
		c.add(r)
		return
	}
	if problems := c.compareLimits(ref.Path, items); len(problems) > 0 {
		r.Message = fmt.Sprintf("the list under %s and the limits disagree in %s; make it name each limit once, beginning with its says",
			ref.String(), plural(len(problems), "place", "places"))
		var detail []string
		for _, p := range problems {
			if p.where == "" {
				detail = append(detail, p.text)
			} else {
				detail = append(detail, p.where+": "+p.text)
			}
		}
		r.Detail, r.Where = strings.Join(detail, "\n"), problems[0].where
		c.add(r)
		return
	}
	r.Status, r.Code, r.Message = OK, "", "lists every limit, and nothing else"
	c.add(r)
}

// listProblem is a difference between the limits and the list in limits-doc.
type listProblem struct {
	where string // "FILE:LINE"
	text  string
}

// compareLimits matches the items of the list in doc against the limits, both ways.
func (c *checker) compareLimits(doc string, items []markdown.Item) []listProblem {
	limits := c.f.Of(claims.KindLimit)
	says := make([]string, len(limits))
	for i, e := range limits {
		says[i] = markdown.Normalize(e.Says)
	}
	itemsOf := make([][]markdown.Item, len(limits))
	var problems []listProblem
	for _, item := range items {
		text := markdown.Normalize(item.Text)
		var matched []string
		for i, s := range says {
			if beginsWith(text, s) {
				matched = append(matched, limits[i].ID)
				itemsOf[i] = append(itemsOf[i], item)
			}
		}
		switch {
		case len(matched) == 0:
			problems = append(problems, listProblem{at(doc, item.Line),
				fmt.Sprintf("the item %s begins with the says of no limit", quoteShort(text))})
		case len(matched) > 1:
			problems = append(problems, listProblem{at(doc, item.Line),
				fmt.Sprintf("the item begins with the says of %s; make the says sentences differ", andList(matched))})
		}
	}
	for i, e := range limits {
		switch n := len(itemsOf[i]); {
		case n == 0:
			problems = append(problems, listProblem{c.claimsAt(e.Line),
				fmt.Sprintf("limit %s has no item in %s; add one that begins with its says", e.ID, doc)})
		case n > 1:
			var lines []string
			for _, item := range itemsOf[i] {
				lines = append(lines, at(doc, item.Line))
			}
			problems = append(problems, listProblem{c.claimsAt(e.Line),
				fmt.Sprintf("limit %s has %d items, at %s; keep one", e.ID, n, andList(lines))})
		}
	}
	return problems
}

// beginsWith reports whether the normalized item text begins with the normalized says: says,
// then the end of the text or a character that is neither a letter nor a digit. "Big files"
// begins "Big files, over 2 GB", but not "Big filesystems".
func beginsWith(text, says string) bool {
	if says == "" || !strings.HasPrefix(text, says) {
		return false
	}
	next, _ := utf8.DecodeRuneInString(text[len(says):])
	return len(text) == len(says) || !(unicode.IsLetter(next) || unicode.IsDigit(next))
}

// checkPage checks that the page on disk is what soundline page writes.
func (c *checker) checkPage() {
	if c.f.Page == "" {
		return
	}
	r := Result{Kind: KindPage, ID: c.f.Page, Status: OK, Message: "current", Where: c.claimsAt(c.f.PageLine)}
	want := renderPage(c.f)
	got, err := os.ReadFile(c.path(c.f.Page))
	info, lerr := os.Lstat(c.path(c.f.Page))
	switch {
	case !c.pageFolderInside():
		// soundline page refuses such a page, so it cannot be kept current there.
		r.Status, r.Code = Failed, CodePageStale
		r.Message = "is in a folder outside the folder of CLAIMS once links are resolved, where soundline page will not write it; set page to a path inside it"
	case lerr == nil && info.Mode()&os.ModeSymlink != 0:
		// soundline page does not write through a link, so the page cannot be kept current there.
		r.Status, r.Code = Failed, CodePageStale
		r.Message = "is a symbolic link, which soundline page does not write through; delete the link, then run soundline page"
	case errors.Is(err, os.ErrNotExist):
		r.Status, r.Code, r.Message = Failed, CodePageStale, "does not exist; run soundline page to write it"
	case err != nil:
		r.Status, r.Code, r.Message = Failed, CodePageStale, fmt.Sprintf("%v; make it readable, or run soundline page", fileError(err))
	case !bytes.Equal(got, want):
		r.Status, r.Code = Failed, CodePageStale
		r.Message = "differs from what soundline page writes from CLAIMS; run soundline page, and change CLAIMS rather than the page"
		r.Where = at(c.f.Page, firstDifferentLine(got, want))
	}
	c.add(r)
}

// firstDifferentLine returns the first line, from 1, on which a and b differ.
func firstDifferentLine(a, b []byte) int {
	n := min(len(a), len(b))
	i := 0
	for i < n && a[i] == b[i] {
		i++
	}
	return bytes.Count(a[:i], []byte("\n")) + 1
}

// pageFolderInside reports whether the page's folder, links resolved, is inside the folder of
// CLAIMS, links resolved: the test soundline page makes before it writes. A folder that does not
// exist yet is resolved as far as it exists. When the folder of CLAIMS cannot be resolved, the
// test is left to the read of the page.
func (c *checker) pageFolderInside() bool {
	abs, err := filepath.Abs(c.f.Dir)
	if err != nil {
		return true
	}
	root, err := filepath.EvalSymlinks(abs)
	if err != nil {
		return true
	}
	folder := resolveExisting(filepath.Dir(filepath.Join(abs, filepath.FromSlash(c.f.Page))))
	rel, err := filepath.Rel(root, folder)
	return err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)) && !filepath.IsAbs(rel)
}

// resolveExisting resolves the links in the longest part of path that exists, and joins the rest
// to it unchanged.
func resolveExisting(path string) string {
	var rest []string
	for {
		if resolved, err := filepath.EvalSymlinks(path); err == nil {
			return filepath.Join(append([]string{resolved}, rest...)...)
		}
		parent := filepath.Dir(path)
		if parent == path {
			return filepath.Join(append([]string{path}, rest...)...)
		}
		rest = append([]string{filepath.Base(path)}, rest...)
		path = parent
	}
}
