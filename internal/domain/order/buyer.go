package order

import (
	"fmt"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/mez-pos/mez/internal/domain/tax"
)

// Buyer is who a bill is to (Phase 20 Task 36b1, ADR-633): a guest who
// asked for their name on it, or a business that asked for "a GST bill".
// With a Registration it is a bill to a registered buyer, which the tax
// register lists by that number. It changes no money and no tax: the place
// of supply is the venue's whoever the buyer is.
//
// It is kept clean (CleanBuyer), and the same value rides on the order, in
// an invoice's and a printed bill's price snapshot, and on a credit note.
type Buyer struct {
	Name string `json:"name"`
	// Registration is the buyer's tax registration under the order's
	// profile: a GSTIN, a VAT number. Empty for a buyer with none, and
	// always under a profile that has none for a buyer.
	Registration string `json:"registration,omitempty"`
	// Address is a line to a printed line, as the seller's is. It may be
	// empty: asked for, never demanded (ADR-633, 12 (a)).
	Address []string `json:"address,omitempty"`
}

// MaxBuyerNameChars is the longest name: a company's legal name runs long,
// and the paper wraps it.
const MaxBuyerNameChars = 100

// BuyerSet names the bill's buyer, or replaces the one named, whole. It is
// refused once the bill is invoiced: the invoice already says who it was
// issued to, and a buyer asked for after it is a credit note and a new bill.
type BuyerSet Buyer

// BuyerCleared takes the buyer off the bill again.
type BuyerCleared struct{}

// CleanBuyer is a buyer as it is kept, from one as typed: the name's runs
// of spaces made one, the registration in capitals with its spaces out, the
// address a line for each line typed with the empty ones left out
// (AddressLines). It checks nothing, and does not write to b.
func CleanBuyer(b Buyer) Buyer {
	return Buyer{
		Name:         cleanWords(b.Name),
		Registration: tax.CleanBuyerRegistration(b.Registration),
		Address:      AddressLines(strings.Join(b.Address, "\n")),
	}
}

// cleanWords is a line of text trimmed, its runs of spaces made one.
func cleanWords(s string) string {
	return strings.Join(strings.Fields(s), " ")
}

// CheckBuyer holds a clean buyer to what a bill may say of one: its words
// (a name, always; an address that fits the paper), then its registration,
// by the code of the profile the order is taxed under. sellers is the
// venue's own registration, which a buyer's may not be. It is the one
// check the projection and the service share. The errors are
// ErrInvalidBuyer and the tax package's three.
func CheckBuyer(b Buyer, profile, sellers string) error {
	if err := b.checkWords(); err != nil {
		return err
	}
	return tax.CheckBuyerRegistration(profile, b.Registration, sellers)
}

// checkWords is what holds under any profile: a name, kept clean, that
// someone can read; an address of a few lines that fit the paper; a
// registration, if there is one, of capital letters and digits. No
// control character and no mark that hides or turns the reading round gets
// past it, whatever a document or a screen does with the text after.
func (b Buyer) checkWords() error {
	switch {
	case b.Name == "":
		return wrongPart(ErrBuyerName, "is missing")
	case utf8.RuneCountInString(b.Name) > MaxBuyerNameChars:
		return wrongPart(ErrBuyerName, "is longer than %d characters", MaxBuyerNameChars)
	case !keptClean(b.Name):
		return wrongPart(ErrBuyerName, "is not one line of plain text")
	case !strings.ContainsFunc(b.Name, letterOrNumber):
		return wrongPart(ErrBuyerName, "has no letter or number in it")
	case len(b.Address) > MaxAddressLines:
		return wrongPart(ErrBuyerAddress, "is more than %d lines", MaxAddressLines)
	case len(b.Registration) > tax.MaxBuyerRegistrationChars || strings.ContainsFunc(b.Registration, notCapitalOrDigit):
		return wrongPart(tax.ErrBuyerRegistration, "(%q is not at most %d capital letters and digits)", b.Registration, tax.MaxBuyerRegistrationChars)
	}
	for i, l := range b.Address {
		switch {
		case l == "" || !keptClean(l):
			return wrongPart(ErrBuyerAddress, "has a line, %d, that is not plain text", i+1)
		case utf8.RuneCountInString(l) > MaxAddressLineChars:
			return wrongPart(ErrBuyerAddress, "has a line, %d, longer than %d characters", i+1, MaxAddressLineChars)
		}
	}
	return nil
}

