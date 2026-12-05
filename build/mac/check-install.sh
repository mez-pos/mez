#!/bin/sh
# Installs the Mac's package on this Mac and checks what ADR-732, ADR-734
# and ADR-736 say it does: the daemon running as _mez and answering, killed
# and started again by launchd, installed over itself as an upgrade with the
# data untouched, an uninstaller from a copy refused, and the uninstaller
# keeping the data (Phase 21 Task 5, ADR-737). CI's Mac job and the
# release's run it on a runner nobody uses. It changes the Mac it runs on,
# as root: never run it on a venue's.
#
#   sh build/mac/check-install.sh dist/mez_v0.3.0_macos.pkg
#
# A check that fails ends it. What only a Mac could tell and nothing here
# holds to yet (the firewall, newsyslog, the till in a browser, launchctl
# answering a person who is not root) is printed as "seen:" for the log,
# and fails nothing. No setup token is printed: a public repository's logs
# are anyone's.
set -eu

pkg=${1:?usage: check-install.sh <package>}
app=/Applications/mez.app
mez=$app/Contents/MacOS/mez
label=com.mezpos.mez
plist=/Library/LaunchDaemons/$label.plist
receipt=com.mezpos.mez
data="/Library/Application Support/mez"
logdir=/Library/Logs/mez
log=$logdir/launchd.log
health=http://localhost:7777/api/v1/health
account=_mez
firewall=/usr/libexec/ApplicationFirewall/socketfilterfw

step() { printf '\n== %s\n' "$1"; }
ok() { printf 'ok: %s\n' "$1"; }
seen() { printf 'seen: %s\n' "$1"; }
fail() {
	printf 'FAIL: %s\n' "$1" >&2
	exit 1
}
# hide keeps a setup token out of what is printed.
hide() { /usr/bin/sed 's/#token=[^ ]*/#token=(hidden)/g'; }

# On the way out of a failure, what it needs read: the scripts' words,
# launchd's own, and what the server said before its log was open.
finish() {
	code=$?
	if [ "$code" -ne 0 ]; then
		step "what was said"
		sudo /usr/bin/grep -E 'preinstall|postinstall' /var/log/install.log | /usr/bin/tail -n 60 | hide || true
		sudo /bin/launchctl print "system/$label" 2>&1 | /usr/bin/head -n 40 || true
		sudo /usr/bin/tail -n 40 "$log" 2>/dev/null | hide || true
	fi
}
trap finish EXIT

# daemon_pid prints the pid launchd gives the daemon, or nothing.
daemon_pid() {
	sudo /bin/launchctl print "system/$label" 2>/dev/null |
		/usr/bin/sed -n 's/^[[:space:]]*pid = \([0-9][0-9]*\)$/\1/p' | /usr/bin/head -n 1
}
loaded() { sudo /bin/launchctl print "system/$label" >/dev/null 2>&1; }
answers() { /usr/bin/curl -fs -o /dev/null --max-time 2 "$health"; }
runs_as_account() {
	pid=$(daemon_pid)
	[ -n "$pid" ] && [ "$(/bin/ps -o user= -p "$pid" | /usr/bin/tr -d ' ')" = "$account" ]
}
# restarted reports whether launchd runs the daemon under a pid other than $1.
restarted() {
	pid=$(daemon_pid)
	[ -n "$pid" ] && [ "$pid" != "$1" ]
}
# within runs a check each second until it holds, for at most $1 seconds.
within() {
	limit=$1
	what=$2
	shift 2
	waited=0
	until "$@"; do
		waited=$((waited + 1))
		if [ "$waited" -ge "$limit" ]; then
			fail "$what: not after ${limit}s"
		fi
		sleep 1
	done
	ok "$what (${waited}s)"
}
# owned checks a path's owner and mode, as "owner mode".
owned() {
	got=$(sudo /usr/bin/stat -f '%Su %Lp' "$1")
	if [ "$got" != "$2" ]; then
		fail "$1 is $got, not $2"
	fi
	ok "$1 is $2"
}
said_by_installer() { sudo /usr/bin/grep -c "$1" /var/log/install.log || true; }

step "before: a Mac with nothing of mez"
[ -f "$pkg" ] || fail "no package at $pkg"
if [ -e "$app" ] || [ -e "$plist" ] || sudo test -e "$data"; then
	fail "mez is on this Mac already: this is for a runner nobody uses"
