package escpos

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/mez-pos/mez/internal/domain/money"
	"github.com/mez-pos/mez/internal/domain/order"
	"github.com/mez-pos/mez/internal/domain/tax"
)

// printed is a byte stream as paper: its lines of text, each with the width
// multiplier it was printed at, and markers for what is not text.
type printed struct {
	lines []printedLine
	cuts  []string // "partial" or "full"
	kicks int
	codes []string // "barcode:DATA", "qr:DATA"
}

type printedLine struct {
	text  string
	width int // character width multiplier
	bold  bool
	font  Font
}

// decode replays a stream the way a printer would (Replay), failing the test
// on a command the package does not know it sent. A barcode is a code, not a
// line of text, so it is left out of the lines.
func decode(t *testing.T, data []byte) printed {
	t.Helper()
	page, err := Replay(data)
	if err != nil {
		t.Fatal(err)
	}
	p := printed{cuts: page.Cuts, kicks: page.Kicks, codes: page.Codes}
	for _, l := range page.Lines {
		if !l.Barcode && !l.QR && l.Image == nil {
			p.lines = append(p.lines, printedLine{l.Text, l.Width, l.Bold, l.Font})
		}
	}
	return p
}

// fits fails the test for any line wider than the paper at its size, in
// its font: Font B holds more to a line than Font A.
func (p printed) fits(t *testing.T, paper Paper) {
	t.Helper()
	for _, l := range p.lines {
		room := paper.Columns
		if l.font == FontB {
			room = paper.FontBColumns
		}
		if len(l.text)*l.width > room {
			t.Errorf("%q is %d columns at width %d in font %d, over %d", l.text, len(l.text), l.width, l.font, room)
		}
	}
}

func (p printed) text() string {
	var b strings.Builder
	for _, l := range p.lines {
		b.WriteString(l.text + "\n")
	}
	return b.String()
}

func (p printed) has(t *testing.T, want ...string) {
	t.Helper()
	all := p.text()
	for _, w := range want {
		if !strings.Contains(all, w) {
			t.Errorf("no %q in:\n%s", w, all)
		}
	}
}

func inr(minor int64) money.Amount { return money.Amount{Minor: minor, Currency: "INR"} }

var issued = time.Date(2026, 9, 25, 13, 5, 0, 0, time.FixedZone("IST", 5*3600+1800))

// receipt is a GST cafe bill: two coffees, one with oat milk and a long
// name, a discount on the second, paid by card with a tip.
func receipt() Receipt {
	return Receipt{
		InvoiceNo: "INV/26-27/000042", IssuedAt: issued, OrderRef: "ord_7K2M9Q4X", Table: 4,
		Prices: order.InvoicePrices{
			Seller: order.InvoiceSeller{Name: "Filter Coffee House", LegalName: "FCH Hospitality LLP", TaxProfile: "gst_in",
				Registration: "29ABCDE1234F1ZW", StateCode: "29"},
			Lines: []order.InvoiceLine{
				{LineID: 2, Name: "Filter coffee", Qty: 2, UnitPrice: inr(6000), HSN: "996331",
					Modifiers: []order.Modifier{{Name: "Oat milk"}, {Name: "Extra hot"}},
					Gross:     inr(12000), Discount: inr(0), Due: inr(12600)},
				{LineID: 3, Name: "Masala dosa with extra chutney and podi on the side", Qty: 1, UnitPrice: inr(1200000),
					HSN: "996331", Gross: inr(1200000), Discount: inr(10000), Due: inr(1249500)},
			},
			Gross: inr(1212000), LineDiscounts: inr(10000), OrderDiscounts: inr(0), Subtotal: inr(1202000),
			Taxable: inr(1202000), Tax: inr(60100), Total: inr(1262100),
		},
		Taxes: []tax.ComponentTotal{{Name: "CGST", Rate: 2500, Amount: inr(30050)}, {Name: "SGST", Rate: 2500, Amount: inr(30050)}},
		Tenders: []order.Tender{
			{Method: order.PaymentCard, Amount: inr(100), Tip: inr(0), Status: order.PaymentStatusVoided},
			{Method: order.PaymentCard, Amount: inr(1262100), Tip: inr(5000), Reference: "AUTH 1234", Status: order.PaymentStatusCaptured},
		},
		Template: Template{Footer: []string{"Thank you. Come back soon!"}},
	}
}

func TestReceipt(t *testing.T) {
	for _, paper := range []Paper{Paper80, Paper80x42, Paper58} {
		t.Run(fmt.Sprintf("%d columns", paper.Columns), func(t *testing.T) {
			data, err := receipt().Layout(paper)
			if err != nil {
				t.Fatal(err)
			}
			p := decode(t, data)
			p.fits(t, paper)
			p.has(t, "FCH Hospitality LLP", "Filter Coffee House", "GSTIN 29ABCDE1234F1ZW", "TAX INVOICE",
				"INV/26-27/000042", "25/09/2026 13:05", "Place of supply  29", "Table 4  ord_7K2M9Q4X",
				"Qty Item", "Rate", "Amount", "  2 Filter coffee", "60.00", "  Oat milk, Extra hot", "  HSN/SAC 996331",
				"    Discount", "-100.00",
				"Taxable value", "CGST 2.5%", "300.50", "TOTAL", "Rs.12,621.00",
				"Paid Card AUTH 1234", "12,621.00", "Tip, apart from the bill", "Thank you. Come back soon!")
			if strings.Contains(p.text(), "DUPLICATE") || strings.Count(p.text(), "Paid Card") != 1 {
				t.Errorf("an original shows DUPLICATE, or the voided tender:\n%s", p.text())
			}
			if len(p.cuts) != 1 || p.cuts[0] != "partial" || p.kicks != 0 {
				t.Errorf("cuts %v, kicks %d: want one partial cut and no drawer", p.cuts, p.kicks)
			}
			if len(p.codes) != 1 || p.codes[0] != "barcode:INV/26-27/000042" {
				t.Errorf("codes = %v", p.codes)
			}
			// Every amount lines up flush right.
			for _, l := range p.lines {
				if strings.HasSuffix(l.text, ".00") && l.width == 1 && len(l.text) != paper.Columns {
					t.Errorf("amount line %q is not flush right", l.text)
				}
			}
		})
	}
}

