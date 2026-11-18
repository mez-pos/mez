package reports

import (
	"context"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/mez-pos/mez/internal/db/gen"
	"github.com/mez-pos/mez/internal/domain/order"
	"github.com/mez-pos/mez/internal/domain/report"
	svcorder "github.com/mez-pos/mez/internal/service/order"
)

var week = []string{"2026-10-01", "2026-10-02", "2026-10-03", "2026-10-04", "2026-10-05", "2026-10-06", "2026-10-07"}

// aWeek is a week of trade: the three days, a bill opened before 04:00 on
// the 4th and paid after (on two days), two on the 5th, and none after.
// It gives the first bill's order and invoice, to write to later.
func (f fixture) aWeek(t *testing.T) (int64, int64) {
	t.Helper()
	f.threeDays(t)
	ctx := context.Background()
	m := svcorder.Meta{VenueID: 1, ActorID: f.asha, DeviceID: 1}
	*f.now = ist(4, 3, 30)
	open, err := f.orders.Open(ctx, m, svcorder.OpenOrder{Channel: order.ChannelCounter})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.orders.AddLine(ctx, m, open.OrderID, svcorder.AddLine{ItemID: 1, Name: "Vada", Qty: 2, UnitPrice: inr(3000), Station: "kitchen"}); err != nil {
		t.Fatal(err)
	}
	*f.now = ist(4, 4, 30)
	if _, err := f.orders.TenderPayment(ctx, m, open.OrderID, svcorder.TenderPayment{Method: order.PaymentCash, Amount: inr(6000)}); err != nil {
		t.Fatal(err)
	}
	if _, err := f.orders.Close(ctx, m, open.OrderID); err != nil {
		t.Fatal(err)
	}
	f.sell(t, ist(5, 9, 0), f.priya, order.ChannelCounter, "Idli", 5000)
	f.sell(t, ist(5, 13, 0), f.asha, order.ChannelQRTable, "Dosa", 12000)
	first, err := f.db.Queries().OrderByID(ctx, 1)
	if err != nil {
		t.Fatal(err)
	}
	st, err := f.db.LoadOrder(ctx, first.ID, order.Taxes{})
	if err != nil {
		t.Fatal(err)
	}
	return first.ID, st.Invoices[0].Seq
}

// liveSales is a range read live, every order from its events, as before
// there were stored days.
func liveSales(t *testing.T, f fixture, qy Query) Sales {
	t.Helper()
	ctx := context.Background()
	q := f.db.Queries()
	fr, err := frameOf(ctx, q, 1)
	if err != nil {
		t.Fatal(err)
	}
	rg := fr.rangeOf(qy.From, qy.To, qy.Every)
	orders, err := rangeOrders(ctx, q, 1, rg)
	if err != nil {
		t.Fatal(err)
	}
	res, err := fr.build(rg, orders)
	if err != nil {
		t.Fatal(err)
	}
	staff, err := staffOf(ctx, q, 1)
	if err != nil {
		t.Fatal(err)
	}
	return named(res, staff)
}

// daysTaken is how many stored days the service takes for a range.
func daysTaken(t *testing.T, f fixture, from, to string) int {
	t.Helper()
	ctx := context.Background()
	fr, err := frameOf(ctx, f.db.Queries(), 1)
	if err != nil {
		t.Fatal(err)
	}
	in, err := f.s.rangeInput(ctx, 1, fr, fr.rangeOf(from, to, report.Day))
	if err != nil {
		t.Fatal(err)
	}
	return len(in.Days)
}

func sumWeek(t *testing.T, f fixture) {
	t.Helper()
	for _, day := range week {
		if err := f.s.SumDay(context.Background(), 1, day); err != nil {
			t.Fatal(err)
		}
	}
}

// everyRange holds every range of the week, by day, week and month, to
// what it is read live now.
func everyRange(t *testing.T, f fixture) {
	t.Helper()
	for i, from := range week {
		for _, to := range week[i:] {
			for _, every := range report.Everys() {
				qy := Query{From: from, To: to, Every: every}
				got, err := f.s.Sales(context.Background(), 1, qy)
				if err != nil {
					t.Fatal(err)
				}
				if want := liveSales(t, f, qy); !reflect.DeepEqual(got, want) {
					t.Fatalf("%s to %s by %s: read through the stored days\n%+v\nlive\n%+v", from, to, every, got.Totals, want.Totals)
				}
			}
		}
	}
}

