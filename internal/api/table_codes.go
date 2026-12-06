package api

import (
	"context"
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/mez-pos/mez/internal/auth"
	"github.com/mez-pos/mez/internal/domain/qr"
	"github.com/mez-pos/mez/internal/service/tablecodes"
)

// The codes on a venue's tables, for whoever runs the venue (phase 11, Task
// 6a, ADR-243):
//
//	GET  /api/v1/table-codes               every table on the floor with its code
//	POST /api/v1/table-codes               give each table without a code one
//	POST /api/v1/tables/{id}/code/renew    a new code; the old one stops working
//	POST /api/v1/tables/{id}/code/revoke   no code: the sticker leads nowhere
//	GET  /api/v1/tables/{id}/code/qr       the table's address as a QR code
//	GET  /api/v1/table-codes/sheet         every table's, to print (ADR-245)
//	POST /api/v1/pickup-code/renew         a new pickup code for the venue
//	POST /api/v1/pickup-code/revoke        no pickup code
//	GET  /api/v1/pickup-code/qr            its address as a QR code (ADR-247)
//
// A code is a guest's only credential (ADR-206), so all of this is for
// someone who may change the venue's settings and for nobody else.

// CodeNoPublicURL: the venue has not said where guests reach it, so there is
// no address to put on a table.
const CodeNoPublicURL ErrorCode = "no_public_url"

// CodeNoPickupCode: the venue has no pickup code.
const CodeNoPickupCode ErrorCode = "no_pickup_code"

// TableCodes is what the API needs of the table codes. *tablecodes.Service
// is it.
type TableCodes interface {
	List(ctx context.Context, venueID int64) ([]tablecodes.Coded, error)
	Ensure(ctx context.Context, venueID int64) ([]tablecodes.Coded, error)
	Renew(ctx context.Context, venueID, tableID int64) (string, error)
	Revoke(ctx context.Context, venueID, tableID int64) error
	Pickup(ctx context.Context, venueID int64) (string, error)
	RenewPickup(ctx context.Context, venueID int64) (string, error)
	RevokePickup(ctx context.Context, venueID int64) error
}

// WithTableCodes lets the back office manage the codes on the tables. It
// needs WithGuests, whose mount is where a code leads. publicURL is the
// address guests reach this venue at, from the venue's own configuration, or
// empty: it is what a printed code says, so it is never taken from a request.
func WithTableCodes(c TableCodes, publicURL string) Option {
	return func(s *Server) {
		s.tableCodes = c
		s.publicURL = strings.TrimRight(publicURL, "/")
	}
}

// tableCodeResponse is a table and the code on it. Code and URL are empty
// for a table with no code, which guests cannot order from.
type tableCodeResponse struct {
	TableID   int64  `json:"table_id"`
	TableName string `json:"table_name"`
	Code      string `json:"code"`
	// URL is the address the code's sticker says, at the venue's public
	// address. Empty when the venue has not set one.
	URL string `json:"url"`
}

// tableCodesResponse is every table on the floor. Address is where guests
// reach the venue, with the code to come after it, or empty when the venue
// has not said: then no table has a URL, and nothing can be printed.
type tableCodesResponse struct {
	Address string `json:"address"`
	// Local is a code that leads to this computer on the venue's own
	// network, there being no public address (Phase 20 Task 50a, ADR-682):
	// it works only on the venue's Wi-Fi, and the card and the sheet say so.
	Local  bool                `json:"local"`
	Tables []tableCodeResponse `json:"tables"`
	// Pickup is the venue's code for ordering to collect (ADR-247). Its
	// code and url are empty when the venue has none.
	Pickup pickupCodeResponse `json:"pickup"`
}

// pickupCodeResponse is the venue's pickup code, and the address a poster
// of it says. It leads to the venue and no table.
type pickupCodeResponse struct {
	Code string `json:"code"`
	URL  string `json:"url"`
	// Ordering is whether an order to collect can be placed at this venue:
	// only where guests can pay online (ADR-250). Where it is false the
	// code leads to a page that says so, and the back office says that
	// before anyone prints it.
	Ordering bool `json:"ordering"`
}

// tableCodeQRResponse is a table's address drawn as a QR code. The picture
// is an SVG in a field, as a report's file is its text in one (ADR-119): the
// staff's API is JSON throughout, and the back office reads it as it reads
// everything else. A screen shows it as an image and never as markup.
type tableCodeQRResponse struct {
	TableID   int64  `json:"table_id"`
	TableName string `json:"table_name"`
	URL       string `json:"url"`
	SVG       string `json:"svg"`
}

