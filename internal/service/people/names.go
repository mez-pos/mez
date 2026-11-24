package people

import (
	"context"
	"fmt"

	"github.com/mez-pos/mez/internal/db/gen"
	"github.com/mez-pos/mez/internal/domain/names"
)

// staffNameFree refuses a person's name that reads as one another active
// person has (EB-4, ADR-607): the sign-in screen, the shift and the reports
// name a person, so two of a name are told apart by nothing there. keep is
// the owner's word that both may have it. self is the person being saved, 0
// for a new one. It runs in the save's transaction.
func staffNameFree(ctx context.Context, q *gen.Queries, venueID, self int64, name string, keep bool) error {
	if keep {
		return nil
	}
	rows, err := q.StaffForVenue(ctx, venueID)
	if err != nil {
		return fmt.Errorf("people: reading staff names: %w", err)
	}
	list := make([]names.Row, len(rows))
	for i, r := range rows {
		list[i] = names.Row{ID: r.ID, Name: r.Name, Active: r.Active}
	}
	other, ok := names.Clash(list, self, name)
	if !ok {
		return nil
	}
	return fmt.Errorf("%w: %w", ErrNameInUse, &Invalid{Field: "name",
		Message: fmt.Sprintf("There is already someone called %s. On the sign-in screen and in the reports the two would read the same.", other.Name)})
}
