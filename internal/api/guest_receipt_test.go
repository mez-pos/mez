package api

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/mez-pos/mez/internal/db/gen"
	"github.com/mez-pos/mez/internal/domain/money"
	"github.com/mez-pos/mez/internal/domain/order"
	svcorder "github.com/mez-pos/mez/internal/service/order"
)

func (o *orderingWorld) receipt(code, bill string) *httptest.ResponseRecorder {
	return o.phoneSend(http.MethodGet, "/order/api/t/"+code+"/receipts/"+bill, "", nil)
}

var counterStaff = svcorder.Meta{VenueID: 1, ActorID: 1, DeviceID: 1}

// TestGuestKeepsAReceipt: the bill names itself while it is open; once it is
// paid the phone asks for its receipt by that name, and is given the
// counter's own invoice with nothing of the counterStaff in it.
func TestGuestKeepsAReceipt(t *testing.T) {
	o := newOrderingWorld(t)
	ctx := context.Background()
	seated := o.seat(t)
	placed := decodeRound(t, o.place("k1", 2))

	bill, _ := o.bill(t)
	if bill.Bill != seated.PublicID || bill.Bill == "" {
		t.Fatalf("the open bill is named %q, want %s", bill.Bill, seated.PublicID)
	}
	// The order says which bill it is on, so a phone that never opened the
	// bill can still ask for the receipt.
	if tracked := o.tracked(t, placed.ID); tracked.Bill != seated.PublicID {
		t.Errorf("the order is on bill %q, want %s", tracked.Bill, seated.PublicID)
	}
	if rec := o.receipt(o.code, bill.Bill); rec.Code != http.StatusNotFound || errorOf(t, rec).Code != CodeReceiptNotFound {
		t.Fatalf("a receipt for a bill still owing: %d %s", rec.Code, rec.Body)
	}

	paid, err := o.orders.TenderPayment(ctx, counterStaff, seated.OrderID, svcorder.TenderPayment{
		Method: order.PaymentUPI, Amount: bill.BalanceDue, Reference: "upi-ref-4471",
	})
	if err != nil {
		t.Fatal(err)
	}

	rec := o.receipt(o.code, bill.Bill)
	if rec.Code != http.StatusOK || rec.Header().Get("Cache-Control") != "no-store" {
		t.Fatalf("the receipt: %d %s", rec.Code, rec.Body)
	}
	var got guestReceiptResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if got.InvoiceNo != paid.State.Invoices[0].InvoiceNo || got.InvoiceNo == "" || got.Bill != bill.Bill || got.TimeZone == "" || got.IssuedAt.IsZero() {
		t.Errorf("receipt %q for %q, issued %v in %q", got.InvoiceNo, got.Bill, got.IssuedAt, got.TimeZone)
	}
	if got.Seller.Name == "" || len(got.Lines) != 1 || got.Lines[0].Qty != 2 || len(got.Lines[0].Choices) != 1 || got.Lines[0].Amount != bill.Lines[0].Amount {
		t.Errorf("seller %+v, lines %+v", got.Seller, got.Lines)
	}
	if got.Total != bill.Total || got.Items != bill.Items || got.TaxIncluded != bill.TaxIncluded || len(got.Taxes) != len(bill.Taxes) {
		t.Errorf("the receipt's money is not the bill's: %+v against %+v", got, bill)
	}
	// With no tax, what the tax would be worked out on is the whole bill.
	if got.Taxable != bill.Total {
		t.Errorf("taxable %v, want the untaxed bill's %v", got.Taxable, bill.Total)
	}
	if len(got.Payments) != 1 || got.Payments[0].Method != order.PaymentUPI || got.Payments[0].Amount != bill.Total {
		t.Errorf("payments = %+v", got.Payments)
	}
	zero := money.Amount{Currency: bill.Total.Currency}
	if got.Credited != zero || got.Refunded != zero {
		t.Errorf("credited %v, refunded %v", got.Credited, got.Refunded)
	}
	// Nothing of the counterStaff: no payment's reference, no ids of lines or staff.
	for _, leak := range []string{"upi-ref-4471", "reference", "line_id", "actor", "staff", "device", "tendered_by", "seq", "table_id"} {
		if strings.Contains(rec.Body.String(), leak) {
			t.Errorf("the receipt says %q: %s", leak, rec.Body)
		}
	}

	// Closed, the bill reads "nothing open", and the receipt is still there.
	if _, err := o.orders.Close(ctx, counterStaff, seated.OrderID); err != nil {
		t.Fatal(err)
	}
	if after, _ := o.bill(t); after.Open || after.Bill != "" {
		t.Errorf("the bill after the close = %+v", after)
	}
	if again := o.receipt(o.code, bill.Bill); again.Code != http.StatusOK {
		t.Errorf("the receipt after the close: %d %s", again.Code, again.Body)
	}
}