func (s *Server) mountTableCodes(mux *http.ServeMux) {
	if s.tableCodes == nil || s.guests == nil {
		return
	}
	handle := func(pattern string, h http.HandlerFunc) {
		mux.Handle(pattern, s.requireDevice(s.requireStaff(s.requirePermission(auth.PermSettingsEdit, h))))
	}
	handle("GET /api/v1/table-codes", s.listTableCodes)
	handle("POST /api/v1/table-codes", s.ensureTableCodes)
	mux.HandleFunc("/api/v1/table-codes", s.methodNotAllowed)
	handle("GET /api/v1/table-codes/sheet", s.tableCodeSheet)
	handle("POST /api/v1/tables/{id}/code/renew", s.renewTableCode)
	handle("POST /api/v1/tables/{id}/code/revoke", s.revokeTableCode)
	handle("GET /api/v1/tables/{id}/code/qr", s.tableCodeQR)
	handle("POST /api/v1/pickup-code/renew", s.renewPickupCode)
	handle("POST /api/v1/pickup-code/revoke", s.revokePickupCode)
	handle("GET /api/v1/pickup-code/qr", s.pickupCodeQR)
}

// tableAddress is where a table's code leads, before the code: at the
// venue's public address; with none, at this computer's own address on the
// venue's network (Phase 20 Task 50a, ADR-682), which tablesLocal says; or
// empty where neither is known.
func (s *Server) tableAddress() string {
	if s.public() != "" {
		return s.public() + s.guestMount + "t/"
	}
	if base := s.localBase(); base != "" && s.guestMount != "" {
		return base + s.guestMount + "t/"
	}
	return ""
}

// tablesLocal is whether a table's code leads to this computer on the
// venue's own network rather than a public address.
func (s *Server) tablesLocal() bool { return s.public() == "" && s.tableAddress() != "" }

// localBase is this computer's address on the venue's network: lan_url's
// where it is set (ADR-741), else its first real adapter's (a virtual
// one's, a VPN's or a virtual machine's, is not where a guest's phone is),
// with no trailing slash; empty when it listens on this computer alone, was
// not told its addresses, or is in a container that was not told lan_url.
// The number, not mez.local: an Android phone's browser does not open a
// .local name.
func (s *Server) localBase() string {
	if s.addresses == nil || s.thisComputerOnly() {
		return ""
	}
	found, err := s.venueAddresses()
	if err != nil {
		return ""
	}
	for _, a := range found {
		if !a.Virtual && a.URL != "" {
			return strings.TrimSuffix(a.URL, "/")
		}
	}
	return ""
}

// pickupAddress is where the venue's pickup code leads at its public
// address, before the code, or empty when the venue has set none. It is not
// a table's address with another code in it: "p" and not "t", so the app
// knows which it was given without asking.
func (s *Server) pickupAddress() string {
	if s.public() == "" {
		return ""
	}
	return s.public() + s.guestMount + "p/"
}

func (s *Server) writeTableCodes(w http.ResponseWriter, r *http.Request, list []tablecodes.Coded) {
	dev, _ := DeviceFrom(r.Context())
	pickup, err := s.tableCodes.Pickup(r.Context(), dev.VenueID)
	if err != nil {
		s.writeTableCodeError(w, r, err)
		return
	}
	address := s.tableAddress()
	out := tableCodesResponse{Address: address, Local: s.tablesLocal(), Tables: make([]tableCodeResponse, len(list)), Pickup: pickupCodeResponse{Code: pickup, Ordering: s.pickupOn()}}
	if pickup != "" && s.pickupAddress() != "" {
		out.Pickup.URL = s.pickupAddress() + pickup
	}
	for i, c := range list {
		out.Tables[i] = tableCodeResponse{TableID: c.TableID, TableName: c.TableName, Code: c.Code}
		if address != "" && c.Code != "" {
			out.Tables[i].URL = address + c.Code
		}
	}
	// Credentials, and they change under a renew: never from a cache.
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, s.log, http.StatusOK, out)
}

func (s *Server) listTableCodes(w http.ResponseWriter, r *http.Request) {
	dev, _ := DeviceFrom(r.Context())
	list, err := s.tableCodes.List(r.Context(), dev.VenueID)
	if err != nil {
		s.writeTableCodeError(w, r, err)
		return
	}
	s.writeTableCodes(w, r, list)
}

func (s *Server) ensureTableCodes(w http.ResponseWriter, r *http.Request) {
	dev, _ := DeviceFrom(r.Context())
	session, _ := SessionFrom(r.Context())
	list, err := s.tableCodes.Ensure(r.Context(), dev.VenueID)
	if err != nil {
		s.writeTableCodeError(w, r, err)
		return
	}
	s.log.Info("codes were made for the tables without one", "venue_id", dev.VenueID, "actor_id", session.Staff.ID, "device_id", dev.ID)
	s.writeTableCodes(w, r, list)
}