// TestAReceiptSaysWhichPricesIncludeTax (ADR-685): on a bill that adds tax
// on top, a bottle of water at its MRP says its price includes tax, under
// it, and nothing else does; the paper adds up all the same, taxable value
// and each tax to the total: 76.94 + 6.06 = 83.00.
func TestAReceiptSaysWhichPricesIncludeTax(t *testing.T) {
	r := receipt()
	r.Prices.Lines = []order.InvoiceLine{
		{LineID: 2, Name: "Cappuccino", Qty: 1, UnitPrice: inr(6000), HSN: "996331", Gross: inr(6000), Discount: inr(0), Tax: inr(300), Due: inr(6300)},
		{LineID: 3, Name: "Water 1l", Qty: 1, UnitPrice: inr(2000), HSN: "2201", Gross: inr(2000), Discount: inr(0), Tax: inr(306), Due: inr(2000), PriceIncludesTax: true},
	}
	r.Prices.Gross, r.Prices.LineDiscounts, r.Prices.Subtotal = inr(8000), inr(0), inr(8000)
	r.Prices.Taxable, r.Prices.Tax, r.Prices.Total = inr(7694), inr(606), inr(8300)
	r.Taxes = []tax.ComponentTotal{
		{Name: "CGST", Rate: 2500, Amount: inr(150)}, {Name: "SGST", Rate: 2500, Amount: inr(150)},
		{Name: "CGST", Rate: 9000, Amount: inr(153)}, {Name: "SGST", Rate: 9000, Amount: inr(153)},
	}
	r.Tenders = []order.Tender{{Method: order.PaymentUPI, Amount: inr(8300), Tip: inr(0), Status: order.PaymentStatusCaptured}}
	for _, paper := range []Paper{Paper80, Paper80x42, Paper58} {
		t.Run(fmt.Sprintf("%d columns", paper.Columns), func(t *testing.T) {
			data, err := r.Layout(paper)
			if err != nil {
				t.Fatal(err)
			}
			p := decode(t, data)
			p.fits(t, paper)
			p.has(t, "Water 1l", "HSN/SAC 2201", "  Price includes tax", "Taxable value", "76.94", "CGST 9%", "1.53", "TOTAL", "Rs.83.00")
			text := p.text()
			if strings.Count(text, "Price includes tax") != 1 {
				t.Errorf("want the water alone marked:\n%s", text)
			}
			// The mark is the water's: under it, after its HSN, before the
			// rule that closes the lines and the totals under it.
			water, mark, totals := strings.Index(text, "HSN/SAC 2201"), strings.Index(text, "Price includes tax"), strings.Index(text, "Taxable value")
			if mark < water || strings.Contains(text[water:mark], "Cappuccino") || totals < mark || !strings.Contains(text[mark:totals], strings.Repeat("-", 10)) {
				t.Errorf("the mark is not under the water, among the lines:\n%s", text)
			}
		})
	}
}

func TestReceiptCopyAndBill(t *testing.T) {
	cp := receipt()
	cp.Copy = true
	data, err := cp.Layout(Paper80)
	if err != nil {
		t.Fatal(err)
	}
	decode(t, data).has(t, "TAX INVOICE - DUPLICATE", "INV/26-27/000042")

	cash := receipt()
	cash.Kick = true
	data, err = cash.Layout(Paper80)
	if err != nil {
		t.Fatal(err)
	}
	if p := decode(t, data); p.kicks != 1 {
		t.Errorf("a cash receipt kicked the drawer %d times", p.kicks)
	}

	bill := receipt()
	bill.InvoiceNo, bill.Tenders = "", nil
	data, err = bill.Layout(Paper80)
	if err != nil {
		t.Fatal(err)
	}
	p := decode(t, data)
	p.has(t, "BILL - NOT A TAX INVOICE", "Pay at the counter to receive your tax invoice.")
	if strings.Contains(p.text(), "No. ") || len(p.codes) != 0 {
		t.Errorf("a bill carries a number or a barcode:\n%s%v", p.text(), p.codes)
	}
	if strings.Contains(p.text(), "Balance due") {
		t.Errorf("a bill with nothing paid prints a balance; its TOTAL is the balance:\n%s", p.text())
	}

	// A part-paid table's bill (ADR-434): what was paid, then what is left.
	for _, paper := range []Paper{Paper80, Paper58} {
		part := receipt()
		part.InvoiceNo = ""
		part.Tenders = []order.Tender{{Method: order.PaymentCash, Amount: inr(500000), Status: order.PaymentStatusCaptured}}
		part.Due = inr(762100)
		data, err = part.Layout(paper)
		if err != nil {
			t.Fatal(err)
		}
		p = decode(t, data)
		p.fits(t, paper)
		p.has(t, "BILL - NOT A TAX INVOICE", "Paid Cash", "5,000.00", "Balance due", "7,621.00")
	}

	// An invoice settles in full: no balance line.
	data, err = receipt().Layout(Paper80)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(decode(t, data).text(), "Balance due") {
		t.Error("an invoice prints a balance due")
	}
}