// TestAReceiptIsItsTablesOwn: a table's code reads its own bills. Another
// table's, a bill that is not there, and a code that leads nowhere each
// find nothing.
func TestAReceiptIsItsTablesOwn(t *testing.T) {
	o := newOrderingWorld(t)
	ctx := context.Background()
	seated := o.seat(t)
	o.place("k1", 1)
	bill, _ := o.bill(t)
	if _, err := o.orders.TenderPayment(ctx, counterStaff, seated.OrderID, svcorder.TenderPayment{Method: order.PaymentCash, Amount: bill.BalanceDue}); err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		name string
		code string
		bill string
		want ErrorCode
	}{
		{"another table's code", o.tableCode(t, 5), bill.Bill, CodeReceiptNotFound},
		{"no such bill", o.code, "ord_NOSUCH01", CodeReceiptNotFound},
		{"a code that leads nowhere", "nosuchcode22", bill.Bill, CodeTableCodeUnknown},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := o.receipt(tt.code, tt.bill)
			if rec.Code != http.StatusNotFound || errorOf(t, rec).Code != tt.want {
				t.Errorf("%d %s, want 404 %s", rec.Code, rec.Body, tt.want)
			}
		})
	}
}

// TestGuestReceiptNamesTheRegistration: the receipt carries the profile its
// invoice was issued under, so the phone says "GSTIN" as the paper one does
// (GST-15), and the venue's FSSAI number as the invoice carried it (Phase 19
// Task 15a), and where it is and how it is reached (Phase 20 Task 28a).
func TestGuestReceiptNamesTheRegistration(t *testing.T) {
	o := newOrderingWorld(t)
	o.giveGST(t, "inclusive")
	ctx := context.Background()
	if err := o.db.WriteTx(ctx, func(q *gen.Queries) error {
		for key, v := range map[string]string{
			svcorder.SettingFSSAI: "11223344556677", svcorder.SettingAddress: "12, 100 Feet Road\nBengaluru 560038",
			svcorder.SettingPhone: "080 4123 4567", svcorder.SettingEmail: "hello@bluedoor.in",
		} {
			if err := q.SetSetting(ctx, gen.SetSettingParams{VenueID: 1, Key: key, Value: v, UpdatedAt: seededAt}); err != nil {
				return err
			}
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	seated := o.seat(t)
	decodeRound(t, o.place("k1", 1))
	bill, _ := o.bill(t)
	if _, err := o.orders.TenderPayment(context.Background(), counterStaff, seated.OrderID, svcorder.TenderPayment{
		Method: order.PaymentUPI, Amount: bill.BalanceDue, Reference: "upi-ref-15",
	}); err != nil {
		t.Fatal(err)
	}
	rec := o.receipt(o.code, bill.Bill)
	var got guestReceiptResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &got); rec.Code != http.StatusOK || err != nil {
		t.Fatalf("the receipt: %d %s", rec.Code, rec.Body)
	}
	if got.Seller.TaxProfile != "gst_in" || got.Seller.Registration != "29ABCDE1234F1ZW" || got.Seller.FSSAI != "11223344556677" {
		t.Errorf("seller = %+v, want gst_in, its GSTIN and its FSSAI number", got.Seller)
	}
	if !slices.Equal(got.Seller.Address, []string{"12, 100 Feet Road", "Bengaluru 560038"}) || got.Seller.Phone != "080 4123 4567" || got.Seller.Email != "hello@bluedoor.in" {
		t.Errorf("seller = %+v, want its address, phone and email", got.Seller)
	}
}

// TestGuestReceiptNamesItsBuyer (Phase 20 Task 36c2, ADR-633, 5 and 6): the
// e-bill names who its invoice named, and says what their number is called,
// by the profile the invoice was issued under, so the phone works no word
// out. A buyer with no number has no word sent, and a receipt to nobody
// says nothing of a buyer at all.
func TestGuestReceiptNamesItsBuyer(t *testing.T) {
	registered := svcorder.SetBuyer{Name: "Acme Foods Pvt Ltd", Registration: buyerGSTIN(t), Address: []string{"14 MG Road", "Pune 411001"}}
	tests := []struct {
		name  string
		gst   bool
		buyer *svcorder.SetBuyer
		label string
	}{
		{"a registered buyer at a GST venue", true, &registered, "GSTIN"},
		{"a name alone at a GST venue", true, &svcorder.SetBuyer{Name: "Priya Nair"}, ""},
		{"a name and an address where no tax is charged", false, &svcorder.SetBuyer{Name: "Priya Nair", Address: []string{"14 MG Road"}}, ""},
		{"nobody", true, nil, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			o := newOrderingWorld(t)
			ctx := context.Background()
			if tt.gst {
				o.giveGST(t, "inclusive")
			}
			seated := o.seat(t)
			decodeRound(t, o.place("k1", 1))
			if tt.buyer != nil {
				if _, err := o.orders.SetBuyer(ctx, counterStaff, seated.OrderID, *tt.buyer); err != nil {
					t.Fatal(err)
				}
			}
			bill, _ := o.bill(t)
			paid, err := o.orders.TenderPayment(ctx, counterStaff, seated.OrderID, svcorder.TenderPayment{Method: order.PaymentCash, Amount: bill.BalanceDue})
			if err != nil {
				t.Fatal(err)
			}
			link, err := o.orders.EBillLink(ctx, 1, paid.State.Invoices[0].InvoiceNo)
			if err != nil || link == "" {
				t.Fatalf("the link: %q, %v", link, err)
			}
			byCode, byLink := o.receipt(o.code, bill.Bill), o.phoneSend(http.MethodGet, "/order/api/r/"+link, "", nil)
			for way, rec := range map[string]*httptest.ResponseRecorder{"by the table's code": byCode, "by its link": byLink} {
				var got guestReceiptResponse
				if err := json.Unmarshal(rec.Body.Bytes(), &got); rec.Code != http.StatusOK || err != nil {
					t.Fatalf("%s: %d %s", way, rec.Code, rec.Body)
				}
				body := rec.Body.String()
				if tt.buyer == nil {
					if got.Buyer != nil || strings.Contains(body, "buyer") {
						t.Errorf("%s: a receipt to nobody says %s", way, body)
					}
					continue
				}
				if want := order.Buyer(*tt.buyer); got.Buyer == nil || !reflect.DeepEqual(*got.Buyer, want) {
					t.Errorf("%s: buyer %+v, want %+v", way, got.Buyer, want)
				}
				if got.BuyerRegistrationLabel != tt.label || strings.Contains(body, "buyer_registration_label") != (tt.label != "") {
					t.Errorf("%s: the number is called %q, want %q: %s", way, got.BuyerRegistrationLabel, tt.label, body)
				}
			}
		})
	}
}

// TestABuyersNumberKeepsTheWordItsInvoiceWasIssuedUnder: the word is the
// document's, by the profile on its own snapshot. A venue that has since
// moved to another profile still reads its old invoice, on the till and on
// the phone, as it was issued: a GSTIN is never renamed a VAT number.
func TestABuyersNumberKeepsTheWordItsInvoiceWasIssuedUnder(t *testing.T) {
	o := newOrderingWorld(t)
	ctx := context.Background()
	o.giveGST(t, "inclusive")
	seated := o.seat(t)
	decodeRound(t, o.place("k1", 1))
	if _, err := o.orders.SetBuyer(ctx, counterStaff, seated.OrderID, svcorder.SetBuyer{Name: "Acme Foods Pvt Ltd", Registration: buyerGSTIN(t)}); err != nil {
		t.Fatal(err)
	}
	bill, _ := o.bill(t)
	if _, err := o.orders.TenderPayment(ctx, counterStaff, seated.OrderID, svcorder.TenderPayment{Method: order.PaymentCash, Amount: bill.BalanceDue}); err != nil {
		t.Fatal(err)
	}
	if _, err := o.db.Writer().ExecContext(ctx, `UPDATE venues SET tax_profile = 'vat_uk', tax_registration_id = 'GB123456789' WHERE id = 1`); err != nil {
		t.Fatal(err)
	}

	rec := o.receipt(o.code, bill.Bill)
	var got guestReceiptResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &got); rec.Code != http.StatusOK || err != nil {
		t.Fatalf("the receipt: %d %s", rec.Code, rec.Body)
	}
	if got.BuyerRegistrationLabel != "GSTIN" || got.Seller.TaxProfile != "gst_in" {
		t.Errorf("the receipt calls the number %q under %q, want GSTIN under gst_in, as issued", got.BuyerRegistrationLabel, got.Seller.TaxProfile)
	}
}

