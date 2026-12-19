#!/bin/sh
# Build the release archives into dist/: VERSION=v1.2.3 sh scripts/dist.sh
#
#   dist/soundline_<version>_<os>_<arch>.tar.gz   linux and darwin, amd64 and arm64
#   dist/SHA256SUMS                               for sha256sum -c or shasum -a 256 -c
#
# Each archive holds one folder of the same name with soundline, LICENSE, README.md and
# CHANGELOG.md. The release workflow (.github/workflows/release.yml) runs this on a tag;
# docs/releasing.md says how to check it by hand. It replaces earlier archives and SHA256SUMS in
# dist/ and leaves other files there alone.
#
# The version: soundline prints the version in Go's build information, which go build (Go 1.24 and
# later) takes from the git tag on HEAD. So the binaries report VERSION only when HEAD carries the
# tag VERSION and nothing is changed or untracked. In that case, and always with DIST_RELEASE=yes,
# this script checks that the binary for this machine says so; otherwise it prints what that binary
# reports and goes on. That binary
# also lints soundline's own CLAIMS and checks that GREEN.md is what its page command writes; both
# run no command.
#
# Reproducible as far as the tools allow: the binaries are built with -trimpath and CGO off, so the
# same commit and Go version give the same bytes. The archives list their entries in a fixed
# order, owned by root (0), with fixed modes and every time set to SOURCE_DATE_EPOCH (the commit
# time of HEAD unless set), in ustar format; gzip leaves out the name and time. GNU tar and gzip
# (Linux) and bsdtar and Apple's gzip (macOS) compress differently, so archives match from run to
# run on one kind of machine, not across the two.
set -eu

fail() {
	echo "dist: $*" >&2
	exit 1
}

root=$(cd "$(dirname "$0")/.." && pwd -P)
cd "$root"

version=${VERSION:-}
[ -n "$version" ] || fail "set VERSION, as in: VERSION=v1.2.3 sh scripts/dist.sh"
# v<major>.<minor>.<patch> and an optional -suffix of letters, digits, dots and hyphens; no build
# metadata and no leading zeros.
if ! printf '%s\n' "$version" | grep -Eq '^v(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)(-[0-9A-Za-z][0-9A-Za-z.-]*)?$'; then
	fail "write VERSION as v1.2.3 or v1.2.3-rc.1; $version is neither"
fi
[ "$(printf '%s\n' "$version" | wc -l | tr -d ' ')" = 1 ] || fail "write VERSION on one line"

epoch=${SOURCE_DATE_EPOCH:-}
if [ -z "$epoch" ]; then
	epoch=$(git log -1 --format=%ct 2>/dev/null) || fail "set SOURCE_DATE_EPOCH; HEAD's commit time could not be read"
fi
case $epoch in '' | *[!0-9]*) fail "set SOURCE_DATE_EPOCH to seconds since 1970; $epoch is not that" ;; esac

# touch -t wants [[CC]YY]MMDDhhmm[.SS]; GNU date reads @<epoch>, BSD date takes -r.
if date -u -d "@0" >/dev/null 2>&1; then
	stamp=$(date -u -d "@$epoch" +%Y%m%d%H%M.%S)
else
	stamp=$(date -u -r "$epoch" +%Y%m%d%H%M.%S)
fi

if command -v sha256sum >/dev/null 2>&1; then
	sum() { sha256sum "$@"; }
elif command -v shasum >/dev/null 2>&1; then
	sum() { shasum -a 256 "$@"; }
else
	fail "install sha256sum or shasum; neither was found"
fi

# Owner, time and metadata options differ between GNU tar and bsdtar.
case $(tar --version 2>/dev/null | head -n 1) in
*"GNU tar"*)
	tarflags="--format=ustar --no-recursion --owner=root:0 --group=root:0 --mtime=@$epoch"
	;;
*bsdtar*)
	tarflags="--format=ustar --no-recursion --uid 0 --uname root --gid 0 --gname root --no-mac-metadata --no-xattrs --no-acls --no-fflags"
	;;
*) fail "install GNU tar or bsdtar; found: $(tar --version 2>&1 | head -n 1)" ;;
esac
# Apple's tar would otherwise add ._ files for extended attributes.
COPYFILE_DISABLE=1
export COPYFILE_DISABLE

for f in LICENSE README.md CHANGELOG.md; do
	[ -f "$f" ] || fail "add $f; every archive carries it"
