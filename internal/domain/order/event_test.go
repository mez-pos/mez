package order

import (
	"encoding/json"
	"errors"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/mez-pos/mez/internal/domain/kitchen"
	"github.com/mez-pos/mez/internal/domain/money"
	"github.com/mez-pos/mez/internal/domain/tax"
)

func inr(minor int64) money.Amount { return money.Amount{Minor: minor, Currency: "INR"} }

var testAt = time.Date(2026, 9, 18, 13, 45, 7, 123456789, time.UTC)

// samplePayloads holds one fully populated payload per event type. Every field
// is set to a non-zero value, so a field that fails to round-trip shows up.
func samplePayloads() []Payload {
	fiftyOff := inr(5000)
	return []Payload{
		OrderOpened{Channel: ChannelQRTable, Currency: "INR", TableID: 4, Covers: 3, OpenedBy: 11},
		LineAdded{
			ItemID: 42, Name: "Cold brew", Qty: 2, UnitPrice: inr(22000),
			Modifiers: []Modifier{
				{ModifierID: 7, Name: "Oat milk", Price: inr(4000)},
				{ModifierID: 8, Name: "No ice", Price: inr(0)},
			},
			Course: 1, Station: "bar",
			TaxRate: 5000, HSN: "996331", TaxExempt: true,
		},
		LineQtyChanged{LineID: 2, From: 2, To: 3},
		OrderHeld{},
		OrderResumed{},
		OrderTableChanged{From: 4, To: 7},
		TablesJoined{Tables: []int64{8, 9}},
		TablesParted{Tables: []int64{9}},
		CoversChanged{From: 3, To: 5},
		OrderJoinedInto{Order: "ord_7K3M9QX2", Number: 142},
		OrderTookIn{Order: "ord_4HTB2WNC", Number: 143},
		LineCarried{
			LineAdded: LineAdded{
				ItemID: 42, Name: "Cold brew", Qty: 2, UnitPrice: inr(22000),
				Modifiers: []Modifier{{ModifierID: 7, Name: "Oat milk", Price: inr(4000)}},
				Course:    1, Station: "bar", TaxRate: 5000, HSN: "996331", TaxExempt: true, Packing: inr(1000),
			},
			FromOrder: "ord_4HTB2WNC", FromLine: 6,
			Comp:   &CarriedComp{ReasonCode: "birthday", AuthorisedBy: 3},
			DoneAt: time.Date(2026, 11, 25, 13, 5, 0, 0, time.UTC),
		},
		LineCarried{LineAdded: LineAdded{ItemID: 7, Name: "Idli", Qty: 1, UnitPrice: inr(9000), Modifiers: []Modifier{}, Station: "kitchen"}, FromOrder: "ord_4HTB2WNC", FromLine: 2},
		TicketCarried{
			Station: "bar", LineIDs: []int64{9, 10}, FromOrder: "ord_4HTB2WNC", FromSeq: 4, SentBy: 12, Status: kitchen.TicketCollected,
			SentAt:    time.Date(2026, 11, 25, 13, 0, 0, 0, time.UTC),
			StartedAt: time.Date(2026, 11, 25, 13, 2, 0, 0, time.UTC),
			ReadyAt:   time.Date(2026, 11, 25, 13, 6, 0, 0, time.UTC),
			ServedAt:  time.Date(2026, 11, 25, 13, 8, 0, 0, time.UTC),
		},
		TicketCarried{Station: "kitchen", LineIDs: []int64{11}, FromOrder: "ord_4HTB2WNC", FromSeq: 7, Status: kitchen.TicketFired, SentAt: time.Date(2026, 11, 25, 13, 0, 0, 0, time.UTC)},
		TicketBumped{TicketSeq: 7, Station: "kitchen"},
		TicketRecalled{TicketSeq: 7, Station: "kitchen"},
		TicketRecalled{TicketSeq: 7, Station: "kitchen", Remake: true},
		TicketStarted{TicketSeq: 7, Station: "kitchen"},
		TicketLineDone{TicketSeq: 7, Station: "kitchen", LineID: 3, Done: true},
		TicketServed{TicketSeq: 7, Station: "kitchen", Served: true},
		TicketReprinted{TicketSeq: 7, Station: "kitchen"},
		LineModified{LineID: 2, From: []Modifier{{ModifierID: 3, Name: "Dairy", Price: inr(0)}},
			To: []Modifier{{ModifierID: 4, Name: "Oat", Price: inr(5000)}}},
		LineVoided{LineID: 2, ReasonCode: "wrong_item", AuthorisedBy: 3},
		LineComped{LineID: 2, ReasonCode: "long_wait", AuthorisedBy: 3},
		DiscountApplied{Scope: ScopeLine, LineID: 2, Kind: DiscountPercent, BasisPoints: 1000, Reason: "staff"},
		NoteAdded{Scope: ScopeLine, LineID: 2, Text: "extra hot"},
		CourseFired{Course: 2},
		TicketSent{Station: "kitchen", LineIDs: []int64{2, 5, 6}},
		PaymentTendered{Method: PaymentCash, Amount: inr(52000), Tip: inr(5000), Reference: "R-0042", TenderedBy: 11, AuthorisedBy: 7, Received: inr(60000)},
		PaymentVoided{PaymentID: 9, Reason: "double charge", AuthorisedBy: 3},
		InvoiceIssued{InvoiceNo: "NF/2026-27/000123", Series: "NF", TaxSnapshot: json.RawMessage(`{"profile":"gst","cgst":1300}`)},
		InvoiceIssued{InvoiceNo: "NF/2026-27/000124", Series: "NF", TaxSnapshot: json.RawMessage(`{}`), Prices: &InvoicePrices{
			Seller: InvoiceSeller{Name: "Filter Coffee House", LegalName: "FCH LLP", TaxProfile: "gst_in", Registration: "29ABCDE1234F1ZW", StateCode: "29"},
			Lines: []InvoiceLine{{LineID: 2, Name: "Filter coffee", Qty: 2, UnitPrice: inr(4000), HSN: "996331",
				Gross: inr(8000), Discount: inr(0), OrderDiscount: inr(0), Tax: inr(400), Due: inr(8400)}},
			Gross: inr(8000), LineDiscounts: inr(0), OrderDiscounts: inr(0), Subtotal: inr(8000), Taxable: inr(8000), Tax: inr(400), Total: inr(8400),
		}},
		InvoiceIssued{InvoiceNo: "NF/2026-27/000125", Series: "NF", TaxSnapshot: json.RawMessage(`{}`), NoReceipt: true},
		InvoiceReprinted{InvoiceNo: "NF/2026-27/000123", Reason: "guest_copy", AuthorisedBy: 2},
		ReceiptPrinted{InvoiceNo: "NF/2026-27/000125"},
		BillPrinted{
			Prices: InvoicePrices{
				Seller: InvoiceSeller{Name: "Filter Coffee", LegalName: "Filter Coffee LLP", TaxProfile: "gst_in"},
				Lines:  []InvoiceLine{{LineID: 2, Name: "Masala dosa", Qty: 2, UnitPrice: inr(12000), Gross: inr(24000), Due: inr(24000)}},
				Gross:  inr(24000), Subtotal: inr(24000), Total: inr(24000),
			},
			TaxSnapshot: json.RawMessage(`{"profile":"gst_in"}`),
		},
		CreditNoteIssued{
			CreditNo: "CN/26-27/000001", Series: "CN", AgainstInvoiceNo: "NF/2026-27/000123", Reason: "cold", AuthorisedBy: 2,
			Lines: []CreditLine{{LineID: 2, Name: "Filter coffee", Qty: 1, Taxable: inr(4000), Tax: inr(200), Amount: inr(4200),
				Components: []tax.ComponentAmount{{Name: "CGST", Rate: 2500, Amount: inr(100)}, {Name: "SGST", Rate: 2500, Amount: inr(100)}}}},
			Taxable: inr(4000), Tax: inr(200), Total: inr(4200),
			Components: []tax.ComponentTotal{{Name: "CGST", Rate: 2500, Taxable: inr(4000), Amount: inr(100)}, {Name: "SGST", Rate: 2500, Taxable: inr(4000), Amount: inr(100)}},
			Seller:     &InvoiceSeller{Name: "Filter Coffee House", LegalName: "FCH LLP", TaxProfile: "gst_in", Registration: "29ABCDE1234F1ZW"},
		},
		RefundIssued{Amount: inr(22000), AgainstPaymentID: 9, Reason: "cold food"},
		OrderClosed{ClosedBy: 11},
		OrderReopened{Reason: "tip entered wrong", AuthorisedBy: 3},
		DiscountApplied{Scope: ScopeOrder, Kind: DiscountAmount, Amount: &fiftyOff, Reason: "loyalty"},
		DiscountRemoved{Seq: 7, Reason: "entered_in_error", AuthorisedBy: 3},
		BuyerSet{Name: "Acme Foods Pvt Ltd", Registration: "27AAACB1234C1ZF", Address: []string{"14 MG Road", "Pune 411001"}},
		BuyerSet{Name: "Priya Nair"},
		BuyerCleared{},
		// The documents that keep the buyer they were issued to (ADR-633).
		InvoiceIssued{InvoiceNo: "NF/2026-27/000126", Series: "NF", TaxSnapshot: json.RawMessage(`{}`), Prices: &InvoicePrices{
			Seller: InvoiceSeller{Name: "Filter Coffee House", LegalName: "FCH LLP", TaxProfile: "gst_in"},
			Lines:  []InvoiceLine{{LineID: 2, Name: "Filter coffee", Qty: 1, UnitPrice: inr(4000), Gross: inr(4000), Discount: inr(0), OrderDiscount: inr(0), Tax: inr(0), Due: inr(4000)}},
			Gross:  inr(4000), LineDiscounts: inr(0), OrderDiscounts: inr(0), Subtotal: inr(4000), Taxable: inr(4000), Tax: inr(0), Total: inr(4000),
			Buyer: &Buyer{Name: "Acme Foods Pvt Ltd", Registration: "27AAACB1234C1ZF", Address: []string{"14 MG Road", "Pune 411001"}},
		}},
		CreditNoteIssued{
			CreditNo: "CN/26-27/000002", Series: "CN", AgainstInvoiceNo: "NF/2026-27/000126", Reason: "cold", AuthorisedBy: 2,
			Lines:   []CreditLine{{LineID: 2, Name: "Filter coffee", Qty: 1, Taxable: inr(4000), Tax: inr(0), Amount: inr(4000)}},
			Taxable: inr(4000), Tax: inr(0), Total: inr(4000),
			Buyer: &Buyer{Name: "Priya Nair"},
		},
	}
}

