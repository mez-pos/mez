#!/bin/sh
# What a release needs beside the binaries: its compose file, their
# checksums, and its notes. The release workflow
# (.github/workflows/release.yml) runs all three; so can anyone, to see
# what a release would say before it is made.
#
#   build/release.sh compose DIR [VERSION]    write DIR/docker-compose.yml
#   build/release.sh checksums DIR            write DIR/mez_<version>_checksums.txt
#   build/release.sh notes [VERSION]          print the notes for VERSION (a tag)
#
# VERSION defaults to what `git describe` says of HEAD, as the Makefile's does.

set -eu

version() {
	git describe --tags --always --dirty 2>/dev/null || echo dev
}

# sha256 of each file given, as `sha256sum` prints it. macOS has shasum.
sums() {
	if command -v sha256sum >/dev/null 2>&1; then
		sha256sum "$@"
	else
		shasum -a 256 "$@"
	fi
}

# The image a release pushes, and the tag build/docker-compose.yml names it
# by in the repository, where no release has written its version (ADR-740).
image=ghcr.io/mez-pos/mez
unreleased=unreleased

# compose writes the release's docker-compose.yml: the repository's, with
# its image's tag the version's, without its v, as the image is tagged. It
# runs as downloaded, so it refuses a file that still builds from source or
# names the image other than once, and a version that is not a tag.
compose() {
	dir=${1:?usage: release.sh compose DIR [VERSION]}
	v=${2:-$(version)}
	tag=${v#v}
	src=$(dirname "$0")/docker-compose.yml
	case "$tag" in
	"" | [.-]* | *[!A-Za-z0-9._-]*)
		echo "release.sh: $v cannot be an image's tag" >&2
		exit 1
		;;
	esac
	n=$(grep -c "^    image: $image:$unreleased\$" "$src" || true)
	if [ "$n" != 1 ]; then
		echo "release.sh: $src names $image:$unreleased $n times, not once" >&2
		exit 1
	fi
	if grep -q "^ *build:" "$src"; then
		echo "release.sh: $src builds from source; a release's runs as downloaded" >&2
		exit 1
	fi
	mkdir -p "$dir"
	sed "s|^    image: $image:$unreleased\$|    image: $image:$tag|" "$src" >"$dir/docker-compose.yml.tmp"
	mv "$dir/docker-compose.yml.tmp" "$dir/docker-compose.yml"
	echo "  compose $dir/docker-compose.yml ($image:$tag)"
}

checksums() {
	dir=${1:?usage: release.sh checksums DIR}
	v=${2:-$(version)}
	out="mez_${v}_checksums.txt"
	# In the directory, so the file names in it are bare: it is checked from
	# wherever the files were downloaded to. Sorted by name, in the C locale,
	# so that two runs over the same files make the same file. Text files (the
	# unit, the compose file) are summed in binary mode like the rest: a
	# checksum that depended on a line ending would be no checksum.
	(
		cd "$dir"
		rm -f "$out"
		# The release's own files, named by make: ls is safe with them.
		# shellcheck disable=SC2012
		files=$(ls -1 | LC_ALL=C sort)
		[ -n "$files" ] || { echo "release.sh: nothing in $dir to sum" >&2; exit 1; }
		# shellcheck disable=SC2086
		sums -b $files | sed 's/ \*/  /' >"$out.tmp"
		mv "$out.tmp" "$out"
	)
	echo "  checksums $dir/$out"
}

# tablet_app is what the notes say of the tablet app, from TABLET_APP (the
# release workflow's yes or no; ADR-421). Unset, as on a developer's run,
# nothing.
tablet_app() {
	case "${TABLET_APP:-}" in
	yes)
		printf '\n%s\n' "**The mez app for Android tablets** comes with mez, in every download above and the Docker image: a tablet on the venue's wifi gets it from the venue's PC. In the back office, Devices, **Pair a device** for a till or a kitchen display shows one code to scan, and a tablet that scans it is offered the app before it pairs. The same package is here as \`mez_${v}_android.apk\`, for a tablet that cannot fetch it from its PC: copy it to the tablet and open it there."
		;;
	no)
		printf '\n%s\n' "**This release carries no tablet app.** It was made without the app's signing key; tablets use mez in their browser, as before."
		;;
	esac
}

