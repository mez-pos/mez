package api

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/mez-pos/mez/internal/domain/shift"
	svcorder "github.com/mez-pos/mez/internal/service/order"
	svcshift "github.com/mez-pos/mez/internal/service/shift"
)

// seededClock stops at seededAt: 10:00 on 18 September in Kolkata.
type seededClock struct{}

func (seededClock) Now() time.Time { return seededAt }

// shiftTill is a till with shifts and orders wired in, and no shift open.
type shiftTill struct {
	*till
	cashier, owner string // staff session tokens
}

func newShiftTill(t *testing.T) *shiftTill {
	t.Helper()
	w := newTill(t)
	orders, err := svcorder.New(svcorder.Options{DB: w.db})
	if err != nil {
		t.Fatal(err)
	}
	shifts, err := svcshift.New(svcshift.Options{DB: w.db, Clock: seededClock{}})
	if err != nil {
		t.Fatal(err)
	}
	// The thali the cashier rings in TestMyShiftOverHTTP, priced from here.
	menu := newTillMenu()
	menu.stopEcho()
	menu.stock(menuItem(1, "Thali", 20000, "kitchen"))
	w.rebuild(t, WithOrders(orders), WithShifts(shifts), WithMenus(menu))
	return &shiftTill{
		till:    w,
		cashier: w.signIn(t, "2468").Token,
		owner:   w.signInAs(t, "stf_PRIYA001", "2468").Token,
	}
}

// do sends a request as the staff member signed in with token, with an
// idempotency key when key is not empty.
func (w *shiftTill) do(token, method, path, body, key string) (int, []byte) {
	header := w.asStaff(token)
	if key != "" {
		header[HeaderIdempotencyKey] = key
	}
	rec := send(w.handler, method, path, body, header)
	return rec.Code, rec.Body.Bytes()
}

func (w *shiftTill) shift(t *testing.T, token, method, path, body string, want int) shiftResponse {
	t.Helper()
	status, raw := w.do(token, method, path, body, "")
	if status != want {
		t.Fatalf("%s %s: status %d, want %d: %s", method, path, status, want, raw)
	}
	var out shiftResponse
	if err := json.Unmarshal(raw, &out); err != nil {
		t.Fatalf("%s %s: %v: %s", method, path, err, raw)
	}
	return out
}

func (w *shiftTill) refused(t *testing.T, token, method, path, body string, status int, code ErrorCode) {
	t.Helper()
	got, raw := w.do(token, method, path, body, "")
	if got != status {
		t.Fatalf("%s %s: status %d, want %d: %s", method, path, got, status, raw)
	}
	var e errorBody
	if err := json.Unmarshal(raw, &e); err != nil || e.Error.Code != code {
		t.Fatalf("%s %s: code %q, want %q: %s", method, path, e.Error.Code, code, raw)
	}
}

func (w *shiftTill) current(t *testing.T) *shiftResponse {
	t.Helper()
	status, raw := w.do(w.cashier, http.MethodGet, "/api/v1/shift", "", "")
	if status != http.StatusOK {
		t.Fatalf("GET shift: %d %s", status, raw)
	}
	// Blind: nothing that gives the drawer's figure away before the count.
	if !strings.Contains(string(raw), `"counted":true`) {
		for _, tell := range []string{"drawer", "expected", "sales", "reconciliation", "variance"} {
			if strings.Contains(string(raw), tell) {
				t.Errorf("the shift says %q before the blind count: %s", tell, raw)
			}
		}
	}
	var out currentShiftResponse
	if err := json.Unmarshal(raw, &out); err != nil {
		t.Fatal(err)
	}
	return out.Shift
}

const openOrderBody = `{"channel":"counter","covers":1}`

