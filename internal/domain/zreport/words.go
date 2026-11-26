package zreport

import (
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/mez-pos/mez/internal/domain/order"
)

// The headings of a report in words, for paper and files alike, so neither
// says "qr_table" (EB-19, Phase 20 Task 49e, ADR-678). A code not listed is
// said as its words: "new_thing" is "New thing".

var channelWords = map[string]string{
	"counter": "Counter", "qr_table": "QR at the table", "web": "Web", "kiosk": "Kiosk", "aggregator": "Delivery apps",
}

var serviceWords = map[string]string{"dine_in": "Dine-in", "takeaway": "Takeaway", "delivery": "Delivery"}

// ChannelName is where an order came from, in words.
func ChannelName(g Group) string { return named(channelWords, g) }

// ServiceName is how an order was served, in words.
func ServiceName(g Group) string { return named(serviceWords, g) }

// MethodName is how a payment was made, in words.
func MethodName(m order.PaymentMethod) string {
	switch m {
	case order.PaymentCash:
		return "Cash"
	case order.PaymentCard:
		return "Card"
	case order.PaymentUPI:
		return "UPI"
	}
	return "Other"
}

func named(words map[string]string, g Group) string {
	if w, ok := words[g.Key]; ok {
		return w
	}
	if g.Name != "" && g.Name != g.Key {
		return g.Name
	}
	return Humanise(g.Key)
}

// Humanise is a code as words: its underscores spaces, its first letter a
// capital. "guest_changed_mind" is "Guest changed mind".
func Humanise(code string) string {
	s := strings.Join(strings.Fields(strings.ReplaceAll(code, "_", " ")), " ")
	first, n := utf8.DecodeRuneInString(s)
	if n == 0 {
		return ""
	}
	return string(unicode.ToUpper(first)) + s[n:]
}