# tablet_row is the app's line in the table of downloads, when the release
# has one (ADR-747).
tablet_row() {
	if [ "${TABLET_APP:-}" = yes ]; then
		printf '\n%s' "| An Android tablet, for a till or a kitchen display | Nothing: it gets the app from the venue's PC. \`mez_${v}_android.apk\` is the same app as a file |"
	fi
}

notes() {
	v=${1:-$(version)}
	# The tag before this one, if there is one: what is new is what came since.
	prev=$(git describe --tags --abbrev=0 "$v^" 2>/dev/null || true)
	if [ -n "$prev" ]; then
		range="$prev..$v"
		since="since $prev"
	else
		range="$v"
		since="in this first release"
	fi

	cat <<EOF
## Installing

| You have | Download |
|---|---|
| Windows 10 or 11 | \`mez_${v}_windows_amd64_setup.exe\`, the installer |
| Linux, 64-bit | \`mez_${v}_linux_amd64\`, with \`mez.service\` |
| A Raspberry Pi 4 or 5 | \`mez_${v}_linux_arm64\`, with \`mez.service\` |
| Docker | \`docker-compose.yml\`, in a folder of its own: \`docker compose up -d\` there pulls \`ghcr.io/mez-pos/mez:${v#v}\` |
| A Mac, Apple silicon or Intel, macOS 12 or later | \`mez_${v}_macos.pkg\`, the installer |
| macOS, the bare binary, Apple silicon | \`mez_${v}_darwin_arm64\` |
| macOS, the bare binary, Intel | \`mez_${v}_darwin_amd64\` |$(tablet_row)

[docs/deploy.md](https://github.com/mez-pos/mez/blob/${v}/docs/deploy.md) says what to do with each.
$(tablet_app)

**Windows will warn you about the installer.** It is not signed, so
SmartScreen says "Windows protected your PC". Choose **More info**, then
**Run anyway**, after checking the file is the one published here:

\`\`\`powershell
Get-FileHash .\\mez_${v}_windows_amd64_setup.exe -Algorithm SHA256
\`\`\`

and compare it with the line for that file in \`mez_${v}_checksums.txt\`. On
Linux: \`sha256sum -c mez_${v}_checksums.txt --ignore-missing\`.

**A Mac will refuse the package the first time.** It is not signed or
notarized, so macOS says it cannot check it for malicious software (on
older versions, that it is from an unidentified developer). Check first
that the file is the one published here, in Terminal:

\`\`\`sh
shasum -a 256 mez_${v}_macos.pkg
\`\`\`

and compare it with its line in \`mez_${v}_checksums.txt\`. Then, where
macOS refused it, choose **Done**, open System Settings, **Privacy &
Security**, and choose **Open Anyway** beside the line about
\`mez_${v}_macos.pkg\`; give your password, and the installer opens. It
sets mez up to start with the Mac, before anyone signs in, and opens the
venue's setup in your browser.

**Upgrading?** Back up first: Settings, Backup, **Back up now**. Migrations
only go forward.

## What changed $since

EOF
	# One line a commit, as its author wrote it. Merges say nothing of their own.
	git log --no-merges --reverse --pretty='- %s (%h)' "$range"
}

cmd=${1:-}
[ $# -gt 0 ] && shift
case "$cmd" in
compose) compose "$@" ;;
checksums) checksums "$@" ;;
notes) notes "$@" ;;
*)
	sed -n '2,12p' "$0" | sed 's/^# \{0,1\}//'
	exit 2
	;;
esac