func TestKitchenTicket(t *testing.T) {
	k := KitchenTicket{
		Station: "Kitchen", OrderRef: "#0142", Table: "T12", Service: "Dine in", Covers: 4, Course: "Dessert", At: issued, By: "Asha",
		Part: 1, Parts: 2,
		Lines: []KitchenLine{
			{Qty: 2, Name: "Masala dosa", Modifiers: []KitchenModifier{
				{Name: "Extra chutney"}, {Name: "No onion", Alert: Removal}, {Name: "Nut allergy", Alert: Allergy},
			}, Note: "well done"},
			{Qty: 12, Name: "Paneer tikka with a very long name that has to wrap"},
		},
		Note: "Birthday table",
	}
	for _, paper := range []Paper{Paper80, Paper80x42, Paper58} {
		data, err := k.Layout(paper)
		if err != nil {
			t.Fatal(err)
		}
		p := decode(t, data)
		p.fits(t, paper)
		p.has(t, "#0142", "13:05", "T12", "DINE IN  4 guests  Asha", "DESSERT",
			" 2  MASALA DOSA", "    + Extra chutney", "    - NO ONION", "    !! NUT ALLERGY", "    NOTE: well done",
			"12  PANEER TIKKA", "ORDER NOTE: Birthday table", "Kitchen  1 of 2", "2 items / 14 pcs")
		if strings.Contains(p.text(), "x Masala") || strings.Contains(p.text(), "covers") {
			t.Errorf("the old face:\n%s", p.text())
		}
		// The number and the time, and where it goes, at double width; the
		// dishes at single width, double height (Task 16a1).
		for _, l := range p.lines {
			trimmed := strings.TrimSpace(l.text)
			switch {
			case strings.HasPrefix(trimmed, "#0142"), trimmed == "T12":
				if l.width != 2 || !l.bold {
					t.Errorf("%q prints at width %d, bold %v; want 2, bold", l.text, l.width, l.bold)
				}
			case strings.Contains(l.text, "MASALA DOSA"):
				if l.width != 1 || !l.bold {
					t.Errorf("%q prints at width %d, bold %v; want 1, bold", l.text, l.width, l.bold)
				}
			case trimmed == "DESSERT":
				// The course, by the name the back office gives it (EK-5, ADR-588).
				if !l.bold {
					t.Errorf("the course prints plain: %q", l.text)
				}
			case trimmed == "+ Extra chutney":
				if l.bold {
					t.Error("a plain choice prints bold")
				}
			case trimmed == "- NO ONION", trimmed == "!! NUT ALLERGY":
				// The paper has no red: a removal is bold, an allergy bold and double height (ADR-445).
				if !l.bold {
					t.Errorf("%q prints plain", l.text)
				}
			}
		}
		// A long name hangs under itself, clear of the quantities.
		for _, l := range p.lines {
			if strings.HasSuffix(l.text, "WRAP") && !strings.HasPrefix(l.text, "    ") {
				t.Errorf("a wrapped dish name does not hang: %q", l.text)
			}
		}
		if strings.Contains(p.text(), ".00") {
			t.Errorf("a kitchen ticket shows a price:\n%s", p.text())
		}
		if len(p.cuts) != 1 || p.cuts[0] != "full" {
			t.Errorf("cuts = %v, want one full cut", p.cuts)
		}
	}

	// An order's first ticket at its station has no mark; a long course
	// name wraps on the narrowest paper (EK-5, ADR-588).
	first := k
	first.Course = ""
	if got := decode(t, must(first.Layout(Paper58))).text(); strings.Contains(got, "DESSERT") || strings.Contains(got, "COURSE") {
		t.Errorf("a first ticket prints a course:\n%s", got)
	}
	long := k
	long.Course = "Something sweet from the counter, after the mains"
	lp := decode(t, must(long.Layout(Paper58)))
	lp.fits(t, Paper58)
	lp.has(t, "SOMETHING SWEET")

	// Where it goes at no table: how it is served, or the counter.
	for _, tt := range []struct{ service, want string }{
		{"Takeaway", "TAKEAWAY"}, {"Delivery", "DELIVERY"}, {"Dine in", "COUNTER"}, {"", "COUNTER"},
	} {
		c := k
		c.Table, c.Service = "", tt.service
		got := decode(t, must(c.Layout(Paper58)))
		got.has(t, tt.want)
		if strings.Contains(got.text(), "DINE IN") {
			t.Errorf("%q at no table repeats how it is served:\n%s", tt.service, got.text())
		}
	}

	// One send to one station has no "1 of 1"; one item, one piece.
	c := k
	c.Parts, c.Part = 1, 1
	c.Lines = []KitchenLine{{Qty: 1, Name: "Filter coffee"}}
	got := decode(t, must(c.Layout(Paper80)))
	got.has(t, "1  FILTER COFFEE", "1 item / 1 pc")
	if strings.Contains(got.text(), "1 of 1") {
		t.Errorf("one station prints 1 of 1:\n%s", got.text())
	}

	c.Reprint = true
	decode(t, must(c.Layout(Paper80))).has(t, "REPRINT", "ALREADY SENT, MAKE IT ONCE", "1  FILTER COFFEE", "1 item / 1 pc")

	// An order from before numbers prints no number (ADR-431), the time
	// alone; with no guests and nobody named, no empty line.
	c.Reprint, c.OrderRef, c.Covers, c.By = false, "", 0, ""
	got = decode(t, must(c.Layout(Paper80)))
	got.has(t, "13:05", "DINE IN")
	if strings.Contains(got.text(), "#") {
		t.Errorf("an order from before numbers prints a number:\n%s", got.text())
	}
	c.Service = ""
	got = decode(t, must(c.Layout(Paper80)))
	if strings.Contains(got.text(), "T12\n\n") {
		t.Errorf("an order with nothing to say under its table prints an empty line:\n%s", got.text())
	}
}

