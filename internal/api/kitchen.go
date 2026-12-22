package api

import (
	"context"
	"maps"
	"net/http"
	"slices"
	"strconv"
	"time"

	"github.com/mez-pos/mez/internal/auth"
	"github.com/mez-pos/mez/internal/domain/kitchen"
	"github.com/mez-pos/mez/internal/domain/order"
	svcorder "github.com/mez-pos/mez/internal/service/order"
)

// The kitchen display's API (phase 08, Task 4, ADR-090): a station's board,
// and bump and recall. A person signed in on a terminal who may see the
// kitchen uses it too (ADR-179). A device paired as a kitchen display uses it with no
// staff sign-in, since a wall-mounted screen has nobody to type a PIN; the
// events it appends carry the device, and actor 0.

// Kitchen is what the kitchen display needs of the orders. *order.Service
// is the implementation; it is part of Orders.
type Kitchen interface {
	Bump(ctx context.Context, meta svcorder.Meta, orderID int64, cmd svcorder.BumpTicket) (svcorder.Result, error)
	ClearTicket(ctx context.Context, meta svcorder.Meta, orderID int64, cmd svcorder.BumpTicket) (svcorder.Result, error)
	Recall(ctx context.Context, meta svcorder.Meta, orderID int64, cmd svcorder.BumpTicket) (svcorder.Result, error)
	UndoReady(ctx context.Context, meta svcorder.Meta, orderID int64, cmd svcorder.BumpTicket) (svcorder.Result, error)
	MarkLine(ctx context.Context, meta svcorder.Meta, orderID int64, cmd svcorder.LineDone) (svcorder.Result, error)
	Start(ctx context.Context, meta svcorder.Meta, orderID int64, cmd svcorder.BumpTicket) (svcorder.Result, error)
	Serve(ctx context.Context, meta svcorder.Meta, orderID int64, cmd svcorder.ServeTickets) (svcorder.Result, error)
	Unserve(ctx context.Context, meta svcorder.Meta, orderID int64, cmd svcorder.ServeTickets) (svcorder.Result, error)
	Board(ctx context.Context, venueID int64, station string) (svcorder.Board, error)
	Expo(ctx context.Context, venueID int64, station string) (svcorder.ExpoBoard, error)
	Done(ctx context.Context, venueID int64, station string) (svcorder.Done, error)
	ExpoDone(ctx context.Context, venueID int64, station string) (svcorder.ExpoDone, error)
}

// kitchenLineResponse is a line as the pass reads it: what to make.
type kitchenLineResponse struct {
	ID        int64                     `json:"id"`
	Name      string                    `json:"name"`
	Qty       int64                     `json:"qty"`
	Course    int64                     `json:"course"`
	Modifiers []kitchenModifierResponse `json:"modifiers"`
	Notes     []string                  `json:"notes"`
	Status    order.LineStatus          `json:"status"` // a line voided after it was sent shows struck
	// VoidReason is why a voided line was taken off, its reason code
	// ("guest_changed_mind"), for its chip (ADR-446).
	VoidReason string `json:"void_reason,omitempty"`
	// Done is the dish made ahead of its ticket (ADR-449).
	Done bool `json:"done"`
	// DoneUnits is which of its portions are made, counted from 1 (ADR-742). A
	// line marked done whole is Done and names none.
	DoneUnits []int64 `json:"done_units,omitempty"`
}

// kitchenModifierResponse is one of a line's choices on the pass, and its
// kind: a removal or an allergy is drawn red with a glyph, a plain choice
// (no kind) as it always was (ADR-445).
type kitchenModifierResponse struct {
	Name string             `json:"name"`
	Kind order.ModifierKind `json:"kind,omitempty"`
}