// TestAShiftOverHTTP: nothing sells until the owner counts a float in;
// the cashier pays out with the owner's override; the owner closes, and
// the till is shut again.
func TestAShiftOverHTTP(t *testing.T) {
	w := newShiftTill(t)

	if got := w.current(t); got != nil {
		t.Fatalf("a new venue has a shift open: %+v", got)
	}
	w.refused(t, w.cashier, http.MethodPost, "/api/v1/orders", openOrderBody, http.StatusConflict, CodeNoOpenShift)
	// In the till's words, not the database's (ADR-571).
	if _, raw := w.do(w.cashier, http.MethodPost, "/api/v1/orders", openOrderBody, ""); !strings.Contains(string(raw), "The shift isn't open.") || strings.Contains(string(raw), "db:") {
		t.Errorf("a sale with no shift open is answered %s", raw)
	}

	float := `{"total":{"minor":110000,"currency":"INR"},"denominations":[{"face":1000,"count":10},{"face":50000,"count":2}]}`
	w.refused(t, w.owner, http.MethodPost, "/api/v1/shift/open",
		`{"total":{"minor":100000,"currency":"INR"},"denominations":[{"face":50000,"count":1}]}`,
		http.StatusUnprocessableEntity, CodeInvalidCount)

	opened := w.shift(t, w.owner, http.MethodPost, "/api/v1/shift/open", float, http.StatusCreated)
	if opened.Status != shift.StatusOpen || opened.Float.Minor != 110000 || opened.TradingDay != "2026-09-18" {
		t.Errorf("opened = %+v", opened)
	}
	w.refused(t, w.owner, http.MethodPost, "/api/v1/shift/open", float, http.StatusConflict, CodeShiftOpen)
	if got := w.current(t); got == nil || got.ID != opened.ID {
		t.Fatalf("current = %+v, want shift %d", got, opened.ID)
	}

	if status, raw := w.do(w.cashier, http.MethodPost, "/api/v1/orders", openOrderBody, ""); status != http.StatusCreated {
		t.Fatalf("an order in an open shift: %d %s", status, raw)
	}

	cash := fmt.Sprintf("/api/v1/shift/%d/cash", opened.ID)
	payout := func(by string) string {
		return `{"kind":"cash_out","amount":{"minor":12050,"currency":"INR"},"reason":"ice from the shop",` +
			`"override":{"authorised_by":"` + by + `","pin":"2468"}}`
	}
	w.refused(t, w.cashier, http.MethodPost, cash, payout("stf_ASHA0001"), http.StatusForbidden, CodeForbidden)
	w.refused(t, w.cashier, http.MethodPost, cash,
		`{"kind":"cash_out","amount":{"minor":100,"currency":"INR"},"reason":" ","override":{"authorised_by":"stf_PRIYA001","pin":"2468"}}`,
		http.StatusUnprocessableEntity, CodeInvalidCash)

	for range 2 { // a retry on flaky wifi records it once
		if status, raw := w.do(w.cashier, http.MethodPost, cash, payout("stf_PRIYA001"), "payout-1"); status != http.StatusOK {
			t.Fatalf("payout: %d %s", status, raw)
		}
	}
	moved := w.current(t)
	if len(moved.Events) != 2 {
		t.Fatalf("events = %+v, want opened and one payout", moved.Events)
	}
	out := moved.Events[1]
	if out.Type != svcshift.EventCashOut || out.Amount.Minor != 12050 || out.Reason != "ice from the shop" || out.AuthorisedBy != 2 || out.ActorID != 1 {
		t.Errorf("payout = %+v", out)
	}

	closePath := fmt.Sprintf("/api/v1/shift/%d/close", opened.ID)
	countPath := fmt.Sprintf("/api/v1/shift/%d/count", opened.ID)
	reasonPath := fmt.Sprintf("/api/v1/shift/%d/reason", opened.ID)
	w.refused(t, w.cashier, http.MethodPost, closePath, "", http.StatusForbidden, CodeForbidden)
	w.refused(t, w.owner, http.MethodPost, closePath, "", http.StatusConflict, CodeNotCounted)
	w.refused(t, w.cashier, http.MethodPost, reasonPath, `{"reason":"early"}`, http.StatusConflict, CodeNotCounted)

	// The blind count: ₹970 counted against ₹1,100 float less ₹120.50 out,
	// revealed only in the answer.
	blind := `{"total":{"minor":97000,"currency":"INR"},"denominations":[{"face":50000,"count":1},{"face":1000,"count":47}]}`
	counted := w.shift(t, w.cashier, http.MethodPost, countPath, blind, http.StatusOK)
	rec := counted.Reconciliation
	if !counted.Counted || rec == nil || rec.Expected.Minor != 97950 || rec.Counted.Minor != 97000 ||
		rec.Variance.Minor != -950 || !rec.Short || rec.Over || !rec.ReasonRequired || rec.CountedBy != 1 {
		t.Fatalf("the reveal = %+v", rec)
	}
	// And how it was reached, with it and not before it (ADR-662): ₹1,100 float less ₹120.50 out.
	if p := rec.Parts; p == nil || p.Float.Minor != 110000 || p.CashIn.Minor != 0 || p.CashOut.Minor != 12050 || p.Taken.Minor != 0 || p.HandedBack.Minor != 0 {
		t.Errorf("the parts = %+v", rec.Parts)
	}
	w.refused(t, w.cashier, http.MethodPost, countPath, `{"total":{"minor":97950,"currency":"INR"}}`, http.StatusConflict, CodeAlreadyCounted)
	w.refused(t, w.cashier, http.MethodPost, cash, payout("stf_PRIYA001"), http.StatusConflict, CodeDrawerCounted)
	// A sale after the count is told the drawer is counted, in the till's
	// words, not that the shift never opened (EC-4, ADR-571).
	w.refused(t, w.cashier, http.MethodPost, "/api/v1/orders", openOrderBody, http.StatusConflict, CodeDrawerCounted)
	if _, raw := w.do(w.cashier, http.MethodPost, "/api/v1/orders", openOrderBody, ""); !strings.Contains(string(raw), "The drawer has been counted. A manager is closing the day") ||
		strings.Contains(string(raw), "db:") {
		t.Errorf("a sale after the count is answered %s", raw)
	}
	if got := w.current(t); got == nil || got.Reconciliation == nil || got.Reconciliation.Variance.Minor != -950 {
		t.Errorf("after the count the shift shows its reconciliation: %+v", got)
	}

	w.refused(t, w.owner, http.MethodPost, closePath, "", http.StatusConflict, CodeVarianceUnexplained)
	w.refused(t, w.cashier, http.MethodPost, reasonPath, `{"reason":"  "}`, http.StatusBadRequest, CodeInvalidRequest)
	explained := w.shift(t, w.cashier, http.MethodPost, reasonPath, `{"reason":"change given twice"}`, http.StatusOK)
	if explained.Reason == nil || explained.Reason.Reason != "change given twice" || explained.Reason.ExplainedBy != 1 {
		t.Errorf("reason = %+v", explained.Reason)
	}
	w.refused(t, w.cashier, http.MethodPost, reasonPath, `{"reason":"another"}`, http.StatusConflict, CodeAlreadyExplained)

	closed := w.shift(t, w.owner, http.MethodPost, closePath, "", http.StatusOK)
	if closed.Status != shift.StatusClosed || closed.ClosedAt == nil || closed.ClosedBy != 2 {
		t.Errorf("closed = %+v", closed)
	}
	w.refused(t, w.owner, http.MethodPost, closePath, "", http.StatusConflict, CodeShiftClosed)
	w.refused(t, w.cashier, http.MethodPost, cash, payout("stf_PRIYA001"), http.StatusConflict, CodeShiftClosed)
	w.refused(t, w.owner, http.MethodPost, "/api/v1/shift/99/close", "", http.StatusNotFound, CodeShiftUnknown)

	if got := w.current(t); got != nil {
		t.Errorf("after close: current = %+v", got)
	}
	w.refused(t, w.cashier, http.MethodPost, "/api/v1/orders", openOrderBody, http.StatusConflict, CodeNoOpenShift)
}