// must is a layout that must not fail.
func must(data []byte, err error) []byte {
	if err != nil {
		panic(err)
	}
	return data
}

func TestZReport(t *testing.T) {
	counted, diff := inr(1195000), inr(-5000)
	z := ZReport{
		Final: true, Number: 118, Venue: "Filter Coffee House", Device: "Counter 1",
		From: issued.Add(-10 * time.Hour), To: issued, By: "Ravi",
		Bills: 212, Gross: inr(4500000), Discounts: inr(50000), Net: inr(4450000), Taxable: inr(4238095),
		Taxes: []ZTax{{Name: "CGST", Amount: inr(105953)}, {Name: "SGST", Amount: inr(105952)}}, Total: inr(4450000),
		Tenders: []ZTender{
			{Method: order.PaymentCash, Count: 80, Amount: inr(1200000)},
			{Method: order.PaymentCard, Count: 60, Amount: inr(1800000)},
			{Method: order.PaymentUPI, Count: 72, Amount: inr(1450000)},
		},
		Tips: inr(62000), Refunds: ZCount{Count: 1, Amount: inr(22000)}, Voids: ZCount{Count: 3, Amount: inr(54000)},
		Comps: ZCount{Count: 2, Amount: inr(12000)}, FirstInvoice: "INV/26-27/001201", LastInvoice: "INV/26-27/001412",
		Invoices: 212, Reprints: 2, CashExpected: inr(1200000), CashCounted: &counted, CashDifference: &diff,
	}
	for _, paper := range []Paper{Paper80, Paper58} {
		data, err := z.Layout(paper)
		if err != nil {
			t.Fatal(err)
		}
		p := decode(t, data)
		p.fits(t, paper)
		p.has(t, "Z-REPORT 118", "Filter Coffee House", "Counter 1", "Ravi", "Bills", "212", "45,000.00", "-500.00",
			"CGST", "44,500.00", "Cash (80)", "Card (60)", "UPI (72)", "Tips, apart from sales", "620.00",
			"Refunds (1)", "Voids (3)", "Comps (2)", "Reprints", "INV/26-27/001201", "INV/26-27/001412",
			"Expected", "12,000.00", "Counted", "11,950.00", "Short", "50.00")
		if text := p.text(); strings.Contains(text, "Difference") || strings.Contains(text, "Orders") {
			t.Errorf("the slip says Difference or Orders, which the screen does not:\n%s", text)
		}
	}

	x := ZReport{Venue: "Filter Coffee House", CashExpected: inr(0)}
	data, err := x.Layout(Paper80)
	if err != nil {
		t.Fatal(err)
	}
	p := decode(t, data)
	p.has(t, "X-REPORT", "Not a close: nothing was reset", "not yet")
	if strings.Contains(p.text(), "First") {
		t.Errorf("no invoices, but a first and last are printed:\n%s", p.text())
	}
}

func TestTestPage(t *testing.T) {
	for _, paper := range []Paper{Paper80, Paper80x42, Paper58} {
		data, err := TestPage(paper, issued, "v1.2.3", DrawerKicked)
		if err != nil {
			t.Fatal(err)
		}
		p := decode(t, data)
		p.fits(t, paper)
		p.has(t, "MEZ", "Printer test", "mez v1.2.3", ruler(paper.Columns), "bold", "double height",
			"Cash drawer: kicked", "Small type (Font")
		// The Font B ruler fills Font B's line, in Font B.
		if at := lineIndex(p, ruler(paper.FontBColumns)); at < 0 || p.lines[at].font != FontB {
			t.Errorf("%d columns: no Font B ruler of %d:\n%s", paper.Columns, paper.FontBColumns, p.text())
		}
		// On 80mm it says which way to change the width; 58mm has one.
		says := strings.Contains(strings.Join(strings.Fields(p.text()), " "), "on the Printers page")
		if says != (paper != Paper58) {
			t.Errorf("%d columns: the advice on the width is there %v", paper.Columns, says)
		}
		if p.kicks != 1 || len(p.cuts) != 1 || len(p.codes) != 2 || p.codes[1] != "qr:"+testQR {
			t.Errorf("kicks %d, cuts %v, codes %v", p.kicks, p.cuts, p.codes)
		}
		// ES-3: the sample is a first invoice's number as a new venue
		// writes one, not the old product's prefix.
		if p.codes[0] != "barcode:INV/26-27/000001" || strings.Contains(p.text(), "NF/") {
			t.Errorf("%d columns: the barcode is %q:\n%s", paper.Columns, p.codes[0], p.text())
		}
		if len(ruler(paper.Columns)) != paper.Columns {
			t.Errorf("ruler is %d wide", len(ruler(paper.Columns)))
		}
	}
}

