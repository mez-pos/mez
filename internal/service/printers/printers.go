// Package printers is the back office's printer settings (phase 07, Task
// 5c, ADR-082): the venue's printers, which prints receipts, which prints
// each station's tickets, and a test page through the print queue.
package printers

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net"
	"net/netip"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/mez-pos/mez/internal/db"
	"github.com/mez-pos/mez/internal/db/gen"
	"github.com/mez-pos/mez/internal/device/discover"
	"github.com/mez-pos/mez/internal/device/escpos"
	"github.com/mez-pos/mez/internal/device/printq"
	"github.com/mez-pos/mez/internal/domain/printjob"
)

// The refusals. The API maps them to codes; Invalid carries the field.
var (
	// ErrNoFinder means this server was built with no way to look for
	// printers.
	ErrNoFinder  = errors.New("this server cannot search for printers")
	ErrNotFound  = errors.New("no such printer at this venue")
	ErrRetired   = errors.New("the printer is retired")
	ErrNoStation = errors.New("no such station at this venue")
	ErrDuplicate = errors.New("a printer with that name already exists")
)

// Invalid is a setting that cannot be saved, and the field it is about.
type Invalid struct {
	Field   string
	Message string
}

func (e *Invalid) Error() string { return e.Field + ": " + e.Message }

// Queue is what the service needs of the print queue: a test page is a job
// like any other, so it retries and shows on the terminals' queue; and a
// printer retired or moved changes its jobs, which the tills must hear of.
type Queue interface {
	Enqueue(ctx context.Context, j printq.Job) (int64, error)
	// EnqueueTestPage writes a test page and lets its printer's earlier ones
	// go, in one transaction (printq.Superseded, SET-38).
	EnqueueTestPage(ctx context.Context, j printq.Job) (int64, error)
	Notify(venueID int64)
	// Forget drops what a printer retired or moved last said, so that
	// health hears of it again only when it is next sent to (ADR-702).
	Forget(printerID int64)
}

// Clock is where the service gets the time.
type Clock interface{ Now() time.Time }

type systemClock struct{}

func (systemClock) Now() time.Time { return time.Now() }

// Finder looks for printers the server could print on. *discover.Finder
// is the implementation.
type Finder interface {
	Find(ctx context.Context) (discover.Result, error)
}

// Option adjusts a Service at construction.
type Option func(*Service)

// WithFinder gives the service a way to look for printers (ADR-268).
// Without one, Discover says it cannot.
func WithFinder(f Finder) Option {
	return func(s *Service) { s.finder = f }
}

// Service is the printer settings.
type Service struct {
	db      *db.DB
	queue   Queue
	clock   Clock
	version string
	finder  Finder
}

// New returns a Service. version is printed on the test page.
func New(d *db.DB, q Queue, clock Clock, version string, opts ...Option) (*Service, error) {
	if d == nil || q == nil {
		return nil, errors.New("printers: a database and a queue are required")
	}
	if clock == nil {
		clock = systemClock{}
	}
	s := &Service{db: d, queue: q, clock: clock, version: version}
	for _, opt := range opts {
		opt(s)
	}
	return s, nil
}

// Transport is how the server reaches a printer: its network address, or a
// Windows printer this computer drives. printers.transport stores it.
type Transport string

// The two transports (ADR-080).
const (
	Network Transport = printq.TCP
	USB     Transport = printq.Windows
)

// Transports is every transport, for the generated vocabulary.
func Transports() []Transport { return []Transport{Network, USB} }

// Settings is a printer as the back office edits it.
type Settings struct {
	Name      string    `json:"name"`
	Transport Transport `json:"transport"`
	Address   string    `json:"address"`
	PaperMM   int64     `json:"paper_mm"`
	// Columns is how many characters its line holds (Phase 19 Task 15b2):
	// 48 or 42 on 80mm, 32 on 58mm. Left out, it is the paper's usual, as
	// every printer was before it could be chosen.
	Columns int64 `json:"columns,omitempty"`
}

// maxName bounds a printer's name: it is a label, not a description.
const maxName = 40