// setRole moves Asha to another of the venue's default roles.
func (w *shiftTill) setRole(t *testing.T, role string) {
	t.Helper()
	res, err := w.db.Writer().ExecContext(context.Background(),
		`UPDATE staff SET role_id = (SELECT id FROM roles WHERE name = ?) WHERE public_id = 'stf_ASHA0001'`, role)
	if err != nil {
		t.Fatal(err)
	}
	if n, err := res.RowsAffected(); err != nil || n != 1 {
		t.Fatalf("moving Asha to %s: %d rows, %v", role, n, err)
	}
}

// TestACashierOpensTheShiftAndAWaiterCannot: opening is shift.open, which
// the cashier holds and the waiter does not; closing is still shift.manage,
// which neither holds (ADR-152).
func TestACashierOpensTheShiftAndAWaiterCannot(t *testing.T) {
	w := newShiftTill(t)
	float := `{"total":{"minor":50000,"currency":"INR"}}`

	w.setRole(t, "waiter")
	w.refused(t, w.cashier, http.MethodPost, "/api/v1/shift/open", float, http.StatusForbidden, CodeForbidden)
	if got := w.current(t); got != nil {
		t.Fatalf("a refused open left a shift: %+v", got)
	}

	w.setRole(t, "cashier")
	opened := w.shift(t, w.cashier, http.MethodPost, "/api/v1/shift/open", float, http.StatusCreated)
	if opened.Status != shift.StatusOpen || opened.Float.Minor != 50000 {
		t.Errorf("opened = %+v", opened)
	}
	w.refused(t, w.cashier, http.MethodPost, fmt.Sprintf("/api/v1/shift/%d/close", opened.ID), "", http.StatusForbidden, CodeForbidden)
}