// TestWhatADocumentCallsItsBuyersNumber: the tax package's word, by the
// profile the seller was under on the document, and no word where the
// document names no number.
func TestWhatADocumentCallsItsBuyersNumber(t *testing.T) {
	numbered, named := &order.Buyer{Name: "Acme", Registration: "27AAACB1234C1ZF"}, &order.Buyer{Name: "Acme"}
	tests := []struct {
		name    string
		buyer   *order.Buyer
		profile string
		want    string
	}{
		{"GST", numbered, "gst_in", "GSTIN"},
		{"the composition scheme", numbered, "gst_in_composition", "GSTIN"},
		{"VAT", numbered, "vat_uk", "VAT No."},
		{"a profile with no word for it", numbered, "none", ""},
		{"a buyer with no number", named, "gst_in", ""},
		{"nobody", nil, "gst_in", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := buyerLabelOn(tt.buyer, tt.profile); got != tt.want {
				t.Errorf("buyerLabelOn(%+v, %q) = %q, want %q", tt.buyer, tt.profile, got, tt.want)
			}
		})
	}
}

// TestGuestReceiptSaysItsTaxableValue (GST-27): a tax invoice says what its
// tax was worked out on, the invoice's own figure, and with each tax it
// comes to the total, whether the prices hold the tax or it is added, with
// a discount taken off the order. Where the tax is added, it is what the
// dishes came to less the discount.
func TestGuestReceiptSaysItsTaxableValue(t *testing.T) {
	for _, pricing := range []string{"inclusive", "exclusive"} {
		t.Run(pricing, func(t *testing.T) {
			o := newOrderingWorld(t)
			o.giveGST(t, pricing)
			seated := o.seat(t)
			decodeRound(t, o.place("k1", 2))
			off := money.Amount{Minor: 5000, Currency: "INR"}
			if _, err := o.orders.ApplyDiscount(context.Background(), counterStaff, seated.OrderID, svcorder.ApplyDiscount{
				Scope: order.ScopeOrder, Kind: order.DiscountAmount, Amount: &off, Reason: "regular",
			}); err != nil {
				t.Fatal(err)
			}
			bill, _ := o.bill(t)
			paid, err := o.orders.TenderPayment(context.Background(), counterStaff, seated.OrderID, svcorder.TenderPayment{
				Method: order.PaymentUPI, Amount: bill.BalanceDue, Reference: "upi-ref-27",
			})
			if err != nil {
				t.Fatal(err)
			}
			rec := o.receipt(o.code, bill.Bill)
			var got guestReceiptResponse
			if err := json.Unmarshal(rec.Body.Bytes(), &got); rec.Code != http.StatusOK || err != nil {
				t.Fatalf("the receipt: %d %s", rec.Code, rec.Body)
			}
			inv, err := o.orders.Invoice(context.Background(), 1, seated.OrderID, paid.State.Invoices[0].Seq)
			if err != nil || inv.Prices == nil {
				t.Fatalf("the invoice: %+v, %v", inv, err)
			}
			if got.Taxable != inv.Prices.Taxable || got.Taxable.Minor <= 0 || len(got.Taxes) == 0 {
				t.Fatalf("taxable %v with %d taxes, want the invoice's %v", got.Taxable, len(got.Taxes), inv.Prices.Taxable)
			}
			sum := got.Taxable.Minor
			for _, c := range got.Taxes {
				sum += c.Amount.Minor
			}
			if sum != got.Total.Minor || !strings.Contains(rec.Body.String(), `"taxable":`) {
				t.Errorf("taxable %v and its taxes come to %d, the total is %v", got.Taxable, sum, got.Total)
			}
			if got.Discounts != off {
				t.Errorf("discounts %v, want %v", got.Discounts, off)
			}
			if pricing == "exclusive" && got.Taxable.Minor != got.Items.Minor-got.Discounts.Minor {
				t.Errorf("tax added: taxable %v, want items %v less %v", got.Taxable, got.Items, got.Discounts)
			}
		})
	}
}

