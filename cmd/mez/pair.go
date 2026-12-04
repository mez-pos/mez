package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"time"

	"github.com/mez-pos/mez/internal/auth"
	"github.com/mez-pos/mez/internal/config"
	"github.com/mez-pos/mez/internal/db"
	"github.com/mez-pos/mez/internal/logging"
)

// ErrPairedAlready is -first on a venue a device of its own has paired with.
var ErrPairedAlready = errors.New("a device has paired with this venue already, and -first makes the first one's code only: pair from the back office's Devices")

// ErrNoVenue means there is no venue to pair a device to: setup has not run.
var ErrNoVenue = errors.New("this database has no venue: run `mez setup` first")

// pairOptions is everything `mez pair` takes.
type pairOptions struct {
	DataDir    string
	DeviceName string
	DeviceKind auth.DeviceKind
	// CodeFile is where the code is written as well as printed: what
	// `mez open` reads, having run this as an administrator for a venue
	// nothing has paired with (ADR-729, 4).
	CodeFile string
	// First makes a code only for a venue no device of its own has ever
	// paired with: `mez open` asks for it, and a venue paired between its
	// question and the person's leave is given none (ADR-729, 4).
	First bool
}

// pairResult is the code pair made, for the line printed after it.
type pairResult struct {
	Code       auth.PairingCode
	DeviceName string
	Device     auth.DeviceKind
	Zone       *time.Location
}

// defaultDeviceNames is what a device is called when -device-name is left
// out: the name of the thing it is, which the owner can change in the back
// office's Devices screen.
var defaultDeviceNames = map[auth.DeviceKind]string{
	auth.KindTerminal:   "Counter",
	auth.KindKitchen:    "Kitchen",
	auth.KindBackOffice: "Back office",
}

// runPair is `mez pair`: a pairing code made at the machine itself.
//
// Setup makes the first code, and after that only a signed-in person with
// the permission can make more. A venue whose first device was a till has no
// way into the back office from there, and a venue whose owner forgot to pair
// one has none at all. Being sat at the machine is the same trust setup
// relies on, so the same door is open here, and no more of it: this makes a
// code and changes no venue data. (It does bring the schema up to date, as
// every start of the server does.)
func runPair(args []string, stdout io.Writer) error {
	opts, err := parsePairFlags(args, stdout)
	if err != nil {
		return err
	}

	var shared []string
	if opts.DataDir != "" {
		shared = append(shared, "-data-dir", opts.DataDir)
	}
	cfg, err := config.LoadArgs(shared)
	if err != nil {
		return err
	}

	path, err := venueDatabase("mez pair", cfg.DataDir)
	if err != nil {
		return err
	}

	ctx := context.Background()
	log := logging.Bootstrap()
	// A sim build's moved clock, if it has one (ADR-538).
	now, err := openClock(log, "")
	if err != nil {
		return err
	}
	database, err := db.Open(ctx, db.Options{Path: path, Log: log, Release: buildInfo().Version})
	if err != nil {
		return err
	}
	defer func() {
		if err := database.Close(context.Background()); err != nil {
			log.Warn("closing the database", "error", err)
		}
	}()
	if err := database.Migrate(ctx); err != nil {
		return err
	}
	devices, err := auth.NewDevices(auth.DevicesOptions{DB: database, Log: log, Now: now.Now})
	if err != nil {
		return err
	}

	res, err := pairDevice(ctx, database, devices, opts)
	if err != nil {
		return err
	}
	writePairSummary(stdout, res)
	if opts.CodeFile != "" {
		return writeCodeFile(opts.CodeFile, res.Code.Code)
	}
	return nil
}

