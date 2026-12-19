#!/usr/bin/env bash
# soundline demo: what soundline catches when a coding agent changes a repository.
#
# Run from anywhere inside the soundline checkout:
#
#     bash examples/demo/run.sh      (or: make demo)
#
# Needs Go and bash (3.2 or later). It builds soundline from this checkout (or uses $SOUNDLINE if
# set), copies examples/go-module into a temporary folder, tells the story there, and deletes the
# folder at the end, also when a step fails. KEEP=1 keeps it and names it on standard error.
# Nothing outside that folder is touched.
#
# The output must stay the same as transcript.txt on macOS and Linux; scripts/demo-check.sh checks
# that, so run it after any change here and copy the new output into transcript.txt. Nothing that
# differs between machines or runs may reach standard output: no temporary path, date, duration or
# version.
set -euo pipefail

# An exported CDPATH would make cd print the folder and change the paths below.
unset CDPATH
here=$(cd "$(dirname "$0")" && pwd)
root=$(cd "$here/../.." && pwd)
work=$(mktemp -d "${TMPDIR:-/tmp}/soundline-demo.XXXXXX")
if [[ "${KEEP:-}" == 1 ]]; then
	trap 'echo "Demo folder kept at: $work" >&2' EXIT
else
	trap 'rm -rf "$work"' EXIT
fi
trap 'exit 1' HUP INT TERM

if [[ -t 1 ]]; then
	say() { printf '\n\033[1m%s\033[0m\n' "$*"; }
else
	say() { printf '\n%s\n' "$*"; }
fi
note() { printf '%s\n' "$*"; }
show() { printf '\n$ %s\n' "$*"; }
# block: stdin, indented by four spaces, as text shown on screen.
block() { while IFS= read -r line; do printf '    %s\n' "$line"; done; }

# Plain messages; the local Go toolchain and the caller's build cache; no go.work from outside; the
# large-file test stays skipped.
export LC_ALL=C LANG=C
export GOTOOLCHAIN=local GOFLAGS= GOWORK=off
unset WORDCOUNT_LARGE NO_COLOR FORCE_COLOR

# die MESSAGE: stops the demo with a message on standard error and exit status 1.
die() { echo "demo: $*" >&2; exit 1; }

if [[ -n "${SOUNDLINE:-}" ]]; then
	# Made absolute now, since the story runs in another folder.
	case $SOUNDLINE in
	/*) sl=$SOUNDLINE ;;
	*/*) sl="$PWD/$SOUNDLINE" ;;
	*) sl=$(command -v "$SOUNDLINE") || die "SOUNDLINE names no program: $SOUNDLINE" ;;
	esac
	[[ -x "$sl" ]] || die "SOUNDLINE names no program: $SOUNDLINE"
else
	say "Building soundline from this checkout"
	(cd "$root" && go build -trimpath -o "$work/bin/soundline" ./cmd/soundline)
	sl="$work/bin/soundline"
fi

# run_sl WANT ARGS...: shows the command, runs soundline, and shows its exit status. The demo stops
# when the status is not WANT, the one the story expects, so it never ends well when soundline
# cannot run or behaves otherwise.
run_sl() {
	local want=$1
	shift
	show "soundline $*"
	set +e
	"$sl" "$@"
	local code=$?
	set -e
	note "(exit $code)"
	[[ $code == "$want" ]] || die "soundline $* exited $code, but the story expects $want"
}

# replace_line FILE OLD NEW: replaces each line of FILE that is exactly OLD with NEW. Portable,
# unlike sed -i; it keeps the file's mode, and backslashes in OLD and NEW are taken as written.
replace_line() {
	OLD=$2 NEW=$3 awk '$0 == ENVIRON["OLD"] { print ENVIRON["NEW"]; n++; next } { print }
		END { if (!n) exit 1 }' "$1" >"$work/edit.tmp" ||
		die "$1 has no line: $2"
	cat "$work/edit.tmp" >"$1"
}

# drop_entry FILE HEADING: deletes an entry of a CLAIMS file, from its heading to the next one.
drop_entry() {
	H=$2 awk '/^== / { drop = ($0 == ENVIRON["H"]); if (drop) n++ } !drop
		END { if (!n) exit 1 }' "$1" >"$work/edit.tmp" ||
		die "$1 has no entry: $2"
	cat "$work/edit.tmp" >"$1"
}

# Only the example's own files are copied, so that a test binary or other leftovers in the checkout
# cannot change the run: the files git tracks there, or, outside a git work tree (or before they
# are tracked), the files the example has.
example="$root/examples/go-module"
files=$(git -C "$example" ls-files 2>/dev/null || true)
if [[ -z "$files" ]]; then
	files=".gitignore CLAIMS GREEN.md README.md go.mod limits_test.go wordcount.go wordcount_test.go"
