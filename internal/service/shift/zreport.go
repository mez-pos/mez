package shift

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/mez-pos/mez/internal/domain/order"
	"strings"
	"time"

	"github.com/mez-pos/mez/internal/db/gen"
	"github.com/mez-pos/mez/internal/domain/money"
	"github.com/mez-pos/mez/internal/domain/shift"
	"github.com/mez-pos/mez/internal/domain/zreport"
	svcorder "github.com/mez-pos/mez/internal/service/order"
	"github.com/mez-pos/mez/internal/service/restored"
)

// The Z-report's refusals (ADR-098).
var (
	ErrZReportNotFound = errors.New("no such Z-report at this venue")
	ErrShiftStillOpen  = errors.New("the shift is still open: its Z-report comes with the close")
)

// ZDocument is a Z-report as issued: everything it prints, frozen. It is
// never worked out again from the orders once written.
type ZDocument struct {
	Number   int64  `json:"number"`
	Corrects int64  `json:"corrects,omitempty"` // the number this one corrects
	Reason   string `json:"reason,omitempty"`   // why it was corrected

	Shift  ZShift         `json:"shift"`
	Report zreport.Report `json:"report"`
	Drawer ZDrawer        `json:"drawer"`
	// Carried is the orders still open when the shift closed, as the
	// Orders screen's Open tab counts them, and what was still to pay on
	// them: they go on into the next shift (ADR-384). It is read at the
	// close and only then, so a correction keeps it. A report issued
	// before it was counted has none.
	Carried *zreport.Tally `json:"carried,omitempty"`
	// Seller is the venue's tax number as the report was issued, which the
	// slip prints under its name as a bill does (ET-22, Phase 20 Task 45c).
	// A venue with none, and a report issued before it was kept, have none.
	Seller *ZSeller `json:"seller,omitempty"`
	// Restored is each time the venue was brought back from its backup
	// during the shift, the first first (Phase 20 Task 42a2c, ADR-691):
	// what was sold after the backup was last written is not in the report,
	// nor its cash in what the drawer expected. Read from the restores'
	// record, so a correction says the same. None for most shifts.
	Restored []ZRestored `json:"restored,omitempty"`
	// Names are the staff the report mentions, by ID, as they were named
	// when it was issued.
	Names map[int64]string `json:"names"`

	GeneratedBy int64     `json:"generated_by"`
	GeneratedAt time.Time `json:"generated_at"`
}

// ZSeller is a venue's tax number, and the profile that names it ("GSTIN"
// under GST).
type ZSeller struct {
	TaxProfile   string `json:"tax_profile"`
	Registration string `json:"registration"`
}

// ZRestored is one restore during a shift, as the report says it.
type ZRestored struct {
	At time.Time `json:"at"`
	// BackupWrittenAt is when the backup was last written; absent where it
	// is not known.
	BackupWrittenAt *time.Time `json:"backup_written_at,omitempty"`
	// Invoices and Credits are where the numbers that may be on paper only
	// begin, for the series the restore closed (restored.Paper).
	Invoices ZLost `json:"invoices"`
	Credits  ZLost `json:"credits"`
}

// ZLost is where one closed series' lost numbers begin: From, its next in
// the restore's financial year, and Earlier, its last in a year before
// where it had none in that year yet. Each absent where there is none.
type ZLost struct {
	From    string `json:"from,omitempty"`
	Earlier string `json:"earlier,omitempty"`
}

// ZShift is the shift a report is of.
type ZShift struct {
	PublicID   string    `json:"public_id"`
	TradingDay string    `json:"trading_day"`
	OpenedBy   int64     `json:"opened_by"`
	OpenedAt   time.Time `json:"opened_at"`
	ClosedBy   int64     `json:"closed_by"`
	ClosedAt   time.Time `json:"closed_at"`
}

