#!/bin/sh
# Removes mez from this Mac (ADR-732, 10; ADR-736, 12), as the Windows
# uninstaller does:
#
#   sudo /Applications/mez.app/Contents/Resources/uninstall.sh
#
# The daemon is stopped and removed by mez itself, then the firewall's
# entry, the turning over of its log, the package's receipt and mez.app go.
# The venue's data, the account _mez that owns it and launchd's log for it
# stay unless the person at the terminal says so twice: keeping them is
# what a slip of the hand or no terminal at all gives. Installing mez again
# picks the data up where it stopped.
set -u

label=com.mezpos.mez
plist=/Library/LaunchDaemons/$label.plist
receipt=com.mezpos.mez
data="/Library/Application Support/mez"
logs=/Library/Logs/mez
account=_mez
firewall=/usr/libexec/ApplicationFirewall/socketfilterfw
buddy=/usr/libexec/PlistBuddy

if [ "$(/usr/bin/id -u)" -ne 0 ]; then
	printf 'Only root may remove mez: run it again with sudo in front of it.\n' >&2
	exit 1
fi

# mez.app is the bundle this script is in; nothing else is removed by its
# name.
here=$(cd "$(dirname "$0")" && pwd -P) || exit 1
app=${here%/Contents/Resources}
case $app in
*/mez.app) ;;
*)
	printf 'This script removes the mez.app it is in, and %s is not in one.\n' "$here" >&2
	exit 1
	;;
esac
mez=$app/Contents/MacOS/mez

# The daemon's plist, root's, says which binary it runs and where the
# venue's data is (its working directory, ADR-734, 1). A copy of mez.app
# that is not the installed one is refused: it would take the daemon away
# and leave the app that runs it.
if [ -f "$plist" ]; then
	program=$("$buddy" -c 'Print :ProgramArguments:0' "$plist" 2>/dev/null || true)
	if [ -n "$program" ] && [ "$program" != "$mez" ]; then
		printf 'This mez.app is not the one installed: the daemon runs %s. Run the uninstall.sh in that one.\n' "$program" >&2
		exit 1
	fi
	workdir=$("$buddy" -c 'Print :WorkingDirectory' "$plist" 2>/dev/null || true)
	if [ -n "$workdir" ]; then
		data=$workdir
	fi
fi

if [ -f "$plist" ] || /bin/launchctl print "system/$label" >/dev/null 2>&1; then
	if [ -x "$mez" ]; then
		"$mez" service uninstall || exit 1
	else
		/bin/launchctl bootout "system/$label" 2>/dev/null
		/bin/rm -f "$plist"
	fi
fi
"$firewall" --remove "$mez" >/dev/null 2>&1 || true
/bin/rm -f /etc/newsyslog.d/mez.conf
/usr/sbin/pkgutil --forget "$receipt" >/dev/null 2>&1 || true
/bin/rm -rf "$app" || exit 1
printf 'mez has been removed.\n'

# kept says what stays and how it goes later.
kept() {
	printf "The venue's data is still on this Mac, in %s: every sale, invoice, the menu, the staff and the logs. Installing mez again picks it up where it stopped.\n" "$data"
	printf "To delete it later, with the account %s and launchd's log:\n" "$account"
	printf "  sudo rm -rf '%s' %s && sudo dscl . -delete /Users/%s && sudo dscl . -delete /Groups/%s\n" "$data" "$logs" "$account" "$account"
	exit 0
}

if [ ! -d "$data" ] && [ ! -d "$logs" ] && ! /usr/bin/dscl . -read "/Users/$account" >/dev/null 2>&1; then
	exit 0
fi
[ -t 0 ] || kept
# Only a folder that is the venue's is deleted here: the Library's, or one
# holding its database. Anything else is the owner's to delete by hand.
case $data in
/*) ;;
*) kept ;;
esac
if [ "$data" = / ] || { [ "$data" != "/Library/Application Support/mez" ] && [ ! -f "$data/mez.db" ]; }; then
	kept
fi

printf "\nThe venue's data is still on this Mac, in %s: every sale, invoice, the menu, the staff and the logs.\n" "$data"
printf 'Delete the data as well? Type yes to delete it, or press Return to keep it: '
read -r answer || kept
[ "$answer" = yes ] || kept
printf '\nThis deletes every sale and invoice this venue has recorded. It cannot be undone, and there is no copy unless you made one.\n'
printf 'Type delete to delete %s: ' "$data"
read -r answer || kept
[ "$answer" = delete ] || kept

/bin/rm -rf "$data" "$logs" || {
	printf 'Some of the data could not be deleted. What is left is in %s and %s.\n' "$data" "$logs" >&2
	exit 1
}
# The account goes after its files, so that nothing is left owned by an id
# nobody has. One a person made by hand under that name goes too.
if /usr/bin/dscl . -read "/Users/$account" >/dev/null 2>&1; then
	/usr/bin/dscl . -delete "/Users/$account" || printf 'The account %s was not removed: sudo dscl . -delete /Users/%s\n' "$account" "$account" >&2
fi
if /usr/bin/dscl . -read "/Groups/$account" >/dev/null 2>&1; then
	/usr/bin/dscl . -delete "/Groups/$account" || printf 'The group %s was not removed: sudo dscl . -delete /Groups/%s\n' "$account" "$account" >&2
fi
printf "The data, the account %s and launchd's log are deleted.\n" "$account"
