package escpos

import (
	"fmt"
	"strings"
	"testing"

	"github.com/mez-pos/mez/internal/domain/tax"
)

// TestFSSAIOnEveryDocument (Phase 19 Task 15a): the venue's food licence
// number prints on the line under its registration on an invoice, its
// duplicate, the bill before payment and a credit note, at either width. It
// is not tax's: a venue under no tax prints it too, under its name.
func TestFSSAIOnEveryDocument(t *testing.T) {
	const want = "FSSAI 11223344556677"
	withFSSAI := func(r Receipt) Receipt {
		r.Prices.Seller.FSSAI = "11223344556677"
		return r
	}
	invoice := withFSSAI(receipt())
	duplicate := withFSSAI(receipt())
	duplicate.Copy = true
	bill := withFSSAI(receipt())
	bill.InvoiceNo, bill.Tenders = "", nil
	untaxed := withFSSAI(receipt())
	untaxed.Prices.Seller.TaxProfile, untaxed.Prices.Seller.Registration, untaxed.Taxes = tax.CodeNone, "", nil

	docs := map[string]func(Paper) ([]byte, error){
		"invoice": invoice.Layout, "duplicate": duplicate.Layout, "bill": bill.Layout, "under no tax": untaxed.Layout,
		"credit note": func(p Paper) ([]byte, error) {
			c := creditNote()
			c.Seller.FSSAI = "11223344556677"
			return c.Layout(p)
		},
	}
	for name, layout := range docs {
		for _, paper := range []Paper{Paper80, Paper58} {
			t.Run(fmt.Sprintf("%s at %d columns", name, paper.Columns), func(t *testing.T) {
				data, err := layout(paper)
				if err != nil {
					t.Fatal(err)
				}
				p := decode(t, data)
				p.fits(t, paper)
				above := "GSTIN 29ABCDE1234F1ZW"
				if name == "under no tax" {
					above = "Filter Coffee House"
				}
				at := lineIndex(p, want)
				if at < 1 || p.lines[at-1].text != above {
					t.Errorf("%q is not on the line under %q:\n%s", want, above, p.text())
				}
				if n := strings.Count(p.text(), "FSSAI"); n != 1 {
					t.Errorf("the number printed %d times, want once:\n%s", n, p.text())
				}
			})
		}
	}
}

// TestNoFSSAIWithoutANumber: a venue that has given none prints no label.
func TestNoFSSAIWithoutANumber(t *testing.T) {
	for name, layout := range map[string]func(Paper) ([]byte, error){
		"invoice": receipt().Layout, "credit note": creditNote().Layout,
	} {
		data, err := layout(Paper80)
		if err != nil {
			t.Fatal(err)
		}
		if p := decode(t, data); strings.Contains(p.text(), "FSSAI") {
			t.Errorf("%s with no number prints a label:\n%s", name, p.text())
		}
	}
}

// lineIndex is the first line that reads s in full, or -1.
func lineIndex(p printed, s string) int {
	for i, l := range p.lines {
		if l.text == s {
			return i
		}
	}
	return -1
}