// TestTestPageDrawer (ES-3): what the page says of the cash drawer, by who
// asked for it. A browser's is not told of a flag it has no way to pass.
func TestTestPageDrawer(t *testing.T) {
	tests := []struct {
		name   string
		drawer TestDrawer
		kicks  int
		says   string
		never  string
	}{
		{"from the back office or the wizard", DrawerLeftShut, 0, "Cash drawer: a test page leaves it shut. It opens when a sale is paid in cash.", "-drawer"},
		{"from the command line, without -drawer", DrawerOnFlag, 0, "Cash drawer: not kicked (add -drawer).", "paid in cash"},
		{"from the command line, with -drawer", DrawerKicked, 1, "Cash drawer: kicked. It should be open.", "-drawer"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			data, err := TestPage(Paper80, issued, "", tt.drawer)
			if err != nil {
				t.Fatal(err)
			}
			p := decode(t, data)
			text := strings.Join(strings.Fields(p.text()), " ")
			if p.kicks != tt.kicks || !strings.Contains(text, tt.says) || strings.Contains(text, tt.never) {
				t.Errorf("kicks %d, want %d; said:\n%s\nwant %q and never %q", p.kicks, tt.kicks, p.text(), tt.says, tt.never)
			}
		})
	}
}

// creditNote is money back on receipt()'s invoice: a dosa in full and part of
// a coffee, refunded in cash.
func creditNote() CreditNote {
	return CreditNote{
		CreditNo: "CN/26-27/000001", AgainstInvoiceNo: "INV/26-27/000042", IssuedAt: issued, OrderRef: "ord_7K2M9Q4X",
		Seller: order.InvoiceSeller{Name: "Filter Coffee House", LegalName: "FCH Hospitality LLP", TaxProfile: "gst_in", Registration: "29ABCDE1234F1ZW", StateCode: "29"},
		Reason: "one dosa was cold",
		Lines: []order.CreditLine{
			{LineID: 2, Name: "Masala dosa", Qty: 1, Taxable: inr(12000), Tax: inr(600), Amount: inr(12600)},
			{LineID: 3, Name: "Filter coffee", Taxable: inr(952), Tax: inr(48), Amount: inr(1000)},
		},
		Taxable: inr(12952), Tax: inr(648), Total: inr(13600),
		Components: []tax.ComponentTotal{{Name: "CGST", Rate: 2500, Taxable: inr(12952), Amount: inr(324)}, {Name: "SGST", Rate: 2500, Taxable: inr(12952), Amount: inr(324)}},
		Refunds:    []CreditRefund{{Method: order.PaymentCash, Amount: inr(13600)}},
		Kick:       true,
	}
}

// TestACreditNoteSaysWhichPricesIncludeTax (ADR-685): a water given back at
// its MRP says its price held its tax, under it, as its invoice did; the
// note adds up from its taxable value all the same.
func TestACreditNoteSaysWhichPricesIncludeTax(t *testing.T) {
	c := creditNote()
	c.Lines = []order.CreditLine{
		{LineID: 3, Name: "Water 1l", Qty: 1, Taxable: inr(1696), Tax: inr(304), Amount: inr(2000), PriceIncludesTax: true},
		{LineID: 2, Name: "Cappuccino", Qty: 1, Taxable: inr(6000), Tax: inr(300), Amount: inr(6300)},
	}
	c.Taxable, c.Tax, c.Total = inr(7696), inr(604), inr(8300)
	c.Components = []tax.ComponentTotal{
		{Name: "CGST", Rate: 9000, Taxable: inr(1696), Amount: inr(152)}, {Name: "SGST", Rate: 9000, Taxable: inr(1696), Amount: inr(152)},
		{Name: "CGST", Rate: 2500, Taxable: inr(6000), Amount: inr(150)}, {Name: "SGST", Rate: 2500, Taxable: inr(6000), Amount: inr(150)},
	}
	c.Refunds = []CreditRefund{{Method: order.PaymentCash, Amount: inr(8300)}}
	for _, paper := range []Paper{Paper80, Paper80x42, Paper58} {
		data, err := c.Layout(paper)
		if err != nil {
			t.Fatal(err)
		}
		p := decode(t, data)
		p.fits(t, paper)
		p.has(t, "Water 1l", "  Price includes tax", "Taxable value", "76.96")
		text := p.text()
		water, mark, coffee := strings.Index(text, "Water 1l"), strings.Index(text, "Price includes tax"), strings.Index(text, "Cappuccino")
		if strings.Count(text, "Price includes tax") != 1 || mark < water || mark > coffee {
			t.Errorf("%d columns: want the water alone marked, under it:\n%s", paper.Columns, text)
		}
	}
}

// TestACreditNoteBooksTheRoundOffBack (ADR-695): the whole of a bill paid
// as 135.80 for 136.00 credited, the note prints its round-off as the
// invoice did, then the CREDIT as refunded, and the paper adds up to the
// refund under it. A note that books none prints no such line.
func TestACreditNoteBooksTheRoundOffBack(t *testing.T) {
	c := creditNote()
	c.RoundOff = inr(-20)
	c.Refunds = []CreditRefund{{Method: order.PaymentCash, Amount: inr(13580)}}
	for _, paper := range []Paper{Paper80, Paper80x42, Paper58} {
		data, err := c.Layout(paper)
		if err != nil {
			t.Fatal(err)
		}
		p := decode(t, data)
		p.fits(t, paper)
		p.has(t, "Round off", "-0.20", "CREDIT", "Rs.135.80", "Refunded to Cash", "135.80")
		text := p.text()
		sgst, roundOff, credit := strings.Index(text, "SGST"), strings.Index(text, "Round off"), strings.LastIndex(text, "CREDIT")
		if strings.Contains(text, "136.00") || sgst >= roundOff || roundOff >= credit {
			t.Errorf("%d columns: want the tax, the round-off, then the CREDIT as refunded and no 136.00:\n%s", paper.Columns, text)
		}
	}
	plain, err := creditNote().Layout(Paper80)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(decode(t, plain).text(), "Round off") {
		t.Error("a note that books no round-off prints a Round off line")
	}
}