// ZDrawer is the cash reconciliation: how the expected figure is made up,
// and the blind count against it.
type ZDrawer struct {
	Float     money.Amount    `json:"float"`
	CashIn    money.Amount    `json:"cash_in"`
	CashOut   money.Amount    `json:"cash_out"`
	Sales     shift.CashSales `json:"sales"`
	Expected  money.Amount    `json:"expected"`
	Counted   money.Amount    `json:"counted"`
	Variance  money.Amount    `json:"variance"`
	Threshold money.Amount    `json:"threshold"`
	Reason    string          `json:"reason,omitempty"`
	CountedBy int64           `json:"counted_by"`
	// Moves is each cash in and out that CashIn and CashOut sum, in the
	// order they were made (RT-19, Phase 20 Task 66): what it was for, who
	// moved it and who allowed it. A report issued before they were kept
	// has none, and says its two sums alone.
	Moves []ZMove `json:"moves,omitempty"`
}

// ZMove is one cash movement as the report lists it.
type ZMove struct {
	Kind         EventType    `json:"kind"` // cash_in or cash_out
	Amount       money.Amount `json:"amount"`
	Reason       string       `json:"reason"`
	By           int64        `json:"by"`            // who moved it, at the till
	AuthorisedBy int64        `json:"authorised_by"` // the manager whose PIN allowed it
	At           time.Time    `json:"at"`
}

// ZReport is a stored Z-report.
type ZReport struct {
	ID       int64     `json:"id"`
	ShiftID  int64     `json:"shift_id"`
	Document ZDocument `json:"document"`
	// ReplacedBy is the report a later correction of the shift issued, the
	// one its figures now stand in; 0 for the shift's newest (ADR-670).
	ReplacedBy int64 `json:"replaced_by,omitempty"`
	// Changes is, for a correction, every money figure it changed against
	// the report it corrects; none for an original.
	Changes []ZChange `json:"changes,omitempty"`
}

// ZSummary is a report in the list.
type ZSummary struct {
	Number        int64        `json:"number"`
	ShiftID       int64        `json:"shift_id"`
	ShiftPublicID string       `json:"shift_public_id"`
	TradingDay    string       `json:"trading_day"`
	Correction    bool         `json:"correction"`
	Reason        string       `json:"reason,omitempty"`
	GeneratedAt   time.Time    `json:"generated_at"`
	SalesTotal    money.Amount `json:"sales_total"`
	// Corrects is the number of the report a correction corrects;
	// ReplacedBy the shift's newer report, where one corrected this
	// (ADR-670). Each 0 for none.
	Corrects   int64 `json:"corrects,omitempty"`
	ReplacedBy int64 `json:"replaced_by,omitempty"`
}

// document builds a closed shift's report from its orders, now.
func document(ctx context.Context, q *gen.Queries, venueID int64, sh Shift, currency string, by int64, at time.Time) (ZDocument, error) {
	taxes, err := svcorder.VenueTaxes(ctx, q, venueID)
	if err != nil {
		return ZDocument{}, err
	}
	orders, err := stampedOrders(ctx, q, sh.ID)
	if err != nil {
		return ZDocument{}, err
	}
	return documentFrom(ctx, q, venueID, sh, currency, by, at, taxes, orders)
}

