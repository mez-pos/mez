package settings

import (
	"context"
	"errors"
	"strings"
	"testing"

	svcorder "github.com/mez-pos/mez/internal/service/order"
)

// TestTheVenueCardKeepsTheFSSAINumber (Phase 19 Task 15a): the number is
// saved with the venue's name, without the certificate's spaces, and read
// back on the card; one that is not 14 digits is refused under its own
// field with nothing saved; a card that does not name it leaves it alone;
// an empty one clears it. Saved through the generic write, it is kept
// without its spaces too.
func TestTheVenueCardKeepsTheFSSAINumber(t *testing.T) {
	s, _ := newService(t)
	ctx := context.Background()
	fssaiOf := func() (string, bool) {
		t.Helper()
		o, err := s.Read(ctx, 1)
		if err != nil {
			t.Fatal(err)
		}
		for _, e := range o.Entries {
			if e.Key == svcorder.SettingFSSAI {
				return o.Venue.FSSAI, e.Set
			}
		}
		t.Fatalf("no %s among the entries", svcorder.SettingFSSAI)
		return "", false
	}

	text := func(s string) *string { return &s }
	if err := s.UpdateDetails(ctx, 1, Details{Name: "Blue Door", Timezone: "Asia/Kolkata", FSSAI: text(" 112 2334 4556 677 ")}); err != nil {
		t.Fatal(err)
	}
	if got, set := fssaiOf(); got != "11223344556677" || !set {
		t.Fatalf("saved %q (set %v), want 11223344556677", got, set)
	}

	err := s.UpdateDetails(ctx, 1, Details{Name: "Green Door", Timezone: "Asia/Kolkata", FSSAI: text("1122334455")})
	var inv *Invalid
	if !errors.As(err, &inv) || inv.Field != "fssai" || !strings.Contains(inv.Message, "14 digits") {
		t.Fatalf("a short number: %v", err)
	}
	o, err := s.Read(ctx, 1)
	if err != nil {
		t.Fatal(err)
	}
	if o.Venue.Name != "Blue Door" || o.Venue.FSSAI != "11223344556677" {
		t.Fatalf("a refused card saved part of itself: %+v", o.Venue)
	}

	if err := s.UpdateDetails(ctx, 1, Details{Name: "Red Door", Timezone: "Asia/Kolkata"}); err != nil {
		t.Fatal(err)
	}
	if got, _ := fssaiOf(); got != "11223344556677" {
		t.Fatalf("a card that did not name the number changed it to %q", got)
	}

	if err := s.UpdateDetails(ctx, 1, Details{Name: "Blue Door", Timezone: "Asia/Kolkata", FSSAI: text("")}); err != nil {
		t.Fatal(err)
	}
	if got, set := fssaiOf(); got != "" || set {
		t.Fatalf("after clearing: %q (set %v)", got, set)
	}

	if err := s.Set(ctx, 1, map[string]string{svcorder.SettingFSSAI: "112 2334 4556 677"}); err != nil {
		t.Fatal(err)
	}
	if got, _ := fssaiOf(); got != "11223344556677" {
		t.Fatalf("the generic write kept %q, want the number without its spaces", got)
	}
}

// TestThePreviewPrintsTheFSSAINumber: the sample receipt is laid out under
// the venue as a real invoice would name it, its licence number included.
func TestThePreviewPrintsTheFSSAINumber(t *testing.T) {
	s, _ := newService(t)
	ctx := context.Background()
	p, err := s.PreviewReceipt(ctx, 1, ReceiptInput{}, PreviewOptions{PaperMM: 80})
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(previewText(p), "FSSAI") {
		t.Errorf("a venue with no number previews a label:\n%s", previewText(p))
	}
	number := "11223344556677"
	if err := s.UpdateDetails(ctx, 1, Details{Name: "Cafe", LegalName: "Cafe Pvt Ltd", Timezone: "Asia/Kolkata", FSSAI: &number}); err != nil {
		t.Fatal(err)
	}
	for _, mm := range []int{80, 58} {
		p, err := s.PreviewReceipt(ctx, 1, ReceiptInput{}, PreviewOptions{PaperMM: mm})
		if err != nil {
			t.Fatal(err)
		}
		if text := previewText(p); !strings.Contains(text, "GSTIN 29ABCDE1234F1Z5\nFSSAI 11223344556677\n") {
			t.Errorf("%dmm: the number is not under the GSTIN:\n%s", mm, text)
		}
	}
}

// TestTheReceiptSaysItsPrintersLine (Phase 19 Task 15b2): the receipt's
// settings name the receipt printer's paper and line, for the preview to
// start at; with no receipt printer, none.
func TestTheReceiptSaysItsPrintersLine(t *testing.T) {
	s, d := newService(t)
	ctx := context.Background()
	r, err := s.Receipt(ctx, 1)
	if err != nil || r.PaperMM != 0 || r.Columns != 0 {
		t.Fatalf("with no receipt printer: %d and %d, %v", r.PaperMM, r.Columns, err)
	}
	if _, err := d.Writer().ExecContext(ctx, `INSERT INTO printers (venue_id, name, transport, address, paper_mm, line_columns, is_receipt, created_at, updated_at)
		VALUES (1, 'Counter', 'tcp', '10.0.0.5', 80, 42, 1, '2026-11-04 12:00:00+00:00', '2026-11-04 12:00:00+00:00')`); err != nil {
		t.Fatal(err)
	}
	if r, err = s.Receipt(ctx, 1); err != nil || r.PaperMM != 80 || r.Columns != 42 {
		t.Errorf("with a receipt printer at 80mm and 42: %d and %d, %v", r.PaperMM, r.Columns, err)
	}
}