func TestEveryEventTypeRoundTrips(t *testing.T) {
	for i, p := range samplePayloads() {
		t.Run(string(p.EventType()), func(t *testing.T) {
			in := NewEvent(int64(i+1), testAt, 11, 2, p)

			b, err := json.Marshal(in)
			if err != nil {
				t.Fatalf("marshal: %v", err)
			}
			var out Event
			if err := json.Unmarshal(b, &out); err != nil {
				t.Fatalf("unmarshal %s: %v", b, err)
			}
			if !reflect.DeepEqual(in, out) {
				t.Errorf("round trip changed the event\n in: %#v\nout: %#v\njson: %s", in, out, b)
			}
		})
	}
}

// TestSamplesCoverEveryType stops a new event type from being added without a
// round-trip case: the registry and the samples must list the same types.
func TestSamplesCoverEveryType(t *testing.T) {
	covered := map[Type]bool{}
	for _, p := range samplePayloads() {
		covered[p.EventType()] = true
	}
	for _, typ := range Types() {
		if !covered[typ] {
			t.Errorf("no round-trip sample for %q", typ)
		}
	}
	// 16 since line.modified (ADR-071), 18 since order.held and resumed (ADR-074),
	// 19 since invoice.reprinted (ADR-078), 20 since credit_note.issued (ADR-083),
	// 23 since the table moves (ADR-088), 25 since bump and recall (ADR-090),
	// 26 since a ticket is started (ADR-175), 27 since a discount can be
	// removed (ADR-373), 28 since a bill prints before payment (ADR-434), 29
	// since a receipt prints when asked (Phase 19 Task 9b), 30 since a dish is
	// done ahead of its ticket (ADR-449), 31 since a ticket is served (ADR-452),
	// 32 since a ticket is printed again (ADR-467), 34 since a bill names its
	// buyer and may take them off again (ADR-633), 35 since the guests are
	// counted again (ADR-644), 39 since two parties become one bill (ADR-647).
	if got, want := len(Types()), 39; got != want {
		t.Errorf("Types() has %d types, docs/02-domain.md lists %d", got, want)
	}
}