type kitchenTicketResponse struct {
	OrderID string `json:"order_id"`
	// Number is the order's daily number, "#0142" on the card (ADR-431): what names a counter ticket; 0 on
	// an order opened before numbers existed, which a screen names otherwise.
	Number    int64 `json:"number"`
	TicketSeq int64 `json:"ticket_seq"`
	// Round is which send to this station the ticket is for its order: 1
	// for the first, 2 for the next, an add-on or a later course (KDS-12).
	Round     int                   `json:"round"`
	Station   string                `json:"station"`
	Status    kitchen.TicketStatus  `json:"status"`
	SentAt    time.Time             `json:"sent_at"`
	StartedAt *time.Time            `json:"started_at,omitempty"` // when a cook picked it up, if one has
	ReadyAt   *time.Time            `json:"ready_at,omitempty"`
	ServedAt  *time.Time            `json:"served_at,omitempty"` // when it was served from the pass (ADR-452), if it was
	Channel   order.Channel         `json:"channel"`
	Service   order.ServiceType     `json:"service"` // dine_in, takeaway or delivery: what the pass boxes up
	TableID   int64                 `json:"table_id,omitempty"`
	Table     string                `json:"table,omitempty"` // its name, and any joined to it: "T4 + T7"
	Covers    int64                 `json:"covers"`
	Notes     []string              `json:"notes"` // the order's own notes: "birthday, candle on the cake"
	Lines     []kitchenLineResponse `json:"lines"`
	// SentBy is who sent it, by name: empty for a guest's order from a
	// table's phone (ADR-446).
	SentBy string `json:"sent_by,omitempty"`
	// ChangedSeq is the order's event that last changed what to make, or
	// where it goes, since it was sent (a line voided or noted, the order
	// noted, the party moved before it was served, ADR-589); 0 for none. A
	// display flashes CHANGED until it has seen this one (ADR-446).
	ChangedSeq int64 `json:"changed_seq,omitempty"`
}

// kitchenStatsResponse is a station's trading day so far (D10, "Today's
// stats"): the tickets it was sent, those still in the kitchen and those put
// on the pass, and how long from sent to ready.
type kitchenStatsResponse struct {
	Sent      int64 `json:"sent"`
	InKitchen int64 `json:"in_kitchen"`
	Ready     int64 `json:"ready"`
	// AverageSeconds is the mean from sent to ready. Zero until one is ready.
	AverageSeconds int64 `json:"average_seconds"`
	// Slowest is the ready ticket that took longest, named by its first dish.
	Slowest *kitchenSlowestResponse `json:"slowest,omitempty"`
}

type kitchenSlowestResponse struct {
	Name    string `json:"name"`
	More    int64  `json:"more"` // the other dishes on the same ticket
	Seconds int64  `json:"seconds"`
}

// kitchenComingResponse is a course a station has not been sent yet, on an
// order that has already sent it something: what is coming (ADR-181).
type kitchenComingResponse struct {
	OrderID string              `json:"order_id"`
	Number  int64               `json:"number"` // the order's daily number (ADR-431); 0 from before numbers
	Service order.ServiceType   `json:"service"`
	TableID int64               `json:"table_id,omitempty"`
	Table   string              `json:"table,omitempty"`
	Covers  int64               `json:"covers"`
	Course  int64               `json:"course"`
	Lines   []kitchenComingLine `json:"lines"`
}

type kitchenComingLine struct {
	Name string `json:"name"`
	Qty  int64  `json:"qty"`
}

type kitchenBoardResponse struct {
	Station string                  `json:"station"`
	Tickets []kitchenTicketResponse `json:"tickets"`
	// Stats is the station's trading day so far.
	Stats kitchenStatsResponse `json:"stats"`
	// Coming is the next few courses held back for the station, from the
	// orders open longest; ComingMore is how many more wait behind them.
	Coming     []kitchenComingResponse `json:"coming"`
	ComingMore int64                   `json:"coming_more"`
	// RecallMinutes is how long a bumped ticket stays to be recalled.
	RecallMinutes int64 `json:"recall_minutes"`
	// WarnAfterMinutes and LateAfterMinutes are the station's (ADR-447): a
	// ticket is Waiting, then Late, this long after it was sent.
	WarnAfterMinutes int64 `json:"warn_after_minutes"`
	LateAfterMinutes int64 `json:"late_after_minutes"`
	// SkipPreparing and ReadyWhenDone are the station's flow (ADR-451): a
	// new ticket's one button is Ready, and the tap on a ticket's last dish
	// puts it on the pass.
	SkipPreparing bool `json:"skip_preparing"`
	ReadyWhenDone bool `json:"ready_when_done"`
	// Shift is whether the venue is taking orders (EK-8, ADR-594): with no
	// shift open, or its drawer counted, no ticket comes, and an empty board
	// says so.
	Shift svcorder.ShiftState `json:"shift"`
}