// tableIDFrom reads the table in the path, and has answered when ok is false.
func (s *Server) tableIDFrom(w http.ResponseWriter, r *http.Request) (int64, bool) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		writeError(w, s.log, http.StatusNotFound, CodeTableNotFound, "No such table on the floor.")
		return 0, false
	}
	return id, true
}

func (s *Server) renewTableCode(w http.ResponseWriter, r *http.Request) {
	id, ok := s.tableIDFrom(w, r)
	if !ok {
		return
	}
	dev, _ := DeviceFrom(r.Context())
	session, _ := SessionFrom(r.Context())
	if _, err := s.tableCodes.Renew(r.Context(), dev.VenueID, id); err != nil {
		s.writeTableCodeError(w, r, err)
		return
	}
	// The code is not logged: it is the credential.
	s.log.Info("a table's code was renewed", "venue_id", dev.VenueID, "actor_id", session.Staff.ID, "device_id", dev.ID, "table_id", id)
	s.listTableCodes(w, r)
}

func (s *Server) revokeTableCode(w http.ResponseWriter, r *http.Request) {
	id, ok := s.tableIDFrom(w, r)
	if !ok {
		return
	}
	dev, _ := DeviceFrom(r.Context())
	session, _ := SessionFrom(r.Context())
	if err := s.tableCodes.Revoke(r.Context(), dev.VenueID, id); err != nil {
		s.writeTableCodeError(w, r, err)
		return
	}
	s.log.Info("a table's code was turned off", "venue_id", dev.VenueID, "actor_id", session.Staff.ID, "device_id", dev.ID, "table_id", id)
	s.listTableCodes(w, r)
}

func (s *Server) renewPickupCode(w http.ResponseWriter, r *http.Request) {
	dev, _ := DeviceFrom(r.Context())
	session, _ := SessionFrom(r.Context())
	if _, err := s.tableCodes.RenewPickup(r.Context(), dev.VenueID); err != nil {
		s.writeTableCodeError(w, r, err)
		return
	}
	s.log.Info("the venue's pickup code was renewed", "venue_id", dev.VenueID, "actor_id", session.Staff.ID, "device_id", dev.ID)
	s.listTableCodes(w, r)
}

func (s *Server) revokePickupCode(w http.ResponseWriter, r *http.Request) {
	dev, _ := DeviceFrom(r.Context())
	session, _ := SessionFrom(r.Context())
	if err := s.tableCodes.RevokePickup(r.Context(), dev.VenueID); err != nil {
		s.writeTableCodeError(w, r, err)
		return
	}
	s.log.Info("the venue's pickup code was turned off", "venue_id", dev.VenueID, "actor_id", session.Staff.ID, "device_id", dev.ID)
	s.listTableCodes(w, r)
}

// pickupCodeQR draws the pickup code's address as a QR code, the venue's
// public address and no other: ordering to collect is paid online, so it has
// no address on the venue's own Wi-Fi, as a table's code may (ADR-682).
func (s *Server) pickupCodeQR(w http.ResponseWriter, r *http.Request) {
	dev, _ := DeviceFrom(r.Context())
	w.Header().Set("Cache-Control", "no-store")
	address := s.pickupAddress()
	if address == "" {
		writeError(w, s.log, http.StatusConflict, CodeNoPublicURL,
			"Ordering to collect is paid online, so its code needs the venue's public address: connect it to mez Cloud, on the Devices screen.")
		return
	}
	code, err := s.tableCodes.Pickup(r.Context(), dev.VenueID)
	if err != nil {
		s.writeTableCodeError(w, r, err)
		return
	}
	if code == "" {
		writeError(w, s.log, http.StatusNotFound, CodeNoPickupCode, "The venue has no pickup code to draw.")
		return
	}
	drawn, err := qr.Encode([]byte(address + code))
	if err != nil {
		s.internalError(w, r, "drawing the pickup code as a QR failed", err, "venue_id", dev.VenueID)
		return
	}
	writeJSON(w, s.log, http.StatusOK, pickupCodeQRResponse{URL: address + code, SVG: drawn.SVG(qrQuiet)})
}