// TestEveryPayloadIsDecodedAsItsOwnType checks the registry wiring: a type
// string must decode into the payload that claims it, not a neighbour with
// the same field names, such as line.voided and line.comped.
func TestEveryPayloadIsDecodedAsItsOwnType(t *testing.T) {
	for _, typ := range Types() {
		p, err := decoders[typ](json.RawMessage(`{}`))
		if err != nil {
			t.Fatalf("%q: decoding an empty object: %v", typ, err)
		}
		if p.EventType() != typ {
			t.Errorf("%q decodes into a %q payload", typ, p.EventType())
		}
	}
}

func TestWireFormat(t *testing.T) {
	ist := time.FixedZone("IST", 5*3600+1800)
	e := NewEvent(3, time.Date(2026, 9, 18, 19, 15, 0, 0, ist), 11, 2,
		LineVoided{LineID: 2, ReasonCode: "wrong_item", AuthorisedBy: 3})

	b, err := json.Marshal(e)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	want := `{"seq":3,"type":"line.voided","at":"2026-09-18T13:45:00Z","actor_id":11,"device_id":2,` +
		`"payload":{"line_id":2,"reason_code":"wrong_item","authorised_by":3}}`
	if string(b) != want {
		t.Errorf("wire format\n got: %s\nwant: %s", b, want)
	}
}

