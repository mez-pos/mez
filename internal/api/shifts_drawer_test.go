package api

import (
	"fmt"
	"net/http"
	"strings"
	"testing"

	svcshift "github.com/mez-pos/mez/internal/service/shift"
)

// TestACashOutOverTheDrawerOverHTTP (ADR-621, EC-9): a cash-out over what
// the drawer should hold is refused, 409 over_drawer, in words that name no
// figure (the count at close is blind, ADR-095), and nothing is written; sent
// again with over_drawer, it is taken.
func TestACashOutOverTheDrawerOverHTTP(t *testing.T) {
	w := newShiftTill(t)
	logger, logged := capturingLogger()
	w.srv.log = logger
	opened := w.shift(t, w.owner, http.MethodPost, "/api/v1/shift/open", `{"total":{"minor":110000,"currency":"INR"}}`, http.StatusCreated)
	cash := fmt.Sprintf("/api/v1/shift/%d/cash", opened.ID)
	payout := func(minor int64, extra string) string {
		return fmt.Sprintf(`{"kind":"cash_out","amount":{"minor":%d,"currency":"INR"},"reason":"to the safe",`+
			`"override":{"authorised_by":"stf_PRIYA001","pin":"2468"}%s}`, minor, extra)
	}

	status, raw := w.do(w.cashier, http.MethodPost, cash, payout(110001, ""), "drop-1")
	if status != http.StatusConflict || !strings.Contains(string(raw), `"over_drawer"`) {
		t.Fatalf("a paisa over the drawer: %d %s, want 409 over_drawer", status, raw)
	}
	if !strings.Contains(string(raw), overDrawerText) {
		t.Errorf("the refusal's words: %s", raw)
	}
	for _, figure := range []string{"1100", "110000", "1,100", "expected"} {
		if strings.Contains(string(raw), figure) {
			t.Errorf("the refusal names what the drawer should hold (%q): %s", figure, raw)
		}
	}
	if got := w.current(t); len(got.Events) != 1 {
		t.Fatalf("a refused cash-out was written: %+v", got.Events)
	}
	// On the record all the same (ADR-622): who asked, who allowed it, how much; never the drawer's figure.
	line := findLine(t, logged.String(), overDrawerLogged)
	if line["actor_id"] != float64(1) || line["authorised_by"] != float64(2) || line["amount_minor"] != float64(110001) || line["shift_id"] != float64(opened.ID) {
		t.Errorf("the refusal's log line = %v", line)
	}
	if strings.Contains(logged.String(), "110000") {
		t.Errorf("the log names what the drawer should hold:\n%s", logged.String())
	}

	// Within the drawer it is taken at once, and exactly the drawer too.
	if status, raw := w.do(w.cashier, http.MethodPost, cash, payout(110000, ""), "drop-2"); status != http.StatusOK {
		t.Fatalf("the drawer emptied: %d %s", status, raw)
	}
	// Sent again as meant, it is taken, and a retry of it is answered as it was.
	for range 2 {
		if status, raw := w.do(w.cashier, http.MethodPost, cash, payout(5000, `,"over_drawer":true`), "drop-3"); status != http.StatusOK {
			t.Fatalf("the meant cash-out: %d %s", status, raw)
		}
	}
	got := w.current(t)
	if len(got.Events) != 3 {
		t.Fatalf("events = %+v, want opened and two cash-outs", got.Events)
	}
	if last := got.Events[2]; last.Type != svcshift.EventCashOut || last.Amount.Minor != 5000 || last.AuthorisedBy != 2 {
		t.Errorf("the meant cash-out = %+v", last)
	}
	// Cash in is never asked twice.
	if status, raw := w.do(w.cashier, http.MethodPost, cash,
		`{"kind":"cash_in","amount":{"minor":99999900,"currency":"INR"},"reason":"float","override":{"authorised_by":"stf_PRIYA001","pin":"2468"}}`, "in-1"); status != http.StatusOK {
		t.Fatalf("cash in: %d %s", status, raw)
	}
}
