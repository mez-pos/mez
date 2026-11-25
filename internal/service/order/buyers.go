package order

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/mez-pos/mez/internal/db/gen"
	"github.com/mez-pos/mez/internal/domain/order"
	"github.com/mez-pos/mez/internal/domain/tax"
)

// The buyers the till remembers (Phase 20 Task 36f1, ADR-633, 11; ADR-642).
// An invoice to a registered buyer writes them as it is issued
// (issueInvoice); "Bill to" asks for those whose number or name starts
// with what is typed. It is what the invoices already say and nothing
// more: no phone, no visits, no totals.

// MaxBuyersOffered is the most buyers one question is answered with: a
// short list under a box, the most lately invoiced first.
const MaxBuyersOffered = 5

// minBuyerStart is the fewest characters that are asked about. Fewer finds
// nobody, so nothing typed, or one letter, never lists the venue's buyers.
const minBuyerStart = 2

// Buyers is the venue's remembered buyers whose registration or name
// starts with query, the most lately invoiced first, MaxBuyersOffered at
// most. The registration is compared as it is kept, in capitals with no
// spaces, so "27 aaacb" finds 27AAACB...; the name with a to z in either
// case. What is typed is text: a "%" finds a name with a "%" in it.
func (s *Service) Buyers(ctx context.Context, venueID int64, query string) ([]order.Buyer, error) {
	name := strings.Join(strings.Fields(query), " ")
	if n := utf8.RuneCountInString(name); n < minBuyerStart || n > order.MaxBuyerNameChars {
		return nil, nil
	}
	registration := tax.CleanBuyerRegistration(query)
	if n := utf8.RuneCountInString(registration); n < minBuyerStart || n > tax.MaxBuyerRegistrationChars {
		registration = "" // no number starts so: the name alone is asked
	}
	rows, err := s.db.Queries().BuyersStartingWith(ctx, gen.BuyersStartingWithParams{
		VenueID: venueID, RegistrationStart: registration, NameStart: name, Most: MaxBuyersOffered,
	})
	if err != nil {
		return nil, fmt.Errorf("reading the buyers of venue %d: %w", venueID, err)
	}
	out := make([]order.Buyer, len(rows))
	for i, row := range rows {
		var address []string
		if err := json.Unmarshal([]byte(row.Address), &address); err != nil {
			// The row is not named: an error reaches the log, and the number is someone's.
			return nil, fmt.Errorf("the address kept for a buyer of venue %d: %w", venueID, err)
		}
		out[i] = order.Buyer{Name: row.Name, Registration: row.Registration}
		if len(address) > 0 {
			out[i].Address = address
		}
	}
	return out, nil
}

// ForgetBuyer takes a buyer out of what the till offers, by their
// registration as kept or as keyed, and says whether there was one. The
// invoices issued to them are untouched, each still naming who it was to,
// and the next invoice to that registration remembers it again.
func (s *Service) ForgetBuyer(ctx context.Context, venueID int64, registration string) (bool, error) {
	registration = tax.CleanBuyerRegistration(registration)
	if registration == "" {
		return false, nil
	}
	var gone int64
	err := s.db.WriteTx(ctx, func(q *gen.Queries) error {
		n, err := q.ForgetBuyer(ctx, gen.ForgetBuyerParams{VenueID: venueID, Registration: registration})
		gone = n
		return err
	})
	if err != nil {
		return false, fmt.Errorf("forgetting a buyer of venue %d: %w", venueID, err)
	}
	return gone > 0, nil
}
