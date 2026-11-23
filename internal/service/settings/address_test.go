package settings

import (
	"context"
	"errors"
	"strings"
	"testing"

	svcorder "github.com/mez-pos/mez/internal/service/order"
)

// TestTheVenueCardKeepsItsAddress (Phase 20 Task 28a): the address, phone
// and email are saved with the venue's name, kept clean (the address a line
// to a line, the blank ones gone), and read back on the card; each refused
// under its own field with nothing of the card saved; a card that does not
// name them leaves them alone; empty clears each. The generic write keeps
// and refuses them the same way.
func TestTheVenueCardKeepsItsAddress(t *testing.T) {
	s, _ := newService(t)
	ctx := context.Background()
	text := func(s string) *string { return &s }
	read := func() Venue {
		t.Helper()
		o, err := s.Read(ctx, 1)
		if err != nil {
			t.Fatal(err)
		}
		return o.Venue
	}

	err := s.UpdateDetails(ctx, 1, Details{
		Name: "Blue Door", Timezone: "Asia/Kolkata",
		Address: text("  12, 100 Feet  Road\r\n\r\nIndiranagar\r\nBengaluru 560038\r\n"),
		Phone:   text(" +91 80  4123 4567 "), Email: text(" hello@bluedoor.in "),
	})
	if err != nil {
		t.Fatal(err)
	}
	want := Venue{
		Name: "Blue Door", Currency: "INR", Timezone: "Asia/Kolkata", LegalName: read().LegalName,
		Address: "12, 100 Feet Road\nIndiranagar\nBengaluru 560038", Phone: "+91 80 4123 4567", Email: "hello@bluedoor.in",
	}
	if got := read(); got != want {
		t.Fatalf("saved %+v, want %+v", got, want)
	}

	refused := []struct {
		name, field, says string
		d                 Details
	}{
		{"four lines", "address", "3 lines", Details{Address: text("a\nb\nc\nd")}},
		{"a line too long", "address", "line 2 of the address to 48", Details{Address: text("12, 100 Feet Road\n" + strings.Repeat("x", 49))}},
		{"a line the printer cannot print", "address", "Line 1 of the address has “१”", Details{Address: text("१२ १०० फ़ीट रोड")}},
		{"a byte order mark, which is no space", "address", "Line 1 of the address has a character,", Details{Address: text(string(rune(0xfeff)) + "12, MG Road")}},
		{"two phone numbers", "phone", "one phone number", Details{Phone: text("080 4123 4567 / 98450 12345")}},
		{"a phone of letters", "phone", "one phone number", Details{Phone: text("call us")}},
		{"an email without a domain", "email", "not an email address", Details{Email: text("hello@bluedoor")}},
		{"an email too long", "email", "80 characters", Details{Email: text(strings.Repeat("a", 70) + "@bluedoor.in")}},
	}
	for _, c := range refused {
		t.Run(c.name, func(t *testing.T) {
			c.d.Name, c.d.Timezone = "Green Door", "Asia/Kolkata"
			err := s.UpdateDetails(ctx, 1, c.d)
			var inv *Invalid
			if !errors.As(err, &inv) || inv.Field != c.field || !strings.Contains(inv.Message, c.says) {
				t.Fatalf("refused with %v, want %s saying %q", err, c.field, c.says)
			}
			if got := read(); got != want {
				t.Fatalf("a refused card saved part of itself: %+v", got)
			}
		})
	}

	if err := s.UpdateDetails(ctx, 1, Details{Name: "Blue Door", Timezone: "Asia/Kolkata"}); err != nil {
		t.Fatal(err)
	}
	if got := read(); got != want {
		t.Fatalf("a card that did not name them changed them: %+v", got)
	}

	if err := s.UpdateDetails(ctx, 1, Details{Name: "Blue Door", Timezone: "Asia/Kolkata", Address: text(" \n "), Phone: text(""), Email: text("")}); err != nil {
		t.Fatal(err)
	}
	o, err := s.Read(ctx, 1)
	if err != nil {
		t.Fatal(err)
	}
	if o.Venue.Address != "" || o.Venue.Phone != "" || o.Venue.Email != "" {
		t.Fatalf("after clearing: %+v", o.Venue)
	}
	for _, e := range o.Entries {
		if (e.Key == svcorder.SettingAddress || e.Key == svcorder.SettingPhone || e.Key == svcorder.SettingEmail) && e.Set {
			t.Errorf("%s is still set after clearing", e.Key)
		}
	}

	if err := s.Set(ctx, 1, map[string]string{svcorder.SettingAddress: "12, MG Road\r\n\r\nBengaluru", svcorder.SettingPhone: "080  4123 4567"}); err != nil {
		t.Fatal(err)
	}
	if got := read(); got.Address != "12, MG Road\nBengaluru" || got.Phone != "080 4123 4567" {
		t.Fatalf("the generic write kept %q and %q, want them clean", got.Address, got.Phone)
	}
	err = s.Set(ctx, 1, map[string]string{svcorder.SettingEmail: "not an address"})
	var inv *Invalid
	if !errors.As(err, &inv) || inv.Field != svcorder.SettingEmail {
		t.Fatalf("the generic write took a bad email: %v", err)
	}
}

// TestThePreviewPrintsTheAddress: the sample receipt is laid out under the
// venue as a real invoice would name it, where it is and how it is reached
// included, under its name and above its GSTIN.
func TestThePreviewPrintsTheAddress(t *testing.T) {
	s, _ := newService(t)
	ctx := context.Background()
	text := func(s string) *string { return &s }
	if err := s.UpdateDetails(ctx, 1, Details{
		Name: "Cafe", LegalName: "Cafe Pvt Ltd", Timezone: "Asia/Kolkata",
		Address: text("12, 100 Feet Road\nBengaluru 560038"), Phone: text("080 4123 4567"), Email: text("hello@cafe.in"),
	}); err != nil {
		t.Fatal(err)
	}
	for _, mm := range []int{80, 58} {
		p, err := s.PreviewReceipt(ctx, 1, ReceiptInput{}, PreviewOptions{PaperMM: mm})
		if err != nil {
			t.Fatal(err)
		}
		want := "Cafe\n12, 100 Feet Road\nBengaluru 560038\nPhone 080 4123 4567\nhello@cafe.in\nGSTIN 29ABCDE1234F1Z5\n"
		if text := previewText(p); !strings.Contains(text, want) {
			t.Errorf("%dmm: the address is not under the name and above the GSTIN:\n%s", mm, text)
		}
	}
}