func TestMarshalNormalisesTimeToUTC(t *testing.T) {
	// An Event built by hand, not through NewEvent, may carry a local time.
	ist := time.FixedZone("IST", 5*3600+1800)
	e := Event{Seq: 1, Type: TypeOrderClosed, At: time.Date(2026, 4, 1, 0, 30, 0, 0, ist), Payload: OrderClosed{ClosedBy: 1}}

	b, err := json.Marshal(e)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	if !strings.Contains(string(b), `"at":"2026-03-31T19:00:00Z"`) {
		t.Errorf("time not written as UTC: %s", b)
	}
}

func TestNewEvent(t *testing.T) {
	ist := time.FixedZone("IST", 5*3600+1800)
	e := NewEvent(1, time.Date(2026, 9, 18, 19, 15, 0, 0, ist), 11, 2, CourseFired{Course: 1})

	if e.Type != TypeCourseFired {
		t.Errorf("Type = %q, want %q", e.Type, TypeCourseFired)
	}
	if e.At.Location() != time.UTC {
		t.Errorf("At is in %v, want UTC", e.At.Location())
	}
	if nilPayload := NewEvent(1, testAt, 0, 0, nil); nilPayload.Type != "" {
		t.Errorf("an event with no payload got type %q", nilPayload.Type)
	}
}

func TestUnknownEventTypeIsAnError(t *testing.T) {
	data := `{"seq":7,"type":"loyalty.points_earned","at":"2026-09-18T13:45:00Z","actor_id":1,"device_id":1,"payload":{"points":40}}`

	var e Event
	err := json.Unmarshal([]byte(data), &e)
	if !errors.Is(err, ErrUnknownEventType) {
		t.Fatalf("err = %v, want ErrUnknownEventType", err)
	}
	var unknown *UnknownEventTypeError
	if !errors.As(err, &unknown) {
		t.Fatalf("err = %T, want *UnknownEventTypeError", err)
	}
	if unknown.Type != "loyalty.points_earned" || unknown.Seq != 7 {
		t.Errorf("error carries type %q seq %d, want loyalty.points_earned seq 7", unknown.Type, unknown.Seq)
	}
	if !strings.Contains(err.Error(), "seq 7") {
		t.Errorf("message %q does not say where the event is", err.Error())
	}
}

