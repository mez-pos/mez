package shift

import (
	"database/sql"
	"encoding/csv"
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/mez-pos/mez/internal/domain/export"
	"github.com/mez-pos/mez/internal/domain/order"
	svcorder "github.com/mez-pos/mez/internal/service/order"
)

func TestClosingWritesTheExports(t *testing.T) {
	f := newFixture(t)
	withStaff(t, f)
	w := newTillFor(t, f)
	open := must(f.svc.Open(ctx, cashier, float(t, 0)))
	w.sale(45000, cash(45000, 5000))
	w.sale(30000, card(30000))
	closeExact(t, f, cashier, open.ID)

	files := must(f.svc.Exports(ctx, 1, open.ID))
	// Named by the day and the Z-report, as every screen names the shift, not its shf_ id (BO-22).
	wantNames := []string{
		"2026-09-27-z-report-1-tax-register.csv",
		// Named for what it is, not for Tally (ADR-673).
		"2026-09-27-z-report-1-ledger-entries.csv",
		"2026-09-27-z-report-1-sales.csv",
	}
	if len(files) != 3 {
		t.Fatalf("files = %+v, want three", files)
	}
	for i, want := range wantNames {
		if files[i].Filename != want || files[i].Size == 0 {
			t.Errorf("file %d = %+v, want %s", i, files[i], want)
		}
	}

	sales := must(f.svc.Export(ctx, 1, files[2].ID))
	lines := strings.Split(strings.TrimSpace(sales.Text), "\r\n")
	if len(lines) != 3 || !strings.HasPrefix(lines[0], "Date,Time,Type,Number") || !strings.Contains(lines[1], ",450.00,450.00,,,") || !strings.Contains(lines[2], ",300.00,,300.00,,") {
		t.Errorf("sales file:\n%s", sales.Text)
	}
	// Who opened each bill, by name (EC-14, ADR-551): Ravi, the cashier.
	for _, l := range lines[1:] {
		if cells := strings.Split(l, ","); len(cells) < 7 || cells[6] != "Ravi" {
			t.Errorf("a sales row's Opened by is not Ravi: %s", l)
		}
	}
	tally := must(f.svc.Export(ctx, 1, files[1].ID))
	if !strings.Contains(tally.Text, "Cash,450.00,") || !strings.Contains(tally.Text, "Sales,,450.00") {
		t.Errorf("tally file:\n%s", tally.Text)
	}
	if sales.ShiftID != open.ID || sales.Kind != ExportSales {
		t.Errorf("export = %+v", sales.ExportFile)
	}

	if _, err := f.svc.Export(ctx, 2, files[0].ID); !errors.Is(err, ErrExportNotFound) {
		t.Errorf("venue 1's export from venue 2: err = %v, want ErrExportNotFound", err)
	}
	if _, err := f.svc.Export(ctx, 1, 999); !errors.Is(err, ErrExportNotFound) {
		t.Errorf("no such export: err = %v, want ErrExportNotFound", err)
	}
	if _, err := f.svc.Exports(ctx, 2, open.ID); !errors.Is(err, ErrShiftNotFound) {
		t.Errorf("venue 1's shift from venue 2: err = %v, want ErrShiftNotFound", err)
	}
	for _, stmt := range []string{"UPDATE exports SET body = ''", "DELETE FROM exports"} {
		err := f.db.Tx(ctx, func(tx *sql.Tx) error {
			_, err := tx.ExecContext(ctx, stmt)
			return err
		})
		if err == nil {
			t.Errorf("the database let %q through", stmt)
		}
	}
}

func TestAnOpenShiftHasNoExports(t *testing.T) {
	f := newFixture(t)
	open := must(f.svc.Open(ctx, cashier, float(t, 0)))
	if files := must(f.svc.Exports(ctx, 1, open.ID)); len(files) != 0 {
		t.Errorf("an open shift's exports = %+v", files)
	}
}

