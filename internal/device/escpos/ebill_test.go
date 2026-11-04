package escpos

import (
	"strings"
	"testing"
)

const ebill = "https://nofiltr.mezpos.com/order/r/0001abcdef10203040ff"

// TestTheInvoicesEBillQR (Phase 19 Task 15d2a): an invoice whose venue
// guests reach from outside prints one QR at its foot, its e-bill, in place
// of the barcode, at every width, a duplicate too; with no address it
// prints the barcode as before; the venue's switch for the code at the foot
// leaves both off; the bill before payment never carries it.
func TestTheInvoicesEBillQR(t *testing.T) {
	codesOf := func(r Receipt, p Paper) (printed, []string) {
		t.Helper()
		data, err := r.Layout(p)
		if err != nil {
			t.Fatal(err)
		}
		d := decode(t, data)
		d.fits(t, p)
		return d, d.codes
	}
	for _, paper := range []Paper{Paper80, Paper80x42, Paper58} {
		for _, copy := range []bool{false, true} {
			r := receipt()
			r.EBill, r.Copy = ebill, copy
			p, codes := codesOf(r, paper)
			if len(codes) != 1 || codes[0] != "qr:"+ebill {
				t.Errorf("%d columns, copy %v: codes %v, want the e-bill alone", paper.Columns, copy, codes)
			}
			if !strings.Contains(strings.Join(strings.Fields(p.text()), " "), "Scan to keep this bill on your phone") {
				t.Errorf("%d columns: no words over the QR:\n%s", paper.Columns, p.text())
			}
		}
	}

	plain := receipt()
	if _, codes := codesOf(plain, Paper80); len(codes) != 1 || codes[0] != "barcode:INV/26-27/000042" {
		t.Errorf("with no address: codes %v, want the barcode", codes)
	}

	hidden := receipt()
	hidden.EBill, hidden.Template.HideBarcode = ebill, true
	if p, codes := codesOf(hidden, Paper80); len(codes) != 0 || strings.Contains(p.text(), "Scan to keep") {
		t.Errorf("the code at the foot switched off: codes %v", codes)
	}

	// An address too long for any QR on the roll: the barcode, as before.
	long := receipt()
	long.EBill = "https://" + strings.Repeat("a", 2400)
	if _, codes := codesOf(long, Paper58); len(codes) != 1 || !strings.HasPrefix(codes[0], "barcode:") {
		t.Errorf("an address too long for a QR: codes %v, want the barcode", codes)
	}

	bill := receipt()
	bill.InvoiceNo, bill.Tenders, bill.EBill = "", nil, ebill
	if p, codes := codesOf(bill, Paper80); len(codes) != 0 || strings.Contains(p.text(), "Scan to keep") {
		t.Errorf("a bill before payment carries the e-bill: codes %v", codes)
	}
}
