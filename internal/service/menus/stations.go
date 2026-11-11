package menus

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"github.com/mez-pos/mez/internal/db"
	"github.com/mez-pos/mez/internal/db/gen"
	"github.com/mez-pos/mez/internal/domain/kitchen"
)

// ErrStationNotFound means the station is not this venue's.
var ErrStationNotFound = errors.New("no such station at this venue")

// maxCodeLength is the schema's limit on a station's code.
const maxCodeLength = 32

// StationInput is a station as the editor sends it. The code is what a line
// snapshots and what the kitchen stream routes on, so it is chosen once, when
// the station is made, and never changes. Empty takes one from the name.
// WarnMinutes and LateMinutes are when its tickets are Waiting and Late on
// its board (ADR-447); left out (or 0, which is the same in JSON), a new
// station takes its code's (a bar's 3 and 6, any other's 8 and 15) and a
// saved one keeps its own. Below 0 is refused, as Waiting before a minute is.
// SkipPreparing and ReadyWhenDone are how its tickets move (ADR-451): left
// out, a new station takes its code's (a bar skips Preparing) and a saved
// one keeps its own, so an editor that does not know them changes nothing.
// Kind is prep or expo (ADR-453), chosen when the station is made, empty
// for prep, and never changed after: an edit's is not read.
type StationInput struct {
	Code          string              `json:"code"`
	Name          string              `json:"name"`
	Kind          kitchen.StationKind `json:"kind,omitempty"`
	WarnMinutes   int64               `json:"warn_minutes,omitempty"`
	LateMinutes   int64               `json:"late_minutes,omitempty"`
	SkipPreparing *bool               `json:"skip_preparing,omitempty"`
	ReadyWhenDone *bool               `json:"ready_when_done,omitempty"`
}

// settings is set with what in changes, checked.
func (in StationInput) settings(set kitchen.Settings) (kitchen.Settings, error) {
	if in.WarnMinutes != 0 {
		set.WarnMinutes = in.WarnMinutes
	}
	if in.LateMinutes != 0 {
		set.LateMinutes = in.LateMinutes
	}
	if p := set.Check(); p != nil {
		return kitchen.Settings{}, &Invalid{p.Field, p.Message}
	}
	if in.SkipPreparing != nil {
		set.SkipPreparing = *in.SkipPreparing
	}
	if in.ReadyWhenDone != nil {
		set.ReadyWhenDone = *in.ReadyWhenDone
	}
	return set, nil
}

// RetireInput says where what a station or course carries goes when it is
// retired: the id of another one in service. It may be left out when
// nothing needs to go anywhere.
type RetireInput struct {
	MoveTo int64 `json:"move_to"`
}

// StationRetired is what retiring a station moved.
type StationRetired struct {
	ItemsMoved int64 `json:"items_moved"`
	// PrinterMoved is true when the station's printer now serves the station
	// its items went to. The printer is left alone, and the station it came
	// from stops printing, when the other already had one.
	PrinterMoved bool `json:"printer_moved"`
}

// CreateStation adds a station at the end of the list.
func (s *Service) CreateStation(ctx context.Context, venueID int64, in StationInput) (int64, error) {
	name, err := cleanName(in.Name)
	if err != nil {
		return 0, err
	}
	code, err := stationCode(in.Code, name)
	if err != nil {
		return 0, err
	}
	kind := in.Kind
	if kind == "" {
		kind = kitchen.StationPrep
	}
	if !kind.Valid() {
		return 0, &Invalid{"kind", "A station is a prep station, where items are made, or an expo."}
	}
	set, err := in.settings(kitchen.DefaultSettings(code))
	if err != nil {
		return 0, err
	}
	if !kind.Makes() {
		// An expo makes nothing: no Preparing to skip, no dishes to finish.
		set.Flow = kitchen.Flow{}
	}
	now := s.now()
	var id int64
	err = s.edit(ctx, venueID, func(q *gen.Queries) error {
		next, err := q.NextStationSort(ctx, venueID)
		if err != nil {
			return fmt.Errorf("menus: next station place: %w", err)
		}
		id, err = q.CreateStation(ctx, gen.CreateStationParams{
			VenueID: venueID, Code: code, Name: name, SortOrder: next,
			WarnMinutes: set.WarnMinutes, LateMinutes: set.LateMinutes, SkipPreparing: set.SkipPreparing, ReadyWhenDone: set.ReadyWhenDone,
			Kind: string(kind), CreatedAt: now, UpdatedAt: now,
		})
		if db.IsUniqueViolation(err) {
			return &Invalid{"code", fmt.Sprintf("A station already uses the code %q. Give this one a code of its own.", code)}
		}
		return err
	})
	return id, err
}

