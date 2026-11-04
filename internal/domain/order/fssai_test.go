package order_test

import (
	"testing"

	"github.com/mez-pos/mez/internal/domain/order"
)

// TestFSSAI: a licence number is fourteen digits. The owner may type it with
// the spaces it is printed with on the certificate; nothing else is taken.
func TestFSSAI(t *testing.T) {
	for _, c := range []struct {
		name, in, clean string
		valid           bool
	}{
		{"fourteen digits", "11223344556677", "11223344556677", true},
		{"a registration's, starting 2", "21523012000123", "21523012000123", true},
		{"grouped as the certificate prints it", " 112 2334 4556 677 ", "11223344556677", true},
		{"empty", "", "", false},
		{"thirteen digits", "1122334455667", "1122334455667", false},
		{"fifteen digits", "112233445566778", "112233445566778", false},
		{"a letter", "1122334455667A", "1122334455667A", false},
		{"a hyphen", "11223-344556677", "11223-344556677", false},
		{"a GSTIN", "29ABCDE1234F1Z5", "29ABCDE1234F1Z5", false},
		{"Devanagari digits", "११२२३३४४५५६६७७", "११२२३३४४५५६६७७", false},
	} {
		t.Run(c.name, func(t *testing.T) {
			got := order.CleanFSSAI(c.in)
			if got != c.clean {
				t.Errorf("CleanFSSAI(%q) = %q, want %q", c.in, got, c.clean)
			}
			if v := order.ValidFSSAI(got); v != c.valid {
				t.Errorf("ValidFSSAI(%q) = %v, want %v", got, v, c.valid)
			}
		})
	}
}
