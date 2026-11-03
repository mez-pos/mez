package printing

import (
	"testing"

	"github.com/mez-pos/mez/internal/domain/order"
)

// TestPaperCallsTheOrderByItsNumber: a receipt, a kitchen ticket and a
// credit note name the order as the screens do, "#0142" (ADR-431), and an
// order from before numbers by nothing, never its ord_ id.
func TestPaperCallsTheOrderByItsNumber(t *testing.T) {
	tests := []struct {
		name   string
		number int64
		want   string
	}{
		{"the day's first", 1, "#0001"},
		{"four figures", 142, "#0142"},
		{"past four figures", 10_042, "#10042"},
		{"from before numbers", 0, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := orderRef(order.State{Number: tt.number}); got != tt.want {
				t.Errorf("orderRef = %q, want %q", got, tt.want)
			}
		})
	}
}
