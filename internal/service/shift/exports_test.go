package shift

import (
	"database/sql"
	"errors"
	"strings"
	"testing"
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
		"2026-09-27-z-report-1-tally.csv",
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
	// The Packing column is last and empty: these bills had none (ADR-632).
	if len(sales) != 3 || !strings.HasSuffix(sales[0], ",Other,Round off,Packing") ||
		!strings.HasSuffix(sales[1], ",139.70,139.50,,,,-0.20,") || !strings.HasSuffix(sales[2], ",139.80,140.00,,,,0.20,") {
		t.Errorf("sales file:\n%s", strings.Join(sales, "\n"))
	}
}
