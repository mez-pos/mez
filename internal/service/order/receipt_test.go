package order

import (
	"bytes"
	"context"
	"errors"
	"testing"

	"github.com/mez-pos/mez/internal/device/escpos"
	"github.com/mez-pos/mez/internal/device/printq"
	"github.com/mez-pos/mez/internal/domain/menu"
	"github.com/mez-pos/mez/internal/domain/order"
)

// counterSale opens a counter sale with no table, which the settling payment
// closes (ADR-383), and rings up a coffee: the bar has no printer, so the
// only jobs are the payment's.
func counterSale(t *testing.T, s *Service) int64 {
	t.Helper()
	ctx := context.Background()
	id := must(t)(s.Open(ctx, cashier(""), OpenOrder{Channel: order.ChannelCounter})).OrderID
	must(t)(s.AddLine(ctx, cashier(""), id, coffee(1)))
	return id
}

// TestTheReceiptFollowsTheVenuesChoice: the settling payment's invoice says
// whether its receipt printed, from till.receipt read as it is issued (Phase
// 19 Task 9b). "print", or no row, prints the receipt as before, the drawer
// kicked first for cash. "none" prints nothing for a card, and for cash only
// the drawer's kick, with no paper; with no receipt printer there is no
// drawer, and nothing is queued.
func TestTheReceiptFollowsTheVenuesChoice(t *testing.T) {
	kick, err := escpos.DrawerKick()
	if err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		name      string
		setting   string // "" is no row
		printer   bool
		method    order.PaymentMethod
		noReceipt bool
		label     string // the one job queued, "" for none
		kicks     bool
	}{
		{"no row, cash", "", true, order.PaymentCash, false, "Receipt INV/26-27/000001", true},
		{"print, card", "print", true, order.PaymentCard, false, "Receipt INV/26-27/000001", false},
		{"none, card", "none", true, order.PaymentCard, true, "", false},
		{"none, cash", "none", true, order.PaymentCash, true, "Drawer INV/26-27/000001", true},
		{"none, cash, no receipt printer", "none", false, order.PaymentCash, true, "", false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			s, d, _ := printingService(t, tc.printer)
			if tc.setting != "" {
				setSetting(t, d, menu.SettingTillReceipt, tc.setting)
			}
			id := counterSale(t, s)
			res := must(t)(s.TenderPayment(context.Background(), cashier("pay"), id, TenderPayment{Method: tc.method, Amount: inr(4200)}))
			var inv order.InvoiceIssued
			for _, e := range res.Events {
				if p, ok := e.Payload.(order.InvoiceIssued); ok {
					inv = p
				}
			}
			if inv.InvoiceNo == "" || inv.NoReceipt != tc.noReceipt || res.State.Invoices[0].ReceiptPrinted == tc.noReceipt {
				t.Fatalf("the invoice: %+v, state %+v", inv, res.State.Invoices)
			}

			got := jobs(t, d)
			if tc.label == "" {
				if len(got) != 0 {
					t.Fatalf("queued %+v, want nothing", got)
				}
				return
			}
			if len(got) != 1 || got[0].Label != tc.label || got[0].Kind != "receipt" || (tc.printer && got[0].PrinterID.Int64 != 1) {
				t.Fatalf("jobs = %+v, want one %q", got, tc.label)
			}
			p := payload(t, d, got[0].ID)
			if kicked := bytes.Contains(p, []byte{0x10, 0x14, 1, 0, 2}); kicked != tc.kicks {
				t.Errorf("drawer kicked %v, want %v", kicked, tc.kicks)
			}
			if tc.noReceipt && !bytes.Equal(p, kick) {
				t.Errorf("the drawer's job is %q, want the kick alone", p)
			}
		})
	}
}

