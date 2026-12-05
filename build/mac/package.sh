#!/bin/sh
# Builds mez's package for a Mac, <dist>/mez_<version>_macos.pkg (ADR-732),
# from the two Mac binaries `make dist` put in <dist>:
#
#   sh build/mac/package.sh v0.3.0 dist        (make mac-package)
#
# The two are joined into one universal binary with lipo and signed ad hoc,
# which Apple silicon requires of anything it runs (ADR-732, 2); mez.app is
# put together around it, its executable the script that opens the till;
# pkgbuild makes mez.app's package with the scripts, and productbuild the
# installer around it. On a Mac only: lipo, codesign, pkgbuild and
# productbuild are Apple's. The package is neither signed nor notarized, and
# macOS asks for Open Anyway before it opens it.
set -eu

usage="usage: package.sh <version> <dist folder>"
version=${1:?$usage}
dist=${2:?$usage}
here=$(cd "$(dirname "$0")" && pwd)

if [ "$(uname -s)" != Darwin ]; then
	echo "package.sh: the Mac's package is made on a Mac: lipo, codesign, pkgbuild and productbuild are Apple's" >&2
	exit 1
fi
# The version goes into two plists and a file name as it is.
case $version in
*[!A-Za-z0-9._+-]*)
	echo "package.sh: version $version: letters, digits, dots, dashes and pluses only" >&2
	exit 1
	;;
esac
# A bundle's and a package's version are numbers alone:
# v0.2.0-beta.5-8-g3790ceb1 is 0.2.0.
number=$(printf '%s\n' "$version" | sed -n 's/^v\{0,1\}\([0-9][0-9]*\.[0-9][0-9]*\.[0-9][0-9]*\).*/\1/p')
if [ -z "$number" ]; then
	number=0.0.0
fi

arm=$dist/mez_${version}_darwin_arm64
intel=$dist/mez_${version}_darwin_amd64
for binary in "$arm" "$intel"; do
	if [ ! -f "$binary" ]; then
		echo "package.sh: no $binary: run 'make dist' first" >&2
		exit 1
	fi
done
# A script that does not parse would end an install half done.
for script in "$here/mez-open" "$here/uninstall.sh" "$here/scripts/preinstall" "$here/scripts/postinstall"; do
	sh -n "$script"
done

work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
app=$work/root/mez.app
mkdir -p "$app/Contents/MacOS" "$app/Contents/Resources" "$work/scripts"

# One binary for both processors, signed after the join, which would
# otherwise leave each half with the signature Go's linker gave it alone.
# Signed outside the bundle: inside one with no Info.plist yet, codesign
# takes it for the app's own executable (the bundle's name) and seals the
# bundle's files into its signature, which every file put in after breaks
# ("invalid resource directory", seen on the runner, ADR-737).
joined=$work/mez
lipo -create -output "$joined" "$arm" "$intel"
lipo "$joined" -verify_arch arm64 x86_64
codesign --force --sign - "$joined"
server=$app/Contents/MacOS/mez
install -m 0755 "$joined" "$server"

sed -e "s|@VERSION@|$version|g" -e "s|@NUMBER@|$number|g" "$here/Info.plist" >"$app/Contents/Info.plist"
plutil -lint "$app/Contents/Info.plist"
printf 'APPL????' >"$app/Contents/PkgInfo"
install -m 0755 "$here/mez-open" "$app/Contents/MacOS/mez-open"
install -m 0755 "$here/uninstall.sh" "$app/Contents/Resources/uninstall.sh"
install -m 0644 "$here/mez.icns" "$here/newsyslog.conf" "$app/Contents/Resources/"
install -m 0755 "$here/scripts/preinstall" "$here/scripts/postinstall" "$work/scripts/"
# Checked where it will be, with the bundle whole around it.
codesign --verify --strict "$server"

# Owned by root at the install (pkgbuild's recommended ownership), put in
# /Applications and nowhere else (component.plist).
pkgbuild --root "$work/root" --component-plist "$here/component.plist" \
	--identifier com.mezpos.mez --version "$number" \
	--install-location /Applications --scripts "$work/scripts" \
	"$work/mez-app.pkg"

sed -e "s|@NUMBER@|$number|g" "$here/distribution.xml" >"$work/distribution.xml"
out=$dist/mez_${version}_macos.pkg
productbuild --distribution "$work/distribution.xml" --resources "$here/resources" \
	--package-path "$work" "$out"
echo "  mac-package $out ($(lipo -archs "$server"); not signed: macOS asks for Open Anyway, ADR-732, 2)"
