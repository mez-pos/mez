package api

import (
	"net/http"
	"time"

	"github.com/mez-pos/mez/internal/domain/order"
	svcorder "github.com/mez-pos/mez/internal/service/order"
)

// waitingOrderResponse is an order a guest waits on too long (Phase 19 Task
// 17c2, ADR-473): a ticket of it late in the kitchen by its station's own
// minutes, and where the rest of it is.
type waitingOrderResponse struct {
	ID string `json:"id"`
	// Number is its daily number, what names it without a table.
	Number  int64  `json:"number"`
	TableID int64  `json:"table_id,omitempty"`
	Table   string `json:"table,omitempty"`
	// Since is when its earliest late ticket was sent.
	Since time.Time `json:"since"`
	// Late, Cooking and AtPass are the stations, by name, with a ticket of
	// it late in the kitchen, in the kitchen in time, and on the pass. Held
	// is how many of its dishes wait for their course to be fired.
	Late    []string `json:"late"`
	Cooking []string `json:"cooking"`
	AtPass  []string `json:"at_pass"`
	Held    int      `json:"held"`
}

// waitingResponse is the orders waiting too long, the longest first, as of
// At. More says more orders were in the kitchen than were read.
type waitingResponse struct {
	At     time.Time              `json:"at"`
	Orders []waitingOrderResponse `json:"orders"`
	More   bool                   `json:"more"`
}

func toWaitingResponse(w svcorder.Waits) waitingResponse {
	out := waitingResponse{At: w.At.UTC(), Orders: make([]waitingOrderResponse, len(w.Orders)), More: w.More}
	stations := func(ts []order.Ticket) []string {
		names := []string{}
		seen := map[string]bool{}
		for _, t := range ts {
			if seen[t.Station] {
				continue
			}
			seen[t.Station] = true
			name := w.Stations[t.Station]
			if name == "" {
				name = t.Station
			}
			names = append(names, name)
		}
		return names
	}
	for i, o := range w.Orders {
		out.Orders[i] = waitingOrderResponse{
			ID: o.PublicID, Number: o.Number, TableID: o.TableID, Table: w.Tables[o.TableID],
			Since: o.Wait.Since.UTC(),
			Late:  stations(o.Wait.Late), Cooking: stations(o.Wait.Cooking), AtPass: stations(o.Wait.AtPass), Held: o.Wait.Held,
		}
	}
	return out
}

// listWaiting answers the orders a guest waits on too long, for the back
// office's Needs attention. It takes nothing: the venue's day, its stations'
// minutes and the moment are the server's.
func (s *Server) listWaiting(w http.ResponseWriter, r *http.Request) {
	waits, err := s.orders.Waiting(r.Context(), Meta(r).VenueID)
	if err != nil {
		s.writeOrderError(w, r, err)
		return
	}
	writeJSON(w, s.log, http.StatusOK, toWaitingResponse(waits))
}
