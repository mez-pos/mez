package api

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"testing"

	"github.com/mez-pos/mez/internal/db/gen"
	svcorder "github.com/mez-pos/mez/internal/service/order"
)

// TestDayOrdersOverHTTP: the day's list has the open ticket and the settled
// bill, each with its status, type and items, and what was collected.
func TestDayOrdersOverHTTP(t *testing.T) {
	r := newRegister(t)
	line := `{"item_id":1,"name":"Dosa","qty":2,"unit_price":{"minor":10000,"currency":"INR"},"station":"kitchen","tax_rate":5000,"hsn":"996331"}`
	paidID := r.openOrder(t)
	added := r.ok(t, http.MethodPost, "/api/v1/orders/"+paidID+"/lines", line)
	due := added.Order.Totals.BalanceDue.Minor
	r.ok(t, http.MethodPost, "/api/v1/orders/"+paidID+"/payments", fmt.Sprintf(`{"method":"cash","amount":{"minor":%d,"currency":"INR"}}`, due))
	r.ok(t, http.MethodPost, "/api/v1/orders/"+paidID+"/close", ``)
	openID := r.openOrder(t)
	r.ok(t, http.MethodPost, "/api/v1/orders/"+openID+"/lines", line)

	rec := send(r.handler, http.MethodGet, "/api/v1/orders/today", "", r.asStaff(r.staffToken))
	var day dayOrdersResponse
	if rec.Code != http.StatusOK || json.Unmarshal(rec.Body.Bytes(), &day) != nil {
		t.Fatalf("today: %d %s", rec.Code, rec.Body)
	}
	if len(day.Orders) != 2 || day.Collected.Minor != due || day.Day == "" {
		t.Fatalf("day = %+v", day)
	}
	byID := map[string]dayOrderResponse{}
	for _, o := range day.Orders {
		byID[o.ID] = o
	}
	paid, open := byID[paidID], byID[openID]
	if paid.Status != svcorder.DayPaid || paid.InvoiceNo != "INV/26-27/000001" || paid.ClosedAt == nil || paid.BalanceDue.Minor != 0 {
		t.Errorf("the paid bill = %+v", paid)
	}
	if open.Status != svcorder.DayOpen || open.ClosedAt != nil || open.InvoiceNo != "" || open.BalanceDue.Minor != due {
		t.Errorf("the open ticket = %+v", open)
	}
	if len(paid.Items) != 1 || paid.Items[0] != (dayOrderItem{Qty: 2, Name: "Dosa"}) || paid.TableID != 4 || paid.Covers != 2 || paid.Service == "" {
		t.Errorf("what the row shows = %+v", paid)
	}

	// Nobody signed in reads no list.
	if rec := send(r.handler, http.MethodGet, "/api/v1/orders/today", "", r.asStaff("")); rec.Code != http.StatusUnauthorized {
		t.Errorf("unsigned: %d", rec.Code)
	}
}

// TestTheListsCarryABillsCashRounding: a bill settled in cash at a venue
// that rounds cash is listed, today and before today, with its rounding
// beside its total, so a row can show what was paid as the receipt does
// (ADR-464); an open ticket's rounding is nothing.
func TestTheListsCarryABillsCashRounding(t *testing.T) {
	r := newRegister(t)
	roundsCashTo(t, r, 100)
	line := `{"item_id":1,"name":"Dosa","qty":1,"unit_price":{"minor":10037,"currency":"INR"},"station":"kitchen","tax_rate":5000,"hsn":"996331"}`
	paidID := r.openOrder(t)
	added := r.ok(t, http.MethodPost, "/api/v1/orders/"+paidID+"/lines", line)
	totals := added.Order.Totals
	if totals.CashDue.Minor%100 != 0 || totals.CashDue.Minor == totals.Total.Minor {
		t.Fatalf("the fixture must round: total %d, cash due %d", totals.Total.Minor, totals.CashDue.Minor)
	}
	r.ok(t, http.MethodPost, "/api/v1/orders/"+paidID+"/payments", fmt.Sprintf(`{"method":"cash","amount":{"minor":%d,"currency":"INR"}}`, totals.CashDue.Minor))
	r.ok(t, http.MethodPost, "/api/v1/orders/"+paidID+"/close", ``)
	openID := r.openOrder(t)
	r.ok(t, http.MethodPost, "/api/v1/orders/"+openID+"/lines", line)
	wantRounding := totals.CashDue.Minor - totals.Total.Minor

	rec := send(r.handler, http.MethodGet, "/api/v1/orders/today", "", r.asStaff(r.staffToken))
	var day dayOrdersResponse
	if rec.Code != http.StatusOK || json.Unmarshal(rec.Body.Bytes(), &day) != nil {
		t.Fatalf("today: %d %s", rec.Code, rec.Body)
	}
	for _, o := range day.Orders {
		switch o.ID {
		case paidID:
			if o.Total.Minor != totals.Total.Minor || o.Rounding.Minor != wantRounding || o.Rounding.Currency != "INR" {
				t.Errorf("the paid bill's row: total %+v, rounding %+v, want %d and %d", o.Total, o.Rounding, totals.Total.Minor, wantRounding)
			}
		case openID:
			if o.Rounding.Minor != 0 || o.Total.Minor != totals.Total.Minor {
				t.Errorf("the open ticket's row: total %+v, rounding %+v", o.Total, o.Rounding)
			}
		}
	}

	rec = send(r.handler, http.MethodGet, "/api/v1/orders/closed", "", r.asStaff(r.staffToken))
	var past pastBillsResponse
	if rec.Code != http.StatusOK || json.Unmarshal(rec.Body.Bytes(), &past) != nil || len(past.Bills) != 1 {
		t.Fatalf("closed: %d %s", rec.Code, rec.Body)
	}
	if b := past.Bills[0]; b.Total.Minor != totals.Total.Minor || b.Rounding.Minor != wantRounding {
		t.Errorf("the past bill's row: total %+v, rounding %+v, want %d and %d", b.Total, b.Rounding, totals.Total.Minor, wantRounding)
	}
}

// roundsCashTo makes the register's venue round cash to step minor units,
// for the orders it opens from now on (ADR-377).
func roundsCashTo(t *testing.T, r *register, step int64) {
	t.Helper()
	ctx := context.Background()
	err := r.db.WriteTx(ctx, func(q *gen.Queries) error {
		_, err := q.UpdateVenue(ctx, gen.UpdateVenueParams{
			ID: 1, Name: "Filter Coffee House", LegalName: "Filter Coffee House",
			Timezone: "Asia/Kolkata", FinancialYearStartMonth: 4,
			TaxProfile: "gst_in", TaxRegistrationID: "29ABCDE1234F1ZW",
			CashRoundingStepMinor: step, UpdatedAt: seededAt,
		})
		return err
	})
	if err != nil {
		t.Fatalf("rounding cash to %d: %v", step, err)
	}
}