// A week's every range read through its stored days is what it is read
// live, and its items and CSV with it (Phase 20 Task 14c2, ADR-566).
func TestStoredDaysReadAsLive(t *testing.T) {
	f := newFixture(t)
	f.aWeek(t)
	ctx := context.Background()
	whole := Query{From: week[0], To: week[6], Every: report.Day}
	items, err := f.s.Items(ctx, 1, whole)
	if err != nil {
		t.Fatal(err)
	}
	sheet, err := f.s.SalesTable(ctx, 1, whole, report.SheetItems)
	if err != nil {
		t.Fatal(err)
	}
	if n := daysTaken(t, f, week[0], week[6]); n != 0 {
		t.Fatalf("%d days taken before any was summed", n)
	}

	sumWeek(t, f)
	if n := daysTaken(t, f, week[0], week[6]); n != len(week) {
		t.Fatalf("%d of the week's %d days taken", n, len(week))
	}
	everyRange(t, f)
	if got, err := f.s.Items(ctx, 1, whole); err != nil || !reflect.DeepEqual(got, items) {
		t.Errorf("the items through the stored days: %v\n%+v\nwant %+v", err, got, items)
	}
	if got, err := f.s.SalesTable(ctx, 1, whole, report.SheetItems); err != nil || !reflect.DeepEqual(got, sheet) {
		t.Errorf("the items sheet through the stored days: %v", err)
	}
	if got := liveSales(t, f, whole); got.Totals.Sales.Bills != 6 {
		t.Errorf("the week has %d bills, want 6", got.Totals.Sales.Bills)
	}
}

// A bill written to after its day was summed spoils that day alone: the
// day is read live, the others are taken, and the range is what it is now.
func TestADayWrittenToSinceItWasSummedIsReadLive(t *testing.T) {
	f := newFixture(t)
	first, invoice := f.aWeek(t)
	sumWeek(t, f)
	*f.now = ist(6, 11, 0)
	m := svcorder.Meta{VenueID: 1, ActorID: f.priya, DeviceID: 1}
	if _, err := f.orders.Reprint(context.Background(), m, first, svcorder.ReprintInvoice{InvoiceSeq: invoice, Reason: "for the accounts", AuthorisedBy: f.priya}); err != nil {
		t.Fatal(err)
	}
	f.sell(t, ist(6, 12, 0), f.asha, order.ChannelCounter, "Uttapam", 9000) // a bill the 6th's sums never held
	if n := daysTaken(t, f, week[0], week[6]); n != len(week)-1 {
		t.Errorf("%d days taken, want all but the 1st", n)
	}
	everyRange(t, f)
	if got, err := f.s.Sales(context.Background(), 1, Query{From: week[0], To: week[6]}); err != nil || got.Totals.Reprints != 1 || got.Totals.Sales.Bills != 7 {
		t.Errorf("the week: %v, reprints %d, bills %d; want the reprint and the new bill", err, got.Totals.Reprints, got.Totals.Sales.Bills)
	}
}

// A change to what the days are summed under (the venue's taxes, its
// timezone, its day start, the release) leaves every stored day unused
// until it is summed again; the reports are read live meanwhile.
func TestAChangeToTheVenueLeavesTheStoredDays(t *testing.T) {
	ctx := context.Background()
	for name, change := range map[string]func(f fixture) error{
		"taxes": func(f fixture) error {
			if _, err := f.db.Writer().ExecContext(ctx, `UPDATE venues SET tax_profile = 'gst_in', tax_registration_id = '29ABCDE1234F1Z5' WHERE id = 1`); err != nil {
				return err
			}
			return f.db.WriteTx(ctx, func(q *gen.Queries) error {
				for k, v := range map[string]string{svcorder.SettingTaxStateCode: "29", svcorder.SettingTaxPricing: "exclusive"} {
					if err := q.SetSetting(ctx, gen.SetSettingParams{VenueID: 1, Key: k, Value: v, UpdatedAt: *f.now}); err != nil {
						return err
					}
				}
				return nil
			})
		},
		"timezone": func(f fixture) error {
			_, err := f.db.Writer().ExecContext(ctx, `UPDATE venues SET timezone = 'Asia/Dubai' WHERE id = 1`)
			return err
		},
		"day start": func(f fixture) error {
			return f.db.WriteTx(ctx, func(q *gen.Queries) error {
				return q.SetSetting(ctx, gen.SetSettingParams{VenueID: 1, Key: svcorder.SettingDayStart, Value: "05:00", UpdatedAt: *f.now})
			})
		},
	} {
		t.Run(name, func(t *testing.T) {
			f := newFixture(t)
			f.aWeek(t)
			sumWeek(t, f)
			if err := change(f); err != nil {
				t.Fatal(err)
			}
			if n := daysTaken(t, f, week[0], week[6]); n != 0 {
				t.Fatalf("%d days taken after the %s changed", n, name)
			}
			everyRange(t, f)
			sumWeek(t, f)
			if n := daysTaken(t, f, week[0], week[6]); n != len(week) {
				t.Fatalf("%d days taken once summed again", n)
			}
			everyRange(t, f)
		})
	}
}

