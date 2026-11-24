package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/mez-pos/mez/internal/config"
	"github.com/mez-pos/mez/internal/db"
	"github.com/mez-pos/mez/internal/restore"
)

// runGoBack is `mez go-back` (ADR-554): the copy of the venue's database
// from before an upgrade, put back in its place, so the release the venue
// had can run on it again. The upgraded database is set aside, never
// removed.
func runGoBack(args []string, stdout io.Writer) error {
	var dataDir, named string
	var list bool
	set := flag.NewFlagSet("mez go-back", flag.ContinueOnError)
	set.SetOutput(stdout)
	set.Usage = func() {
		fmt.Fprint(stdout, strings.TrimLeft(`
mez go-back puts the copy of the venue's database taken before an upgrade
back in its place, so the release the venue had can run on it again. The
upgraded database is set aside, with everything done since the upgrade.
Stop mez first; then install the release you had.

  mez go-back
  mez go-back -list
  mez go-back -copy mez.db.before-upgrade-schema71-20261117T091312Z

`, "\n"))
		set.PrintDefaults()
	}
	set.StringVar(&dataDir, "data-dir", "", "the venue's data directory (default: as the server resolves it)")
	set.StringVar(&named, "copy", "", "put back this copy, by its name from -list (default: the one before the last upgrade)")
	set.BoolVar(&list, "list", false, "list the copies and put none back")
	if err := parseCommandFlags(set, args); err != nil {
		return err
	}

	var shared []string
	if dataDir != "" {
		shared = append(shared, "-data-dir", dataDir)
	}
	cfg, err := config.LoadArgs(shared)
	if err != nil {
		return err
	}
	dbPath := filepath.Join(cfg.DataDir, db.FileName)
	if list {
		return listCopies(stdout, dbPath)
	}
	// A copy is put back by renames in the data directory: a folder that
	// cannot be written is said before one is chosen (ES-8). The database
	// there is replaced, so its being read-only is not refused.
	if err := replaceableDataDir("mez go-back", cfg.DataDir, false); err != nil {
		return err
	}

	chosen, err := restore.ChooseCopy(dbPath, named)
	if err != nil {
		return err
	}
	// Held while the database is changed, so that no server starts on it
	// half put back; and refused while a server holds it, saying which
	// (ADR-556).
	held, err := holdForCommand(cfg.DataDir, "go-back")
	if err != nil {
		return err
	}
	// The lock goes with the process in any case.
	defer func() { _ = held.Release() }()
	went, err := restore.GoBack(context.Background(), dbPath, chosen, time.Now())
	if err != nil {
		return err
	}
	fmt.Fprintf(stdout, "Put back the copy of %s from before the upgrade:\n  %s, schema version %d, taken %s\n",
		went.Venue, filepath.Base(went.Copy.Path), went.Copy.Version, localTime(went.Copy.Taken))
	if went.Aside != "" {
		fmt.Fprintf(stdout, "The upgraded database is set aside, with everything done since the upgrade:\n  %s\n", went.Aside)
	}
	for _, k := range went.Kept {
		fmt.Fprintf(stdout, "  %s, an earlier state of it, is kept beside it\n", filepath.Base(k))
	}
	for _, kind := range []struct {
		what   string
		issued restore.Issued
	}{{"Invoices", went.Invoices}, {"Credit notes", went.CreditNotes}} {
		if kind.issued.Count == 0 {
			continue
		}
		fmt.Fprintf(stdout, "\n%s issued after the copy was taken are only in the database set aside: %s.\n"+
			"The copy does not know their numbers, so it will issue %s again. A tax document's\n"+
			"number is not used twice: before selling, ask your accountant how to go on (ADR-342).\n",
			kind.what, kind.issued, kind.issued.First)
	}
	for _, note := range went.Notes {
		fmt.Fprintf(stdout, "\nNote: %s\n", note)
	}
	fmt.Fprint(stdout, "\nNow install the release you had before the upgrade, and start it. Look at the last\ninvoices before selling: what was sold after the upgrade is in the database set aside.\n")
	return nil
}

// listCopies says which copies from before an upgrade are beside the
// database, and which go-back would take.
func listCopies(stdout io.Writer, dbPath string) error {
	copies, err := db.CopiesBeside(dbPath)
	if err != nil {
		return err
	}
	if len(copies) == 0 {
		fmt.Fprintf(stdout, "There is no copy from before an upgrade beside %s.\n", dbPath)
		return nil
	}
	// Listed whatever go-back would take, and said where it takes none.
	chosen, chooseErr := restore.ChooseCopy(dbPath, "")
	fmt.Fprintf(stdout, "Copies from before an upgrade, beside %s:\n", dbPath)
	for _, c := range copies {
		size := ""
		if info, err := os.Stat(c.Path); err == nil {
			size = fmt.Sprintf(", %.1f MB", float64(info.Size())/(1<<20))
		}
		mark := ""
		if chooseErr == nil && c.Path == chosen.Path {
			mark = "   (the one go-back takes)"
		}
		fmt.Fprintf(stdout, "  %s   schema version %d, taken %s%s%s\n", filepath.Base(c.Path), c.Version, localTime(c.Taken), size, mark)
	}
	if chooseErr != nil {
		fmt.Fprintf(stdout, "\n  None of them is one go-back takes: %v\n", chooseErr)
	}
	fmt.Fprintln(stdout, "\n  To put back another: mez go-back -copy NAME")
	return nil
}