// expoOrderResponse is one order on the expo's board (ADR-453): its tickets
// in the kitchen or on the pass, every station's, in the order sent. Each
// carries the order's table, number and notes, as a station's ticket does.
type expoOrderResponse struct {
	OrderID string                  `json:"order_id"`
	Tickets []kitchenTicketResponse `json:"tickets"`
}

// expoStationResponse names a station by its code, for "Kitchen · Ready".
type expoStationResponse struct {
	Code string `json:"code"`
	Name string `json:"name"`
}

// expoBoardResponse is the expo's board: the orders with a ticket in the
// kitchen or on the pass, the one sent longest ago first.
type expoBoardResponse struct {
	Station string              `json:"station"`
	Orders  []expoOrderResponse `json:"orders"`
	// More is true when more orders wait than the board reads: the newest
	// are left off whole.
	More     bool                  `json:"more"`
	Stations []expoStationResponse `json:"stations"`
	// RecallMinutes is how long a ticket stays on the pass, here as on its
	// station's board; WarnAfterMinutes and LateAfterMinutes are the expo
	// station's own (ADR-447).
	RecallMinutes    int64 `json:"recall_minutes"`
	WarnAfterMinutes int64 `json:"warn_after_minutes"`
	LateAfterMinutes int64 `json:"late_after_minutes"`
	// Shift is whether the venue is taking orders, as on a station's board.
	Shift svcorder.ShiftState `json:"shift"`
}

// kitchenDoneResponse is a station's done drawer (ADR-455): its tickets made
// today and off its pass, served or past the recall window, the newest on
// the pass first; more when the day holds more than the drawer.
type kitchenDoneResponse struct {
	Station string                  `json:"station"`
	Tickets []kitchenTicketResponse `json:"tickets"`
	More    bool                    `json:"more"`
}

// expoDoneResponse is the expo's Done today (Phase 20 Task 25d2, ADR-593):
// the orders served today, the one served last first, each with its tickets
// served today (served_at says when each went) and those still on the board,
// in the kitchen or on the pass (no served_at); more when the day served more
// orders than the drawer holds.
type expoDoneResponse struct {
	Station string              `json:"station"`
	Orders  []expoOrderResponse `json:"orders"`
	More    bool                `json:"more"`
}

func (s *Server) mountKitchen(mux *http.ServeMux) {
	if s.devices == nil || s.orders == nil {
		return
	}
	handle := func(pattern string, p auth.Permission, h http.HandlerFunc) {
		mux.Handle(pattern, s.requireDevice(s.kitchenAccess(p, h)))
	}
	// Seeing the board and moving its tickets are two permissions for a
	// person (ADR-180); a kitchen display does both.
	handle("GET /api/v1/kitchen/{station}/tickets", auth.PermKitchenView, s.kitchenBoard)
	// The expo's board: every station's tickets in the kitchen or on the pass, a table's together (ADR-453).
	handle("GET /api/v1/kitchen/{station}/expo", auth.PermKitchenView, s.expoBoard)
	// The orders the expo served today, what went and when: its Done today (ADR-593).
	handle("GET /api/v1/kitchen/{station}/expo/done", auth.PermKitchenView, s.expoDone)
	// A station's tickets made today and gone from its pass: the done drawer (ADR-455).
	handle("GET /api/v1/kitchen/{station}/done", auth.PermKitchenView, s.kitchenDone)
	handle("POST /api/v1/kitchen/orders/{id}/tickets/{seq}/start", auth.PermKitchenWork, s.kitchenMove(s.orders.Start))
	handle("POST /api/v1/kitchen/orders/{id}/tickets/{seq}/bump", auth.PermKitchenWork, s.kitchenMove(s.orders.Bump))
	handle("POST /api/v1/kitchen/orders/{id}/tickets/{seq}/recall", auth.PermKitchenWork, s.kitchenMove(s.orders.Recall))
	// A Ready undone in its first seconds: back as it was, its dishes as they were (ADR-597); a recall is made again.
	handle("POST /api/v1/kitchen/orders/{id}/tickets/{seq}/unready", auth.PermKitchenWork, s.kitchenMove(s.orders.UndoReady))
	// A ticket whose every dish was voided: off the board, never onto the pass (KDS-43, ADR-533).
	handle("POST /api/v1/kitchen/orders/{id}/tickets/{seq}/clear", auth.PermKitchenWork, s.kitchenMove(s.orders.ClearTicket))
	// One dish on a ticket made ahead of it, or not after all (ADR-449).
	handle("POST /api/v1/kitchen/orders/{id}/tickets/{seq}/lines/{line}/done", auth.PermKitchenWork, s.kitchenLine(true))
	handle("POST /api/v1/kitchen/orders/{id}/tickets/{seq}/lines/{line}/undone", auth.PermKitchenWork, s.kitchenLine(false))
	// The expo's Served: an order's tickets, named, from the pass to the guest, every station's at once, and its Undo (ADR-452).
	handle("POST /api/v1/kitchen/orders/{id}/served", auth.PermKitchenWork, s.kitchenServe(s.orders.Serve))
	handle("POST /api/v1/kitchen/orders/{id}/unserved", auth.PermKitchenWork, s.kitchenServe(s.orders.Unserve))
}

