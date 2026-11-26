package audit

import "testing"

// A reason in the file is what the till offered, by the kind of correction,
// never its code ("guest_changed_mind"; EB-19, Phase 20 Task 49e, ADR-678).
// A code the till no longer offers is its words; words typed stay as typed.
func TestReasonText(t *testing.T) {
	tests := []struct {
		kind         Kind
		reason, want string
	}{
		{Void, "wrong_item", "Wrong item"},
		{Refund, "wrong_item", "Dish was wrong"},
		{Void, "guest_changed_mind", "Guest changed their mind"},
		{Refund, "guest_changed_mind", "Guest changed their mind"},
		{Void, "entered_in_error", "Entered in error"},
		{Void, "walked_out", "Guest walked out"},
		{Comp, "quality", "Not right"},
		{Discount, "manager_call", "Manager's call"},
		{PaymentVoid, "wrong_method", "Wrong method recorded"},
		{Void, "out_of_stock", "Out of stock"},
		{Refund, "cold food", "cold food"},
		{Discount, "Happy hour", "Happy hour"},
		{Reopen, "", ""},
	}
	for _, tt := range tests {
		if got := reasonText(tt.kind, tt.reason); got != tt.want {
			t.Errorf("reasonText(%s, %q) = %q, want %q", tt.kind, tt.reason, got, tt.want)
		}
	}
}
