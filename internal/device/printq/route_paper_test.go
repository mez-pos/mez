package printq

import (
	"testing"

	"github.com/mez-pos/mez/internal/device/escpos"
)

// TestARoutesPaper (Phase 19 Task 15b2): a route lays out at its printer's
// line; a pairing no printer prints, written by hand, at its paper's usual;
// no printer at all, at 80mm, for a job kept dead.
func TestARoutesPaper(t *testing.T) {
	tests := []struct {
		name  string
		route Route
		want  escpos.Paper
	}{
		{"80mm at 48", Route{PrinterID: 1, PaperMM: 80, Columns: 48}, escpos.Paper80},
		{"80mm at 42", Route{PrinterID: 1, PaperMM: 80, Columns: 42}, escpos.Paper80x42},
		{"58mm", Route{PrinterID: 1, PaperMM: 58, Columns: 32}, escpos.Paper58},
		{"58mm at 48, written by hand", Route{PrinterID: 1, PaperMM: 58, Columns: 48}, escpos.Paper58},
		{"no printer", Route{PaperMM: 80}, escpos.Paper80},
		{"nothing at all", Route{}, escpos.Paper80},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.route.Paper(); got != tt.want {
				t.Errorf("Paper() = %+v, want %+v", got, tt.want)
			}
		})
	}
}
