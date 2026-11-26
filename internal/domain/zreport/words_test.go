package zreport

import (
	"testing"

	"github.com/mez-pos/mez/internal/domain/order"
)

// The headings a report gives a reader, never a code (EB-19, Phase 20 Task
// 49e, ADR-678): "qr_table" read raw in the sales file.
func TestWords(t *testing.T) {
	channels := map[string]string{
		"counter": "Counter", "qr_table": "QR at the table", "web": "Web", "kiosk": "Kiosk", "aggregator": "Delivery apps",
		"new_thing": "New thing",
	}
	for code, want := range channels {
		if got := ChannelName(Group{Key: code, Name: code}); got != want {
			t.Errorf("channel %q = %q, want %q", code, got, want)
		}
	}
	if got := ServiceName(Group{Key: "dine_in", Name: "dine_in"}); got != "Dine-in" {
		t.Errorf("dine_in = %q", got)
	}
	methods := map[order.PaymentMethod]string{order.PaymentCash: "Cash", order.PaymentCard: "Card", order.PaymentUPI: "UPI", order.PaymentOther: "Other"}
	for m, want := range methods {
		if got := MethodName(m); got != want {
			t.Errorf("method %q = %q, want %q", m, got, want)
		}
	}
}