func TestUnknownEventTypeFailsAStream(t *testing.T) {
	// A stream is decoded as a whole. One unknown event must fail it, not
	// leave a shorter list that projects to a wrong total.
	data := `[
		{"seq":1,"type":"order.opened","at":"2026-09-18T13:45:00Z","actor_id":1,"device_id":1,"payload":{"channel":"counter","covers":1,"opened_by":1}},
		{"seq":2,"type":"payment.split_v2","at":"2026-09-18T13:46:00Z","actor_id":1,"device_id":1,"payload":{}}
	]`

	var events []Event
	if err := json.Unmarshal([]byte(data), &events); !errors.Is(err, ErrUnknownEventType) {
		t.Fatalf("err = %v, want ErrUnknownEventType", err)
	}
}

func TestUnknownFieldsAreIgnored(t *testing.T) {
	data := `{"seq":1,"type":"order.closed","at":"2026-09-18T13:45:00Z","actor_id":1,"device_id":1,"shard":"b",` +
		`"payload":{"closed_by":5,"closed_reason_v2":"end of shift"}}`

	var e Event
	if err := json.Unmarshal([]byte(data), &e); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if want := (OrderClosed{ClosedBy: 5}); e.Payload != want {
		t.Errorf("payload = %#v, want %#v", e.Payload, want)
	}
}

func TestMalformedEventsAreRejected(t *testing.T) {
	tests := []struct {
		name string
		data string
	}{
		{name: "not json", data: `{"seq":1,`},
		{name: "not an object", data: `[1,2]`},
		{name: "no type", data: `{"seq":1,"payload":{}}`},
		{name: "empty type", data: `{"seq":1,"type":"","payload":{}}`},
		{name: "no payload", data: `{"seq":1,"type":"order.closed"}`},
		{name: "null payload", data: `{"seq":1,"type":"order.closed","payload":null}`},
		{name: "array payload", data: `{"seq":1,"type":"ticket.sent","payload":[1]}`},
		{name: "string payload", data: `{"seq":1,"type":"order.closed","payload":"closed"}`},
		{name: "wrong field kind", data: `{"seq":1,"type":"line.qty_changed","payload":{"line_id":"two"}}`},
		{name: "fractional money", data: `{"seq":1,"type":"refund.issued","payload":{"amount":{"minor":12.5,"currency":"INR"}}}`},
		{name: "bad time", data: `{"seq":1,"type":"order.closed","at":"yesterday","payload":{}}`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Called directly: json.Unmarshal rejects invalid syntax with
			// its own *json.SyntaxError before our decoder ever runs.
			var e Event
			err := e.UnmarshalJSON([]byte(tt.data))
			if !errors.Is(err, ErrMalformedEvent) {
				t.Fatalf("err = %v, want ErrMalformedEvent", err)
			}
			if !reflect.DeepEqual(e, Event{}) {
				t.Errorf("a failed decode left a partial event: %#v", e)
			}
		})
	}
}

func TestMarshalRefusesAnInconsistentEvent(t *testing.T) {
	tests := []struct {
		name string
		in   Event
	}{
		{name: "no payload", in: Event{Seq: 1, Type: TypeOrderClosed, At: testAt}},
		{name: "type disagrees with payload", in: Event{Seq: 1, Type: TypeLineVoided, At: testAt, Payload: LineComped{LineID: 2}}},
		{name: "no type", in: Event{Seq: 1, At: testAt, Payload: OrderClosed{ClosedBy: 1}}},
		{name: "payload cannot be encoded", in: NewEvent(1, testAt, 1, 1, InvoiceIssued{TaxSnapshot: json.RawMessage(`{not json`)})},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := json.Marshal(tt.in); !errors.Is(err, ErrMalformedEvent) {
				t.Errorf("err = %v, want ErrMalformedEvent", err)
			}
		})
	}
}

func TestTypesIsSortedAndStable(t *testing.T) {
	got := Types()
	for i := 1; i < len(got); i++ {
		if got[i-1] >= got[i] {
			t.Errorf("Types() not strictly sorted at %d: %q then %q", i, got[i-1], got[i])
		}
	}
	if !reflect.DeepEqual(got, Types()) {
		t.Error("Types() returned a different order on a second call")
	}
}