// documentFrom is document over the venue's taxes and the shift's orders
// already read (ADR-372).
func documentFrom(ctx context.Context, q *gen.Queries, venueID int64, sh Shift, currency string, by int64, at time.Time, taxes order.Taxes, orders [][]shift.StampedEvent) (ZDocument, error) {
	if sh.Closing == nil {
		return ZDocument{}, fmt.Errorf("%w: shift %s", ErrNotCounted, sh.PublicID)
	}
	categories, err := itemCategories(ctx, q, venueID)
	if err != nil {
		return ZDocument{}, err
	}
	report, err := zreport.Build(zreport.Input{ShiftID: sh.ID, Currency: currency, Taxes: taxes, Orders: orders, Categories: categories})
	if err != nil {
		return ZDocument{}, fmt.Errorf("the Z-report for %s: %w", sh.PublicID, err)
	}
	drawer, err := drawerOf(sh, currency)
	if err != nil {
		return ZDocument{}, err
	}
	doc := ZDocument{
		Shift: ZShift{
			PublicID: sh.PublicID, TradingDay: sh.TradingDay, OpenedBy: sh.OpenedBy, OpenedAt: sh.OpenedAt,
			ClosedBy: sh.ClosedBy, ClosedAt: sh.ClosedAt,
		},
		Report: report, Drawer: drawer, GeneratedBy: by, GeneratedAt: at,
	}
	if err := name(ctx, q, venueID, &doc); err != nil {
		return ZDocument{}, err
	}
	seller, err := sellerOf(ctx, q, venueID)
	if err != nil {
		return ZDocument{}, err
	}
	doc.Seller = seller
	if doc.Restored, err = restoresIn(ctx, q, venueID, sh.OpenedAt, sh.ClosedAt); err != nil {
		return ZDocument{}, err
	}
	return doc, nil
}

// restoresIn is each restore of the venue from opened to closed, the first
// first: a shift open in the backup is open in the venue it brings back, so
// a restore falls inside the shift it cut across. A shift wholly lost, sold
// after the backup and before the failure, is in no table here, and the
// back office's notice is what says so (ADR-690).
func restoresIn(ctx context.Context, q *gen.Queries, venueID int64, opened, closed time.Time) ([]ZRestored, error) {
	rows, err := q.RestoresForVenue(ctx, venueID)
	if err != nil {
		return nil, fmt.Errorf("reading the restores of venue %d: %w", venueID, err)
	}
	var out []ZRestored
	var v *gen.Venue
	for i := len(rows) - 1; i >= 0; i-- { // the latest first, as read
		r := rows[i]
		if r.RestoredAt.Before(opened) || r.RestoredAt.After(closed) {
			continue
		}
		if v == nil {
			row, err := q.VenueByID(ctx, venueID)
			if err != nil {
				return nil, fmt.Errorf("reading venue %d: %w", venueID, err)
			}
			v = &row
		}
		z := ZRestored{At: r.RestoredAt.UTC()}
		// Where the lost numbers begin, where it can be worked out: a venue
		// whose numbering cannot be read now is told that the venue was
		// restored all the same, and the close is never refused for it.
		if inv, credit, _, err := restored.Paper(ctx, q, *v, r); err == nil {
			z.Invoices, z.Credits = ZLost(inv), ZLost(credit)
		}
		if !r.BackupWrittenAt.IsZero() {
			at := r.BackupWrittenAt.UTC()
			z.BackupWrittenAt = &at
		}
		out = append(out, z)
	}
	return out, nil
}

// sellerOf is the venue's tax number now, or nil where it has none.
func sellerOf(ctx context.Context, q *gen.Queries, venueID int64) (*ZSeller, error) {
	row, err := q.VenueByID(ctx, venueID)
	if err != nil {
		return nil, fmt.Errorf("reading venue %d's tax number: %w", venueID, err)
	}
	reg := strings.TrimSpace(row.TaxRegistrationID)
	if reg == "" {
		return nil, nil
	}
	return &ZSeller{TaxProfile: row.TaxProfile, Registration: reg}, nil
}