// TestAClosedTillNamesWhoCanOpenIt: a waiter, who cannot open the shift, is
// told who can, and only while it is closed (ADR-150, ADR-152).
func TestAClosedTillNamesWhoCanOpenIt(t *testing.T) {
	w := newShiftTill(t)
	w.setRole(t, "waiter")
	read := func() currentShiftResponse {
		t.Helper()
		status, raw := w.do(w.cashier, http.MethodGet, "/api/v1/shift", "", "")
		if status != http.StatusOK {
			t.Fatalf("GET shift: %d %s", status, raw)
		}
		var out currentShiftResponse
		if err := json.Unmarshal(raw, &out); err != nil {
			t.Fatal(err)
		}
		return out
	}

	closed := read()
	if closed.Shift != nil || len(closed.Openers) != 1 {
		t.Fatalf("a closed till answers %+v, want no shift and one opener", closed)
	}
	if got := closed.Openers[0]; got.ID != "stf_PRIYA001" || got.Name != "Priya" || got.Role == "" {
		t.Errorf("the opener is %+v, want Priya with her role", got)
	}

	w.shift(t, w.owner, http.MethodPost, "/api/v1/shift/open", `{"total":{"minor":0,"currency":"INR"}}`, http.StatusCreated)
	if open := read(); open.Shift == nil || len(open.Openers) != 0 {
		t.Errorf("an open shift answers %+v, want the shift and no openers", open)
	}
}

// TestAFloatTypedInWhole: a float with no notes and coins, and one of
// nothing, are both a float.
func TestAFloatTypedInWhole(t *testing.T) {
	w := newShiftTill(t)
	opened := w.shift(t, w.owner, http.MethodPost, "/api/v1/shift/open", `{"total":{"minor":0,"currency":"INR"}}`, http.StatusCreated)
	if opened.Float.Minor != 0 || opened.Float.Currency != "INR" {
		t.Errorf("float = %+v", opened.Float)
	}
}

// TestShiftRoutesAreGuarded: no device, no staff session, no answer.
func TestShiftRoutesAreGuarded(t *testing.T) {
	w := newShiftTill(t)
	for _, route := range []struct{ method, path string }{
		{http.MethodGet, "/api/v1/shift"},
		{http.MethodPost, "/api/v1/shift/open"},
		{http.MethodPost, "/api/v1/shift/1/cash"},
		{http.MethodPost, "/api/v1/shift/1/close"},
	} {
		if rec := send(w.handler, route.method, route.path, "{}", nil); rec.Code != http.StatusUnauthorized {
			t.Errorf("%s %s with no device: %d, want 401", route.method, route.path, rec.Code)
		}
		if rec := send(w.handler, route.method, route.path, "{}", w.asDevice()); rec.Code == http.StatusOK || rec.Code == http.StatusCreated {
			t.Errorf("%s %s with no staff session: %d", route.method, route.path, rec.Code)
		}
	}
}