func TestADayIsSummedUnderTheReleaseAndTheVersions(t *testing.T) {
	f := newFixture(t)
	fr, err := frameOf(context.Background(), f.db.Queries(), 1)
	if err != nil {
		t.Fatal(err)
	}
	a, err := fr.stamp("v0.2.0")
	if err != nil {
		t.Fatal(err)
	}
	b, err := fr.stamp("v0.2.1")
	if err != nil {
		t.Fatal(err)
	}
	if a == b {
		t.Error("two releases sum a day the same")
	}
	for _, want := range []string{`"sums":`, `"projection":`, `"zone":"Asia/Kolkata"`, `"day_start":"04:00"`, `"currency":"INR"`, `"taxes":`} {
		if !strings.Contains(a, want) {
			t.Errorf("a day is summed under %s, with no %s", a, want)
		}
	}
}

// A stored day that does not read as the day it is filed under is never
// taken: it is read live, and summed again over.
func TestAStoredDayThatDoesNotReadIsNotTaken(t *testing.T) {
	f := newFixture(t)
	f.aWeek(t)
	ctx := context.Background()
	fr, err := frameOf(ctx, f.db.Queries(), 1)
	if err != nil {
		t.Fatal(err)
	}
	stamp, err := fr.stamp(f.db.Release())
	if err != nil {
		t.Fatal(err)
	}
	put := func(day, body string) {
		t.Helper()
		err := f.db.WriteTx(ctx, func(q *gen.Queries) error {
			return q.PutReportDay(ctx, gen.PutReportDayParams{VenueID: 1, TradingDay: day, SummedUnder: stamp, Body: body, SummedAt: time.Now().UTC()})
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	put("2026-10-01", `{"day":"2026-10-03"}`)
	put("2026-10-02", `{"day":"2026-10-02","version":1,"orders":"none"}`)
	if n := daysTaken(t, f, week[0], week[6]); n != 0 {
		t.Errorf("%d days taken from rows that do not read", n)
	}
	everyRange(t, f)
	if err := f.s.SumDay(ctx, 1, "2026-10-01"); err != nil {
		t.Fatal(err)
	}
	if n := daysTaken(t, f, week[0], week[6]); n != 1 {
		t.Errorf("%d days taken once the 1st was summed over its row, want 1", n)
	}
	if err := f.s.SumDay(ctx, 1, "1 October"); err == nil {
		t.Error("a day that is not one was summed")
	}
}

// The orders a range holds its stored days against are the orders it would
// read live: the two queries' WHERE must not drift apart.
func TestTheTwoReadsOfARangeReadTheSameOrders(t *testing.T) {
	f := newFixture(t)
	f.aWeek(t)
	ctx := context.Background()
	q := f.db.Queries()
	fr, err := frameOf(ctx, q, 1)
	if err != nil {
		t.Fatal(err)
	}
	for i, from := range week {
		for _, to := range week[i:] {
			rg := fr.rangeOf(from, to, report.Day)
			periods, err := rg.Periods()
			if err != nil {
				t.Fatal(err)
			}
			a, b, err := instants(rg, periods)
			if err != nil {
				t.Fatal(err)
			}
			_, live, err := ordersTouching(ctx, q, 1, a, b)
			if err != nil {
				t.Fatal(err)
			}
			at, err := q.OrdersTouchingRangeAt(ctx, gen.OrdersTouchingRangeAtParams{VenueID: 1, FromAt: a, ToAt: b})
			if err != nil {
				t.Fatal(err)
			}
			var held []int64
			for _, o := range at {
				held = append(held, o.ID)
			}
			slices.Sort(held)
			if !slices.Equal(held, live) {
				t.Errorf("%s to %s: the orders at their last events %v, the orders read live %v", from, to, held, live)
			}
		}
	}
}

// An order named and not read back is a fault, never a report short of it.
func TestOrdersNamedAndNotReadAreAFault(t *testing.T) {
	f := newFixture(t)
	f.aWeek(t)
	if _, _, err := ordersNamed(context.Background(), f.db.Queries(), 1, []int64{1, 999}); err == nil {
		t.Error("an order that is not there was named and nothing said")
	}
	orders, ids, err := ordersNamed(context.Background(), f.db.Queries(), 1, []int64{1, 2})
	if err != nil || len(orders) != 2 || !slices.Equal(ids, []int64{1, 2}) {
		t.Errorf("two orders named: %d read, %v, %v", len(orders), ids, err)
	}
}
