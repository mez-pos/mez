package escpos

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/mez-pos/mez/internal/domain/order"
	"github.com/mez-pos/mez/internal/domain/tax"
)

// TestTheAddressOnEveryDocument (Phase 20 Task 28a): where the venue is and
// how it is reached print under its names and above its registration, the
// address a line to a line, then the phone, then the email, on an invoice,
// its duplicate, the bill before payment and a credit note, at 48, 42 and
// 32 columns. It is not tax's: a venue under no tax prints it too.
func TestTheAddressOnEveryDocument(t *testing.T) {
	contact := func(s order.InvoiceSeller) order.InvoiceSeller {
		s.Address = []string{"12, 100 Feet Road", "Indiranagar", "Bengaluru 560038"}
		s.Phone, s.Email = "+91 80 4123 4567", "hello@fch.in"
		return s
	}
	with := func(r Receipt) Receipt {
		r.Prices.Seller = contact(r.Prices.Seller)
		return r
	}
	invoice := with(receipt())
	duplicate := with(receipt())
	duplicate.Copy = true
	bill := with(receipt())
	bill.InvoiceNo, bill.Tenders = "", nil
	untaxed := with(receipt())
	untaxed.Prices.Seller.TaxProfile, untaxed.Prices.Seller.Registration, untaxed.Taxes = tax.CodeNone, "", nil

	docs := map[string]func(Paper) ([]byte, error){
		"invoice": invoice.Layout, "duplicate": duplicate.Layout, "bill": bill.Layout, "under no tax": untaxed.Layout,
		"credit note": func(p Paper) ([]byte, error) {
			c := creditNote()
			c.Seller = contact(c.Seller)
			return c.Layout(p)
		},
	}
	want := []string{"Filter Coffee House", "12, 100 Feet Road", "Indiranagar", "Bengaluru 560038", "Phone +91 80 4123 4567", "hello@fch.in"}
	for name, layout := range docs {
		for _, paper := range []Paper{Paper80, Paper80x42, Paper58} {
			t.Run(fmt.Sprintf("%s at %d columns", name, paper.Columns), func(t *testing.T) {
				data, err := layout(paper)
				if err != nil {
					t.Fatal(err)
				}
				p := decode(t, data)
				p.fits(t, paper)
				at := lineIndex(p, want[0])
				if at < 0 || at+len(want) > len(p.lines) {
					t.Fatalf("no %q to read the address under:\n%s", want[0], p.text())
				}
				var got []string
				for _, l := range p.lines[at : at+len(want)] {
					got = append(got, l.text)
				}
				if !slices.Equal(got, want) {
					t.Errorf("under the names: %q, want %q:\n%s", got, want, p.text())
				}
				next := p.lines[at+len(want)].text
				if name != "under no tax" && next != "GSTIN 29ABCDE1234F1ZW" {
					t.Errorf("the registration is not under the email: %q follows it:\n%s", next, p.text())
				}
				if n := strings.Count(p.text(), "Indiranagar"); n != 1 {
					t.Errorf("the address printed %d times, want once:\n%s", n, p.text())
				}
			})
		}
	}
}

// TestALongAddressLineWraps: a line of 48, as the setting allows, wraps
// under itself at 32 columns, and so does a long email; nothing runs off the
// paper and nothing is lost.
func TestALongAddressLineWraps(t *testing.T) {
	r := receipt()
	r.Prices.Seller.Address = []string{"Ground floor, Sobha Ivory, 10 Wood Street Ashok"}
	r.Prices.Seller.Email = "reservations.and.events@filtercoffeehouse.example.in"
	for _, paper := range []Paper{Paper80, Paper80x42, Paper58} {
		data, err := r.Layout(paper)
		if err != nil {
			t.Fatal(err)
		}
		p := decode(t, data)
		p.fits(t, paper)
		text := strings.Join(strings.Fields(p.text()), " ")
		for _, part := range []string{"Ground floor, Sobha Ivory, 10 Wood Street Ashok"} {
			if !strings.Contains(text, part) {
				t.Errorf("%d columns: %q is not all there:\n%s", paper.Columns, part, p.text())
			}
		}
		if !strings.Contains(strings.ReplaceAll(p.text(), "\n", ""), r.Prices.Seller.Email) {
			t.Errorf("%d columns: the email is not all there:\n%s", paper.Columns, p.text())
		}
	}
}

// TestNoContactWithoutOne: a venue that has given none prints no "Phone"
// and no empty lines where an address would be.
func TestNoContactWithoutOne(t *testing.T) {
	for name, layout := range map[string]func(Paper) ([]byte, error){
		"invoice": receipt().Layout, "credit note": creditNote().Layout,
	} {
		data, err := layout(Paper80)
		if err != nil {
			t.Fatal(err)
		}
		p := decode(t, data)
		if strings.Contains(p.text(), "Phone") {
			t.Errorf("%s with no phone prints a label:\n%s", name, p.text())
		}
		at := lineIndex(p, "Filter Coffee House")
		if at < 0 || p.lines[at+1].text != "GSTIN 29ABCDE1234F1ZW" {
			t.Errorf("%s: the registration is not straight under the name:\n%s", name, p.text())
		}
	}
}