// TestZReportsOverHTTP: the close answers with its Z number; the owner
// reads it, lists it and corrects it; a cashier cannot see reports.
func TestZReportsOverHTTP(t *testing.T) {
	w := newShiftTill(t)
	opened := w.shift(t, w.owner, http.MethodPost, "/api/v1/shift/open", `{"total":{"minor":10000,"currency":"INR"}}`, http.StatusCreated)
	base := fmt.Sprintf("/api/v1/shift/%d", opened.ID)
	w.refused(t, w.owner, http.MethodGet, base+"/z-report", "", http.StatusNotFound, CodeZReportNotFound)
	w.refused(t, w.owner, http.MethodPost, base+"/z-report/corrections", `{"reason":"early"}`, http.StatusConflict, CodeShiftStillOpen)
	w.shift(t, w.cashier, http.MethodPost, base+"/count", `{"total":{"minor":10000,"currency":"INR"}}`, http.StatusOK)
	closed := w.shift(t, w.owner, http.MethodPost, base+"/close", "", http.StatusOK)
	if closed.ZReport != 1 {
		t.Fatalf("the close's Z number = %d, want 1", closed.ZReport)
	}

	w.refused(t, w.cashier, http.MethodGet, "/api/v1/z-reports/1", "", http.StatusForbidden, CodeForbidden)
	status, raw := w.do(w.owner, http.MethodGet, "/api/v1/z-reports/1", "", "")
	var z zReportResponse
	if status != http.StatusOK || json.Unmarshal(raw, &z) != nil {
		t.Fatalf("GET Z 1: %d %s", status, raw)
	}
	if z.Number != 1 || z.ShiftID != opened.ID || z.Drawer.Float.Minor != 10000 || z.Drawer.Counted.Minor != 10000 ||
		z.Shift.TradingDay != "2026-09-18" || len(z.Names) == 0 || z.Names[0].Name != "Asha" {
		t.Errorf("Z 1 = %+v", z)
	}
	w.refused(t, w.owner, http.MethodGet, "/api/v1/z-reports/99", "", http.StatusNotFound, CodeZReportNotFound)
	// A copy with no receipt printer is refused in words (BO-30, ADR-508).
	w.refused(t, w.owner, http.MethodPost, "/api/v1/z-reports/1/print", "", http.StatusConflict, CodeNoPrinter)
	if _, err := w.db.Writer().ExecContext(context.Background(), `INSERT INTO printers (venue_id, name, transport, address, is_receipt, created_at, updated_at)
		VALUES (1, 'Counter', 'tcp', '127.0.0.1:1', 1, '2026-09-18 04:30:00+00:00', '2026-09-18 04:30:00+00:00')`); err != nil {
		t.Fatal(err)
	}
	if status, raw := w.do(w.owner, http.MethodPost, "/api/v1/z-reports/1/print", "", ""); status != http.StatusNoContent {
		t.Errorf("printing a copy: %d %s", status, raw)
	}
	w.refused(t, w.owner, http.MethodPost, "/api/v1/z-reports/99/print", "", http.StatusNotFound, CodeZReportNotFound)
	w.refused(t, w.cashier, http.MethodPost, "/api/v1/z-reports/1/print", "", http.StatusForbidden, CodeForbidden)

	w.refused(t, w.cashier, http.MethodPost, base+"/z-report/corrections", `{"reason":"recount"}`, http.StatusForbidden, CodeForbidden)
	status, raw = w.do(w.owner, http.MethodPost, base+"/z-report/corrections", `{"reason":"categories fixed"}`, "")
	if status != http.StatusCreated || json.Unmarshal(raw, &z) != nil || z.Number != 2 || z.Corrects != 1 || z.Reason != "categories fixed" {
		t.Fatalf("correction: %d %s", status, raw)
	}
	status, raw = w.do(w.owner, http.MethodGet, base+"/z-report", "", "")
	if status != http.StatusOK || json.Unmarshal(raw, &z) != nil || z.Number != 2 {
		t.Errorf("the shift's report now: %d %s", status, raw)
	}

	status, raw = w.do(w.owner, http.MethodGet, "/api/v1/z-reports", "", "")
	var list zReportsResponse
	if status != http.StatusOK || json.Unmarshal(raw, &list) != nil || len(list.Reports) != 2 || list.Reports[0].Number != 2 || list.NextBefore != 0 {
		t.Errorf("list: %d %s", status, raw)
	}
	w.refused(t, w.owner, http.MethodGet, "/api/v1/z-reports?before=nope", "", http.StatusBadRequest, CodeInvalidRequest)
}

