package backup

import (
	"os"
	"path/filepath"
	"strings"
)

// Near is a backup found one level from a folder a restore was pointed at
// (Phase 20 Task 42c1, EO-19): the folder to restore from instead, and the
// generation, where the folder named was one generation's own.
type Near struct {
	Folder     string
	Generation string
}

// BackupsNear finds the backups one level from folder, for a restore that
// found none there or no folder at all: the backup folder is inside, as
// D:\ for D:\mez-backup; or folder is inside a backup, as its db or photos
// folder, a folder under it that is not there, or one generation's folder
// (D:\mez-backup\db\20261120T090000Z-a1b2c3). It reads the folders and
// changes nothing; none is nothing found.
func BackupsNear(folder string) []Near {
	folder = filepath.Clean(folder)
	up := filepath.Dir(folder)
	if up != folder && isBackup(up) {
		return []Near{{Folder: up}}
	}
	// Windows does not tell DB from db, and a person typing it need not.
	if top := filepath.Dir(up); strings.EqualFold(filepath.Base(up), databaseDir) && generationName.MatchString(filepath.Base(folder)) && isBackup(top) {
		return []Near{{Folder: top, Generation: filepath.Base(folder)}}
	}
	entries, err := os.ReadDir(folder)
	if err != nil {
		return nil
	}
	var found []Near
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		if inside := filepath.Join(folder, e.Name()); isBackup(inside) {
			found = append(found, Near{Folder: inside})
		}
	}
	return found
}

// isBackup says a folder is a mez backup's destination: the note every
// backup leaves at its top, or, from before there was a note, a generation
// in its database folder.
func isBackup(folder string) bool {
	if holdsBackup(folder) {
		return true
	}
	names, err := foldersIn(filepath.Join(folder, databaseDir))
	if err != nil {
		return false
	}
	for _, n := range names {
		if generationName.MatchString(n) {
			return true
		}
	}
	return false
}
