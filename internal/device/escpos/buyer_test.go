package escpos

import (
	"slices"
	"strings"
	"testing"

	"github.com/mez-pos/mez/internal/domain/order"
	"github.com/mez-pos/mez/internal/domain/tax"
)

// Who a document is to, on its paper (Phase 20 Task 36c1, ADR-633, 6):
// "Billed to" and the name, the registration on a line of its own under
// its profile's word, then the address, under the number, the place of
// supply and the order, on the receipt, the bill before payment and the
// credit note, at every width a cafe's printer prints.

var everyPaper = []Paper{Paper80, Paper80x42, Paper58}

func acme() *order.Buyer {
	return &order.Buyer{Name: "Acme Foods Pvt Ltd", Registration: "27AAACB1234C1ZF", Address: []string{"14 MG Road", "Pune 411001"}}
}

// lineOf is where the first line that is exactly want, or starts with it
// when prefix is set, sits on the page; -1 where there is none.
func (p printed) lineOf(want string, prefix bool) int {
	return slices.IndexFunc(p.lines, func(l printedLine) bool {
		if prefix {
			return strings.HasPrefix(l.text, want)
		}
		return l.text == want
	})
}

// between fails the test unless the lines named are on the page, each a
// line of its own, in the order given.
func (p printed) inOrder(t *testing.T, lines ...string) {
	t.Helper()
	last := -1
	for _, want := range lines {
		at := p.lineOf(want, false)
		if at < 0 {
			t.Fatalf("no line %q in:\n%s", want, p.text())
		}
		if at <= last {
			t.Errorf("%q is at line %d, before the line it should follow (%d), in:\n%s", want, at, last, p.text())
		}
		last = at
	}
}

func laid(t *testing.T, layout func(Paper) ([]byte, error), paper Paper) printed {
	t.Helper()
	data, err := layout(paper)
	if err != nil {
		t.Fatal(err)
	}
	p := decode(t, data)
	p.fits(t, paper)
	return p
}

func TestAReceiptNamesItsBuyer(t *testing.T) {
	for _, paper := range everyPaper {
		r := receipt()
		r.Prices.Buyer = acme()
		p := laid(t, r.Layout, paper)
		// Under the number, the place of supply and the order, and above
		// what was sold; the number never shares its line.
		p.inOrder(t, "TAX INVOICE", "Place of supply  29", "Table 4  ord_7K2M9Q4X",
			"Billed to Acme Foods Pvt Ltd", "GSTIN 27AAACB1234C1ZF", "14 MG Road", "Pune 411001", rule('-', paper.Columns))
		if items := p.lineOf("Qty Item", true); items < p.lineOf("Pune 411001", false) {
			t.Errorf("%d columns: the buyer is below the items' heading:\n%s", paper.Columns, p.text())
		}
		// A copy is of the same document: the buyer with it.
		r.Copy = true
		laid(t, r.Layout, paper).inOrder(t, "TAX INVOICE - DUPLICATE", "Billed to Acme Foods Pvt Ltd", "GSTIN 27AAACB1234C1ZF", "14 MG Road", "Pune 411001")
	}
}

func TestABillBeforePaymentNamesItsBuyer(t *testing.T) {
	for _, paper := range everyPaper {
		r := receipt()
		r.InvoiceNo, r.Prices.Buyer = "", acme()
		// The bill is where the buyer is checked, while it can be put right.
		laid(t, r.Layout, paper).inOrder(t, "BILL - NOT A TAX INVOICE", "Billed to Acme Foods Pvt Ltd", "GSTIN 27AAACB1234C1ZF", "14 MG Road", "Pune 411001")
	}
}

func TestACreditNoteNamesItsBuyer(t *testing.T) {
	for _, paper := range everyPaper {
		c := creditNote()
		c.Buyer = acme()
		p := laid(t, c.Layout, paper)
		p.inOrder(t, "CREDIT NOTE", "Against invoice INV/26-27/000042", "Billed to Acme Foods Pvt Ltd", "GSTIN 27AAACB1234C1ZF",
			"14 MG Road", "Pune 411001", "Reason: one dosa was cold")
	}
}