// TestTipsOverHTTP: the owner reads a shift's tips and pools them once it
// is closed; a cashier can do neither.
func TestTipsOverHTTP(t *testing.T) {
	w := newShiftTill(t)
	opened := w.shift(t, w.owner, http.MethodPost, "/api/v1/shift/open", `{"total":{"minor":0,"currency":"INR"}}`, http.StatusCreated)
	path := fmt.Sprintf("/api/v1/shift/%d/tips", opened.ID)
	both := `{"members":[{"staff_id":"stf_ASHA0001","minutes":0},{"staff_id":"stf_PRIYA001","minutes":0}]}`
	w.refused(t, w.owner, http.MethodPost, path, both, http.StatusConflict, CodeShiftStillOpen)

	w.shift(t, w.cashier, http.MethodPost, fmt.Sprintf("/api/v1/shift/%d/count", opened.ID), `{"total":{"minor":0,"currency":"INR"}}`, http.StatusOK)
	w.shift(t, w.owner, http.MethodPost, fmt.Sprintf("/api/v1/shift/%d/close", opened.ID), "", http.StatusOK)

	w.refused(t, w.cashier, http.MethodGet, path, "", http.StatusForbidden, CodeForbidden)
	w.refused(t, w.cashier, http.MethodPost, path, both, http.StatusForbidden, CodeForbidden)
	w.refused(t, w.owner, http.MethodPost, path, `{"members":[{"staff_id":"stf_NOBODY01"}]}`, http.StatusUnprocessableEntity, CodeNotStaff)
	w.refused(t, w.owner, http.MethodPost, path, `{"members":[]}`, http.StatusUnprocessableEntity, CodeInvalidTipPool)

	status, raw := w.do(w.owner, http.MethodGet, path, "", "")
	var p tipPoolResponse
	if status != http.StatusOK || json.Unmarshal(raw, &p) != nil || p.Pooled || p.Rule != "even" || p.Total.Minor != 0 {
		t.Fatalf("preview: %d %s", status, raw)
	}
	status, raw = w.do(w.owner, http.MethodPost, path+"/preview", both, "")
	if status != http.StatusOK || json.Unmarshal(raw, &p) != nil || p.Pooled || len(p.Members) != 2 {
		t.Fatalf("preview with members: %d %s", status, raw)
	}
	status, raw = w.do(w.owner, http.MethodPost, path, both, "")
	if status != http.StatusOK || json.Unmarshal(raw, &p) != nil || !p.Pooled || len(p.Members) != 2 || p.Members[1].StaffID != "stf_PRIYA001" || p.Members[1].Name != "Priya" {
		t.Fatalf("pool: %d %s", status, raw)
	}
	w.refused(t, w.owner, http.MethodPost, path, `{"members":[{"staff_id":"stf_ASHA0001"}]}`, http.StatusConflict, CodeAlreadyPooled)
}