// A bill settled in cash under the venue's rounding (ADR-377) closes with
// its shift, and the files book the round-off (ADR-482). Before, the Tally
// vouchers refused the invoice, its cash short of its sales and tax by the
// rounding, and the close failed with it.
func TestAShiftWithCashRoundedBillsCloses(t *testing.T) {
	f := newFixture(t)
	if err := f.db.Tx(ctx, func(tx *sql.Tx) error {
		_, err := tx.ExecContext(ctx, "UPDATE venues SET cash_rounding_step_minor = 50 WHERE id = 1")
		return err
	}); err != nil {
		t.Fatal(err)
	}
	w := newTillFor(t, f)
	open := must(f.svc.Open(ctx, cashier, float(t, 0)))
	w.sale(13970, cash(13950, 0)) // 139.70 rounded down to 139.50
	w.sale(13980, cash(14000, 0)) // 139.80 rounded up to 140.00
	closeExact(t, f, cashier, open.ID)

	files := must(f.svc.Exports(ctx, 1, open.ID))
	if len(files) != 3 {
		t.Fatalf("files = %+v, want three", files)
	}
	tally := must(f.svc.Export(ctx, 1, files[1].ID)).Text
	for _, want := range []string{"Cash,139.50,", "Round off,0.20,", "Sales,,139.70", "Cash,140.00,", "Round off,,0.20", "Sales,,139.80"} {
		if !strings.Contains(tally, want) {
			t.Errorf("tally file has no %q:\n%s", want, tally)
		}
	}
	sales := strings.Split(strings.TrimSpace(must(f.svc.Export(ctx, 1, files[2].ID)).Text), "\r\n")
	// The Packing column is empty: these bills had none (ADR-632). After it, the
	// buyer's, a name alone at a venue with no tax, and nobody was named (ADR-640);
	// last the invoice's date, which an invoice's own row leaves blank (Phase 20 Task 64).
	if len(sales) != 3 || !strings.HasSuffix(sales[0], ",Other,Round off,Packing,Buyer,Against date") ||
		!strings.HasSuffix(sales[1], ",139.70,139.50,,,,-0.20,,,") || !strings.HasSuffix(sales[2], ",139.80,140.00,,,,0.20,,,") {
		t.Errorf("sales file:\n%s", strings.Join(sales, "\n"))
	}
}

// TestTheExportsNameTheBuyer (Phase 20 Task 36e1, ADR-633, 9; ADR-640): a
// closed shift's register and sales file say who an invoice was to, under
// the word the venue's profile has for a buyer's number, and nothing for an
// invoice to nobody. The files are read back as a spreadsheet reads them.
func TestTheExportsNameTheBuyer(t *testing.T) {
	f := newFixture(t)
	withStaff(t, f)
	// Under the composition scheme the register is the invoices and their
	// values, and a buyer's number is a GSTIN.
	if err := f.db.Tx(ctx, func(tx *sql.Tx) error {
		_, err := tx.ExecContext(ctx, "UPDATE venues SET tax_profile = 'gst_in_composition', tax_registration_id = '29ABCDE1234F1ZW' WHERE id = 1")
		return err
	}); err != nil {
		t.Fatal(err)
	}
	w := newTillFor(t, f)
	open := must(f.svc.Open(ctx, cashier, float(t, 0)))
	w.sale(30000, card(30000))
	named := must(w.orders.Open(ctx, seller, svcorder.OpenOrder{Channel: order.ChannelCounter, Covers: 1}))
	must(w.orders.AddLine(ctx, seller, named.OrderID, svcorder.AddLine{ItemID: 1, Name: "Thali", Qty: 1, UnitPrice: inr(45000), Station: "kitchen"}))
	// A name with a comma in it: one cell, whatever it holds.
	must(w.orders.SetBuyer(ctx, seller, named.OrderID, svcorder.SetBuyer{Name: "Acme Foods, Pune", Registration: "27AAACB1234C1ZF"}))
	must(w.orders.TenderPayment(ctx, seller, named.OrderID, card(45000)))
	closeExact(t, f, cashier, open.ID)

	files := must(f.svc.Exports(ctx, 1, open.ID))
	if len(files) != 3 {
		t.Fatalf("files = %+v, want three", files)
	}
	read := func(id int64) [][]string {
		t.Helper()
		rows, err := csv.NewReader(strings.NewReader(must(f.svc.Export(ctx, 1, id)).Text)).ReadAll()
		if err != nil || len(rows) != 3 {
			t.Fatalf("file %d: %d rows, %v", id, len(rows), err)
		}
		return rows
	}
	register, sales := read(files[0].ID), read(files[2].ID)
	if want := []string{"Invoice No.", "Date", "Value", "Buyer GSTIN", "Buyer name"}; !slices.Equal(register[0], want) {
		t.Errorf("the register's headings are %q, want %q", register[0], want)
	}
	if got := register[1][3:]; !slices.Equal(got, []string{"", ""}) {
		t.Errorf("an invoice to nobody says %q in the register", got)
	}
	if got := register[2][3:]; !slices.Equal(got, []string{"27AAACB1234C1ZF", "Acme Foods, Pune"}) {
		t.Errorf("the register's buyer = %q", got)
	}
	// The buyer's, then only the invoice's date (Phase 20 Task 64), blank on an invoice's own row.
	if got := sales[0][len(sales[0])-4:]; !slices.Equal(got, []string{"Packing", "Buyer", "Buyer GSTIN", "Against date"}) {
		t.Errorf("the sales file's last headings are %q", got)
	}
	n := len(sales[0]) - 1
	if got := sales[1][n-2 : n]; !slices.Equal(got, []string{"", ""}) {
		t.Errorf("an invoice to nobody says %q in the sales file", got)
	}
	if got := sales[2][n-2 : n]; !slices.Equal(got, []string{"Acme Foods, Pune", "27AAACB1234C1ZF"}) {
		t.Errorf("the sales file's buyer = %q", got)
	}
	// The Tally file names no party (ADR-633, 9).
	if tally := must(f.svc.Export(ctx, 1, files[1].ID)).Text; strings.Contains(tally, "Acme") || strings.Contains(tally, "27AAACB1234C1ZF") {
		t.Errorf("the Tally file names the buyer:\n%s", tally)
	}
}

