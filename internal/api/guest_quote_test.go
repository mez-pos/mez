package api

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/mez-pos/mez/internal/domain/money"
	"github.com/mez-pos/mez/internal/domain/order"
	svcorder "github.com/mez-pos/mez/internal/service/order"
)

// quote asks the table's price for a cart, as the phone's cart does.
func (o *orderingWorld) quote(body string) *httptest.ResponseRecorder {
	return o.phoneSend(http.MethodPost, "/order/api/t/"+o.code+"/quote", body, map[string]string{"Content-Type": "application/json"})
}

func decodeQuote(t *testing.T, rec *httptest.ResponseRecorder) guestQuoteResponse {
	t.Helper()
	var got guestQuoteResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("decoding %s: %v", rec.Body, err)
	}
	return got
}

// TestAGuestsCartIsPricedWithItsTax: two oat flat whites, 440.00, priced as
// the bill will price them, under each way a venue is taxed (EG-3).
func TestAGuestsCartIsPricedWithItsTax(t *testing.T) {
	inr := func(minor int64) money.Amount { return money.Amount{Minor: minor, Currency: "INR"} }
	tests := []struct {
		name     string
		pricing  string // "" leaves the venue untaxed
		tax, all int64
	}{
		{"an untaxed venue", "", 0, 44000},
		{"GST in the prices", "inclusive", 0, 44000},
		{"GST on top of the prices", "exclusive", 2200, 46200},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			o := newOrderingWorld(t)
			if tc.pricing != "" {
				o.giveGST(t, tc.pricing)
			}
			rec := o.quote(fmt.Sprintf(`{"lines":[{"item_id":%d,"modifier_ids":[%d],"qty":2}]}`, o.white, o.oat))
			if rec.Code != http.StatusOK {
				t.Fatalf("status %d, body %s", rec.Code, rec.Body)
			}
			want := guestQuoteResponse{Dishes: inr(44000), Discount: inr(0), Tax: inr(tc.tax), Total: inr(tc.all)}
			if got := decodeQuote(t, rec); got != want {
				t.Errorf("quote = %+v, want %+v", got, want)
			}
			if rec.Header().Get("Cache-Control") != "no-store" {
				t.Error("a cart's price may be cached, and the menu and the bill move")
			}
			for _, word := range []string{"order_id", "table_id", "venue_id", "tax_rate", "hsn", "station"} {
				if strings.Contains(rec.Body.String(), `"`+word) {
					t.Errorf("the answer carries %s: %s", word, rec.Body)
				}
			}
			// Priced, not placed: there is nothing for staff to answer.
			if list, err := o.orders.WaitingRounds(context.Background(), 1); err != nil || len(list) != 0 {
				t.Errorf("a quote left %d requests (%v)", len(list), err)
			}
		})
	}
}

// TestACartIsPricedOftenAndNeverRefusedForIt: a guest changing a cart asks
// each time it is still. Pricing is counted apart, so the table's thirty a
// minute of changes is not spent on it, and an order placed after forty
// quotes goes through.
func TestACartIsPricedOftenAndNeverRefusedForIt(t *testing.T) {
	o := newOrderingWorld(t)
	for n := 1; n <= 40; n++ {
		if rec := o.quote(fmt.Sprintf(`{"lines":[{"item_id":%d,"modifier_ids":[%d],"qty":%d}]}`, o.white, o.oat, n%20+1)); rec.Code != http.StatusOK {
			t.Fatalf("quote %d: %d %s", n, rec.Code, rec.Body)
		}
	}
	if rec := o.place("k1", 1); rec.Code != http.StatusCreated {
		t.Errorf("the order after the quotes: %d %s", rec.Code, rec.Body)
	}
}

// TestACartThatCannotBeOrderedIsRefusedAsAnOrderIs: in the same words, so
// the cart's price never stands for a cart the venue would not take.
func TestACartThatCannotBeOrderedIsRefusedAsAnOrderIs(t *testing.T) {
	o := newOrderingWorld(t)
	tests := []struct {
		name   string
		body   string
		status int
		code   ErrorCode
	}{
		{"a dish not on the menu", `{"lines":[{"item_id":9999,"modifier_ids":[],"qty":1}]}`, http.StatusConflict, CodeDishUnavailable},
		{"a flat white with no milk", fmt.Sprintf(`{"lines":[{"item_id":%d,"modifier_ids":[],"qty":1}]}`, o.white), http.StatusConflict, CodeChoicesInvalid},
		{"nothing in it", `{"lines":[]}`, http.StatusBadRequest, CodeInvalidRequest},
		{"not a cart", `{"dishes":[]}`, http.StatusBadRequest, CodeInvalidRequest},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			rec := o.quote(tc.body)
			if rec.Code != tc.status || !strings.Contains(rec.Body.String(), `"`+string(tc.code)+`"`) {
				t.Errorf("status %d, body %s; want %d %s", rec.Code, rec.Body, tc.status, tc.code)
			}
		})
	}
	rec := send(o.handler, http.MethodPost, "/order/api/t/not-a-code/quote", `{"lines":[]}`, map[string]string{"Content-Type": "application/json"})
	if rec.Code != http.StatusNotFound || !strings.Contains(rec.Body.String(), string(CodeTableCodeUnknown)) {
		t.Errorf("a code that leads nowhere: %d %s", rec.Code, rec.Body)
	}
}