// clean trims a printer's settings and refuses what cannot work.
func (s Settings) clean() (Settings, error) {
	s.Name, s.Address = strings.TrimSpace(s.Name), strings.TrimSpace(s.Address)
	switch {
	case s.Name == "":
		return s, &Invalid{"name", "Give the printer a name, like Counter or Kitchen."}
	case len(s.Name) > maxName:
		return s, &Invalid{"name", fmt.Sprintf("Keep the name to %d characters.", maxName)}
	case s.PaperMM != 80 && s.PaperMM != 58:
		return s, &Invalid{"paper_mm", "Choose 80mm or 58mm."}
	}
	paper, ok := escpos.PaperOf(s.PaperMM, s.Columns)
	switch {
	case !ok && s.PaperMM == 58:
		return s, &Invalid{"columns", "A 58mm printer prints 32 characters to a line."}
	case !ok:
		return s, &Invalid{"columns", "An 80mm printer prints 48 or 42 characters to a line: its test page says which."}
	}
	s.Columns = int64(paper.Columns)
	switch s.Transport {
	case Network:
		if problem := networkAddressProblem(s.Address); problem != "" {
			return s, &Invalid{"address", problem}
		}
	case USB:
		if problem := windowsNameProblem(s.Address); problem != "" {
			return s, &Invalid{"address", problem}
		}
	default:
		return s, &Invalid{"transport", "Choose network or USB."}
	}
	return s, nil
}

// What is wrong with a network printer's address, said as the printers
// screen and the wizard say it: what was typed, and what to type instead,
// never a range's name (SET-12).
const (
	notAnAddress = "Enter the printer's IP address, such as 192.168.1.50, with :port after it if the port is not 9100."
	notAPort     = "A port is a number from 1 to 65535 after a colon, such as 192.168.1.50:9100."
	notHere      = "%s is not an address on this network. A printer here has one that begins 192.168, 10, or 172.16 to 172.31, such as 192.168.1.50."
	onlyPort9100 = "An address on this computer, or one that begins 169.254 or fe80, takes port 9100 only. Leave the port off."
)

// printerPort is the port a printer listens on when none is given, and the
// only one allowed on an address that is not a LAN address. The same value
// as escpos.DefaultPort, as a string, for comparing with what was typed.
const printerPort = "9100"

// validNetworkAddress reports whether addr is one networkAddressProblem
// lets through: what discovery keeps of what it finds.
func validNetworkAddress(addr string) bool {
	return networkAddressProblem(addr) == ""
}

// networkAddressProblem accepts an IP on this network, alone or with a port
// 1 to 65535, and says what is wrong with anything else; alone, the send
// adds 9100 (escpos.DefaultPort). A hostname is refused, because what it
// resolves to can change after it is saved, and so is any address outside
// the private, link-local and loopback ranges: a printer is on the venue's
// LAN, and an address anywhere else would let the printers screen aim the
// server's sends at the internet (ADR-259).
//
// A private address may use any port, since some printers serve a second
// one at 9101 or 9102. A loopback or link-local address may use only 9100:
// on a server in a container or on a VPS, 127.0.0.1:6379 is the cache and
// 169.254.169.254:80 is the cloud's metadata service, and the printers
// screen must not be a way to send bytes to either.
func networkAddressProblem(addr string) string {
	if addr == "" || strings.ContainsAny(addr, " /\\") {
		return notAnAddress
	}
	host, port, err := net.SplitHostPort(addr)
	switch {
	case err == nil:
		if !validPort(port) {
			return notAPort
		}
	case strings.HasPrefix(addr, "[") && strings.HasSuffix(addr, "]"):
		host = addr[1 : len(addr)-1] // an IPv6 address in brackets, no port
	default:
		host = addr
	}
	ip, err := netip.ParseAddr(host)
	if err != nil {
		return notAnAddress // a hostname, or not an address at all
	}
	if strings.HasPrefix(addr, "[") && !ip.Is6() {
		return notAnAddress // brackets are for IPv6
	}
	if ip.Zone() != "" && !ip.IsLinkLocalUnicast() {
		return notAnAddress // a zone names the interface a link-local address is on
	}
	ip = ip.Unmap()
	switch {
	case ip.IsPrivate():
		return ""
	case ip.IsLinkLocalUnicast(), ip.IsLoopback():
		if port == "" || port == printerPort {
			return ""
		}
		return onlyPort9100
	default:
		return fmt.Sprintf(notHere, ip.WithZone("").String())
	}
}

