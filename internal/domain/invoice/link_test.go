package invoice_test

import (
	"bytes"
	"crypto/rand"
	"errors"
	"testing"

	"github.com/mez-pos/mez/internal/domain/invoice"
)

// TestALink (Phase 19 Task 15d1): an invoice's e-bill link is twenty
// lowercase hex digits drawn from the reader, so two are never the same in
// practice and none is guessed; one that is not that shape is no link.
func TestALink(t *testing.T) {
	got, err := invoice.NewLink(bytes.NewReader([]byte{0x00, 0x01, 0xab, 0xcd, 0xef, 0x10, 0x20, 0x30, 0x40, 0xff}))
	if err != nil || got != "0001abcdef10203040ff" {
		t.Fatalf("NewLink = %q, %v", got, err)
	}
	a, err := invoice.NewLink(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	b, err := invoice.NewLink(rand.Reader)
	if err != nil || a == b || !invoice.ValidLink(a) {
		t.Errorf("two links %q and %q (%v)", a, b, err)
	}
	if _, err := invoice.NewLink(bytes.NewReader([]byte{1, 2, 3})); !errors.Is(err, invoice.ErrLink) {
		t.Errorf("a reader that runs dry: %v", err)
	}
	for _, bad := range []string{"", "0001abcdef10203040f", "0001abcdef10203040fff", "0001ABCDEF10203040FF", "0001abcdef10203040fg", "ord_7K3M9QX2"} {
		if invoice.ValidLink(bad) {
			t.Errorf("ValidLink(%q) = true", bad)
		}
	}
}