// TestMyShiftOverHTTP: anyone who sells reads what they did in the open
// shift, each their own; with no shift open there is nothing to read.
func TestMyShiftOverHTTP(t *testing.T) {
	w := newShiftTill(t)
	w.refused(t, w.cashier, http.MethodGet, "/api/v1/shift/mine", "", http.StatusConflict, CodeNoOpenShift)
	opened := w.shift(t, w.owner, http.MethodPost, "/api/v1/shift/open", `{"total":{"minor":0,"currency":"INR"}}`, http.StatusCreated)

	status, raw := w.do(w.cashier, http.MethodPost, "/api/v1/orders", `{"channel":"counter","covers":1}`, "mine-open")
	var cmd struct {
		Order struct {
			ID string `json:"id"`
		} `json:"order"`
	}
	if status != http.StatusCreated || json.Unmarshal(raw, &cmd) != nil || cmd.Order.ID == "" {
		t.Fatalf("opening an order: %d %s", status, raw)
	}
	line := `{"item_id":1,"name":"Thali","qty":1,"unit_price":{"minor":20000,"currency":"INR"},"station":"kitchen"}`
	if status, raw = w.do(w.cashier, http.MethodPost, "/api/v1/orders/"+cmd.Order.ID+"/lines", line, "mine-line"); status != http.StatusOK {
		t.Fatalf("adding a line: %d %s", status, raw)
	}
	pay := `{"method":"upi","amount":{"minor":20000,"currency":"INR"},"tip":{"minor":1500,"currency":"INR"}}`
	if status, raw = w.do(w.cashier, http.MethodPost, "/api/v1/orders/"+cmd.Order.ID+"/payments", pay, "mine-pay"); status != http.StatusOK {
		t.Fatalf("taking a payment: %d %s", status, raw)
	}

	var mine myShiftResponse
	status, raw = w.do(w.cashier, http.MethodGet, "/api/v1/shift/mine", "", "")
	if status != http.StatusOK || json.Unmarshal(raw, &mine) != nil {
		t.Fatalf("my shift: %d %s", status, raw)
	}
	if mine.ShiftID != opened.ID || mine.Orders != 1 || mine.Tables != 0 || mine.Sales.Minor != 20000 || mine.Tips.Minor != 1500 || mine.FirstAt == nil {
		t.Errorf("the cashier's shift: %s", raw)
	}
	if len(mine.TipsByTable) != 1 || mine.TipsByTable[0].TableID != 0 || mine.TipsByTable[0].Tips.Minor != 1500 {
		t.Errorf("tips by table: %s", raw)
	}

	var idle myShiftResponse
	status, raw = w.do(w.owner, http.MethodGet, "/api/v1/shift/mine", "", "")
	if status != http.StatusOK || json.Unmarshal(raw, &idle) != nil {
		t.Fatalf("the owner's shift: %d %s", status, raw)
	}
	// An empty list, not null: the screen maps over it.
	if idle.Orders != 0 || idle.Sales.Minor != 0 || idle.Tips.Minor != 0 || idle.TipsByTable == nil || len(idle.TipsByTable) != 0 || idle.FirstAt != nil {
		t.Errorf("the owner did nothing: %s", raw)
	}
	if rec := send(w.handler, http.MethodGet, "/api/v1/shift/mine", "", w.asDevice()); rec.Code != http.StatusUnauthorized {
		t.Errorf("signed out: status %d", rec.Code)
	}
}