func TestCreditNote(t *testing.T) {
	c := creditNote()
	for _, paper := range []Paper{Paper80, Paper80x42, Paper58} {
		data, err := c.Layout(paper)
		if err != nil {
			t.Fatal(err)
		}
		p := decode(t, data)
		p.fits(t, paper)
		p.has(t, "CREDIT NOTE", "CN/26-27/000001", "Against invoice INV/26-27/000042", "GSTIN 29ABCDE1234F1ZW",
			"Reason: one dosa was cold", "Qty Item", "Amount", "  1 Masala dosa", "126.00", "    Filter coffee (part)", "10.00",
			"Taxable value", "CGST 2.5%", "3.24", "CREDIT", "Rs.136.00", "Refunded to Cash")
		if p.kicks != 1 || len(p.cuts) != 1 || len(p.codes) != 1 || p.codes[0] != "barcode:CN/26-27/000001" {
			t.Errorf("kicks %d, cuts %v, codes %v", p.kicks, p.cuts, p.codes)
		}
	}
}

func TestZReportPhase09Sections(t *testing.T) {
	float, net, counted, diff, paid := inr(200000), inr(61080), inr(252000), inr(-950), inr(5000)
	z := ZReport{
		Final: true, Copy: true, Number: 3, Corrects: 1, Reason: "The cakes were filed under coffee",
		Venue: "Filter Coffee House", Device: "Counter 1", TradingDay: "2026-09-28", By: "Priya",
		Bills: 3, Gross: inr(79000), Discounts: inr(3500), Discounted: ZCount{Count: 2, Amount: inr(3500)},
		Taxable: inr(75500), Total: inr(81030), NetOfCredits: &net,
		Taxes:       []ZTax{{Name: "CGST 2.5%", Amount: inr(1075)}, {Name: "CGST 9%", Amount: inr(1215)}},
		Categories:  []ZLine{{Name: "Coffee", Count: 5, Amount: inr(65100)}, {Name: "Cakes", Count: 1, Amount: inr(15930)}},
		Channels:    []ZLine{{Name: "Counter", Count: 2, Amount: inr(41130)}},
		Staff:       []ZLine{{Name: "Ravi", Count: 2, Amount: inr(41130)}},
		CreditNotes: ZCount{Count: 1, Amount: inr(19950)}, Removed: ZCount{Count: 1, Amount: inr(12000)},
		Unbalanced: &paid, CashFloat: &float, CashIn: inr(0), CashOut: inr(12050), CashTaken: inr(28530),
		CashExpected: inr(252950), CashCounted: &counted, CashDifference: &diff, CashReason: "Change given twice to table 4",
	}
	for _, paper := range []Paper{Paper80, Paper58} {
		data, err := z.Layout(paper)
		if err != nil {
			t.Fatal(err)
		}
		p := decode(t, data)
		p.fits(t, paper)
		p.has(t, "Z-REPORT 3", "COPY", "CORRECTS Z-REPORT 1", "The cakes were", "Trading day", "2026-09-28",
			"Discounts (2)", "CGST 2.5%", "CGST 9%", "Less credit notes", "-199.50", "Net sales", "610.80",
			"BY CATEGORY", "Coffee (5)", "651.00", "Cakes (1)", "BY CHANNEL", "Counter (2)", "BY STAFF", "Ravi (2)",
			"Payments less sales", "50.00", "Credit notes (1)", "Removed in error (1)",
			"Float", "2,000.00", "Cash out", "-120.50", "Cash taken", "285.30", "Expected", "2,529.50",
			"Short", "9.50", "Why: Change given twice")
	}
}

// TestZReportBalanceParts (EC-6, ADR-549): where payments and sales
// differ, a line for each part not zero, on both papers; "Paid for other
// shifts" is gone, and a day that balances prints none of them.
func TestZReportBalanceParts(t *testing.T) {
	for _, tc := range []struct {
		name    string
		balance ZBalance
		has     []string
		hasNot  []string
	}{
		{"Monday's 999.70", ZBalance{Rounding: inr(-30), OnOpen: inr(100000), Earlier: inr(0), Other: inr(0)},
			// On 58mm a long label wraps, as the drawer's reason does.
			[]string{"Cash rounding", "-0.30", "Taken on bills still", "1,000.00"},
			[]string{"Taken earlier", "Other difference", "Paid for other shifts", "Payments less sales"}},
		{"Tuesday's -1,001.17", ZBalance{Rounding: inr(-117), OnOpen: inr(0), Earlier: inr(100000), Other: inr(0)},
			// On 58mm the label wraps after its comma.
			[]string{"Cash rounding", "-1.17", "Taken earlier,", "invoiced now", "-1,000.00"},
			[]string{"Taken on bills still open", "Other difference"}},
		{"what is left", ZBalance{Rounding: inr(0), OnOpen: inr(0), Earlier: inr(0), Other: inr(-13650)},
			[]string{"Other difference", "-136.50"},
			[]string{"Cash rounding"}},
		{"a day that balances", ZBalance{Rounding: inr(0), OnOpen: inr(0), Earlier: inr(0), Other: inr(0)},
			nil,
			[]string{"Cash rounding", "Taken on", "Taken earlier", "Other difference", "Payments less sales"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			b := tc.balance
			z := ZReport{Final: true, Number: 1, Venue: "Filter Coffee House", TradingDay: "2026-11-16", Tips: inr(0), Balance: &b}
			for _, paper := range []Paper{Paper80, Paper58} {
				data, err := z.Layout(paper)
				if err != nil {
					t.Fatal(err)
				}
				p := decode(t, data)
				p.fits(t, paper)
				if len(tc.has) > 0 {
					p.has(t, tc.has...)
				}
				for _, s := range tc.hasNot {
					if strings.Contains(p.text(), s) {
						t.Errorf("%v: prints %q", paper, s)
					}
				}
			}
		})
	}
}

