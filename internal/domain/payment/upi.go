package payment

import (
	"errors"
	"fmt"
	"net/url"
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/mez-pos/mez/internal/domain/money"
)

// A UPI pay link (phase 11, Task 4e1, ADR-215). UPI is India's bank-to-bank
// payment rail: a venue has an address, "cafe@okbank", and a phone's UPI app
// opens on a upi://pay link with the address and the amount filled in.
//
// The link moves no money and tells the venue nothing. The guest's bank pays
// the venue's bank, the venue sees it on its own phone, and a member of
// staff records the payment as they do one made at the counter. So building
// a link needs no network, no account and no secret.

var (
	// ErrNoUPIAddress means the venue has not said where it is paid.
	ErrNoUPIAddress = errors.New("the venue has no UPI address")
	// ErrUPICurrency means the amount is not in rupees: UPI moves nothing else.
	ErrUPICurrency = errors.New("UPI pays in INR only")
	// ErrUPIAmount means there is nothing to pay.
	ErrUPIAmount = errors.New("a UPI payment needs an amount above zero")
)

// MaxUPIPayee is the longest payee name a link carries.
const MaxUPIPayee = 60

// upiAddress is a virtual payment address: a handle, "@", and the bank's
// name. NPCI allows letters, digits, dot, hyphen and underscore before the
// "@", and letters and digits after it.
var upiAddress = regexp.MustCompile(`^[A-Za-z0-9._-]{2,256}@[A-Za-z][A-Za-z0-9]{1,63}$`)

// ValidUPIAddress reports whether s has the shape of a UPI address. It
// cannot say whether the address exists: only a payment finds that out.
func ValidUPIAddress(s string) bool { return upiAddress.MatchString(s) }

// UPIAccount is where a venue is paid by UPI.
type UPIAccount struct {
	Address string // "cafe@okbank"
	Payee   string // the name the guest's app shows: the venue's
}

// Set reports whether the venue has given an address.
func (a UPIAccount) Set() bool { return a.Address != "" }

// Link is the upi://pay link for amount, with note as what the guest's app
// shows the payment is for. The amount is written from minor units, "540.00",
// never through a float.
func (a UPIAccount) Link(amount money.Amount, note string) (string, error) {
	if !a.Set() {
		return "", ErrNoUPIAddress
	}
	if !ValidUPIAddress(a.Address) {
		return "", fmt.Errorf("%w: %q is not a UPI address", ErrNoUPIAddress, a.Address)
	}
	if amount.Currency != "INR" {
		return "", fmt.Errorf("%w: not %s", ErrUPICurrency, amount.Currency)
	}
	if amount.Minor <= 0 {
		return "", ErrUPIAmount
	}
	// "540.00 INR" without its currency: the link names the currency itself.
	figure := strings.TrimSuffix(amount.String(), " INR")

	q := url.Values{}
	q.Set("pa", a.Address)
	if payee := clip(a.Payee, MaxUPIPayee); payee != "" {
		q.Set("pn", payee)
	}
	q.Set("am", figure)
	q.Set("cu", "INR")
	if note = clip(note, 50); note != "" {
		q.Set("tn", note)
	}
	// A space as %20: some UPI apps show a "+" as it is written.
	return "upi://pay?" + strings.ReplaceAll(q.Encode(), "+", "%20"), nil
}

var (
	// ErrUPIOverBalance means a payment was to take more of a bill than
	// the bill owes.
	ErrUPIOverBalance = errors.New("a UPI payment takes no more of a bill than it owes")
	// ErrUPITip means a tip below nothing.
	ErrUPITip = errors.New("a tip is never below nothing")
)

// UPIRequest is what one payment asks a guest for by UPI: the link, and the
// sum it carries.
type UPIRequest struct {
	Link string
	// Amount is the bill's part and the tip together: what leaves the
	// guest's bank.
	Amount money.Amount
}

// Request is the pay link for one payment a till takes by UPI (Phase 20
// Task 38a, ADR-656): amount of a bill that owes owed, and a tip on top.
// The rules are the ones a payment's sums obey: something of the bill, never
// more than it owes, and a tip that is never part of it. The two are added
// in minor units and the link is for the sum, since a guest pays once. The
// venue's tip ceiling is not asked here (ADR-656, 4): it needs a manager's
// approval, which the payment carries and a link cannot.
//
// A venue that cannot be paid by UPI at all (no address, a bill not in
// rupees) is refused as that before anything is said of the sums, so a till
// asking with a stale amount is still told the one thing it can act on.
func (a UPIAccount) Request(owed, amount, tip money.Amount, note string) (UPIRequest, error) {
	if !a.Set() || !ValidUPIAddress(a.Address) {
		return UPIRequest{}, fmt.Errorf("%w: %q", ErrNoUPIAddress, a.Address)
	}
	if owed.Currency != "INR" {
		return UPIRequest{}, fmt.Errorf("%w: not %s", ErrUPICurrency, owed.Currency)
	}
	over, err := amount.Compare(owed)
	if err != nil {
		return UPIRequest{}, fmt.Errorf("holding a payment to its bill: %w", err)
	}
	switch {
	case amount.Minor <= 0:
		return UPIRequest{}, ErrUPIAmount
	case tip.Minor < 0:
		return UPIRequest{}, ErrUPITip
	case over > 0:
		return UPIRequest{}, fmt.Errorf("%w: asked %d, owed %d", ErrUPIOverBalance, amount.Minor, owed.Minor)
	}
	// After the amount is held to the bill: a sum past what a number holds
	// is then the tip's doing, and is said of the tip.
	sum, err := amount.Add(tip)
	if err != nil {
		return UPIRequest{}, fmt.Errorf("adding a tip to a payment: %w", err)
	}
	link, err := a.Link(sum, note)
	if err != nil {
		return UPIRequest{}, err
	}
	return UPIRequest{Link: link, Amount: sum}, nil
}

// clip trims s and holds it to n characters.
func clip(s string, n int) string {
	s = strings.TrimSpace(s)
	if utf8.RuneCountInString(s) <= n {
		return s
	}
	return strings.TrimSpace(string([]rune(s)[:n]))
}