// TestGuestReceiptByItsLink (Phase 19 Task 15d1): an invoice's e-bill link
// opens its receipt with no table code, never from a cache; a link of no
// invoice, or not a link at all, is the same 404 a table's code gets.
func TestGuestReceiptByItsLink(t *testing.T) {
	o := newOrderingWorld(t)
	seated := o.seat(t)
	decodeRound(t, o.place("k1", 1))
	bill, _ := o.bill(t)
	paid, err := o.orders.TenderPayment(context.Background(), counterStaff, seated.OrderID, svcorder.TenderPayment{
		Method: order.PaymentUPI, Amount: bill.BalanceDue, Reference: "upi-ref-15d",
	})
	if err != nil {
		t.Fatal(err)
	}
	link, err := o.orders.EBillLink(context.Background(), 1, paid.State.Invoices[0].InvoiceNo)
	if err != nil || link == "" {
		t.Fatalf("the link: %q, %v", link, err)
	}
	rec := o.phoneSend(http.MethodGet, "/order/api/r/"+link, "", nil)
	var got guestReceiptResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &got); rec.Code != http.StatusOK || err != nil {
		t.Fatalf("by its link: %d %s", rec.Code, rec.Body)
	}
	if got.InvoiceNo != paid.State.Invoices[0].InvoiceNo || got.Total != bill.BalanceDue || rec.Header().Get("Cache-Control") != "no-store" {
		t.Errorf("receipt %s for %v, cache %q", got.InvoiceNo, got.Total, rec.Header().Get("Cache-Control"))
	}
	for _, bad := range []string{"00000000000000000000", "not-a-link"} {
		rec := o.phoneSend(http.MethodGet, "/order/api/r/"+bad, "", nil)
		if rec.Code != http.StatusNotFound || errorOf(t, rec).Code != CodeReceiptNotFound {
			t.Errorf("%s: %d %s", bad, rec.Code, rec.Body)
		}
	}
}
