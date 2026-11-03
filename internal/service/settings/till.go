package settings

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/mez-pos/mez/internal/db/gen"
	"github.com/mez-pos/mez/internal/domain/menu"
)

// TillSettings is how the till draws the menu (Phase 19 Task 4, ADR-430) and
// what it does after a payment (Task 9b), as the venue has them.
type TillSettings struct {
	// ShowPhotos is "Show photos on the till": a dish with a photo shows it
	// as a band on its tile. Off by default, so a tile is its name and its
	// price and more of the menu fits.
	ShowPhotos bool
	// QuickNotes are the chips the item dialog offers above the kitchen note
	// (Task 7): up to four, each up to 30 characters. Never nil.
	QuickNotes []string
	// FastCash is "Fast Cash": the exact-cash button completes the payment
	// in one tap. Off by default.
	FastCash bool
	// Receipt is when the receipt prints: with the settling payment (the
	// default), or only when the cashier asks for it.
	Receipt menu.TillReceipt
	// NextOrderSeconds is the paid panel's countdown to the next order, 0
	// for off. menu.DefaultNextOrderSeconds by default.
	NextOrderSeconds int
}

// TillInput is a save of the till's settings. Every field but ShowPhotos may
// be left out (nil), which keeps what the venue has: a client that knows only
// the photo switch cannot wipe the rest. An empty QuickNotes is no chips.
type TillInput struct {
	ShowPhotos       bool
	QuickNotes       []string
	FastCash         *bool
	Receipt          *menu.TillReceipt
	NextOrderSeconds *int
}

// nextOrderWords is what the owner is told of a countdown the till cannot run.
var nextOrderWords = fmt.Sprintf("Enter 0 for off, or a whole number of seconds from %d to %d.",
	menu.MinNextOrderSeconds, menu.MaxNextOrderSeconds)

// Till reads the till's settings.
func (s *Service) Till(ctx context.Context, venueID int64) (TillSettings, error) {
	_, stored, err := rawVenue(ctx, s.db.Queries(), venueID)
	if err != nil {
		return TillSettings{}, err
	}
	return TillSettings{
		ShowPhotos:       strings.TrimSpace(stored[menu.SettingTillPhotos]) == "true",
		QuickNotes:       menu.QuickNotesOf(stored[menu.SettingTillQuickNotes]),
		FastCash:         menu.FastCashOf(stored[menu.SettingTillFastCash]),
		Receipt:          menu.TillReceiptOf(stored[menu.SettingTillReceipt]),
		NextOrderSeconds: menu.NextOrderSecondsOf(stored[menu.SettingTillNextOrderSeconds]),
	}, nil
}

// UpdateTill saves the till's settings. They travel with the menu, so they
// are saved through the menu's write path: the menu's version moves in the
// same transaction, and every open till reads the menu again and redraws, as
// it does for a new price. A save that changes nothing writes nothing, so no
// till reads the whole menu again for it.
func (s *Service) UpdateTill(ctx context.Context, venueID int64, in TillInput) error {
	now, err := s.Till(ctx, venueID)
	if err != nil {
		return err
	}
	next, err := in.applyTo(now)
	if err != nil {
		return err
	}
	values := tillChanges(now, next)
	if len(values) == 0 {
		return nil
	}
	return s.edit(ctx, venueID, func(q *gen.Queries) error {
		if _, _, err := rawVenue(ctx, q, venueID); err != nil {
			return err
		}
		if err := saveKeys(ctx, q, venueID, values, s.clock.Now().UTC()); err != nil {
			return fmt.Errorf("saving venue %d's till settings: %w", venueID, err)
		}
		return nil
	})
}

// applyTo is the till's settings once in is saved over now. It refuses, under
// the field, a value the till could not use.
func (in TillInput) applyTo(now TillSettings) (TillSettings, error) {
	next := now
	next.ShowPhotos = in.ShowPhotos
	if in.QuickNotes != nil {
		notes, err := menu.CleanQuickNotes(in.QuickNotes)
		var qe *menu.QuickNotesError
		if errors.As(err, &qe) {
			return TillSettings{}, &Invalid{"quick_notes", qe.Message}
		}
		if err != nil {
			return TillSettings{}, err
		}
		next.QuickNotes = notes
	}
	if in.FastCash != nil {
		next.FastCash = *in.FastCash
	}
	if in.Receipt != nil {
		if !slices.Contains(menu.TillReceipts(), *in.Receipt) {
			return TillSettings{}, &Invalid{"receipt", "Choose print or none."}
		}
		next.Receipt = *in.Receipt
	}
	if in.NextOrderSeconds != nil {
		if !menu.ValidNextOrderSeconds(*in.NextOrderSeconds) {
			return TillSettings{}, &Invalid{"next_order_seconds", nextOrderWords}
		}
		next.NextOrderSeconds = *in.NextOrderSeconds
	}
	return next, nil
}

// tillChanges is the keys to write to go from now to next, each as stored:
// a default is no row, so a venue that never chose follows a new default.
func tillChanges(now, next TillSettings) map[string]string {
	values := make(map[string]string, 5)
	if next.ShowPhotos != now.ShowPhotos {
		values[menu.SettingTillPhotos] = storedFlag(next.ShowPhotos)
	}
	if !slices.Equal(next.QuickNotes, now.QuickNotes) {
		values[menu.SettingTillQuickNotes] = menu.StoredQuickNotes(next.QuickNotes)
	}
	if next.FastCash != now.FastCash {
		values[menu.SettingTillFastCash] = storedFlag(next.FastCash)
	}
	if next.Receipt != now.Receipt {
		values[menu.SettingTillReceipt] = menu.StoredTillReceipt(next.Receipt)
	}
	if next.NextOrderSeconds != now.NextOrderSeconds {
		values[menu.SettingTillNextOrderSeconds] = menu.StoredNextOrderSeconds(next.NextOrderSeconds)
	}
	return values
}

// storedFlag is a switch as stored: on is "true", off is no row.
func storedFlag(on bool) string {
	if on {
		return "true"
	}
	return ""
}
