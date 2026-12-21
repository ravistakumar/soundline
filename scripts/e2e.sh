#!/bin/sh
# End-to-end check of soundline as a person or a CI job uses it: a freshly built binary, a tiny Go
# module in a temporary folder whose CLAIMS file has every kind of entry, and real go test runs.
# CI runs it on Linux and macOS (`sh scripts/e2e.sh`).
#
#   1. stamp, page, then check: green, exit 0
#   2. one thing broken at a time, each in a fresh copy of the module: a limit whose case now
#      passes, a stale count, a skipped test that no skip names, an edited read file, a stale
#      page; each fails with its code, exit 1, and a last line that says so
#   3. a problem in CLAIMS: lint exits 1; check exits 2 and runs nothing
#   4. check --json parses (with python3, when there is one), --only, --summary
#   5. lint, page, list and stamp run no command
#   6. page refuses to write through a symbolic link
#   7. init writes a file that lints, and never writes over one; without a test command to find, it
#      says to put one in
#   8. version, an unknown command
#
# The script stops at the first check that fails and says why. It writes only under a temporary
# folder, which it removes. It needs go; Go runs with GOTOOLCHAIN=local unless that is set.
set -eu

fail() {
	echo "e2e: FAIL: $*" >&2
	exit 1
}
step() { printf '\n== %s ==\n' "$*"; }

