package printing

import (
	"strings"
	"testing"

	"github.com/mez-pos/mez/internal/domain/money"
	"github.com/mez-pos/mez/internal/domain/payment"
)

// TestPayLink (Phase 19 Task 15c): a bill's QR is the UPI link for what is
// due, noted with the order's number; there is none with no address,
// nothing due, or a bill not in rupees.
func TestPayLink(t *testing.T) {
	cafe := payment.UPIAccount{Address: "cafe@okbank", Payee: "Corner Cafe"}
	inr := func(minor int64) money.Amount { return money.Amount{Minor: minor, Currency: "INR"} }
	tests := []struct {
		name    string
		account payment.UPIAccount
		due     money.Amount
		ref     string
		want    []string // in the link; none for no link
	}{
		{"what is due, noted", cafe, inr(25200), "#0042", []string{"upi://pay?", "pa=cafe%40okbank", "pn=Corner%20Cafe", "am=252.00", "cu=INR", "tn=Order%20%230042"}},
		{"an order from before numbers", cafe, inr(25200), "", []string{"am=252.00"}},
		{"no address", payment.UPIAccount{Payee: "Corner Cafe"}, inr(25200), "#0042", nil},
		{"nothing due", cafe, inr(0), "#0042", nil},
		{"a bill in pounds", cafe, money.Amount{Minor: 2520, Currency: "GBP"}, "#0042", nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := PayLink(tt.account, tt.due, tt.ref)
			if tt.want == nil {
				if got != "" {
					t.Errorf("PayLink = %q, want none", got)
				}
				return
			}
			for _, w := range tt.want {
				if !strings.Contains(got, w) {
					t.Errorf("PayLink = %q, has no %q", got, w)
				}
			}
			if tt.ref == "" && strings.Contains(got, "tn=") {
				t.Errorf("PayLink = %q notes an order it has no number for", got)
			}
		})
	}
}
