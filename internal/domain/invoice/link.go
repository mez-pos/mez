package invoice

import (
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"strings"
)

// An invoice's e-bill link (Phase 19 Task 15d1): the part of an address that
// opens its receipt on a guest's phone, with no table code and no sign-in.
// Whoever holds it can read the bill, so it is drawn at random, eighty bits,
// and never derived from the number or the order: neither is a secret.

// LinkBytes is how many random bytes a link is made of; it is twice as many
// hex digits.
const LinkBytes = 10

// ErrLink means a link could not be drawn.
var ErrLink = errors.New("invoice: no link drawn")

// NewLink draws a link from r: in service, crypto/rand.Reader.
func NewLink(r io.Reader) (string, error) {
	b := make([]byte, LinkBytes)
	if _, err := io.ReadFull(r, b); err != nil {
		return "", fmt.Errorf("%w: %w", ErrLink, err)
	}
	return hex.EncodeToString(b), nil
}

// ValidLink reports whether s has a link's shape: twenty lowercase hex
// digits. What is not cannot be a link, and is not looked up.
func ValidLink(s string) bool {
	if len(s) != 2*LinkBytes {
		return false
	}
	for i := 0; i < len(s); i++ {
		c := s[i]
		if (c < '0' || c > '9') && (c < 'a' || c > 'f') {
			return false
		}
	}
	return true
}

// EBillAddress is where an invoice's e-bill opens (Phase 19 Task 15d2a):
// the guest app at the venue's public address, "https://cafe.example/order/",
// then r/ and the link. Empty where either is: a venue no phone can reach
// from outside, or an invoice with no link, has no e-bill to point at.
func EBillAddress(guestApp, link string) string {
	if guestApp == "" || !ValidLink(link) {
		return ""
	}
	return strings.TrimRight(guestApp, "/") + "/r/" + link
}