fi
mkdir "$work/wordcount"
for f in $files; do
	[[ -f "$example/$f" ]] || die "examples/go-module has no file $f"
	mkdir -p "$work/wordcount/$(dirname "$f")"
	cp "$example/$f" "$work/wordcount/$f"
done
cd "$work/wordcount"

note
note "wordcount is a small Go module with a CLAIMS file (examples/go-module). Its Count function"
note "counts words. Its CLAIMS file has three tested claims, a limit (a tab does not separate"
note "words), a count of the tests written in its README, a suite and a skipped test."

say "Step 1: green, then a reviewer reads the code"
note "The example starts green."
run_sl 0 check

note
note "A reviewer (a person, not the agent) reads wordcount.go and adds a read claim to CLAIMS."
note "The example has none, because no person has read it in the repository."
cat >"$work/claim.txt" <<'EOF'

== claim separators
says: Only the space, the line feed and the carriage return separate words.
level: read
files: wordcount.go
by: a reviewer
EOF
cat "$work/claim.txt" >>CLAIMS
sed -e '1d' "$work/claim.txt" | block
note "Then the reviewer stamps it. A stamp is a person's word that they read the files,"
note "never an agent's: check fails when any of them changes."
run_sl 0 stamp separators
note "CLAIMS changed, so the page that says what green means is written again."
run_sl 0 page
run_sl 0 check

say "Step 2: the agent makes tabs separate words"
note "A coding agent changes one line of wordcount.go:"
tab=$(printf '\t')
replace_line wordcount.go "$tab${tab}case ' ', '\\n', '\\r':" "$tab${tab}case ' ', '\\t', '\\n', '\\r':"
printf '%s\n' "before: case ' ', '\n', '\r':" "after:  case ' ', '\t', '\n', '\r':" | block
note "One change, two failures."
run_sl 1 check
note "The limit's case passes now, so the limit no longer holds: delete the limit and its case."
note "And wordcount.go is not the file the reviewer read, so the read claim is stale."

say "Step 3: the agent adds tests"
note "The agent adds TestTabSeparators, and TestNoBreakSpace, which skips itself."
cat >>wordcount_test.go <<'EOF'

func TestTabSeparators(t *testing.T) {
	if got := Count("one\ttwo"); got != 2 {
		t.Errorf("Count(%q) = %d, want 2", "one\ttwo", got)
	}
}

func TestNoBreakSpace(t *testing.T) {
	t.Skip("not decided yet")
}
EOF
run_sl 1 check
note "The README still says the package has 4 tests, and nothing in CLAIMS says why"
note "TestNoBreakSpace is skipped."

say "Step 4: the fixes"
note "- The limit and its case are deleted: the tabs entry in CLAIMS, and limits_test.go,"
note "  which is taken out of trusted too."
drop_entry CLAIMS "== limit tabs"
replace_line CLAIMS "trusted: wordcount_test.go limits_test.go" "trusted: wordcount_test.go"
rm limits_test.go
note "- The README's number is corrected: The package has 6 tests."
replace_line README.md \
	"The package has 4 tests. One of them, \`TestLargeFile\`, is skipped unless the variable" \
	"The package has 6 tests. One of them, \`TestLargeFile\`, is skipped unless the variable"
note "- A skip with a real reason is added to CLAIMS:"
cat >"$work/skip.txt" <<'EOF'

== skip TestNoBreakSpace
because: The owner has not decided whether a no-break space separates words.
EOF
cat "$work/skip.txt" >>CLAIMS
sed -e '1d' "$work/skip.txt" | block
note "- The reviewer reads wordcount.go again, corrects the claim's sentence, and stamps it."
replace_line CLAIMS \
	"says: Only the space, the line feed and the carriage return separate words." \
	"says: Only the space, the tab, the line feed and the carriage return separate words."
note "    says: Only the space, the tab, the line feed and the carriage return separate words."
run_sl 0 stamp separators

say "Step 5: green again"
run_sl 0 page
run_sl 0 check
note
note "The first lines of the page:"
show "head -n 7 GREEN.md"
head -n 7 GREEN.md

say "What happened"
note "- One change by the agent broke two things a test run alone would not show: a limit that"
note "  no longer holds, and code that is no longer what a person read."
note "- New tests made a number in the README wrong, and a skip with no reason failed the build."
note "- Only a person's stamp brings a read claim back. GREEN.md says what green means here."