// validPort accepts 1 to 65535, written plainly.
func validPort(port string) bool {
	n, err := strconv.Atoi(port)
	return err == nil && n >= 1 && n <= 65535 && strconv.Itoa(n) == port
}

// maxWindowsName bounds a Windows printer's name. Windows allows longer;
// no receipt printer's name comes close.
const maxWindowsName = 128

// windowsNameProblem says what is wrong with a Windows printer's name, or
// returns "". The name goes to OpenPrinterW, which takes more than a local
// printer's name: "\PC\Printer" makes the server connect to another
// computer, and a comma opens a port or monitor handle instead of a
// printer. Windows printer names contain neither a backslash nor a comma,
// so refusing them costs no real printer anything (ADR-259).
func windowsNameProblem(name string) string {
	switch {
	case name == "":
		return "Give the printer's name as Windows shows it, like EPSON TM-T82."
	case utf8.RuneCountInString(name) > maxWindowsName:
		return fmt.Sprintf("Keep the printer's name to %d characters.", maxWindowsName)
	case strings.IndexFunc(name, unicode.IsControl) >= 0 || !utf8.ValidString(name):
		return "Give the printer's name as Windows shows it, on one line."
	case strings.HasPrefix(name, `\`) || strings.HasPrefix(name, "//"):
		return "Give the name of a printer plugged into this computer. A printer shared from another computer cannot be used."
	case strings.Contains(name, ":/") || strings.ContainsAny(name, `\,`):
		return "Give the printer's name as Windows shows it, like EPSON TM-T82, not a path or a link."
	}
	return ""
}

// Overview is everything the printers screen shows.
type Overview struct {
	Printers []gen.PrintersForVenueRow
	Stations []gen.StationsWithPrintersRow
	// Outcomes are when each printer last printed and last failed, by its
	// ID; one with no finished job has none.
	Outcomes map[int64]Outcome
}

// Outcome is how a printer's jobs last ended, whatever is queued behind
// them: the newest job is often waiting its turn behind one that is being
// tried again, so it says nothing (ADR-361, Phase 19 Task 17c1). A printer
// whose last failure is after its last print is not answering.
type Outcome struct {
	// LastPrinted is when a job last printed whole; nil if none has.
	LastPrinted *time.Time
	// LastFailed is when a job last failed or was given up on; nil if none
	// has. Error is its words, and GivenUp whether the queue stopped
	// trying it, so a person must.
	LastFailed *time.Time
	Error      string
	GivenUp    bool
}

// List reads the venue's printers, each with its newest job and how its
// jobs last ended, and its active stations with the printer each prints on.
func (s *Service) List(ctx context.Context, venueID int64) (Overview, error) {
	q := s.db.Queries()
	ps, err := q.PrintersForVenue(ctx, venueID)
	if err != nil {
		return Overview{}, fmt.Errorf("printers: listing: %w", err)
	}
	st, err := q.StationsWithPrinters(ctx, venueID)
	if err != nil {
		return Overview{}, fmt.Errorf("printers: listing stations: %w", err)
	}
	rows, err := q.PrintOutcomesForVenue(ctx, gen.PrintOutcomesForVenueParams{VenueID: venueID, HeldReason: printjob.HeldByRestore})
	if err != nil {
		return Overview{}, fmt.Errorf("printers: reading how jobs ended: %w", err)
	}
	return Overview{Printers: ps, Stations: st, Outcomes: outcomesOf(rows)}, nil
}

// outcomesOf folds each printer's newest printed job and newest failed one
// into its Outcome.
func outcomesOf(rows []gen.PrintOutcomesForVenueRow) map[int64]Outcome {
	out := make(map[int64]Outcome, len(rows))
	for _, r := range rows {
		if !r.PrinterID.Valid {
			continue
		}
		o := out[r.PrinterID.Int64]
		switch printjob.State(r.State) {
		case printjob.Done:
			if r.DoneAt.Valid {
				at := r.DoneAt.Time.UTC()
				o.LastPrinted = &at
			}
		case printjob.Failed, printjob.Dead:
			at := r.UpdatedAt.UTC()
			o.LastFailed, o.Error, o.GivenUp = &at, r.LastError, printjob.State(r.State) == printjob.Dead
		}
		out[r.PrinterID.Int64] = o
	}
	return out
}

// Create adds a printer.
func (s *Service) Create(ctx context.Context, venueID int64, in Settings) (int64, error) {
	in, err := in.clean()
	if err != nil {
		return 0, err
	}
	now := s.clock.Now().UTC()
	var id int64
	err = s.db.WriteTx(ctx, func(tx *gen.Queries) error {
		var err error
		id, err = tx.CreatePrinter(ctx, gen.CreatePrinterParams{
			VenueID: venueID, Name: in.Name, Transport: string(in.Transport), Address: in.Address, PaperMm: in.PaperMM,
			LineColumns: in.Columns, CreatedAt: now, UpdatedAt: now,
		})
		return err
	})
	return id, duplicate(err)
}

// Update changes a printer's name, connection or paper. Jobs already queued
// keep the bytes they were laid out with (ADR-080). Settings that leave its
// line out (a screen from before it could be chosen, the setup wizard)
// keep the line it has on the same paper: an 80mm printer at 42 renamed
// stays at 42. On another paper, the line is that paper's usual.
func (s *Service) Update(ctx context.Context, venueID, id int64, in Settings) error {
	keepLine := in.Columns == 0
	in, err := in.clean()
	if err != nil {
		return err
	}
	moved := false
	err = duplicate(s.write(ctx, func(tx *gen.Queries, now time.Time) (int64, error) {
		p, err := tx.PrinterByID(ctx, id)
		switch {
		case errors.Is(err, sql.ErrNoRows) || (err == nil && p.VenueID != venueID):
			return 0, nil
		case err != nil:
			return 0, fmt.Errorf("printers: reading %d: %w", id, err)
		}
		if keepLine && p.PaperMm == in.PaperMM {
			in.Columns = p.LineColumns
		}
		n, err := tx.UpdatePrinter(ctx, gen.UpdatePrinterParams{
			Name: in.Name, Transport: string(in.Transport), Address: in.Address, PaperMm: in.PaperMM, LineColumns: in.Columns,
			Now: now, ID: id, VenueID: venueID,
		})
		if err != nil {
			// Wrapped with %w: a name taken is still seen as one (duplicate).
			return 0, fmt.Errorf("printers: updating %d: %w", id, err)
		}
		if n != 1 {
			return n, nil
		}
		// Somewhere else now: its test pages were for where it was (ADR-508).
		if p.Transport != string(in.Transport) || p.Address != in.Address {
			moved = true
			if err := printq.Moved(ctx, tx, venueID, id, now); err != nil {
				return 0, err
			}
		}
		return n, nil
	}))
	if err == nil && moved {
		s.queue.Forget(id)
		s.queue.Notify(venueID)
	}
	return err
}

// SetActive retires a printer or brings it back. Retired, it prints
// nothing: its test pages not printed are let go, what else waits for it
// goes dead, to be retried on the printer set up for it now (ADR-508), it
// stops printing receipts, and its stations print nowhere until given
// another. Brought back, it does not take the receipts back.
func (s *Service) SetActive(ctx context.Context, venueID, id int64, active bool) error {
	err := s.write(ctx, func(tx *gen.Queries, now time.Time) (int64, error) {
		n, err := tx.SetPrinterActive(ctx, gen.SetPrinterActiveParams{Active: active, Now: now, ID: id, VenueID: venueID})
		if err != nil {
			return 0, fmt.Errorf("printers: setting %d in service %v: %w", id, active, err)
		}
		if n != 1 || active {
			return n, nil
		}
		p, err := tx.PrinterByID(ctx, id)
		if err != nil {
			return 0, fmt.Errorf("printers: reading %d: %w", id, err)
		}
		if err := printq.Retired(ctx, tx, venueID, id, p.Name, now); err != nil {
			return 0, err
		}
		return n, nil
	})
	if err == nil && !active {
		s.queue.Forget(id)
		s.queue.Notify(venueID)
	}
	return err
}

// SetReceipt makes a printer the receipt printer, or, with id 0, leaves the
// venue with none.
func (s *Service) SetReceipt(ctx context.Context, venueID, id int64) error {
	now := s.clock.Now().UTC()
	return s.db.WriteTx(ctx, func(tx *gen.Queries) error {
		if id != 0 {
			if err := s.usable(ctx, tx, venueID, id); err != nil {
				return err
			}
		}
		if err := tx.ClearReceiptPrinter(ctx, gen.ClearReceiptPrinterParams{Now: now, VenueID: venueID}); err != nil {
			return err
		}
		if id == 0 {
			return nil
		}
		_, err := tx.MarkReceiptPrinter(ctx, gen.MarkReceiptPrinterParams{Now: now, ID: id, VenueID: venueID})
		return err
	})
}

// SetStation sets the printer a station's tickets print on, or, with id 0,
// none.
func (s *Service) SetStation(ctx context.Context, venueID int64, code string, id int64) error {
	now := s.clock.Now().UTC()
	return s.db.WriteTx(ctx, func(tx *gen.Queries) error {
		printer := sql.NullInt64{}
		if id != 0 {
			if err := s.usable(ctx, tx, venueID, id); err != nil {
				return err
			}
			printer = sql.NullInt64{Int64: id, Valid: true}
		}
		n, err := tx.SetStationPrinter(ctx, gen.SetStationPrinterParams{PrinterID: printer, Now: now, VenueID: venueID, Code: code})
		if err != nil {
			return err
		}
		if n != 1 {
			return fmt.Errorf("%w: %q", ErrNoStation, code)
		}
		return nil
	})
}

// TestPage queues escpos.TestPage for a printer, at its line's width, and
// returns the job's id. Its earlier test pages not printed are let go as it
// is written (printq.Superseded): this one stands for them (SET-38).
func (s *Service) TestPage(ctx context.Context, venueID, id int64) (int64, error) {
	p, err := s.printer(ctx, s.db.Queries(), venueID, id)
	if err != nil {
		return 0, err
	}
	if !p.Active {
		return 0, fmt.Errorf("%w: %s", ErrRetired, p.Name)
	}
	paper := printq.Route{PaperMM: p.PaperMm, Columns: p.LineColumns}.Paper()
	// From a browser: the drawer is left shut, and the page says when it
	// opens, not which flag would open it (ES-3).
	page, err := escpos.TestPage(paper, s.clock.Now(), s.version, escpos.DrawerLeftShut)
	if err != nil {
		return 0, err
	}
	return s.queue.EnqueueTestPage(ctx, printq.Job{
		VenueID: venueID, PrinterID: id, Kind: printjob.Test, Label: "Test page, " + p.Name, Payload: page,
	})
}

// write runs one update of a printer and refuses it when it matched none.
func (s *Service) write(ctx context.Context, fn func(tx *gen.Queries, now time.Time) (int64, error)) error {
	return s.db.WriteTx(ctx, func(tx *gen.Queries) error {
		n, err := fn(tx, s.clock.Now().UTC())
		if err != nil {
			return err
		}
		if n != 1 {
			return ErrNotFound
		}
		return nil
	})
}

func (s *Service) printer(ctx context.Context, q *gen.Queries, venueID, id int64) (gen.PrinterByIDRow, error) {
	p, err := q.PrinterByID(ctx, id)
	if errors.Is(err, sql.ErrNoRows) || (err == nil && p.VenueID != venueID) {
		return gen.PrinterByIDRow{}, fmt.Errorf("%w: %d", ErrNotFound, id)
	}
	if err != nil {
		return gen.PrinterByIDRow{}, fmt.Errorf("printers: reading %d: %w", id, err)
	}
	return p, nil
}

// usable refuses a printer from another venue, or a retired one.
func (s *Service) usable(ctx context.Context, q *gen.Queries, venueID, id int64) error {
	p, err := s.printer(ctx, q, venueID, id)
	if err != nil {
		return err
	}
	if !p.Active {
		return fmt.Errorf("%w: %s", ErrRetired, p.Name)
	}
	return nil
}

func duplicate(err error) error {
	if db.IsUniqueViolation(err) {
		return fmt.Errorf("%w: %w", ErrDuplicate, &Invalid{"name", "A printer with that name already exists."})
	}
	return err
}
