package people

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/mez-pos/mez/internal/db/gen"
	svcshift "github.com/mez-pos/mez/internal/service/shift"
)

// carryTipWeight moves a renamed role's tip weight to its new name (Phase 20
// Task 52). A weight names its role and a role not named weighs 1, so a
// weight left under the old name would undo it: a role at 0, the managers
// say, would be back in the pool by role weight, unseen. Only the venue's
// own weights are touched, and a venue that set none is given none. Weights
// that do not read are left as they are, for the Tips page to refuse as it
// does: a rename is not the place to mend them.
func carryTipWeight(ctx context.Context, q *gen.Queries, venueID int64, from, to string, now time.Time) error {
	if from == to {
		return nil
	}
	row, err := q.Setting(ctx, gen.SettingParams{VenueID: venueID, Key: svcshift.SettingTipRoleWeights})
	if errors.Is(err, sql.ErrNoRows) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("people: reading the tip weights: %w", err)
	}
	var weights map[string]int64
	if json.Unmarshal([]byte(row.Value), &weights) != nil {
		return nil
	}
	w, ok := weights[from]
	if !ok {
		return nil
	}
	moved := make(map[string]int64, len(weights))
	for role, n := range weights {
		if role != from {
			moved[role] = n
		}
	}
	moved[to] = w
	body, err := json.Marshal(moved)
	if err != nil {
		return fmt.Errorf("people: writing the tip weights: %w", err)
	}
	if err := q.SetSetting(ctx, gen.SetSettingParams{VenueID: venueID, Key: svcshift.SettingTipRoleWeights, Value: string(body), UpdatedAt: now}); err != nil {
		return fmt.Errorf("people: writing the tip weights: %w", err)
	}
	return nil
}