// TestExportsOverHTTP: a closed shift's three files are listed and read,
// as JSON carrying the CSV; a cashier cannot see them.
func TestExportsOverHTTP(t *testing.T) {
	w := newShiftTill(t)
	opened := w.shift(t, w.owner, http.MethodPost, "/api/v1/shift/open", `{"total":{"minor":0,"currency":"INR"}}`, http.StatusCreated)
	w.shift(t, w.cashier, http.MethodPost, fmt.Sprintf("/api/v1/shift/%d/count", opened.ID), `{"total":{"minor":0,"currency":"INR"}}`, http.StatusOK)
	w.shift(t, w.owner, http.MethodPost, fmt.Sprintf("/api/v1/shift/%d/close", opened.ID), "", http.StatusOK)

	list := fmt.Sprintf("/api/v1/shift/%d/exports", opened.ID)
	w.refused(t, w.cashier, http.MethodGet, list, "", http.StatusForbidden, CodeForbidden)
	status, raw := w.do(w.owner, http.MethodGet, list, "", "")
	var files exportsResponse
	if status != http.StatusOK || json.Unmarshal(raw, &files) != nil || len(files.Files) != 3 || files.Files[0].Kind != "tax_register" {
		t.Fatalf("list: %d %s", status, raw)
	}
	status, raw = w.do(w.owner, http.MethodGet, fmt.Sprintf("/api/v1/exports/%d", files.Files[2].ID), "", "")
	var f exportResponse
	if status != http.StatusOK || json.Unmarshal(raw, &f) != nil || f.Kind != "sales" || !strings.HasPrefix(f.Text, "Date,Time,Type") || f.ContentType != "text/csv; charset=utf-8" {
		t.Fatalf("one: %d %s", status, raw)
	}
	w.refused(t, w.owner, http.MethodGet, "/api/v1/exports/999", "", http.StatusNotFound, CodeExportNotFound)

	// A month's tax register, built when asked (EB-16, ADR-672): to those who read reports.
	month := "/api/v1/exports/tax-register/" + opened.OpenedAt.Format("2006-01")
	w.refused(t, w.cashier, http.MethodGet, month, "", http.StatusForbidden, CodeForbidden)
	status, raw = w.do(w.owner, http.MethodGet, month, "", "")
	var m monthExportResponse
	if status != http.StatusOK || json.Unmarshal(raw, &m) != nil || !strings.HasSuffix(m.Filename, "-tax-register.csv") || m.ContentType != "text/csv; charset=utf-8" || m.Text == "" {
		t.Fatalf("month: %d %s", status, raw)
	}
	w.refused(t, w.owner, http.MethodGet, "/api/v1/exports/tax-register/2026-13", "", http.StatusBadRequest, CodeInvalidMonth)

	// A month's HSN summary (ADR-680): this venue keeps no tax, so it has none, in words.
	hsn := "/api/v1/exports/hsn-summary/" + opened.OpenedAt.Format("2006-01")
	w.refused(t, w.cashier, http.MethodGet, hsn, "", http.StatusForbidden, CodeForbidden)
	w.refused(t, w.owner, http.MethodGet, hsn, "", http.StatusConflict, CodeNotGST)
	w.refused(t, w.owner, http.MethodGet, "/api/v1/exports/hsn-summary/2026-13", "", http.StatusBadRequest, CodeInvalidMonth)
	// And its B2C summary (ADR-681), the same.
	b2c := "/api/v1/exports/b2c-summary/" + opened.OpenedAt.Format("2006-01")
	w.refused(t, w.cashier, http.MethodGet, b2c, "", http.StatusForbidden, CodeForbidden)
	w.refused(t, w.owner, http.MethodGet, b2c, "", http.StatusConflict, CodeNotGST)
	w.refused(t, w.owner, http.MethodGet, "/api/v1/exports/b2c-summary/2026-13", "", http.StatusBadRequest, CodeInvalidMonth)
}

// TestAWaiterNeitherCountsNorExplains: the blind count is taken once and the
// reason written once, and a counted till takes no more orders, so both
// are the cashier's (shift.open) and not every waiter's (ADR-257).
func TestAWaiterNeitherCountsNorExplains(t *testing.T) {
	w := newShiftTill(t)
	opened := w.shift(t, w.cashier, http.MethodPost, "/api/v1/shift/open", `{"total":{"minor":50000,"currency":"INR"}}`, http.StatusCreated)
	countPath := fmt.Sprintf("/api/v1/shift/%d/count", opened.ID)
	reasonPath := fmt.Sprintf("/api/v1/shift/%d/reason", opened.ID)

	w.setRole(t, "waiter")
	w.refused(t, w.cashier, http.MethodPost, countPath, `{"total":{"minor":50000,"currency":"INR"}}`, http.StatusForbidden, CodeForbidden)
	w.refused(t, w.cashier, http.MethodPost, reasonPath, `{"reason":"change"}`, http.StatusForbidden, CodeForbidden)

	w.setRole(t, "cashier")
	w.shift(t, w.cashier, http.MethodPost, countPath, `{"total":{"minor":50000,"currency":"INR"}}`, http.StatusOK)
}
