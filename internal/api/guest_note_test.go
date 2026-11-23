package api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"testing"
)

// noted is a cart of n oat flat whites with a note on the dish and one on
// the order, as the phone sends it (ADR-600).
func (o *orderingWorld) noted(n int, dish, whole string) string {
	line, err := json.Marshal(dish)
	if err != nil {
		panic(err)
	}
	all, err := json.Marshal(whole)
	if err != nil {
		panic(err)
	}
	return fmt.Sprintf(`{"lines":[{"item_id":%d,"modifier_ids":[%d],"qty":%d,"note":%s}],"note":%s}`, o.white, o.oat, n, line, all)
}

// TestAGuestsNotesAreTakenAndSaidBack: the order's answer says them back,
// staff read them on the request before they accept it, and a cart priced
// with notes in it is the cart priced.
func TestAGuestsNotesAreTakenAndSaidBack(t *testing.T) {
	w := newRequestsWorld(t)
	rec := w.post("k1", w.noted(2, " extra hot ", "a birthday"))
	if rec.Code != http.StatusCreated {
		t.Fatalf("status %d, body %s", rec.Code, rec.Body)
	}
	got := decodeRound(t, rec)
	if len(got.Lines) != 1 || got.Lines[0].Note != "extra hot" || got.Note != "a birthday" {
		t.Errorf("the answer = %+v", got)
	}
	waiting := w.waiting(t)
	if len(waiting) != 1 || waiting[0].Lines[0].Note != "extra hot" || waiting[0].Note != "a birthday" {
		t.Errorf("staff see %+v", waiting)
	}

	plain := w.quote(fmt.Sprintf(`{"lines":[{"item_id":%d,"modifier_ids":[%d],"qty":2}]}`, w.white, w.oat))
	with := w.quote(w.noted(2, "extra hot", "a birthday"))
	if plain.Code != http.StatusOK || with.Code != http.StatusOK || decodeQuote(t, plain) != decodeQuote(t, with) {
		t.Errorf("priced plain %d %s, with notes %d %s", plain.Code, plain.Body, with.Code, with.Body)
	}

	// An order with no note says none, as before notes.
	bare := w.place("k2", 1)
	if bare.Code != http.StatusCreated || strings.Contains(bare.Body.String(), `"note"`) {
		t.Errorf("an order with no note: %d %s", bare.Code, bare.Body)
	}
}

// TestANoteTheKitchenCannotTakeIsRefused: in words that say on what and
// why, as 400 note_invalid, and nothing is placed; the cart is priced all
// the same, since a note changes nothing it costs.
func TestANoteTheKitchenCannotTakeIsRefused(t *testing.T) {
	o := newOrderingWorld(t)
	tests := []struct {
		name, dish, whole, says string
	}{
		{"an emoji on the dish", "no 🥜", "", `The note on Flat white has “🥜”, which the kitchen's printer cannot print. Use letters, numbers and punctuation.`},
		{"too long on the order", "", strings.Repeat("x", 141), "Keep the note on your order to 140 characters."},
	}
	for i, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := o.post(fmt.Sprintf("bad-%d", i), o.noted(1, tt.dish, tt.whole))
			if rec.Code != http.StatusBadRequest {
				t.Fatalf("status %d, body %s", rec.Code, rec.Body)
			}
			var e errorBody
			if err := json.Unmarshal(rec.Body.Bytes(), &e); err != nil {
				t.Fatal(err)
			}
			if e.Error.Code != CodeNoteInvalid || e.Error.Message != tt.says {
				t.Errorf("refused with %+v, want %q", e.Error, tt.says)
			}
			if q := o.quote(o.noted(1, tt.dish, tt.whole)); q.Code != http.StatusOK {
				t.Errorf("the cart was not priced: %d %s", q.Code, q.Body)
			}
		})
	}
	if n := len(waitingRows(t, o)); n != 0 {
		t.Errorf("%d orders placed with a refused note", n)
	}
}

// waitingRows is the requests waiting at the venue, read past the API.
func waitingRows(t *testing.T, o *orderingWorld) []string {
	t.Helper()
	rows, err := o.db.Writer().Query(`SELECT public_id FROM guest_rounds`)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = rows.Close() }()
	var out []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			t.Fatal(err)
		}
		out = append(out, id)
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	return out
}