// writeCodeFile writes code to path whole or not at all: beside it first,
// then renamed into place, so whoever is waiting for the file never reads
// half a code. It is a secret for as long as the code lives, so it is the
// owner's alone where modes mean something; on Windows the folder it is put
// in, the person's own temporary folder, is what keeps it. It is made new,
// never written over: run as an administrator, this writes where it is
// told, and a file already there is someone else's.
func writeCodeFile(path, code string) error {
	// The folder it goes in, and the one above, are plain folders: not a
	// link or a junction someone swapped in to point this elsewhere (since
	// Go 1.23 a junction reads as irregular, not as a link).
	for dir, i := filepath.Dir(path), 0; i < 2; dir, i = filepath.Dir(dir), i+1 {
		fi, err := os.Lstat(dir)
		if err != nil || !fi.IsDir() || fi.Mode()&(fs.ModeSymlink|fs.ModeIrregular) != 0 {
			return fmt.Errorf("pair: %s is not a plain folder: the code is written into one only", dir)
		}
	}
	if _, err := os.Lstat(path); !errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("pair: %s is there already: the code is written to a new file only", path)
	}
	part := path + ".part"
	f, err := os.OpenFile(part, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return fmt.Errorf("pair: writing the code: %w", err)
	}
	_, werr := f.WriteString(code + "\n")
	if cerr := f.Close(); werr == nil {
		werr = cerr
	}
	if werr == nil {
		werr = os.Rename(part, path)
	}
	if werr != nil {
		_ = os.Remove(part)
		return fmt.Errorf("pair: writing the code: %w", werr)
	}
	return nil
}

// parsePairFlags reads the command line for pair.
func parsePairFlags(args []string, out io.Writer) (pairOptions, error) {
	var o pairOptions
	set := flag.NewFlagSet("mez pair", flag.ContinueOnError)
	set.SetOutput(out)

	set.StringVar(&o.DataDir, "data-dir", "", "directory holding the database (default: as the server resolves it)")
	set.StringVar(&o.DeviceName, "device-name", "", "what the device will be called (default: by its kind)")
	kind := set.String("device-kind", string(auth.KindTerminal), "terminal, kitchen or back_office")
	set.StringVar(&o.CodeFile, "code-file", "", "also write the code to this file (what `mez open` reads)")
	set.BoolVar(&o.First, "first", false, "make a code only if no device has ever paired with the venue")

	if err := parseCommandFlags(set, args); err != nil {
		return pairOptions{}, err
	}
	o.DeviceKind = auth.DeviceKind(*kind)
	fallback, known := defaultDeviceNames[o.DeviceKind]
	if !known {
		return pairOptions{}, fmt.Errorf("pair: a device cannot be a %q: use terminal, kitchen or back_office", *kind)
	}
	if o.DeviceName == "" {
		o.DeviceName = fallback
	}
	return o, nil
}

// pairDevice finds the venue and makes a code for a device of it. The code is
// not attributed to anyone: it records no person who did not make it.
func pairDevice(ctx context.Context, database *db.DB, devices *auth.Devices, o pairOptions) (pairResult, error) {
	venues, err := database.Queries().ListVenues(ctx)
	if err != nil {
		return pairResult{}, fmt.Errorf("pair: reading the venue: %w", err)
	}
	if len(venues) == 0 {
		return pairResult{}, ErrNoVenue
	}
	venue := venues[0]
	if o.First {
		paired, err := database.Queries().AnyDevicePaired(ctx)
		if err != nil {
			return pairResult{}, fmt.Errorf("pair: reading whether a device has paired: %w", err)
		}
		if paired != 0 {
			return pairResult{}, ErrPairedAlready
		}
	}

	zone, err := time.LoadLocation(venue.Timezone)
	if err != nil {
		zone = time.Local
	}
	code, err := devices.CreatePairingCode(ctx, auth.NewCode{
		VenueID: venue.ID, DeviceName: o.DeviceName, DeviceKind: o.DeviceKind,
	})
	if err != nil {
		return pairResult{}, fmt.Errorf("pair: %w", err)
	}
	return pairResult{Code: code, DeviceName: o.DeviceName, Device: o.DeviceKind, Zone: zone}, nil
}

// writePairSummary prints the code and where to enter it.
func writePairSummary(w io.Writer, res pairResult) {
	fmt.Fprintf(w, "  Pairing code %s   for %q (%s), expires %s\n", res.Code.Code, res.DeviceName, res.Device, expiryIn(res.Code, res.Zone))
	fmt.Fprintf(w, "  To use it, %s and enter the code.\n", openHint(res.Device))
}