// TestACartToCollectIsPricedAsItWillBeAsked: the venue's pickup code prices
// the cart as the order to collect will ask to be paid, tax and all.
func TestACartToCollectIsPricedAsItWillBeAsked(t *testing.T) {
	p := newPickupWorld(t, "https://cafe.example")
	p.giveGST(t, "exclusive")
	rec := send(p.handler, http.MethodPost, p.base+"/quote", p.cart(2), map[string]string{"Content-Type": "application/json"})
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d, body %s", rec.Code, rec.Body)
	}
	got := decodeQuote(t, rec)
	if got.Tax.Minor != 2200 || got.Total.Minor != 46200 {
		t.Errorf("quote = %+v, want 22.00 of tax and 462.00", got)
	}
	placed := decodeRound(t, p.collect("c1", 2))
	if placed.Due == nil || *placed.Due != got.Total {
		t.Errorf("the order asks %v, the cart said %v", placed.Due, got.Total)
	}
}

// TestPricingHasALimitOfItsOwn: past it a table's quotes wait, and its
// reads do not: the menu and an order's tracking are never spent on carts.
func TestPricingHasALimitOfItsOwn(t *testing.T) {
	o := newOrderingWorld(t)
	cart := fmt.Sprintf(`{"lines":[{"item_id":%d,"modifier_ids":[%d],"qty":1}]}`, o.white, o.oat)
	for n := 1; n <= guestQuoteLimit.requests; n++ {
		if rec := o.quote(cart); rec.Code != http.StatusOK {
			t.Fatalf("quote %d of %d: %d %s", n, guestQuoteLimit.requests, rec.Code, rec.Body)
		}
	}
	if rec := o.quote(cart); rec.Code != http.StatusTooManyRequests || rec.Header().Get("Retry-After") == "" {
		t.Errorf("a quote past the limit: %d %s, want 429 with Retry-After", rec.Code, rec.Body)
	}
	if status, _, body := o.guest(http.MethodGet, "/order/api/t/"+o.code+"/menu"); status != http.StatusOK {
		t.Errorf("the menu after the quotes ran out: %d %s", status, body)
	}
}

// TestACartAtABillOnHoldIsNotPriced: the round would be refused, so the
// quote is, in its words, and the phone shows no price for it.
func TestACartAtABillOnHoldIsNotPriced(t *testing.T) {
	o := newOrderingWorld(t)
	seated := o.seat(t)
	if _, err := o.orders.Hold(context.Background(), svcorder.Meta{VenueID: 1, ActorID: 1, DeviceID: 1}, seated.OrderID); err != nil {
		t.Fatal(err)
	}
	rec := o.quote(fmt.Sprintf(`{"lines":[{"item_id":%d,"modifier_ids":[%d],"qty":1}]}`, o.white, o.oat))
	if rec.Code != http.StatusConflict || !strings.Contains(rec.Body.String(), string(CodeTableNotOrdering)) {
		t.Errorf("status %d, body %s; want 409 %s", rec.Code, rec.Body, CodeTableNotOrdering)
	}
}

// TestAStrangersCartSaysNothingOfTheBill: a phone with the table's code
// and no session is priced as a bill of its own; the party's phone, bound
// to the bill, is priced on it, its discount and all (ADR-262, ADR-599).
func TestAStrangersCartSaysNothingOfTheBill(t *testing.T) {
	o := newOrderingWorld(t)
	seated := o.seat(t)
	if rec := o.place("k1", 1); rec.Code != http.StatusCreated {
		t.Fatalf("the party's first order: %d %s", rec.Code, rec.Body)
	}
	if _, err := o.orders.ApplyDiscount(context.Background(), svcorder.Meta{VenueID: 1, ActorID: 1, DeviceID: 1}, seated.OrderID,
		svcorder.ApplyDiscount{Scope: order.ScopeOrder, Kind: order.DiscountPercent, BasisPoints: 1000, Reason: "regular"}); err != nil {
		t.Fatal(err)
	}
	cart := fmt.Sprintf(`{"lines":[{"item_id":%d,"modifier_ids":[%d],"qty":2}]}`, o.white, o.oat)

	party := decodeQuote(t, o.quote(cart))
	if party.Discount.Minor != 4400 || party.Total.Minor != 39600 {
		t.Errorf("the party's phone: %+v, want 44.00 off and 396.00", party)
	}
	rec := send(o.handler, http.MethodPost, "/order/api/t/"+o.code+"/quote", cart, map[string]string{"Content-Type": "application/json"})
	if rec.Code != http.StatusOK {
		t.Fatalf("a phone with no session: %d %s", rec.Code, rec.Body)
	}
	if stranger := decodeQuote(t, rec); stranger.Discount.Minor != 0 || stranger.Total.Minor != 44000 {
		t.Errorf("a phone with no session: %+v, want the cart alone, 440.00 and no discount", stranger)
	}
}