done

# The same Go settings as the Makefile: the local toolchain only, and Go's own per-user build cache
# unless GOCACHE is set (never a shared folder such as /tmp/gocache).
GOTOOLCHAIN=${GOTOOLCHAIN:-local}
export GOTOOLCHAIN

# DIST_RELEASE=yes (the release workflow sets it): the binary must report VERSION exactly, or
# nothing is built for release.
release=${DIST_RELEASE:-no}
case $release in yes | no) ;; *) fail "set DIST_RELEASE to yes or no, not $release" ;; esac

# Does HEAD carry the tag VERSION, with nothing changed or untracked? Then the binaries say VERSION.
tagged=no
if [ "$(git tag --points-at HEAD 2>/dev/null | grep -Fx -- "$version" || true)" = "$version" ] &&
	[ -z "$(git status --porcelain 2>/dev/null)" ]; then
	tagged=yes
fi

mkdir -p dist
rm -f dist/soundline_*.tar.gz dist/SHA256SUMS
stage=$(mktemp -d "${TMPDIR:-/tmp}/soundline-dist.XXXXXX")
# A run that stops part way leaves no archives behind, so that none of a failed run is mistaken
# for a release.
finished=no
trap 'rm -rf "$stage"; [ "$finished" = yes ] || rm -f dist/soundline_*.tar.gz dist/SHA256SUMS' EXIT
trap 'exit 1' INT TERM

hostos=$(go env GOHOSTOS)
hostarch=$(go env GOHOSTARCH)
for target in linux/amd64 linux/arm64 darwin/amd64 darwin/arm64; do
	os=${target%/*}
	arch=${target#*/}
	name="soundline_${version}_${os}_${arch}"
	dir="$stage/$name"
	mkdir "$dir"
	echo "dist: building $name"
	GOOS=$os GOARCH=$arch CGO_ENABLED=0 go build -trimpath -ldflags "-s -w" -o "$dir/soundline" ./cmd/soundline
	if [ "$os/$arch" = "$hostos/$hostarch" ]; then
		got=$("$dir/soundline" version) || fail "$name: soundline version failed"
		if [ "$tagged" = yes ] || [ "$release" = yes ]; then
			[ "$got" = "soundline $version" ] || fail "$name reports \"$got\", not \"soundline $version\"; a release needs HEAD tagged $version and a clean tree"
		else
			echo "dist: HEAD does not carry the tag $version with a clean tree, so the binary reports: $got"
		fi
		# Both read CLAIMS and run no command.
		out=$("$dir/soundline" lint 2>&1) || fail "$name: soundline's own CLAIMS does not pass lint:
$out"
		out=$("$dir/soundline" page --check 2>&1) || fail "$name: GREEN.md differs from what this binary's soundline page writes:
$out"
	fi
	cp LICENSE README.md CHANGELOG.md "$dir/"
	chmod 0755 "$dir" "$dir/soundline"
	chmod 0644 "$dir/LICENSE" "$dir/README.md" "$dir/CHANGELOG.md"
	TZ=UTC0 touch -t "$stamp" "$dir" "$dir/soundline" "$dir/LICENSE" "$dir/README.md" "$dir/CHANGELOG.md"
	# Entries named one by one, sorted bytewise, so no folder order leaks in.
	# tar and gzip run one after the other, not in a pipe, so that set -e sees either one fail.
	# shellcheck disable=SC2086 # tarflags is a list of options
	(cd "$stage" && tar -c -f "$name.tar" $tarflags \
		"$name" "$name/CHANGELOG.md" "$name/LICENSE" "$name/README.md" "$name/soundline") ||
		fail "$name: tar failed"
	gzip -n -9 <"$stage/$name.tar" >"dist/$name.tar.gz" || fail "$name: gzip failed"
	rm -f "$stage/$name.tar"
done

for f in $(cd dist && LC_ALL=C ls soundline_*.tar.gz); do
	(cd dist && sum "$f") >>"$stage/SHA256SUMS" || fail "$f: the SHA-256 sum failed"
done
mv "$stage/SHA256SUMS" dist/SHA256SUMS
finished=yes
echo "dist: wrote $(LC_ALL=C ls dist/soundline_*.tar.gz | wc -l | tr -d ' ') archives and SHA256SUMS to dist/:"
cat dist/SHA256SUMS
