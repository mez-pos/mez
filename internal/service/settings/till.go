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

// TillInput is how the till draws the menu (Phase 19 Task 4, ADR-430). It is
// the home of the till's own settings: Tasks 7 and 9b add theirs here.
type TillInput struct {
	// ShowPhotos is "Show photos on the till": a dish with a photo shows it
	// as a band on its tile. Off by default, so a tile is its name and its
	// price and more of the menu fits.
	ShowPhotos bool `json:"show_photos"`
	// QuickNotes are the chips the item dialog offers above the kitchen note
	// (Task 7): up to four, each up to 30 characters. Read, it is never nil.
	// Saved, nil keeps the notes as they are, so a save of the photo switch
	// alone leaves them; an empty list is no chips.
	QuickNotes []string `json:"quick_notes"`
}

// Till reads how the till draws the menu.
func (s *Service) Till(ctx context.Context, venueID int64) (TillInput, error) {
	_, stored, err := rawVenue(ctx, s.db.Queries(), venueID)
	if err != nil {
		return TillInput{}, err
	}
	return TillInput{
		ShowPhotos: strings.TrimSpace(stored[menu.SettingTillPhotos]) == "true",
		QuickNotes: menu.QuickNotesOf(stored[menu.SettingTillQuickNotes]),
	}, nil
}

// UpdateTill saves how the till draws the menu. The settings travel with the
// menu, so they are saved through the menu's write path: the menu's version
// moves in the same transaction, and every open till reads the menu again
// and redraws, as it does for a new price. A save that changes nothing
// writes nothing, so no till reads the whole menu again for it.
func (s *Service) UpdateTill(ctx context.Context, venueID int64, in TillInput) error {
	var notes []string
	if in.QuickNotes != nil {
		var err error
		if notes, err = menu.CleanQuickNotes(in.QuickNotes); err != nil {
			var qe *menu.QuickNotesError
			if errors.As(err, &qe) {
				return &Invalid{"quick_notes", qe.Message}
			}
			return err
		}
	}
	now, err := s.Till(ctx, venueID)
	if err != nil {
		return err
	}
	if notes == nil {
		notes = now.QuickNotes
	}
	values := make(map[string]string, 2)
	if in.ShowPhotos != now.ShowPhotos {
		// Off is the default, and is stored as no key at all.
		values[menu.SettingTillPhotos] = ""
		if in.ShowPhotos {
			values[menu.SettingTillPhotos] = "true"
		}
	}
	if !slices.Equal(notes, now.QuickNotes) {
		values[menu.SettingTillQuickNotes] = menu.StoredQuickNotes(notes)
	}
	if len(values) == 0 {
		return nil
	}
	return s.edit(ctx, venueID, func(q *gen.Queries) error {
		if _, _, err := rawVenue(ctx, q, venueID); err != nil {
			return err
		}
		if err := saveKeys(ctx, q, venueID, values, s.clock.Now().UTC()); err != nil {
			return fmt.Errorf("saving how venue %d's till draws the menu: %w", venueID, err)
		}
		return nil
	})
}