root=$(cd "$(dirname "$0")/.." && pwd -P)
tmp=$(mktemp -d "${TMPDIR:-/tmp}/soundline-e2e.XXXXXX")
# Every path below is under $tmp: never go on without it.
case $tmp in
/*/soundline-e2e.*) [ -d "$tmp" ] || { echo "e2e: FAIL: mktemp made no folder" >&2; exit 1; } ;;
*) echo "e2e: FAIL: mktemp gave no folder: '$tmp'" >&2; exit 1 ;;
esac
trap 'rm -rf "$tmp"' EXIT
trap 'exit 1' INT TERM

GOTOOLCHAIN=${GOTOOLCHAIN:-local}
LC_ALL=C
LANG=C
export GOTOOLCHAIN LC_ALL LANG
# The skipped test runs when this names a file; here it must stay skipped.
unset WORDCOUNT_LARGE

step "build"
(cd "$root" && go build -o "$tmp/bin/soundline" ./cmd/soundline)
PATH="$tmp/bin:$PATH"
export PATH
soundline version

# run DIR ARGS...: run soundline ARGS in DIR. Sets out (standard output and error together),
# last (the last line of out) and rc.
run() {
	dir=$1
	shift
	set +e
	out=$(cd "$dir" && soundline "$@" 2>&1)
	rc=$?
	set -e
	last=$(printf '%s\n' "$out" | tail -n 1)
	printf '$ soundline %s\n%s\n(exit %s)\n' "$*" "$out" "$rc"
}

# expect_exit N: the last run exited N.
expect_exit() {
	[ "$rc" -eq "$1" ] || fail "soundline exited $rc, want $1"
}

# expect_out TEXT: a line of the last run's output holds TEXT.
expect_out() {
	printf '%s\n' "$out" | grep -Fq -- "$1" || fail "the output has no line with: $1"
}

# expect_green: the last run was check, and every check held.
expect_green() {
	expect_exit 0
	case $last in
	"soundline: ok: all "*" checks held; 1 assumed claim is not checked") ;;
	*) fail "check exited 0 with the last line: $last" ;;
	esac
	if printf '%s\n' "$out" | grep -q '^FAIL  '; then
		fail "check exited 0, but a check failed"
	fi
}

# expect_failed KIND_ID CODE: the last run was check, and exactly one check failed: KIND_ID, with
# CODE.
expect_failed() {
	expect_exit 1
	printf '%s\n' "$out" | grep -q "^FAIL  $1: .* \\[$2\\]\$" ||
		fail "no line FAIL  $1: ... [$2]"
	failed=$(printf '%s\n' "$out" | grep -c '^FAIL  ' || true)
	[ "$failed" -eq 1 ] || fail "$failed checks failed, want only $1"
	case $last in
	"soundline: FAILED: 1 of "*" checks failed; 1 assumed claim is not checked") ;;
	*) fail "check exited 1 with the last line: $last" ;;
	esac
}

# copy NAME: a fresh copy of the green module, at $case, to break one thing in.
copy() {
	case="$tmp/$1"
	cp -R "$green" "$case"
}

step "a tiny Go module: stamp, page, and a green check"
green="$tmp/green"
mkdir "$green"
cat >"$green/go.mod" <<'EOF'
module example.com/wordcount

go 1.21
EOF
cat >"$green/wordcount.go" <<'EOF'
// Package wordcount counts the words in a text.
package wordcount

import "strings"

// Count returns the number of words in s. Only spaces separate words.
func Count(s string) int {
	n := 0
	for _, w := range strings.Split(s, " ") {
		if w != "" {
			n++
		}
	}
	return n
}
EOF
cat >"$green/wordcount_test.go" <<'EOF'
package wordcount

import (
	"os"
	"testing"
)

func TestSpaces(t *testing.T) {
	if n := Count("one two  three"); n != 3 {
		t.Fatalf("Count gave %d, want 3", n)
	}
}

func TestLargeFile(t *testing.T) {
	path := os.Getenv("WORDCOUNT_LARGE")
	if path == "" {
		t.Skip("set WORDCOUNT_LARGE to a large text file")
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if Count(string(data)) == 0 {
		t.Fatal("no words")
	}
}
EOF
cat >"$green/limits_test.go" <<'EOF'
//go:build limits

package wordcount

import "testing"

// TestTabs is the case of the limit tabs: it fails while a tab does not separate words.
func TestTabs(t *testing.T) {
	if n := Count("one\ttwo"); n != 2 {
		t.Fatalf("tabs are not separators: Count gave %d, want 2", n)
	}
}
EOF
cat >"$green/README.md" <<'EOF'
# wordcount

wordcount exports 1 function, Count.

## Limits

- A tab does not separate words.
EOF
cat >"$green/DESIGN.md" <<'EOF'
# Design

## Why spaces only

Splitting on spaces alone keeps Count short. Tabs are a stated limit.
EOF
cat >"$green/CLAIMS" <<'EOF'
# The claims of a tiny module, for soundline's end-to-end check.
format: 1
title: wordcount
page: GREEN.md
timeout: 120s
trusted: CLAIMS wordcount_test.go limits_test.go
limits-doc: README.md#limits

== claim counts-spaces
says: Words separated by spaces are counted.
level: tested
run: go test -count=1 -run 'TestSpaces$' -v .
passes-with: --- PASS: TestSpaces

== claim tests-read
says: The tests check what their names say.
level: read
files: wordcount_test.go limits_test.go
by: the maintainer

== claim spaces-only
says: Splitting on spaces alone is enough here.
level: argued
argument: DESIGN.md#why-spaces-only

== claim utf8
says: Input is UTF-8.
level: assumed

== limit tabs
says: A tab does not separate words.
run: go test -count=1 -tags limits -run 'TestTabs$' .
fails-with: tabs are not separators

== count functions
says: The functions the package exports.
run: grep -c '^func [A-Z]' wordcount.go
in: README.md: exports {} function

== suite go
run: go test -count=1 -json ./...
format: go-test-json

== skip TestLargeFile
because: It needs a large text file, named by WORDCOUNT_LARGE.
EOF

run "$green" lint
expect_exit 0
expect_out "soundline: lint: CLAIMS: 0 problems; 4 claims, 1 limit, 1 count, 1 suite and 1 skip"

run "$green" check
expect_exit 1
expect_out "[E-READ-UNSTAMPED]"
expect_out "[E-PAGE-STALE]"

cp "$green/CLAIMS" "$tmp/unstamped"
run "$green" stamp tests-read
expect_exit 0
expect_out "stamped tests-read: sha256:"
expect_out "Stamp only after the files were read: check fails when any of them changes."
digests=$(grep -c '^digest: sha256:[0-9a-f]\{64\}$' "$green/CLAIMS" || true)
[ "$digests" -eq 1 ] || fail "stamp wrote $digests digest lines, want 1"
changed=$(diff "$tmp/unstamped" "$green/CLAIMS" | grep -c '^[<>]' || true)
[ "$changed" -eq 1 ] || fail "stamp changed $changed lines of CLAIMS, want only the new digest line"

run "$green" page
expect_exit 0
[ "$out" = "soundline: page: wrote GREEN.md" ] || fail "page printed: $out"
run "$green" page
expect_exit 0
[ "$out" = "soundline: page: GREEN.md is current; nothing was written" ] || fail "page printed: $out"
run "$green" page --check
expect_exit 0
sh "$root/scripts/links.sh" "$green/GREEN.md" || fail "GREEN.md has a broken link"
for heading in "# What a green build means in wordcount" "## Limits" "### Tested" "### Read" \
	"### Argued" "### Assumed" "## Numbers in the documents" "## Skipped tests" \
	"## What a green build does not show" "## To trust a green build, read"; do
	grep -Fxq -- "$heading" "$green/GREEN.md" || fail "GREEN.md has no line: $heading"
done

run "$green" check
expect_green

step "a limit whose case now passes: E-LIMIT-PASSED"
copy limit-passed
# Count now splits on tabs too, so the case of the limit tabs passes.
cat >"$case/wordcount.go" <<'EOF'
// Package wordcount counts the words in a text.
package wordcount

import "strings"

// Count returns the number of words in s.
func Count(s string) int {
	return len(strings.Fields(s))
}
EOF
run "$case" check --summary "$tmp/summary.md"
expect_failed "limit tabs" E-LIMIT-PASSED
grep -q '^### soundline: FAILED: 1 of [0-9]* checks failed; 1 assumed claim is not checked$' "$tmp/summary.md" ||
	fail "the summary has no heading with the last line"
grep -Fq '| limit | tabs | E-LIMIT-PASSED | ' "$tmp/summary.md" || fail "the summary has no row for the limit tabs"

step "a stale count: E-COUNT-MISMATCH"
copy count-mismatch
cat >>"$case/wordcount.go" <<'EOF'

// Lines returns the number of line breaks in s.
func Lines(s string) int {
	return strings.Count(s, "\n")
}
EOF
run "$case" check
expect_failed "count functions" E-COUNT-MISMATCH

step "a skipped test that no skip names: E-SKIP-NO-ENTRY"
copy skip-no-entry
cat >"$case/extra_test.go" <<'EOF'
package wordcount

import "testing"

func TestExtra(t *testing.T) {
	t.Skip("not written yet")
}
EOF
run "$case" check
expect_failed "skip TestExtra" E-SKIP-NO-ENTRY

step "an edited read file: E-READ-STALE"
copy read-stale
printf '\n// TestSpaces needs a case with tabs.\n' >>"$case/wordcount_test.go"
run "$case" check
expect_failed "claim tests-read" E-READ-STALE

step "a page edited by hand: E-PAGE-STALE"
copy page-stale
printf '\nEdited by hand.\n' >>"$case/GREEN.md"
run "$case" page --check
expect_exit 1
expect_out "soundline: page: GREEN.md is out of date; run soundline page"
run "$case" check
expect_failed "page GREEN.md" E-PAGE-STALE

step "a problem in CLAIMS: lint exits 1, check exits 2 and runs nothing"
copy lint-problem
printf '\n== claim\nsays: A claim without an ID.\nlevel: tested\nrun: touch ran-anyway\n' >>"$case/CLAIMS"
run "$case" lint
expect_exit 1
expect_out "[E-FILE-"
case $last in
"soundline: lint: CLAIMS: "*" problem"*) ;;
*) fail "lint's last line: $last" ;;
esac
run "$case" check
expect_exit 2
case $last in
"soundline: FAILED: CLAIMS has "*"; nothing was run") ;;
*) fail "check's last line: $last" ;;
esac
if printf '%s\n' "$out" | grep -Eq '^(ok    |FAIL  )'; then
	fail "check printed a result for a file with problems"
fi
[ ! -e "$case/ran-anyway" ] || fail "check ran a command of a file with problems"

step "check --json and --only"
set +e
json=$(cd "$green" && soundline check --json)
rc=$?
set -e
expect_exit 0
if command -v python3 >/dev/null 2>&1; then
	printf '%s' "$json" | python3 -c '
import json, sys
d = json.load(sys.stdin)
assert set(d) == {"file", "ok", "partial", "checks", "failed", "assumed", "results", "problems"}, sorted(d)
assert d["ok"] is True and d["failed"] == 0 and d["assumed"] == 1 and d["problems"] == [], d
assert d["checks"] == len(d["results"]) > 0, d
for r in d["results"]:
    assert set(r) == {"kind", "id", "status", "code", "message", "detail", "where", "duration_ms"}, r
    assert r["status"] == "ok", r
' || fail "check --json printed JSON that is not as documented"
	echo "check --json: parsed with python3"
else
	echo "check --json: python3 is not here, so the JSON was not parsed"
fi
run "$green" check --only counts-spaces
expect_exit 0
[ "$last" = "soundline: ok: 1 check held (only the entries named by --only)" ] || fail "check --only: $last"

step "lint, page, list and stamp run no command"
quiet="$tmp/quiet"
mkdir "$quiet"
printf 'This file has 1 note.\n' >"$quiet/notes.txt"
cat >"$quiet/CLAIMS" <<'EOF'
# Each command here leaves a file named ran-*: only check may run them.
format: 1
page: GREEN.md

== claim tested
says: A tested claim.
level: tested
run: touch ran-claim

== claim read
says: A read claim.
level: read
files: notes.txt

== limit case
says: A limit.
run: touch ran-limit; exit 1
fails-with: never

== count number
says: A number.
run: touch ran-count; echo 1
in: notes.txt: {} note

== suite lines
run: touch ran-suite
format: lines
EOF
for args in "lint" "lint --json" "page" "page --check" "page --out -" "list" "list --json" "stamp read"; do
	# Each string is the words of one command line, split on purpose.
	# shellcheck disable=SC2086
	run "$quiet" $args
	expect_exit 0
done
for f in "$quiet"/ran-*; do
	[ ! -e "$f" ] || fail "lint, page, list or stamp ran a command: $f exists"
done
run "$quiet" check
for f in ran-claim ran-limit ran-count ran-suite; do
	[ -e "$quiet/$f" ] || fail "check did not run the command that writes $f, so this step shows nothing"
done

step "page refuses to write through a symbolic link"
copy linked
rm "$case/GREEN.md"
printf 'not a page\n' >"$tmp/outside.md"
ln -s ../outside.md "$case/GREEN.md"
run "$case" page
expect_exit 2
case $out in
"soundline: page: GREEN.md is a symbolic link"*) ;;
*) fail "page through a link printed: $out" ;;
esac
[ "$(cat "$tmp/outside.md")" = "not a page" ] || fail "page wrote through a symbolic link"

step "init writes a CLAIMS file that lints, and never writes over one"
fresh="$tmp/fresh"
mkdir "$fresh"
printf 'module example.com/fresh\n\ngo 1.21\n' >"$fresh/go.mod"
run "$fresh" init
expect_exit 0
[ "$last" = "next: soundline page, then soundline check" ] || fail "init's last line: $last"
grep -Fxq 'run: go test ./...' "$fresh/CLAIMS" || fail "init did not use go test ./... for a Go module"
grep -Fxq 'format: go-test-json' "$fresh/CLAIMS" || fail "init wrote no go suite for a Go module"
run "$fresh" lint
expect_exit 0
cp "$fresh/CLAIMS" "$tmp/init-before"
run "$fresh" init
expect_exit 2
cmp -s "$fresh/CLAIMS" "$tmp/init-before" || fail "init changed a CLAIMS file that existed"

step "init in an empty folder says to put in the test command"
empty="$tmp/empty"
mkdir "$empty"
run "$empty" init
expect_exit 0
[ "$last" = "next: put your test command in CLAIMS, then soundline page, then soundline check" ] ||
	fail "init's last line in an empty folder: $last"
run "$empty" lint
expect_exit 0

step "version and an unknown command"
run "$tmp" version
expect_exit 0
case $out in
"soundline "?*) ;;
*) fail "version printed: $out" ;;
esac
run "$tmp" frob
expect_exit 2
[ "$out" = "soundline: frob is not a command; run soundline help" ] || fail "an unknown command printed: $out"

printf '\ne2e: all checks passed\n'