// kitchenServe serves an order's tickets from the pass, or puts them back,
// and answers with the order: Served is a table's, across stations, so no
// one station's board is the answer. The body names the tickets.
func (s *Server) kitchenServe(move func(context.Context, svcorder.Meta, int64, svcorder.ServeTickets) (svcorder.Result, error)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		bodyCommand(s, w, r, move)
	}
}

// kitchenAccess lets the kitchen's API be used two ways (ADR-090, ADR-179).
// A device paired as a kitchen display gets in as it is: a screen on a wall
// has nobody to sign in, and its moves carry the device and actor 0. Any
// other device gets in for a person signed in on it who holds p: a cook at a
// shared tablet, whose moves carry their name. p is kitchen.view to read the
// board and kitchen.work to move a ticket (ADR-180), so someone who sells
// can look at the pass and cannot clear it.
func (s *Server) kitchenAccess(p auth.Permission, next http.HandlerFunc) http.Handler {
	var staffed http.Handler
	if s.staff != nil {
		staffed = s.requireStaff(s.requirePermission(p, next))
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		dev, ok := DeviceFrom(r.Context())
		switch {
		case ok && dev.Kind == auth.KindKitchen:
			next(w, r)
		case ok && staffed != nil:
			staffed.ServeHTTP(w, r)
		default:
			writeError(w, s.log, http.StatusForbidden, CodeForbidden, "This is for a device paired as a kitchen display.")
		}
	})
}

func (s *Server) kitchenBoard(w http.ResponseWriter, r *http.Request) {
	s.writeBoard(w, r, r.PathValue("station"))
}

// kitchenDone answers with a station's done drawer.
func (s *Server) kitchenDone(w http.ResponseWriter, r *http.Request) {
	station := r.PathValue("station")
	done, err := s.orders.Done(r.Context(), Meta(r).VenueID, station)
	if err != nil {
		s.writeOrderError(w, r, err)
		return
	}
	out := kitchenDoneResponse{Station: station, Tickets: make([]kitchenTicketResponse, 0, len(done.Tickets)), More: done.More}
	for _, bt := range done.Tickets {
		out.Tickets = append(out.Tickets, kitchenTicket(bt, done.Tables, done.Staff))
	}
	writeJSON(w, s.log, http.StatusOK, out)
}

// expoBoard answers with the expo's board, timed by the station named.
func (s *Server) expoBoard(w http.ResponseWriter, r *http.Request) {
	station := r.PathValue("station")
	board, err := s.orders.Expo(r.Context(), Meta(r).VenueID, station)
	if err != nil {
		s.writeOrderError(w, r, err)
		return
	}
	out := expoBoardResponse{
		Station: station, Orders: make([]expoOrderResponse, 0, len(board.Orders)), More: board.More, Stations: make([]expoStationResponse, 0, len(board.Stations)),
		RecallMinutes:    int64(svcorder.RecallWindow / time.Minute),
		WarnAfterMinutes: int64(board.WarnAfter / time.Minute),
		LateAfterMinutes: int64(board.LateAfter / time.Minute),
		Shift:            board.Shift,
	}
	for _, o := range board.Orders {
		eo := expoOrderResponse{OrderID: o.PublicID, Tickets: make([]kitchenTicketResponse, 0, len(o.Tickets))}
		for _, bt := range o.Tickets {
			eo.Tickets = append(eo.Tickets, kitchenTicket(bt, board.Tables, board.Staff))
		}
		out.Orders = append(out.Orders, eo)
	}
	for _, code := range slices.Sorted(maps.Keys(board.Stations)) {
		out.Stations = append(out.Stations, expoStationResponse{Code: code, Name: board.Stations[code]})
	}
	writeJSON(w, s.log, http.StatusOK, out)
}