// A close says what it carried into the next shift (ADR-384); a report
// issued before that was counted prints no line for it.
func TestZReportOpenOrdersCarried(t *testing.T) {
	carried := ZCount{Count: 2, Amount: inr(45000)}
	for _, tc := range []struct {
		name    string
		carried *ZCount
		want    bool
	}{
		{"two carried", &carried, true},
		{"none carried", &ZCount{Amount: inr(0)}, true},
		{"before it was counted", nil, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			z := ZReport{Final: true, Number: 4, Venue: "Filter Coffee House", CashExpected: inr(0), Carried: tc.carried}
			for _, paper := range []Paper{Paper80, Paper58} {
				data, err := z.Layout(paper)
				if err != nil {
					t.Fatal(err)
				}
				p := decode(t, data)
				p.fits(t, paper)
				if got := strings.Contains(p.text(), "Open orders carried"); got != tc.want {
					t.Fatalf("on %d columns the line printed = %v, want %v:\n%s", paper.Columns, got, tc.want, p.text())
				}
				if tc.carried == &carried {
					p.has(t, "Open orders carried (2)", "450.00")
				}
			}
		})
	}
}

// TestZReportSaysThePacking: a day that sold food at its price to take away
// prints how much of the gross was packing, under Gross, at each width; a
// day with none prints no such line (ADR-632).
func TestZReportSaysThePacking(t *testing.T) {
	z := ZReport{
		Final: true, Number: 7, Venue: "Filter Coffee House", From: issued.Add(-8 * time.Hour), To: issued,
		Bills: 14, Gross: inr(820000), Discounts: inr(0), Taxable: inr(820000), Total: inr(861000),
		Packing: ZCount{Count: 12, Amount: inr(24000)}, CashExpected: inr(0),
	}
	for _, paper := range []Paper{Paper58, Paper80} {
		data, err := z.Layout(paper)
		if err != nil {
			t.Fatal(err)
		}
		p := decode(t, data)
		p.has(t, "Gross", "8,200.00", "Of which packing (12)", "240.00")
		text := p.text()
		if strings.Index(text, "Of which packing") < strings.Index(text, "Gross") || strings.Index(text, "Of which packing") > strings.Index(text, "Discounts") {
			t.Errorf("at %d columns the packing is not between Gross and Discounts:\n%s", paper.Columns, text)
		}
		for _, line := range strings.Split(text, "\n") {
			if len([]rune(line)) > paper.Columns {
				t.Errorf("at %d columns a line is %d wide: %q", paper.Columns, len([]rune(line)), line)
			}
		}
	}

	z.Packing = ZCount{}
	data, err := z.Layout(Paper80)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(decode(t, data).text(), "packing") {
		t.Error("a day with no packing prints a packing line")
	}
}

