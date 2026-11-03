package menu

import "testing"

// TestTillReceiptOf: only "none" stops the receipt; no row and anything this
// build does not know print it, as every till did before it could choose.
func TestTillReceiptOf(t *testing.T) {
	cases := []struct {
		stored string
		want   TillReceipt
	}{
		{"", TillReceiptPrint},
		{"print", TillReceiptPrint},
		{"none", TillReceiptNone},
		{" none ", TillReceiptNone},
		{"NONE", TillReceiptPrint},
		{"email", TillReceiptPrint},
	}
	for _, tc := range cases {
		if got := TillReceiptOf(tc.stored); got != tc.want {
			t.Errorf("TillReceiptOf(%q) = %q, want %q", tc.stored, got, tc.want)
		}
	}
	if StoredTillReceipt(TillReceiptPrint) != "" || StoredTillReceipt(TillReceiptNone) != "none" {
		t.Error("print is stored as no row, none as itself")
	}
}

// TestNextOrderSeconds: 0 is off, 3 to 30 is a countdown, and anything else
// stored by hand reads as the default rather than stopping the till.
func TestNextOrderSeconds(t *testing.T) {
	valid := []struct {
		n  int
		ok bool
	}{
		{0, true}, {3, true}, {8, true}, {30, true},
		{-1, false}, {1, false}, {2, false}, {31, false}, {600, false},
	}
	for _, tc := range valid {
		if got := ValidNextOrderSeconds(tc.n); got != tc.ok {
			t.Errorf("ValidNextOrderSeconds(%d) = %v", tc.n, got)
		}
	}
	read := []struct {
		stored string
		want   int
	}{
		{"", DefaultNextOrderSeconds},
		{"0", 0},
		{"12", 12},
		{" 30 ", 30},
		{"2", DefaultNextOrderSeconds},
		{"eight", DefaultNextOrderSeconds},
		{"8.5", DefaultNextOrderSeconds},
	}
	for _, tc := range read {
		if got := NextOrderSecondsOf(tc.stored); got != tc.want {
			t.Errorf("NextOrderSecondsOf(%q) = %d, want %d", tc.stored, got, tc.want)
		}
	}
	if StoredNextOrderSeconds(DefaultNextOrderSeconds) != "" || StoredNextOrderSeconds(0) != "0" || StoredNextOrderSeconds(12) != "12" {
		t.Error("the default is stored as no row, anything else as its number")
	}
}

func TestFastCashOf(t *testing.T) {
	for stored, want := range map[string]bool{"": false, "false": false, "true": true, " true ": true, "yes": false} {
		if got := FastCashOf(stored); got != want {
			t.Errorf("FastCashOf(%q) = %v", stored, got)
		}
	}
}