// expoDone answers with the expo's Done today.
func (s *Server) expoDone(w http.ResponseWriter, r *http.Request) {
	station := r.PathValue("station")
	done, err := s.orders.ExpoDone(r.Context(), Meta(r).VenueID, station)
	if err != nil {
		s.writeOrderError(w, r, err)
		return
	}
	out := expoDoneResponse{Station: station, Orders: make([]expoOrderResponse, 0, len(done.Orders)), More: done.More}
	for _, o := range done.Orders {
		eo := expoOrderResponse{OrderID: o.PublicID, Tickets: make([]kitchenTicketResponse, 0, len(o.Tickets))}
		for _, bt := range o.Tickets {
			eo.Tickets = append(eo.Tickets, kitchenTicket(bt, done.Tables, done.Staff))
		}
		out.Orders = append(out.Orders, eo)
	}
	writeJSON(w, s.log, http.StatusOK, out)
}

// kitchenLine marks a dish on a ticket done, or not (ADR-449), and answers
// with its station's board as it now stands. ?unit= names one portion of it
// (ADR-742); without it, the whole line.
func (s *Server) kitchenLine(done bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		orderID, ok := s.resolveOrder(w, r)
		if !ok {
			return
		}
		seq, ok := s.pathID(w, r, "seq")
		if !ok {
			return
		}
		line, ok := s.pathID(w, r, "line")
		if !ok {
			return
		}
		var unit int64
		if q := r.URL.Query(); q.Has("unit") {
			n, err := strconv.ParseInt(q.Get("unit"), 10, 64)
			if err != nil || n < 1 {
				writeError(w, s.log, http.StatusBadRequest, CodeInvalidRequest, "unit is a portion of the dish, counted from 1.")
				return
			}
			unit = n
		}
		res, err := s.orders.MarkLine(r.Context(), Meta(r), orderID, svcorder.LineDone{TicketSeq: seq, LineID: line, Unit: unit, Done: done})
		if err != nil {
			s.writeOrderError(w, r, err)
			return
		}
		station := ""
		for _, t := range res.State.Tickets {
			if t.Seq == seq {
				station = t.Station
			}
		}
		s.writeBoard(w, r, station)
	}
}

// kitchenMove starts a ticket, bumps it or recalls it, and answers with
// its station's board as it now stands.
func (s *Server) kitchenMove(move func(context.Context, svcorder.Meta, int64, svcorder.BumpTicket) (svcorder.Result, error)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		orderID, ok := s.resolveOrder(w, r)
		if !ok {
			return
		}
		seq, ok := s.pathID(w, r, "seq")
		if !ok {
			return
		}
		res, err := move(r.Context(), Meta(r), orderID, svcorder.BumpTicket{TicketSeq: seq})
		if err != nil {
			s.writeOrderError(w, r, err)
			return
		}
		station := ""
		for _, t := range res.State.Tickets {
			if t.Seq == seq {
				station = t.Station
			}
		}
		s.writeBoard(w, r, station)
	}
}