// TestZReportSaysWhatTheScreenSays (ET-22, Phase 20 Task 45c): the slip
// carries what the screen's report does, in its words: the guests, the
// venue's GSTIN under its name, by how it was served and by item, the tips
// by who took the payment, the cash taken and what went back out of it, who
// counted, and the count against expected as Short, Over or Balanced.
func TestZReportSaysWhatTheScreenSays(t *testing.T) {
	float, counted := inr(200000), inr(262000)
	for _, tc := range []struct {
		name  string
		diff  money.Amount
		says  []string
		never []string
	}{
		{"over", inr(1500), []string{"Over", "15.00"}, []string{"Short", "Balanced", "Difference"}},
		{"balanced", inr(0), []string{"Balanced"}, []string{"Short", "Over", "Difference"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			diff := tc.diff
			z := ZReport{
				Final: true, Number: 9, Venue: "Filter Coffee House", TaxProfile: "gst_in", Registration: "29ABCDE1234F1ZW",
				Bills: 4, Guests: 11, Gross: inr(90000), Discounts: inr(5000), Net: inr(85000), Taxable: inr(85000), Total: inr(89250),
				Services: []ZLine{{Name: "Dine-in", Count: 3, Amount: inr(70000)}, {Name: "Takeaway", Count: 1, Amount: inr(19250)}},
				Items:    []ZLine{{Name: "Filter coffee", Count: 9, Amount: inr(36000)}, {Name: "Masala dosa", Count: 4, Amount: inr(48000)}},
				Tips:     inr(9000), TipsBy: []ZLine{{Name: "Meera Iyer", Count: 2, Amount: inr(6000)}, {Name: "Ravi", Count: 1, Amount: inr(3000)}},
				TipsApproved: ZCount{Count: 1, Amount: inr(5000)},
				CashFloat:    &float, CashIn: inr(10000), CashOut: inr(12050), CashTaken: inr(70000), CashVoided: inr(2000), CashRefunded: inr(3450),
				CashExpected: inr(260500), CashCounted: &counted, CountedBy: "Arjun Mehta", CashDifference: &diff,
			}
			for _, paper := range []Paper{Paper80, Paper58} {
				data, err := z.Layout(paper)
				if err != nil {
					t.Fatal(err)
				}
				p := decode(t, data)
				p.fits(t, paper)
				p.has(t, append([]string{"GSTIN 29ABCDE1234F1ZW", "Bills", "Guests", "11", "Net", "850.00",
					"BY HOW IT WAS SERVED", "Dine-in (3)", "Takeaway (1)", "BY ITEM", "Filter coffee (9)", "Masala dosa (4)", "480.00",
					"Tips, apart from sales", "90.00", "Meera Iyer (2)", "60.00", "Ravi (1)", "30.00",
					"Cash taken", "700.00", "Cash voided", "-20.00", "Cash refunded", "-34.50", "Counted by Arjun Mehta", "2,620.00"},
					tc.says...)...)
				// A long label wraps with its amount on its first line: read the words alone.
				var words []string
				for f := range strings.FieldsSeq(p.text()) {
					if strings.Trim(f, "0123456789,.-") != "" || !strings.Contains(f, ".") {
						words = append(words, f)
					}
				}
				text := strings.Join(words, " ")
				for _, w := range []string{"Tips on payments taken by Meera Iyer (2)", "Of them, approved by a manager over the ceiling (1)"} {
					if !strings.Contains(text, w) {
						t.Errorf("%d columns: no %q:\n%s", paper.Columns, w, p.text())
					}
				}
				for _, w := range append([]string{"Cash sales, net", "Orders"}, tc.never...) {
					if strings.Contains(text, w) {
						t.Errorf("%d columns: says %q, which the screen does not:\n%s", paper.Columns, w, p.text())
					}
				}
			}
		})
	}

	// None counted, nothing voided or refunded, no number: no lines for them.
	z := ZReport{Final: true, Number: 10, Venue: "Filter Coffee House", Bills: 2, CashFloat: &float, CashExpected: inr(200000)}
	data, err := z.Layout(Paper80)
	if err != nil {
		t.Fatal(err)
	}
	text := decode(t, data).text()
	for _, w := range []string{"Guests", "GSTIN", "Reg.", "Cash voided", "Cash refunded", "BY ITEM", "BY HOW IT WAS SERVED", "Tips on payments", "Of them"} {
		if strings.Contains(text, w) {
			t.Errorf("a day with none prints %q:\n%s", w, text)
		}
	}
}

// TestAnExemptLineIsSaidApart (ADR-696, the audit's EC-16): a bill whose
// lines include an exempt one prints what it was worth as "Exempt value",
// above the "Taxable value", which is then the value the taxes under it
// were charged on: 25.15 taxed and 0.15 exempt, not 25.30 under one word.
// A receipt with nothing exempt, and every invoice from before, prints as
// it did.
func TestAnExemptLineIsSaidApart(t *testing.T) {
	r := receipt()
	r.Prices.Lines = append(r.Prices.Lines, order.InvoiceLine{LineID: 4, Name: "Banana", Qty: 1, UnitPrice: inr(1500), Gross: inr(1500), Discount: inr(0), Due: inr(1500)})
	r.Prices.Gross, r.Prices.Subtotal, r.Prices.Taxable = inr(1213500), inr(1203500), inr(1203500)
	r.Prices.Exempt, r.Prices.Total = inr(1500), inr(1263600)
	for _, paper := range []Paper{Paper80, Paper80x42, Paper58} {
		data, err := r.Layout(paper)
		if err != nil {
			t.Fatal(err)
		}
		p := decode(t, data)
		p.fits(t, paper)
		p.has(t, "Exempt value", "15.00", "Taxable value", "12,020.00", "CGST 2.5%")
		text := p.text()
		exempt, taxable, cgst := strings.Index(text, "Exempt value"), strings.Index(text, "Taxable value"), strings.Index(text, "CGST 2.5%")
		if exempt < 0 || exempt > taxable || taxable > cgst || strings.Contains(text, "12,035.00") {
			t.Errorf("%d columns: want Exempt value, then Taxable value 12,020.00 over the taxes, and no 12,035.00:\n%s", paper.Columns, text)
		}
	}
	plain, err := receipt().Layout(Paper80)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(decode(t, plain).text(), "Exempt value") {
		t.Error("a receipt with nothing exempt says an exempt value")
	}
}

// TestACreditNoteSaysItsExemptApart: a note crediting a dosa and a banana
// says the banana's value apart, as its invoice did (ADR-696).
func TestACreditNoteSaysItsExemptApart(t *testing.T) {
	c := creditNote()
	c.Lines = append(c.Lines, order.CreditLine{LineID: 4, Name: "Banana", Qty: 1, Taxable: inr(1500), Tax: inr(0), Amount: inr(1500)})
	c.Taxable, c.Total, c.Exempt = inr(14452), inr(15100), inr(1500)
	c.Refunds = []CreditRefund{{Method: order.PaymentCash, Amount: inr(15100)}}
	for _, paper := range []Paper{Paper80, Paper80x42, Paper58} {
		data, err := c.Layout(paper)
		if err != nil {
			t.Fatal(err)
		}
		p := decode(t, data)
		p.fits(t, paper)
		p.has(t, "Exempt value", "15.00", "Taxable value", "129.52", "CREDIT", "Rs.151.00")
		if text := p.text(); strings.Index(text, "Exempt value") > strings.Index(text, "Taxable value") || strings.Contains(text, "144.52") {
			t.Errorf("%d columns: want Exempt value above Taxable value 129.52:\n%s", paper.Columns, text)
		}
	}
}
