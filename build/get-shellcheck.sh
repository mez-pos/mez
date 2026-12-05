#!/bin/sh
# Installs shellcheck, at the version make check pins, into the folder it
# names: `make shellcheck` runs it over every shell script of ours. The
# archive is checked against the SHA-256 its release on GitHub lists before
# anything in it is unpacked: a version with no checksum here is refused.
#
#   sh build/get-shellcheck.sh v0.11.0 bin
set -eu

version=${1:?usage: get-shellcheck.sh <version> <folder>}
dir=${2:?usage: get-shellcheck.sh <version> <folder>}

case "$(uname -s)/$(uname -m)" in
Linux/x86_64) platform=linux.x86_64 ;;
Linux/aarch64 | Linux/arm64) platform=linux.aarch64 ;;
Darwin/x86_64) platform=darwin.x86_64 ;;
Darwin/arm64) platform=darwin.aarch64 ;;
MINGW*/* | MSYS*/* | CYGWIN*/*) platform=windows ;;
*)
	echo "get-shellcheck.sh: no shellcheck build for $(uname -s) $(uname -m): put shellcheck $version in $dir yourself" >&2
	exit 1
	;;
esac

# Each archive's SHA-256, as its release lists it.
case $version/$platform in
v0.11.0/linux.x86_64) sum=b7af85e41cc99489dcc21d66c6d5f3685138f06d34651e6d34b42ec6d54fe6f6 ;;
v0.11.0/linux.aarch64) sum=68a8133197a50beb8803f8d42f9908d1af1c5540d4bb05fdfca8c1fa47decefc ;;
v0.11.0/darwin.x86_64) sum=c2c15e08df0e8fbc374c335b230a7ee958c313fa5714817a59aa59f1aa594f51 ;;
v0.11.0/darwin.aarch64) sum=339b930feb1ea764467013cc1f72d09cd6b869ebf1013296ba9055ab2ffbd26f ;;
v0.11.0/windows) sum=8a4e35ab0b331c85d73567b12f2a444df187f483e5079ceffa6bda1faa2e740e ;;
*)
	echo "get-shellcheck.sh: no checksum for shellcheck $version on $platform: add the release's own here" >&2
	exit 1
	;;
esac

archive=shellcheck-$version.$platform.tar.gz
if [ "$platform" = windows ]; then
	archive=shellcheck-$version.zip
fi

tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
curl -fsSL -o "$tmp/$archive" "https://github.com/koalaman/shellcheck/releases/download/$version/$archive"

if command -v sha256sum >/dev/null 2>&1; then
	got=$(sha256sum "$tmp/$archive")
else
	got=$(shasum -a 256 "$tmp/$archive")
fi
got=${got%% *}
if [ "$got" != "$sum" ]; then
	echo "get-shellcheck.sh: $archive has SHA-256 $got, and its release lists $sum: not installed" >&2
	exit 1
fi

mkdir -p "$dir"
if [ "$platform" = windows ]; then
	unzip -q -o "$tmp/$archive" shellcheck.exe -d "$tmp"
	mv "$tmp/shellcheck.exe" "$dir/shellcheck.exe"
else
	tar -xzf "$tmp/$archive" -C "$tmp"
	mv "$tmp/shellcheck-$version/shellcheck" "$dir/shellcheck"
	chmod 0755 "$dir/shellcheck"
fi
echo "  shellcheck $version in $dir"