// TestAMonthsRegister (EB-16, ADR-672): a month's tax register is every
// invoice issued in the month on the venue's clock, whatever shift issued
// it, each once; a month with none is its header alone; and a month that
// is not one is refused.
func TestAMonthsRegister(t *testing.T) {
	f := newFixture(t)
	w := newTillFor(t, f)
	first := must(f.svc.Open(ctx, cashier, float(t, 0)))
	w.sale(45000, cash(45000, 0))
	closeExact(t, f, cashier, first.ID)
	second := must(f.svc.Open(ctx, cashier, float(t, 0)))
	w.sale(30000, card(30000))
	closeExact(t, f, cashier, second.ID)

	sept := must(f.svc.MonthRegister(ctx, 1, "2026-09"))
	lines := strings.Split(strings.TrimSpace(sept.Text), "\r\n")
	if sept.Filename != "2026-09-tax-register.csv" || len(lines) != 3 || !strings.Contains(lines[1], "450.00") || !strings.Contains(lines[2], "300.00") {
		t.Errorf("September's register %s:\n%s", sept.Filename, sept.Text)
	}
	oct := must(f.svc.MonthRegister(ctx, 1, "2026-10"))
	if got := strings.Split(strings.TrimSpace(oct.Text), "\r\n"); len(got) != 1 {
		t.Errorf("October's register, with nothing invoiced:\n%s", oct.Text)
	}
	for _, bad := range []string{"2026-13", "September", "", "1999-12"} {
		if _, err := f.svc.MonthRegister(ctx, 1, bad); !errors.Is(err, ErrInvalidMonth) {
			t.Errorf("month %q: err = %v, want ErrInvalidMonth", bad, err)
		}
	}
	// Another venue's month has none of this venue's invoices.
	if other, err := f.svc.MonthRegister(ctx, 2, "2026-09"); err == nil && strings.Contains(other.Text, "450.00") {
		t.Errorf("venue 2 read venue 1's invoices:\n%s", other.Text)
	}
}

// A month's HSN summary is a GST return's: this venue keeps no tax, so it
// has none, and a month that is not one is said so first (ADR-680). Its
// figures are internal/domain/export's TestTheHSNSummary.
func TestAMonthsHSNSummaryIsGSTs(t *testing.T) {
	f := newFixture(t)
	if _, err := f.svc.MonthHSN(ctx, 1, "2026-09"); !errors.Is(err, export.ErrNotGST) {
		t.Errorf("an untaxed venue's HSN summary: err = %v, want ErrNotGST", err)
	}
	if _, err := f.svc.MonthHSN(ctx, 1, "2026-13"); !errors.Is(err, ErrInvalidMonth) {
		t.Errorf("month 13: err = %v, want ErrInvalidMonth", err)
	}
	// Its B2C summary the same (ADR-681).
	if _, err := f.svc.MonthB2C(ctx, 1, "2026-09"); !errors.Is(err, export.ErrNotGST) {
		t.Errorf("an untaxed venue's B2C summary: err = %v, want ErrNotGST", err)
	}
	if _, err := f.svc.MonthB2C(ctx, 1, "2026-13"); !errors.Is(err, ErrInvalidMonth) {
		t.Errorf("the B2C summary of month 13: err = %v, want ErrInvalidMonth", err)
	}
}
