package menus

import (
	"context"
	"fmt"

	"github.com/mez-pos/mez/internal/db/gen"
	"github.com/mez-pos/mez/internal/domain/names"
)

// categoryNameFree refuses a category name that reads as one another
// category in use has (EB-4, ADR-606): the till's tabs show the name alone.
// keep is the owner's word that both may have it. self is the category being
// saved, 0 for a new one. It runs in the save's transaction.
func categoryNameFree(ctx context.Context, q *gen.Queries, venueID, self int64, name string, keep bool) error {
	if keep {
		return nil
	}
	rows, err := q.CategoryNames(ctx, venueID)
	if err != nil {
		return fmt.Errorf("menus: reading category names: %w", err)
	}
	list := make([]names.Row, len(rows))
	for i, r := range rows {
		list[i] = names.Row{ID: r.ID, Name: r.Name, Active: r.Active}
	}
	other, ok := names.Clash(list, self, name)
	if !ok {
		return nil
	}
	return nameInUse(fmt.Sprintf("There is already a category called %s. On the till the two would read the same.", other.Name))
}

// itemNameFree refuses an item name that reads as one another item in use
// has, in any category (EB-4, ADR-606): a kitchen ticket and a bill print
// the name alone, so a hot and an iced Latte read the same there. keep is
// the owner's word that both may have it. self is the item being saved, 0
// for a new one. It runs in the save's transaction.
func itemNameFree(ctx context.Context, q *gen.Queries, venueID, self int64, name string, keep bool) error {
	if keep {
		return nil
	}
	rows, err := q.ItemNames(ctx, venueID)
	if err != nil {
		return fmt.Errorf("menus: reading item names: %w", err)
	}
	list := make([]names.Row, len(rows))
	category := make(map[int64]string, len(rows))
	for i, r := range rows {
		list[i] = names.Row{ID: r.ID, Name: r.Name, Active: r.Active}
		category[r.ID] = r.CategoryName
	}
	other, ok := names.Clash(list, self, name)
	if !ok {
		return nil
	}
	return nameInUse(fmt.Sprintf("%s already has an item called %s. Tickets and bills print the name alone, so the two would read the same.",
		category[other.ID], other.Name))
}

func nameInUse(message string) error {
	return fmt.Errorf("%w: %w", ErrNameInUse, &Invalid{"name", message})
}
