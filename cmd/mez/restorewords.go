package main

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/mez-pos/mez/internal/backup"
)

// The words `mez restore` refuses in (Phase 20 Task 42c1, EO-17, EO-19): for
// the owner at the terminal, said by main as plain lines and not as a log
// line in the system's words, each with what to do next.

// restoreCommand is how the command is called, for a refusal.
const restoreCommand = "mez restore"

// errEmptyGeneration is a backup named by -generation that holds nothing.
var errEmptyGeneration = errors.New("it was begun and its first copy never arrived")

// restoreRefused is err, met restoring from from, as a refusal in an owner's
// words where it is one mez can name: a folder that is not there or may not
// be read, no backup where one was looked for (with any backup one level
// off), a backup asked for by a name the destination has not or that holds
// nothing. Anything else is err as it was.
func restoreRefused(o restoreOptions, from backup.Config, err error) error {
	folder := from.Kind == backup.KindFolder
	switch {
	case folder && errors.Is(err, backup.ErrDestinationMissing):
		return &refusal{command: restoreCommand, err: err, reason: missingFolder(o, from.Folder, err)}
	case folder && errors.Is(err, backup.ErrNothingToRestore):
		reason := "there is no backup in " + from.Folder
		if near := nearWords(o, from.Folder); near != "" {
			reason += ", and " + near
		} else {
			reason += ". Is it the folder the backup was set to, under Settings, Backup?"
		}
		return &refusal{command: restoreCommand, err: err, reason: reason}
	case errors.Is(err, backup.ErrNothingToRestore):
		return &refusal{command: restoreCommand, err: err, reason: "there is no backup at " + from.Destination()}
	case errors.Is(err, backup.ErrNoSuchGeneration), errors.Is(err, errEmptyGeneration):
		return &refusal{command: restoreCommand, err: err, reason: strings.TrimPrefix(err.Error(), "restore: ")}
	}
	return err
}

// missingFolder is a folder to restore from that cannot be opened, said as
// what to look at: the account, the drive, the share or the name.
func missingFolder(o restoreOptions, folder string, err error) string {
	vol := filepath.VolumeName(folder)
	shared := strings.HasPrefix(vol, `\\`)
	switch {
	case errors.Is(err, fs.ErrPermission) && shared:
		// Being this computer's administrator opens nothing on another.
		return "this account may not open the folder " + folder + ": the computer it is shared from must let this account read it"
	case errors.Is(err, fs.ErrPermission):
		return "this account may not open the folder " + folder + ": run this again from a terminal opened as an administrator"
	}
	if len(vol) == 2 && vol[1] == ':' && !seen(vol+string(filepath.Separator)) {
		return "there is no drive " + vol + " on this computer, for " + folder + ": plug in the drive the backup is on, and run this again"
	}
	reason := "there is no folder " + folder
	if near := nearWords(o, folder); near != "" {
		return reason + ", and " + near
	}
	if shared {
		return reason + ". Is the computer it is shared from switched on, and is the name as it is there?"
	}
	return reason + ". Is the drive it is on plugged in, and is the name as it is on the disk?"
}

// nearWords says the backups one level from folder (backup.BackupsNear) and
// the command that restores from one, or "" where there is none. It follows
// "and", after what was not found.
func nearWords(o restoreOptions, folder string) string {
	found := backup.BackupsNear(folder)
	switch {
	case len(found) == 0:
		return ""
	case len(found) > 1:
		names := make([]string, 0, len(found))
		for _, n := range found {
			names = append(names, n.Folder)
		}
		return "these folders in it are backups: " + strings.Join(names, ", ") + ". Restore from the one that is this venue's, with `" + o.commandFor(found[0].Folder, "") + "` for the first"
	}
	n := found[0]
	run := "`" + o.commandFor(n.Folder, n.Generation) + "`"
	switch {
	case n.Generation != "":
		return "it is one of the backups in " + n.Folder + ": run " + run + " to restore that one"
	case n.Folder == filepath.Dir(filepath.Clean(folder)):
		return n.Folder + ", the folder it is in, is a backup: run " + run + " to restore from it"
	default:
		return n.Folder + ", a folder in it, is a backup: run " + run + " to restore from it"
	}
}

// seen says a path can be seen.
func seen(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

// commandFor is the `mez restore` line that restores from folder, or from
// the destination as it was named where folder is "", with -generation where
// one is given and the data directory where one was.
func (o restoreOptions) commandFor(folder, generation string) string {
	line := []string{"mez", "restore"}
	if o.DataDir != "" {
		line = append(line, "-data-dir", shellWord(o.DataDir))
	}
	switch {
	case folder != "":
		line = append(line, "-from", shellWord(folder))
	case o.ConfigFile != "":
		line = append(line, "-config", shellWord(o.ConfigFile))
	default:
		b := o.Bucket
		line = append(line, "-bucket", b.Bucket)
		for _, f := range []struct{ name, value string }{{"path", b.Path}, {"endpoint", b.Endpoint}, {"region", b.Region}, {"access-key-id", b.AccessKeyID}} {
			if f.value != "" {
				line = append(line, "-"+f.name, shellWord(f.value))
			}
		}
	}
	if generation != "" {
		line = append(line, "-generation", generation)
	}
	return strings.Join(line, " ")
}

// damagedRefusal is a backup that did not restore for what is in it (EO-17):
// the others at the destination are listed on stdout, with the command that
// restores the newest of them, and the refusal says nothing was restored.
// aside is where an empty database was moved from dataDir, or "".
func damagedRefusal(stdout io.Writer, o restoreOptions, from backup.Config, taken backup.Generation, found []backup.Generation, err error, aside, dataDir string) error {
	var others []backup.Generation
	for _, g := range found {
		if g.Name != taken.Name && !g.Empty() {
			others = append(others, g)
		}
	}
	fmt.Fprintf(stdout, "  This backup cannot be restored: a file in it is damaged or missing. Nothing was restored.\n")
	if from.Kind == backup.KindS3 {
		fmt.Fprintln(stdout, "  If the internet dropped as it was read, run this again first.")
	}
	if len(others) == 0 {
		fmt.Fprintln(stdout, "  There is no other backup here to restore instead. If the venue was backed up anywhere")
		fmt.Fprintln(stdout, "  else as well, restore from there; keep this one as it is, for whoever helps.")
	} else {
		fmt.Fprintln(stdout, "  The other backups here, newest first. Each is restored whole, or refused as this one was:")
		for _, g := range others {
			fmt.Fprintf(stdout, "    %s   begun %s, last written %s\n", g.Name, localTime(g.Began), localTime(g.Last))
		}
		folder := ""
		if from.Kind == backup.KindFolder && o.ConfigFile == "" {
			folder = from.Folder
		}
		fmt.Fprintf(stdout, "  A backup holds what was sold until it was last written, and nothing after. To restore the newest of them:\n    %s\n",
			o.commandFor(folder, others[0].Name))
	}
	said := err.Error()
	var d *backup.DamagedError
	if errors.As(err, &d) {
		said = d.Err.Error()
	}
	reason := fmt.Sprintf("the backup %s cannot be restored: a file in it is damaged or missing (%s). Nothing was restored", taken.Name, said)
	if aside != "" {
		reason += fmt.Sprintf(", and there is now no database in %s: restore another backup before starting mez", dataDir)
	}
	return &refusal{command: restoreCommand, err: err, reason: reason}
}