// drawerOf is the shift's cash reconciliation as the report prints it.
func drawerOf(sh Shift, currency string) (ZDrawer, error) {
	zero, err := money.New(0, currency)
	if err != nil {
		return ZDrawer{}, err
	}
	rec := sh.Closing.Reconciliation
	d := ZDrawer{
		Float: sh.Float.Total, CashIn: zero, CashOut: zero, Sales: sh.Sales,
		Expected: rec.Expected, Counted: rec.Counted, Variance: rec.Variance, Threshold: rec.Threshold,
		CountedBy: sh.Closing.CountedBy,
	}
	for _, e := range sh.Events {
		switch e.Type {
		case EventCashIn:
			d.CashIn, err = d.CashIn.Add(e.Amount)
		case EventCashOut:
			d.CashOut, err = d.CashOut.Add(e.Amount)
		default:
			continue
		}
		if err != nil {
			return ZDrawer{}, err
		}
		d.Moves = append(d.Moves, ZMove{
			Kind: e.Type, Amount: e.Amount, Reason: e.Reason, By: e.ActorID, AuthorisedBy: e.AuthorisedBy, At: e.At.UTC(),
		})
	}
	if sh.Reason != nil {
		d.Reason = sh.Reason.Reason
	}
	return d, nil
}

// name gives the report's staff their names: the by-staff headings, and
// every ID it mentions.
func name(ctx context.Context, q *gen.Queries, venueID int64, doc *ZDocument) error {
	rows, err := q.StaffNamesForVenue(ctx, venueID)
	if err != nil {
		return fmt.Errorf("reading the staff names: %w", err)
	}
	all := make(map[int64]string, len(rows))
	for _, r := range rows {
		all[r.ID] = r.Name
	}
	doc.Names = map[int64]string{}
	mention := func(id int64) string {
		if n, ok := all[id]; ok {
			doc.Names[id] = n
			return n
		}
		return fmt.Sprintf("Staff %d", id)
	}
	for i, g := range doc.Report.ByStaff {
		var id int64
		if _, err := fmt.Sscan(g.Key, &id); err == nil {
			doc.Report.ByStaff[i].Name = mention(id)
		}
	}
	for _, t := range doc.Report.Removed {
		mention(t.StaffID)
	}
	for _, t := range doc.Report.TipsBy {
		mention(t.StaffID)
	}
	for _, id := range []int64{doc.Shift.OpenedBy, doc.Shift.ClosedBy, doc.Drawer.CountedBy, doc.GeneratedBy} {
		mention(id)
	}
	for _, m := range doc.Drawer.Moves {
		mention(m.By)
		if m.AuthorisedBy != 0 {
			mention(m.AuthorisedBy)
		}
	}
	return nil
}

func itemCategories(ctx context.Context, q *gen.Queries, venueID int64) (map[int64]zreport.Category, error) {
	rows, err := q.ItemCategoriesForVenue(ctx, venueID)
	if err != nil {
		return nil, fmt.Errorf("reading the menu's categories: %w", err)
	}
	out := make(map[int64]zreport.Category, len(rows))
	for _, r := range rows {
		out[r.ItemID] = zreport.Category{ID: r.CategoryID, Name: r.CategoryName}
	}
	return out, nil
}

// issue numbers a document and stores it, in the caller's transaction.
// The number, and for a correction what it corrects, are set on doc.
func issue(ctx context.Context, q *gen.Queries, venueID, shiftID int64, corrects *ZReport, reason string, doc *ZDocument) (int64, error) {
	number, err := q.NextZNumber(ctx, venueID)
	if err != nil {
		return 0, fmt.Errorf("numbering the Z-report: %w", err)
	}
	doc.Number = number
	var correctsID sql.NullInt64
	if corrects != nil {
		correctsID = sql.NullInt64{Int64: corrects.ID, Valid: true}
		doc.Corrects, doc.Reason = corrects.Document.Number, reason
	}
	body, err := json.Marshal(doc)
	if err != nil {
		return 0, fmt.Errorf("encoding Z-report %d: %w", number, err)
	}
	_, err = q.CreateZReport(ctx, gen.CreateZReportParams{
		VenueID: venueID, Number: number, ShiftID: shiftID, CorrectsID: correctsID, Reason: reason,
		Body: string(body), GeneratedBy: doc.GeneratedBy, GeneratedAt: doc.GeneratedAt,
	})
	if err != nil {
		return 0, fmt.Errorf("storing Z-report %d: %w", number, err)
	}
	return number, nil
}