// RenameStation changes a station's name, its minutes (ADR-447) and its flow
// (ADR-451). Its code stays; what is left out stays as it is.
func (s *Service) RenameStation(ctx context.Context, venueID, id int64, in StationInput) error {
	name, err := cleanName(in.Name)
	if err != nil {
		return err
	}
	return s.edit(ctx, venueID, func(q *gen.Queries) error {
		row, err := q.StationForEdit(ctx, gen.StationForEditParams{VenueID: venueID, ID: id})
		if errors.Is(err, sql.ErrNoRows) {
			return ErrStationNotFound
		}
		if err != nil {
			return fmt.Errorf("menus: reading station %d: %w", id, err)
		}
		set, err := in.settings(kitchen.Settings{
			Timing: kitchen.Timing{WarnMinutes: row.WarnMinutes, LateMinutes: row.LateMinutes},
			Flow:   kitchen.Flow{SkipPreparing: row.SkipPreparing, ReadyWhenDone: row.ReadyWhenDone},
		})
		if err != nil {
			return err
		}
		if !kitchen.StationKind(row.Kind).Makes() {
			set.Flow = kitchen.Flow{}
		}
		now := s.now()
		n, err := q.RenameStation(ctx, gen.RenameStationParams{Name: name, Now: now, VenueID: venueID, ID: id})
		if err := oneRow(n, err, ErrStationNotFound); err != nil {
			return err
		}
		n, err = q.SetStationSettings(ctx, gen.SetStationSettingsParams{
			WarnMinutes: set.WarnMinutes, LateMinutes: set.LateMinutes, SkipPreparing: set.SkipPreparing, ReadyWhenDone: set.ReadyWhenDone,
			Now: now, VenueID: venueID, ID: id,
		})
		return oneRow(n, err, ErrStationNotFound)
	})
}

// OrderStations puts the stations in the order given. ids must name every
// station the venue has, retired ones included, once each.
func (s *Service) OrderStations(ctx context.Context, venueID int64, ids []int64) error {
	return s.edit(ctx, venueID, func(q *gen.Queries) error {
		have, err := q.StationIDs(ctx, venueID)
		if err != nil {
			return fmt.Errorf("menus: reading stations: %w", err)
		}
		now := s.now()
		return resort(have, ids, ErrStationNotFound, func(id, sort int64) (int64, error) {
			return q.SetStationSort(ctx, gen.SetStationSortParams{SortOrder: sort, Now: now, VenueID: venueID, ID: id})
		})
	})
}

// RetireStation takes a station out of service. Its items and its printer
// must go somewhere: in.MoveTo names another station in service, which takes
// every item (retired ones too, so none is brought back onto a station that is
// gone) and the printer, if it has none of its own. A station with a ticket
// still to make is refused: its display would no longer offer it, and nobody
// could mark the ticket ready (BO-56, ADR-533).
//
// A venue keeps at least one station in service that makes items, and an
// expo takes none (ADR-453). Retiring one already retired changes nothing.
func (s *Service) RetireStation(ctx context.Context, venueID, id int64, in RetireInput) (StationRetired, error) {
	var out StationRetired
	// Dishes rung up for it and not yet sent would go to it when sent, and no
	// board offers it then (BO-56, ADR-534). Asked before the edit's write: the
	// orders are read on their own, never inside this transaction.
	if err := s.nothingWaitsFor(ctx, venueID, id); err != nil {
		return out, err
	}
	err := s.edit(ctx, venueID, func(q *gen.Queries) error {
		st, err := q.StationRouting(ctx, gen.StationRoutingParams{VenueID: venueID, ID: id})
		if errors.Is(err, sql.ErrNoRows) {
			return fmt.Errorf("%w: %d", ErrStationNotFound, id)
		}
		if err != nil {
			return fmt.Errorf("menus: reading station %d: %w", id, err)
		}
		if !st.Active {
			return nil
		}
		if kitchen.StationKind(st.Kind).Makes() {
			live, err := q.ActivePrepStationCount(ctx, venueID)
			if err != nil {
				return fmt.Errorf("menus: counting stations: %w", err)
			}
			if live < 2 {
				return &Invalid{"id", "This is the only station in service that makes items. Add another before retiring it."}
			}
		}
		// Its tickets still to make would be stranded: its display no longer offers it (BO-56, ADR-533).
		making, err := q.StationTicketsToMake(ctx, gen.StationTicketsToMakeParams{VenueID: venueID, StationID: id})
		if err != nil {
			return fmt.Errorf("menus: counting station %d's tickets: %w", id, err)
		}
		if making > 0 {
			return &Invalid{"id", fmt.Sprintf("This station still has %s to make. Mark %s ready before retiring it.", tickets(making), them(making))}
		}
		items, err := q.ItemCountForStation(ctx, gen.ItemCountForStationParams{VenueID: venueID, StationID: id})
		if err != nil {
			return fmt.Errorf("menus: counting station %d's items: %w", id, err)
		}
		if items > 0 || st.PrinterID.Valid {
			target, err := q.StationRouting(ctx, gen.StationRoutingParams{VenueID: venueID, ID: in.MoveTo})
			switch {
			case in.MoveTo == 0:
				return &Invalid{"move_to", "Choose the station its items and printer go to."}
			case in.MoveTo == id:
				return &Invalid{"move_to", "Choose a different station."}
			case errors.Is(err, sql.ErrNoRows):
				return &Invalid{"move_to", "That is not a station here."}
			case err != nil:
				return fmt.Errorf("menus: reading station %d: %w", in.MoveTo, err)
			case !target.Active:
				return &Invalid{"move_to", "That station is retired. Choose one in service."}
			case !kitchen.StationKind(target.Kind).Makes():
				return &Invalid{"move_to", "An expo makes nothing. Choose a station where items are made."}
			}
			now := s.now()
			if out.ItemsMoved, err = q.MoveStationItems(ctx, gen.MoveStationItemsParams{
				ToStation: in.MoveTo, Now: now, VenueID: venueID, FromStation: id,
			}); err != nil {
				return fmt.Errorf("menus: moving station %d's items: %w", id, err)
			}
			if st.PrinterID.Valid {
				if !target.PrinterID.Valid {
					if _, err := q.SetStationPrinterByID(ctx, gen.SetStationPrinterByIDParams{
						PrinterID: st.PrinterID, Now: now, VenueID: venueID, ID: in.MoveTo,
					}); err != nil {
						return fmt.Errorf("menus: giving station %d the printer: %w", in.MoveTo, err)
					}
					out.PrinterMoved = true
				}
				if _, err := q.SetStationPrinterByID(ctx, gen.SetStationPrinterByIDParams{Now: now, VenueID: venueID, ID: id}); err != nil {
					return fmt.Errorf("menus: freeing station %d's printer: %w", id, err)
				}
			}
		}
		n, err := q.SetStationActive(ctx, gen.SetStationActiveParams{Active: false, Now: s.now(), VenueID: venueID, ID: id})
		return oneRow(n, err, ErrStationNotFound)
	})
	return out, err
}