fi
seen "macOS $(/usr/bin/sw_vers -productVersion), $(/usr/bin/uname -m), the screen's owner $(/usr/bin/stat -f %Su /dev/console)"
seen "the package's signature: $(/usr/sbin/pkgutil --check-signature "$pkg" 2>&1 | /usr/bin/tr '\n' ' ')"
tokens_before=$(said_by_installer 'setup#token=')
unattended_before=$(said_by_installer 'installed by installer(8)')
# The version the package's name says, which the binary in it must say too.
version=$(/usr/bin/basename "$pkg")
version=${version#mez_}
version=${version%_macos.pkg}

step "installed by installer(8)"
sudo /usr/sbin/installer -pkg "$pkg" -target / || fail "installer refused the package"
sudo /usr/bin/grep -E 'preinstall|postinstall' /var/log/install.log | /usr/bin/grep 'mez: ' | /usr/bin/tail -n 20 | hide || true
if [ "$(said_by_installer 'installed by installer(8)')" -le "$unattended_before" ]; then
	fail "postinstall was not told it ran from installer(8) (COMMAND_LINE_INSTALL)"
fi
ok "postinstall saw COMMAND_LINE_INSTALL, and showed and opened nothing"
if [ "$(said_by_installer 'setup#token=')" -ne "$tokens_before" ]; then
	fail "the setup token is in install.log"
fi
ok "the setup token is not in install.log"

step "mez.app"
[ -x "$mez" ] || fail "no $mez"
archs=$(/usr/bin/lipo -archs "$mez")
for arch in arm64 x86_64; do
	case " $archs " in
	*" $arch "*) ;;
	*) fail "$mez holds $archs, and no $arch" ;;
	esac
done
ok "one binary for both processors: $archs"
/usr/bin/codesign --verify --strict "$mez" || fail "$mez is not signed"
ok "$mez is signed (ad hoc)"
said=$("$mez" version | /usr/bin/head -n 1)
case $said in
*" $version"*) ok "it runs, and is the package's version: $said" ;;
*) fail "the binary says $said, and the package is $version" ;;
esac
if /usr/bin/arch -x86_64 /usr/bin/true 2>/dev/null; then
	ok "the Intel half runs: $(/usr/bin/arch -x86_64 "$mez" version | /usr/bin/head -n 1)"
else
	seen "no Rosetta on this Mac: the Intel half was not run here"
fi
executable=$(/usr/libexec/PlistBuddy -c 'Print :CFBundleExecutable' "$app/Contents/Info.plist")
[ "$executable" = mez-open ] || fail "the app's executable is $executable, not mez-open"
[ -x "$app/Contents/MacOS/mez-open" ] || fail "mez-open is not there to run"
ok "the app's executable is mez-open"
/usr/sbin/pkgutil --pkg-info "$receipt" >/dev/null || fail "no receipt $receipt"
ok "the receipt: $(/usr/sbin/pkgutil --pkg-info "$receipt" | /usr/bin/tr '\n' ' ')"

step "the daemon"
owned "$plist" "root 644"
within 30 "the daemon runs as $account" runs_as_account
within 30 "it answers at $health" answers
uid=$(/usr/bin/id -u "$account")
if [ "$uid" -lt 400 ] || [ "$uid" -gt 499 ]; then
	fail "$account is uid $uid, not one from 400 to 499"
fi
ok "$account is uid $uid"
owned "$data" "$account 700"
sudo test -f "$data/mez.db" || fail "no mez.db in $data"
ok "the venue's database is in $data"
owned "$logdir" "root 755"
owned "$log" "$account 644"
case $(sudo "$mez" service status) in
*running*) ok "mez service status, as root, says running" ;;
*) fail "mez service status, as root: $(sudo "$mez" service status)" ;;
esac
seen "mez service status, as $(/usr/bin/id -un), who is not root: $("$mez" service status 2>&1 | /usr/bin/tr '\n' ' ')"
link=$(sudo "$mez" setup-link)
case $link in
http://localhost:7777/setup#token=?*) ok "setup-link gives the wizard's link, with a token" ;;
*) fail "setup-link said $(printf '%s' "$link" | hide)" ;;
esac
[ -f /etc/newsyslog.d/mez.conf ] || fail "no /etc/newsyslog.d/mez.conf"
seen "newsyslog: $(sudo /usr/sbin/newsyslog -nv 2>&1 | /usr/bin/grep -F "$log" | /usr/bin/head -n 1)"
seen "the firewall: $(sudo "$firewall" --getglobalstate 2>&1 | /usr/bin/tr '\n' ' ')"
if sudo "$firewall" --listapps 2>/dev/null | /usr/bin/grep -qF "$mez"; then
	seen "the firewall lists mez"