// The block is to be read and checked, not announced: plain type at the
// normal size, on a receipt and a credit note alike, and no line of it
// empty.
func TestTheBuyerIsInPlainType(t *testing.T) {
	plain := func(t *testing.T, p printed, paper Paper) {
		t.Helper()
		from, to := p.lineOf("Billed to ", true), p.lineOf("Pune 411001", false)
		if from < 0 || to < from {
			t.Fatalf("%d columns: the block runs from %d to %d:\n%s", paper.Columns, from, to, p.text())
		}
		for _, l := range p.lines[from : to+1] {
			if l.bold || l.width != 1 || l.font != FontA || l.text == "" {
				t.Errorf("%d columns: %q is bold %v, width %d, font %d", paper.Columns, l.text, l.bold, l.width, l.font)
			}
		}
	}
	for _, paper := range everyPaper {
		r := receipt()
		r.Prices.Buyer = acme()
		plain(t, laid(t, r.Layout, paper), paper)
		c := creditNote()
		c.Buyer = acme()
		plain(t, laid(t, c.Layout, paper), paper)
	}
}

// Names the line cannot simply hold: one whose printed form is longer than
// what was typed (a rupee sign prints as "Rs."), and one word longer than
// the paper, which is cut where the line ends and loses nothing.
func TestANameThatDoesNotFitItsLine(t *testing.T) {
	for _, paper := range everyPaper {
		for name, typed := range map[string]string{
			"a name that grows when printed": strings.Repeat("₹", 25) + " Traders",
			"one word longer than the paper": strings.Repeat("A", order.MaxBuyerNameChars),
		} {
			r := receipt()
			r.Prices.Buyer = &order.Buyer{Name: typed, Registration: "27AAACB1234C1ZF"}
			p := laid(t, r.Layout, paper) // every line within the paper
			from, to := p.lineOf("Billed to", true), p.lineOf("GSTIN 27AAACB1234C1ZF", false)
			if from < 0 || to <= from {
				t.Fatalf("%s at %d columns: the name at %d, the number at %d:\n%s", name, paper.Columns, from, to, p.text())
			}
			var got string
			for _, l := range p.lines[from:to] {
				if l.text == "" {
					t.Errorf("%s at %d columns: an empty line in the name", name, paper.Columns)
				}
				got += l.text
			}
			// Nothing of it lost, whatever the lines were cut at.
			want := strings.ReplaceAll("Billed to "+Printable(typed), " ", "")
			if strings.ReplaceAll(got, " ", "") != want {
				t.Errorf("%s at %d columns: printed %q, want the letters of %q", name, paper.Columns, got, want)
			}
		}
	}
}

// A document to nobody named prints as it always did: not a line more.
func TestAPaperToNobodyIsAsItWas(t *testing.T) {
	for _, paper := range everyPaper {
		for name, layout := range map[string]func(Paper) ([]byte, error){
			"receipt": receipt().Layout, "credit note": creditNote().Layout,
			"bill":      func(p Paper) ([]byte, error) { r := receipt(); r.InvoiceNo = ""; return r.Layout(p) },
			"duplicate": func(p Paper) ([]byte, error) { r := receipt(); r.Copy = true; return r.Layout(p) },
		} {
			p := laid(t, layout, paper)
			if at := p.lineOf("Billed to", true); at >= 0 {
				t.Errorf("%s at %d columns: %q with no buyer", name, paper.Columns, p.lines[at].text)
			}
			// The one GSTIN on it is the seller's.
			if n := strings.Count(p.text(), "GSTIN "); n != 1 {
				t.Errorf("%s at %d columns: %d GSTINs, want the seller's alone:\n%s", name, paper.Columns, n, p.text())
			}
		}
	}
}

