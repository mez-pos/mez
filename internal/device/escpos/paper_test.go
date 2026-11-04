package escpos

import "testing"

// TestPaperOf (Phase 19 Task 15b2): a printer's paper and the characters
// its line holds name one of the three lines, 0 meaning the paper's usual;
// any other pairing is no printer's.
func TestPaperOf(t *testing.T) {
	tests := []struct {
		name    string
		mm      int64
		columns int64
		want    Paper
		ok      bool
	}{
		{"80mm at 48", 80, 48, Paper80, true},
		{"80mm at 42", 80, 42, Paper80x42, true},
		{"58mm at 32", 58, 32, Paper58, true},
		{"80mm, its usual", 80, 0, Paper80, true},
		{"58mm, its usual", 58, 0, Paper58, true},
		{"58mm at 42", 58, 42, Paper{}, false},
		{"80mm at 32", 80, 32, Paper{}, false},
		{"76mm", 76, 0, Paper{}, false},
		{"80mm at 40", 80, 40, Paper{}, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := PaperOf(tt.mm, tt.columns)
			if got != tt.want || ok != tt.ok {
				t.Errorf("PaperOf(%d, %d) = %+v, %v; want %+v, %v", tt.mm, tt.columns, got, ok, tt.want, tt.ok)
			}
		})
	}
}