else
	seen "the firewall does not list mez"
fi

step "the till, as the person at the screen opens it"
# A minute at most, and then killed: a failure is a dialog nobody here can
# click (an alarm does not do: Go catches SIGALRM and does nothing with it).
# A dialog's words are its osascript's arguments, which ps shows.
"$mez" open -wait 5s >/dev/null 2>&1 &
opener=$!
waited=0
while /bin/kill -0 "$opener" 2>/dev/null && [ "$waited" -lt 60 ]; do
	sleep 1
	waited=$((waited + 1))
done
if /bin/kill -0 "$opener" 2>/dev/null; then
	seen "mez open, as $(/usr/bin/id -un), had not ended after 60s; what it waits on:"
	/bin/ps -o pid,args -U "$(/usr/bin/id -u)" | /usr/bin/grep -E 'osascript|open |mez open' | /usr/bin/grep -v grep | /usr/bin/cut -c 1-300 | hide || true
	/bin/kill -9 "$opener" 2>/dev/null || true
	/usr/bin/pkill -9 -f 'display alert "mez"' 2>/dev/null || true
else
	status=0
	wait "$opener" || status=$?
	seen "mez open, as $(/usr/bin/id -un), ended $status in ${waited}s (0: a browser was asked to open the till)"
fi
seen "a browser with the till: $(/usr/bin/pgrep -lf -- '--app=http://localhost:7777' | /usr/bin/head -n 2 | /usr/bin/cut -c 1-160 | /usr/bin/tr '\n' ' ' | hide)"

step "killed, and started again by launchd"
old=$(daemon_pid)
sudo /bin/kill -9 "$old"
within 40 "launchd started it again (it was pid $old)" restarted "$old"
within 30 "it answers again" answers

step "installed again over itself, as an upgrade"
inode=$(sudo /usr/bin/stat -f %i "$data/mez.db")
token=$(sudo "$mez" setup-link | /usr/bin/shasum -a 256)
sudo /usr/sbin/installer -pkg "$pkg" -target / || fail "installer refused the package the second time"
within 30 "the daemon runs as $account again" runs_as_account
within 30 "it answers after the upgrade" answers
[ "$(sudo /usr/bin/stat -f %i "$data/mez.db")" = "$inode" ] || fail "mez.db is not the file it was"
[ "$(sudo "$mez" setup-link | /usr/bin/shasum -a 256)" = "$token" ] || fail "the setup token changed"
ok "the data untouched: mez.db the same file, the setup token the same"

step "an uninstaller in a copy of mez.app is refused"
copy=$(/usr/bin/mktemp -d)
sudo /bin/cp -R "$app" "$copy/"
status=0
sudo "$copy/mez.app/Contents/Resources/uninstall.sh" </dev/null || status=$?
sudo /bin/rm -rf "$copy"
[ "$status" -ne 0 ] || fail "the copy's uninstaller went ahead"
[ -d "$app" ] || fail "the copy's uninstaller took $app"
loaded || fail "the copy's uninstaller took the daemon"
ok "refused, and the installed mez left as it was"

step "uninstalled, the data kept"
out=$(sudo "$app/Contents/Resources/uninstall.sh" </dev/null) || fail "the uninstaller failed: $out"
printf '%s\n' "$out"
[ ! -e "$app" ] || fail "$app is still there"
[ ! -e "$plist" ] || fail "$plist is still there"
if loaded; then
	fail "launchd still has the daemon"
fi
if answers; then
	fail "something still answers at $health"
fi
if /usr/sbin/pkgutil --pkg-info "$receipt" >/dev/null 2>&1; then
	fail "the receipt $receipt is still there"
fi
[ ! -e /etc/newsyslog.d/mez.conf ] || fail "/etc/newsyslog.d/mez.conf is still there"
ok "gone: mez.app, the daemon and its plist, the receipt, newsyslog's file"
sudo test -f "$data/mez.db" || fail "the venue's data went with the app"
/usr/bin/dscl . -read "/Users/$account" >/dev/null 2>&1 || fail "the account $account went with the app"
[ -d "$logdir" ] || fail "$logdir went with the app"
case $out in
*'still on this Mac'*) ok "kept: the data, $account and launchd's log, and the uninstaller said where" ;;
*) fail "the uninstaller did not say the data is kept" ;;
esac

step "what the server said on its standard error"
sudo /usr/bin/tail -n 20 "$log" | hide || true
printf '\ncheck-install: every check passed\n'