// RestoreStation brings a station back into service. What was moved off it
// stays where it went.
func (s *Service) RestoreStation(ctx context.Context, venueID, id int64) error {
	return s.edit(ctx, venueID, func(q *gen.Queries) error {
		n, err := q.SetStationActive(ctx, gen.SetStationActiveParams{Active: true, Now: s.now(), VenueID: venueID, ID: id})
		return oneRow(n, err, ErrStationNotFound)
	})
}

// stationCode is the code a station is made with: the one given, or one
// made from its name. It is what the schema accepts: a lowercase letter, then
// lowercase letters, digits, hyphens and underscores, up to 32.
func stationCode(given, name string) (string, error) {
	code := strings.TrimSpace(given)
	if code == "" {
		code = slug(name)
		if code == "" {
			return "", &Invalid{"code", "Give it a code of lowercase letters and digits, like bar."}
		}
		return code, nil
	}
	if !validCode(code) {
		return "", &Invalid{"code", "Use lowercase letters, digits, - and _, starting with a letter, up to 32 characters."}
	}
	return code, nil
}

// slug is a name as a code: lowercase letters and digits, runs of anything
// else made one hyphen. Empty when nothing usable starts with a letter.
func slug(name string) string {
	var b strings.Builder
	dash := false
	for _, r := range strings.ToLower(name) {
		switch {
		case r >= 'a' && r <= 'z', r >= '0' && r <= '9' && b.Len() > 0:
			if dash {
				b.WriteByte('-')
				dash = false
			}
			b.WriteRune(r)
		case b.Len() > 0:
			dash = true
		}
	}
	out := b.String()
	if len(out) > maxCodeLength {
		out = strings.TrimRight(out[:maxCodeLength], "-")
	}
	return out
}

func validCode(code string) bool {
	if len(code) < 1 || len(code) > maxCodeLength || code[0] < 'a' || code[0] > 'z' {
		return false
	}
	return strings.Trim(code, "abcdefghijklmnopqrstuvwxyz0123456789_-") == ""
}

// tickets is "1 ticket" or "3 tickets"; them is "it" or "them", to match.
func tickets(n int64) string {
	if n == 1 {
		return "1 ticket"
	}
	return fmt.Sprintf("%d tickets", n)
}

func them(n int64) string {
	if n == 1 {
		return "it"
	}
	return "them"
}

// nothingWaitsFor refuses a station that dishes on open orders still wait to
// go to (BO-56, ADR-534). A station not found, or retired already, is left to
// RetireStation to answer.
func (s *Service) nothingWaitsFor(ctx context.Context, venueID, id int64) error {
	if s.unsent == nil {
		return nil
	}
	st, err := s.db.Queries().StationRouting(ctx, gen.StationRoutingParams{VenueID: venueID, ID: id})
	if errors.Is(err, sql.ErrNoRows) || (err == nil && !st.Active) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("menus: reading station %d: %w", id, err)
	}
	n, err := s.unsent(ctx, venueID, st.Code)
	if err != nil {
		return fmt.Errorf("menus: counting what waits for station %d: %w", id, err)
	}
	if n == 0 {
		return nil
	}
	items, has, them := "1 item", "has", "it"
	if n > 1 {
		items, has, them = fmt.Sprintf("%d items", n), "have", "them"
	}
	return &Invalid{"id", fmt.Sprintf("%s rung up for this station %s not gone to it yet. Send or void %s before retiring it.", items, has, them)}
}
