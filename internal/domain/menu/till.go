package menu

import (
	"strconv"
	"strings"
)

// The till's settings for after a payment (Phase 19 Task 9b). Like the photo
// switch and the quick notes they travel with the menu: a change to one
// bumps the menu's version, so every open till reads it again.
const (
	// SettingTillFastCash is "Fast Cash": "true" lets the till's exact-cash
	// button complete a payment in one tap. No row is off.
	SettingTillFastCash = "till.fast_cash"

	// SettingTillReceipt is when the receipt prints: TillReceiptPrint, the
	// default and stored as no row, or TillReceiptNone.
	SettingTillReceipt = "till.receipt"

	// SettingTillNextOrderSeconds is how long the paid panel waits before
	// the till starts the next order by itself: 0 is off. No row is
	// DefaultNextOrderSeconds.
	SettingTillNextOrderSeconds = "till.next_order_seconds"
)

// TillReceipt is when the receipt for a payment prints.
type TillReceipt string

// The two choices. The strings are what is stored and sent.
const (
	// TillReceiptPrint prints the receipt with the payment that settles the
	// bill, as every till did before Task 9b.
	TillReceiptPrint TillReceipt = "print"
	// TillReceiptNone prints no receipt unless the cashier asks for it on
	// the paid panel. Cash still opens the drawer.
	TillReceiptNone TillReceipt = "none"
)

// TillReceipts is every choice, for the generated vocabulary and the checks.
func TillReceipts() []TillReceipt { return []TillReceipt{TillReceiptPrint, TillReceiptNone} }

// TillReceiptOf reads a stored value: no row, or anything this build does
// not know, prints, which is what a venue had before it could choose.
func TillReceiptOf(stored string) TillReceipt {
	if TillReceipt(strings.TrimSpace(stored)) == TillReceiptNone {
		return TillReceiptNone
	}
	return TillReceiptPrint
}

// StoredTillReceipt is the value to store: "" (no row) for the default.
func StoredTillReceipt(r TillReceipt) string {
	if r == TillReceiptNone {
		return string(TillReceiptNone)
	}
	return ""
}

// The paid panel's countdown: off, or long enough to read the change and
// short enough that the next guest is not kept waiting.
const (
	DefaultNextOrderSeconds = 8
	MinNextOrderSeconds     = 3
	MaxNextOrderSeconds     = 30
)

// ValidNextOrderSeconds reports whether n is a countdown the till can run:
// 0 (off), or MinNextOrderSeconds to MaxNextOrderSeconds.
func ValidNextOrderSeconds(n int) bool {
	return n == 0 || (n >= MinNextOrderSeconds && n <= MaxNextOrderSeconds)
}

// NextOrderSecondsOf reads a stored value. No row is the default, and so is
// one that will not read: the key's check refuses it as it is saved, so it
// was edited by hand, and a countdown is not worth a till that cannot load.
func NextOrderSecondsOf(stored string) int {
	n, err := strconv.Atoi(strings.TrimSpace(stored))
	if err != nil || !ValidNextOrderSeconds(n) {
		return DefaultNextOrderSeconds
	}
	return n
}

// StoredNextOrderSeconds is the value to store for n: "" (no row) for the
// default, so a venue that never chose follows a future default.
func StoredNextOrderSeconds(n int) string {
	if n == DefaultNextOrderSeconds {
		return ""
	}
	return strconv.Itoa(n)
}

// FastCashOf reads a stored value of SettingTillFastCash: only "true" is on.
func FastCashOf(stored string) bool { return strings.TrimSpace(stored) == "true" }