func TestABuyerOnPaper(t *testing.T) {
	long := "Shree Venkateshwara Hospitality and Catering Services International Private Limited, Bengaluru"
	tests := []struct {
		name    string
		profile string
		buyer   order.Buyer
		want    []string // lines of their own, in order
		never   []string // nowhere on the page
	}{
		{"a name alone", tax.CodeGST, order.Buyer{Name: "Priya Nair"}, []string{"Billed to Priya Nair"}, []string{"GSTIN 27"}},
		{"a name and an address", tax.CodeGST, order.Buyer{Name: "Priya Nair", Address: []string{"3 Church Street"}},
			[]string{"Billed to Priya Nair", "3 Church Street"}, []string{"GSTIN 27"}},
		{"a registered buyer with no address", tax.CodeGST, order.Buyer{Name: "Acme Foods Pvt Ltd", Registration: "27AAACB1234C1ZF"},
			[]string{"Billed to Acme Foods Pvt Ltd", "GSTIN 27AAACB1234C1ZF"}, nil},
		{"on a bill of supply", tax.CodeGSTComposition, *acme(),
			[]string{"BILL OF SUPPLY", "Billed to Acme Foods Pvt Ltd", "GSTIN 27AAACB1234C1ZF", "14 MG Road", "Pune 411001"}, []string{"TAX INVOICE"}},
		{"under VAT", tax.CodeVAT, order.Buyer{Name: "Acme Ltd", Registration: "GB123456789", Address: []string{"1 High Street", "Leeds LS1 4AP"}},
			[]string{"Billed to Acme Ltd", "VAT No. GB123456789", "1 High Street", "Leeds LS1 4AP"}, []string{"GSTIN GB"}},
		{"where nothing is taxed", tax.CodeNone, order.Buyer{Name: "Acme Inc", Address: []string{"1 Main St"}},
			[]string{"Billed to Acme Inc", "1 Main St"}, []string{"GSTIN 27", "VAT No. "}},
		// Accents print as their plain letters, as a dish's name does.
		{"a name with accents", tax.CodeGST, order.Buyer{Name: "Café Müller & Søn"}, []string{"Billed to Cafe Muller & Son"}, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			for _, paper := range everyPaper {
				r := receipt()
				r.Prices.Seller.TaxProfile, r.Prices.Buyer = tt.profile, &tt.buyer
				p := laid(t, r.Layout, paper)
				p.inOrder(t, tt.want...)
				for _, never := range tt.never {
					if strings.Contains(p.text(), never) {
						t.Errorf("%d columns: %q on the page:\n%s", paper.Columns, never, p.text())
					}
				}
			}
		})
	}

	t.Run("a name longer than the line", func(t *testing.T) {
		for _, paper := range everyPaper {
			r := receipt()
			r.Prices.Buyer = &order.Buyer{Name: long, Registration: "27AAACB1234C1ZF", Address: []string{strings.Repeat("9", order.MaxAddressLineChars)}}
			p := laid(t, r.Layout, paper)
			from, to := p.lineOf("Billed to ", true), p.lineOf("GSTIN 27AAACB1234C1ZF", false)
			if from < 0 || to <= from {
				t.Fatalf("%d columns: the name at %d, the number at %d:\n%s", paper.Columns, from, to, p.text())
			}
			// Wrapped at its spaces, nothing lost, and the number whole
			// on its own line after it.
			var name []string
			for _, l := range p.lines[from:to] {
				name = append(name, l.text)
			}
			if got := strings.Join(name, " "); got != "Billed to "+long {
				t.Errorf("%d columns: the name printed as %q", paper.Columns, got)
			}
			// An address line of the longest kept wraps, where the paper
			// is narrower than it, and loses nothing either.
			var digits int
			for _, l := range p.lines[to+1:] {
				if strings.Trim(l.text, "9") != "" {
					break
				}
				digits += len(l.text)
			}
			if digits != order.MaxAddressLineChars {
				t.Errorf("%d columns: %d of the address's %d characters printed", paper.Columns, digits, order.MaxAddressLineChars)
			}
		}
	})

	// A name in a script the printer has no letters for (ADR-634, Cost):
	// each of its characters is a "?", never a byte the printer would read
	// as a command, and the number under it still says who the buyer is.
	t.Run("a name the printer has no letters for", func(t *testing.T) {
		for _, paper := range everyPaper {
			r := receipt()
			r.Prices.Buyer = &order.Buyer{Name: "कैफ़े मुंबई", Registration: "27AAACB1234C1ZF"}
			p := laid(t, r.Layout, paper)
			at := p.lineOf("Billed to ", true)
			if at < 0 || strings.Trim(strings.TrimPrefix(p.lines[at].text, "Billed to "), "? ") != "" {
				t.Fatalf("%d columns: the name printed as %q", paper.Columns, p.text())
			}
			p.inOrder(t, p.lines[at].text, "GSTIN 27AAACB1234C1ZF")
			for _, l := range p.lines {
				for i := 0; i < len(l.text); i++ {
					if l.text[i] < 0x20 || l.text[i] > 0x7E {
						t.Fatalf("%d columns: byte %#x in %q", paper.Columns, l.text[i], l.text)
					}
				}
			}
		}
	})
}

// The paper's word for a registration is the tax package's, for every
// profile that has one for a buyer: one word, wherever it is read.
func TestThePapersWordForARegistrationIsTheTaxPackages(t *testing.T) {
	for _, code := range []string{tax.CodeGST, tax.CodeGSTComposition, tax.CodeVAT} {
		if got, want := registrationLabel(code), tax.BuyerRegistrationLabel(code); got != want || want == "" {
			t.Errorf("under %s the paper says %q and the tax package %q", code, got, want)
		}
	}
}