// wrongPart is ErrInvalidBuyer naming the part at fault, which errors.Is
// finds too: ErrBuyerName, ErrBuyerAddress, or the tax package's
// ErrBuyerRegistration for a registration that is not even letters and
// digits. The part's own words start the sentence what finishes.
func wrongPart(part error, what string, args ...any) error {
	return fmt.Errorf("%w: %w %s", ErrInvalidBuyer, part, fmt.Sprintf(what, args...))
}

// keptClean reports whether s is text as cleanWords leaves it, with
// nothing hidden in it.
func keptClean(s string) bool {
	return utf8.ValidString(s) && s == cleanWords(s) && !strings.ContainsFunc(s, hidden)
}

// The two joiners a name in Malayalam, Kannada or Persian is written with:
// format characters like the rest, and the only two that are part of a word.
const (
	zeroWidthNonJoiner = 0x200c
	zeroWidthJoiner    = 0x200d
)

// hidden is what has no place in a name or an address: a control character
// (a printer's escape, a line's end), a format character (a zero-width
// space, a byte-order mark, the marks that turn the reading round and would
// show a name backwards on a screen), or one of no agreed meaning (private
// use). The two joiners are let through.
func hidden(r rune) bool {
	if r == zeroWidthNonJoiner || r == zeroWidthJoiner {
		return false
	}
	return unicode.IsControl(r) || unicode.In(r, unicode.Cf, unicode.Co)
}

func letterOrNumber(r rune) bool { return unicode.IsLetter(r) || unicode.IsNumber(r) }

func notCapitalOrDigit(r rune) bool {
	return !(r >= '0' && r <= '9') && !(r >= 'A' && r <= 'Z')
}

// Clone is a copy that aliases nothing of b. An address of no lines is
// nil in it however it was written, so a State folded from events and one
// read back from a snapshot, which leaves an empty address out, are equal.
func (b *Buyer) Clone() *Buyer {
	if b == nil {
		return nil
	}
	c := *b
	c.Address = nil
	if len(b.Address) > 0 {
		c.Address = slices.Clone(b.Address)
	}
	return &c
}

// sameBuyer reports whether two documents name the same buyer, or both
// none. An address of no lines is the same written nil or empty.
func sameBuyer(a, b *Buyer) bool {
	if a == nil || b == nil {
		return a == nil && b == nil
	}
	return a.Name == b.Name && a.Registration == b.Registration && slices.Equal(a.Address, b.Address)
}

// Registration is the venue's own tax registration as the order opened:
// its GSTIN, or its VAT number.
func (s *TaxSnapshot) Registration() string {
	if s.GSTIN != "" {
		return s.GSTIN
	}
	return s.VATNumber
}

// setBuyer names the bill's buyer. An order that carries the taxes it
// opened under (ADR-374) holds the registration to its own profile and
// never takes the venue's own. One from before carries none, so the fold
// cannot know its profile: it holds the buyer's words, and the service
// holds the registration to the venue as it is.
func (p *projector) setBuyer(pl BuyerSet) error {
	b := Buyer(pl)
	if p.s.Taxes == nil {
		if err := b.checkWords(); err != nil {
			return err
		}
	} else if err := CheckBuyer(b, p.s.Taxes.Profile, p.s.Taxes.Registration()); err != nil {
		return err
	}
	p.s.Buyer = b.Clone()
	return nil
}

// clearBuyer takes the buyer off a bill that names one.
func (p *projector) clearBuyer() error {
	if p.s.Buyer == nil {
		return ErrNoBuyer
	}
	p.s.Buyer = nil
	return nil
}