// TestAReceiptPrintsWhenAsked: at a venue that prints receipts only when
// asked, Print receipt on the paid panel appends receipt.printed and queues
// the original, not a DUPLICATE and with no drawer kick, on a sale already
// closed (Phase 19 Task 9b). A replayed key prints nothing more; a second ask
// is refused as printed, and a copy is a reprint, as before.
func TestAReceiptPrintsWhenAsked(t *testing.T) {
	s, d, _ := printingService(t, true)
	setSetting(t, d, menu.SettingTillReceipt, "none")
	ctx := context.Background()
	id := counterSale(t, s)
	paid := must(t)(s.TenderPayment(ctx, cashier("pay"), id, TenderPayment{Method: order.PaymentCash, Amount: inr(4200)}))
	if paid.State.Status != order.StatusClosed {
		t.Fatalf("the counter sale is %s", paid.State.Status)
	}
	seq := paid.State.Invoices[0].Seq
	if n := len(jobs(t, d)); n != 1 {
		t.Fatalf("after the payment: %d jobs, want the drawer's alone", n)
	}

	res := must(t)(s.PrintReceipt(ctx, cashier("receipt-1"), id, seq))
	if len(res.Events) != 1 || res.Events[0].Payload != (order.ReceiptPrinted{InvoiceNo: "INV/26-27/000001"}) {
		t.Fatalf("the events: %+v", res.Events)
	}
	if !res.State.Invoices[0].ReceiptPrinted || res.State.Invoices[0].Reprints != 0 {
		t.Errorf("the invoice after the ask: %+v", res.State.Invoices[0])
	}
	got := jobs(t, d)
	if len(got) != 2 || got[0].Label != "Receipt INV/26-27/000001" || got[0].PrinterID.Int64 != 1 || got[0].State != "queued" {
		t.Fatalf("jobs = %+v", got)
	}
	p := payload(t, d, got[0].ID)
	if !bytes.Contains(p, []byte("INV/26-27/000001")) || !bytes.Contains(p, []byte("  1 Filter coffee")) {
		t.Errorf("the receipt:\n%q", p)
	}
	if bytes.Contains(p, []byte("DUPLICATE")) || bytes.Contains(p, []byte{0x10, 0x14}) {
		t.Error("the receipt asked for says DUPLICATE or kicks the drawer")
	}
	j, _ := d.Queries().PrintJobByID(ctx, got[0].ID)
	if j.EventSeq.Int64 != res.Events[0].Seq {
		t.Errorf("the receipt names event %d, the ask was %d", j.EventSeq.Int64, res.Events[0].Seq)
	}

	// The same tap again is a replay: nothing more prints.
	if again := must(t)(s.PrintReceipt(ctx, cashier("receipt-1"), id, seq)); !again.Replayed {
		t.Error("a replayed key was not answered as a replay")
	}
	if n := len(jobs(t, d)); n != 2 {
		t.Errorf("a replayed ask queued %d jobs, want 2", n)
	}
	// A new tap is refused: the original has printed.
	if _, err := s.PrintReceipt(ctx, cashier("receipt-2"), id, seq); !errors.Is(err, order.ErrReceiptPrinted) {
		t.Errorf("a second ask: %v", err)
	}
	if n := len(jobs(t, d)); n != 2 {
		t.Errorf("a refused ask queued %d jobs", n)
	}
	// A copy is a reprint, with its approval, as it always was.
	must(t)(s.Reprint(ctx, cashier("copy"), id, ReprintInvoice{InvoiceSeq: seq, Reason: "guest_copy", AuthorisedBy: 7}))
	if dup := jobs(t, d)[0]; dup.Label != "Duplicate INV/26-27/000001" {
		t.Errorf("the copy: %+v", dup)
	}
}

// TestAReceiptAskIsRefused: an invoice whose receipt printed with its
// payment, or a seq that is not one of the order's invoices, prints nothing.
func TestAReceiptAskIsRefused(t *testing.T) {
	s, d, _ := printingService(t, true)
	ctx := context.Background()
	id := counterSale(t, s)
	paid := must(t)(s.TenderPayment(ctx, cashier("pay"), id, TenderPayment{Method: order.PaymentCard, Amount: inr(4200)}))
	if _, err := s.PrintReceipt(ctx, cashier("ask"), id, paid.State.Invoices[0].Seq); !errors.Is(err, order.ErrReceiptPrinted) {
		t.Errorf("an invoice that printed with its payment: %v", err)
	}
	if _, err := s.PrintReceipt(ctx, cashier("ask-2"), id, 2); !errors.Is(err, order.ErrInvoiceNotFound) {
		t.Errorf("a line's seq for an invoice: %v", err)
	}
	if n := len(jobs(t, d)); n != 1 {
		t.Errorf("%d jobs, want the payment's receipt alone", n)
	}
}

// TestAReceiptNeedsAReceiptPrinter: a receipt is only paper. With no receipt
// printer the ask is refused and nothing is recorded, so the paid panel
// still offers it once a printer is set up (ADR-434's rule for the bill).
func TestAReceiptNeedsAReceiptPrinter(t *testing.T) {
	s, d, _ := printingService(t, false)
	setSetting(t, d, menu.SettingTillReceipt, "none")
	ctx := context.Background()
	id := counterSale(t, s)
	paid := must(t)(s.TenderPayment(ctx, cashier("pay"), id, TenderPayment{Method: order.PaymentCard, Amount: inr(4200)}))
	seq := paid.State.Invoices[0].Seq

	if _, err := s.PrintReceipt(ctx, cashier("ask"), id, seq); !errors.Is(err, printq.ErrStillNoPrinter) {
		t.Fatalf("an ask with no receipt printer: %v", err)
	}
	if n := len(jobs(t, d)); n != 0 {
		t.Errorf("%d jobs queued with no receipt printer", n)
	}
	res := must(t)(s.Order(ctx, 1, id))
	if res.State.Invoices[0].ReceiptPrinted || res.State.LastSeq != paid.State.LastSeq {
		t.Errorf("a refused ask was recorded: %+v, last seq %d", res.State.Invoices[0], res.State.LastSeq)
	}
}