// tableCodeQR draws a table's address as a QR code: what is printed and
// stuck to the table. It is the venue's public address, or with none this
// computer's on the venue's network (ADR-682), a code that works only on its
// Wi-Fi, as the card says; never the address a request claims.
func (s *Server) tableCodeQR(w http.ResponseWriter, r *http.Request) {
	id, ok := s.tableIDFrom(w, r)
	if !ok {
		return
	}
	dev, _ := DeviceFrom(r.Context())
	w.Header().Set("Cache-Control", "no-store")
	address := s.tableAddress()
	if address == "" {
		writeError(w, s.log, http.StatusConflict, CodeNoPublicURL,
			"Guests have no address to reach this venue at: it is not on mez Cloud, and this computer takes no other device on its network.")
		return
	}
	list, err := s.tableCodes.List(r.Context(), dev.VenueID)
	if err != nil {
		s.writeTableCodeError(w, r, err)
		return
	}
	code, name := "", ""
	for _, c := range list {
		if c.TableID == id {
			code, name = c.Code, c.TableName
		}
	}
	if code == "" {
		writeError(w, s.log, http.StatusNotFound, CodeTableNotFound, "That table has no code to draw.")
		return
	}
	drawn, err := qr.Encode([]byte(address + code))
	if err != nil {
		s.internalError(w, r, "drawing a table's address as a QR failed", err, "venue_id", dev.VenueID)
		return
	}
	writeJSON(w, s.log, http.StatusOK, tableCodeQRResponse{TableID: id, TableName: name, URL: address + code, SVG: drawn.SVG(qrQuiet)})
}

// pickupCodeQRResponse is the pickup code's address drawn as a QR code, an
// SVG in a field as a table's is.
type pickupCodeQRResponse struct {
	URL string `json:"url"`
	SVG string `json:"svg"`
}

// tableCodeSheetResponse is every table that has a code, each with its
// address drawn, for the sheet an owner prints and cuts up. A table with no
// code is not on it: there is nothing to stick on that table.
//
// Pickup is the card for the door: the venue's pickup code, drawn (ADR-252).
// It is absent when the venue has no pickup code, and where orders to
// collect are not taken: a poster that leads to a refusal is not printed.
type tableCodeSheetResponse struct {
	// Local is as the list's: these codes work only on the venue's Wi-Fi.
	Local  bool                  `json:"local"`
	Tables []tableCodeQRResponse `json:"tables"`
	Pickup *pickupCodeQRResponse `json:"pickup,omitempty"`
}

// tableCodeSheet draws them all in one answer: a sheet of thirty is one
// request and one moment, so every code on the paper was live together.
func (s *Server) tableCodeSheet(w http.ResponseWriter, r *http.Request) {
	dev, _ := DeviceFrom(r.Context())
	session, _ := SessionFrom(r.Context())
	w.Header().Set("Cache-Control", "no-store")
	address := s.tableAddress()
	if address == "" {
		writeError(w, s.log, http.StatusConflict, CodeNoPublicURL,
			"Guests have no address to reach this venue at: it is not on mez Cloud, and this computer takes no other device on its network.")
		return
	}
	list, err := s.tableCodes.List(r.Context(), dev.VenueID)
	if err != nil {
		s.writeTableCodeError(w, r, err)
		return
	}
	out := tableCodeSheetResponse{Local: s.tablesLocal(), Tables: []tableCodeQRResponse{}}
	for _, c := range list {
		if c.Code == "" {
			continue
		}
		drawn, err := qr.Encode([]byte(address + c.Code))
		if err != nil {
			s.internalError(w, r, "drawing a table's address as a QR failed", err, "venue_id", dev.VenueID)
			return
		}
		out.Tables = append(out.Tables, tableCodeQRResponse{TableID: c.TableID, TableName: c.TableName, URL: address + c.Code, SVG: drawn.SVG(qrQuiet)})
	}
	// The pickup code is a public address's alone: ordering to collect is paid online.
	if s.pickupOn() && s.pickupAddress() != "" {
		pickup, err := s.tableCodes.Pickup(r.Context(), dev.VenueID)
		if err != nil {
			s.writeTableCodeError(w, r, err)
			return
		}
		if pickup != "" {
			url := s.pickupAddress() + pickup
			drawn, err := qr.Encode([]byte(url))
			if err != nil {
				s.internalError(w, r, "drawing the pickup code as a QR failed", err, "venue_id", dev.VenueID)
				return
			}
			out.Pickup = &pickupCodeQRResponse{URL: url, SVG: drawn.SVG(qrQuiet)}
		}
	}
	// Every code the venue has leaves the screen at once: worth a line.
	s.log.Info("the tables' codes were drawn to print", "venue_id", dev.VenueID, "actor_id", session.Staff.ID, "device_id", dev.ID, "tables", len(out.Tables), "pickup", out.Pickup != nil)
	writeJSON(w, s.log, http.StatusOK, out)
}

func (s *Server) writeTableCodeError(w http.ResponseWriter, r *http.Request, err error) {
	if errors.Is(err, tablecodes.ErrNoTable) {
		writeError(w, s.log, http.StatusNotFound, CodeTableNotFound, "No such table on the floor.")
		return
	}
	s.internalError(w, r, "a table code request failed", err)
}