func (s *Server) writeBoard(w http.ResponseWriter, r *http.Request, station string) {
	if station == "" {
		writeError(w, s.log, http.StatusBadRequest, CodeInvalidRequest, "Name the station.")
		return
	}
	board, err := s.orders.Board(r.Context(), Meta(r).VenueID, station)
	if err != nil {
		s.writeOrderError(w, r, err)
		return
	}
	out := kitchenBoardResponse{
		Station: station, Tickets: make([]kitchenTicketResponse, 0, len(board.Tickets)),
		RecallMinutes:    int64(svcorder.RecallWindow / time.Minute),
		WarnAfterMinutes: int64(board.WarnAfter / time.Minute),
		LateAfterMinutes: int64(board.LateAfter / time.Minute),
		SkipPreparing:    board.Flow.SkipPreparing,
		ReadyWhenDone:    board.Flow.ReadyWhenDone,
		Shift:            board.Shift,
	}
	for _, bt := range board.Tickets {
		out.Tickets = append(out.Tickets, kitchenTicket(bt, board.Tables, board.Staff))
	}
	out.Coming, out.ComingMore = make([]kitchenComingResponse, 0, len(board.Coming)), board.ComingMore
	for _, c := range board.Coming {
		coming := kitchenComingResponse{
			OrderID: c.PublicID, Number: c.Order.Number, Service: c.Order.Service, TableID: c.Order.TableID, Table: tableNames(c.Order, board.Tables),
			Covers: c.Order.Covers, Course: c.Course, Lines: []kitchenComingLine{},
		}
		for _, l := range c.Order.Lines {
			if slices.Contains(c.LineIDs, l.ID) {
				coming.Lines = append(coming.Lines, kitchenComingLine{Name: l.Name, Qty: l.Qty})
			}
		}
		out.Coming = append(out.Coming, coming)
	}
	day := board.Day
	out.Stats = kitchenStatsResponse{Sent: day.Sent, InKitchen: day.InKitchen, Ready: day.Ready, AverageSeconds: int64(day.Average / time.Second)}
	if slow := day.SlowestDish; slow != nil {
		out.Stats.Slowest = &kitchenSlowestResponse{Name: slow.Name, More: slow.More, Seconds: int64(slow.Took / time.Second)}
	}
	writeJSON(w, s.log, http.StatusOK, out)
}

// tableNames is where an order sits, by name, with any tables joined to
// it: "T4 + T7". Empty for an order with no table.
func tableNames(o order.State, tables map[int64]string) string {
	var out string
	for _, id := range o.Tables() {
		name := tables[id]
		if name == "" {
			continue
		}
		if out != "" {
			out += " + "
		}
		out += name
	}
	return out
}

func kitchenTicket(bt svcorder.BoardTicket, tables, staff map[int64]string) kitchenTicketResponse {
	t, o := bt.Ticket, bt.Order
	out := kitchenTicketResponse{
		OrderID: bt.PublicID, Number: o.Number, TicketSeq: t.Seq, Round: o.TicketRound(t), Station: t.Station, Status: t.Status, SentAt: t.At.UTC(),
		Channel: o.Channel, Service: o.Service, TableID: o.TableID, Covers: o.Covers, Notes: []string{}, Lines: []kitchenLineResponse{},
		SentBy: staff[t.SentBy], ChangedSeq: t.ChangedSeq,
	}
	if !t.StartedAt.IsZero() {
		started := t.StartedAt.UTC()
		out.StartedAt = &started
	}
	if !t.ReadyAt.IsZero() {
		ready := t.ReadyAt.UTC()
		out.ReadyAt = &ready
	}
	if !t.ServedAt.IsZero() {
		served := t.ServedAt.UTC()
		out.ServedAt = &served
	}
	out.Table = tableNames(o, tables)
	for _, n := range o.Notes {
		if n.Scope == order.ScopeOrder {
			out.Notes = append(out.Notes, n.Text)
		}
	}
	for _, l := range o.Lines {
		if !slices.Contains(t.LineIDs, l.ID) {
			continue
		}
		line := kitchenLineResponse{
			ID: l.ID, Name: l.Name, Qty: l.Qty, Course: l.Course, Status: l.Status, Done: l.Done, DoneUnits: l.DoneUnits,
			Modifiers: make([]kitchenModifierResponse, 0, len(l.Modifiers)), Notes: []string{},
		}
		for _, m := range l.Modifiers {
			line.Modifiers = append(line.Modifiers, kitchenModifierResponse{Name: m.Name, Kind: m.Kind.OnLine()})
		}
		if l.Status == order.LineStatusVoided {
			line.VoidReason = l.ReasonCode
		}
		for _, n := range o.Notes {
			if n.Scope == order.ScopeLine && n.LineID == l.ID {
				line.Notes = append(line.Notes, n.Text)
			}
		}
		out.Lines = append(out.Lines, line)
	}
	return out
}
