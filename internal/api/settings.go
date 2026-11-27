package api

import (
	"context"
	"errors"
	"net/http"

	"github.com/mez-pos/mez/internal/auth"
	"github.com/mez-pos/mez/internal/backup"
	"github.com/mez-pos/mez/internal/service/settings"
)

// Settings is what the API needs from the venue settings.
// *settings.Service is the implementation.
type Settings interface {
	Read(ctx context.Context, venueID int64) (settings.Overview, error)
	Identity(ctx context.Context, venueID int64) (settings.Identity, error)
	UpdateDetails(ctx context.Context, venueID int64, in settings.Details) error
	Tax(ctx context.Context, venueID int64) (settings.TaxSetup, error)
	UpdateTax(ctx context.Context, venueID int64, in settings.TaxInput) error
	Numbering(ctx context.Context, venueID int64) (settings.Numbering, error)
	UpdateNumbering(ctx context.Context, venueID int64, in settings.NumberingInput) error
	// Restores and MarkRestoreRead are what the back office says of a restore (ADR-690).
	Restores(ctx context.Context, venueID int64) ([]settings.Restore, error)
	MarkRestoreRead(ctx context.Context, venueID, id int64) error
	PreviewNumbering(ctx context.Context, venueID int64, in settings.NumberingInput) (settings.Numbering, error)
	Rules(ctx context.Context, venueID int64) (settings.Rules, error)
	UpdateRules(ctx context.Context, venueID int64, in settings.RulesInput) error
	Receipt(ctx context.Context, venueID int64) (settings.Receipt, error)
	UpdateReceipt(ctx context.Context, venueID int64, in settings.ReceiptInput) error
	Payments(ctx context.Context, venueID int64) (settings.Payments, error)
	UpdatePayments(ctx context.Context, venueID int64, in settings.PaymentsInput) error
	Till(ctx context.Context, venueID int64) (settings.TillSettings, error)
	UpdateTill(ctx context.Context, venueID int64, in settings.TillInput) error
	PreviewReceipt(ctx context.Context, venueID int64, in settings.ReceiptInput, opts settings.PreviewOptions) (settings.ReceiptPreview, error)
	// SetLogo and ClearLogo are the logo above the venue's name (ADR-468).
	SetLogo(ctx context.Context, venueID int64, data []byte) (settings.Logo, error)
	ClearLogo(ctx context.Context, venueID int64) error
	CreateTaxClass(ctx context.Context, venueID int64, in settings.TaxClassInput) (int64, error)
	UpdateTaxClass(ctx context.Context, venueID, id int64, in settings.TaxClassInput) error
	SetTaxClassActive(ctx context.Context, venueID, id int64, active bool) error
	Backup(ctx context.Context) (settings.Backup, error)
	UpdateBackup(ctx context.Context, in settings.BackupInput) (settings.Backup, error)
	BackUpNow(ctx context.Context) (settings.Backup, error)
	BackupRisk(ctx context.Context, venueID int64) (settings.BackupRisk, error)
	BackupPlaces(ctx context.Context) ([]backup.Place, error)
}

// WithSettings mounts the venue settings (phase 10, Task 6a). Reading them
// needs WithDevices and WithStaff and settings.edit; the venue's name needs
// only a paired device, for the lock screen.
func WithSettings(v Settings) Option {
	return func(s *Server) { s.settings = v }
}

// The venue settings error codes.
const (
	CodeInvalidSetting ErrorCode = "invalid_setting"
	CodeVenueNotFound  ErrorCode = "venue_not_found"
)

type venueDetailsRequest struct {
	Name      string `json:"name"`
	LegalName string `json:"legal_name"`
	Timezone  string `json:"timezone"`
	// FSSAI is the venue's 14-digit food licence number (Phase 19 Task
	// 15a): empty clears it, and absent leaves it as it is, so a screen
	// from before it cannot wipe it.
	FSSAI *string `json:"fssai,omitempty"`
	// Address, Phone and Email are where the venue is and how it is
	// reached, printed on every bill (Phase 20 Task 28a): the address up
	// to three lines, one to a line. Each as FSSAI: empty clears it, absent
	// leaves it.
	Address *string `json:"address,omitempty"`
	Phone   *string `json:"phone,omitempty"`
	Email   *string `json:"email,omitempty"`
}

// venueNameResponse is what a paired device may know of the venue: its name,
// the IANA zone its clock reads in, which a tablet's own may have wrong, and
// the tip ceiling, a whole percent of a payment, over which a tip needs a
// manager (ADR-261): the till asks for one before the server refuses.
type venueNameResponse struct {
	Name           string `json:"name"`
	Timezone       string `json:"timezone"`
	TipsMaxPercent int    `json:"tips_max_percent"`
	// DayStart is when the trading day begins, the venue's time, "04:00":
	// every screen's "today" is the trading day (ADR-385).
	DayStart string `json:"day_start"`
	// EBills is whether an invoice has an e-bill a guest's phone reaches
	// from outside: the venue has a public address (Phase 19 Task 15d2b).
	// The till offers Send the e-bill only then.
	EBills bool `json:"ebills"`
	// UPICode is whether the till can show a UPI code for a payment (Phase
	// 20 Task 38a, ADR-656): the venue has given a UPI address and sells in
	// rupees. A till asks for a code, and keeps a place for it, only then.
	UPICode bool `json:"upi_code"`
	// GSTR1 is whether the venue files GSTR-1 (ADR-680): the Z-reports
	// screen offers a month's HSN summary only then.
	GSTR1 bool `json:"gstr1"`
}

type settingsVenueResponse struct {
	Name      string `json:"name"`
	LegalName string `json:"legal_name"`
	Currency  string `json:"currency"`
	Timezone  string `json:"timezone"`
	FSSAI     string `json:"fssai"` // empty when the venue has given none
	// Address is one line to a line; each is empty when not given.
	Address string `json:"address"`
	Phone   string `json:"phone"`
	Email   string `json:"email"`
}

// settingEntryResponse is one key: what it is set to, and what it is when
// it is not. Value is empty when not set.
type settingEntryResponse struct {
	Key     string `json:"key"`
	Value   string `json:"value"`
	Set     bool   `json:"set"`
	Default string `json:"default"`
}

type settingsResponse struct {
	Venue    settingsVenueResponse  `json:"venue"`
	Settings []settingEntryResponse `json:"settings"`
}

func (s *Server) mountSettings(mux *http.ServeMux) {
	if s.devices == nil || s.settings == nil {
		return
	}
	mux.Handle("GET /api/v1/venue", s.requireDevice(http.HandlerFunc(s.readVenueName)))
	mux.HandleFunc("/api/v1/venue", s.methodNotAllowed)

	if s.staff == nil {
		return
	}
	handle := func(pattern string, h http.HandlerFunc) {
		mux.Handle(pattern, s.requireDevice(s.requireStaff(s.requirePermission(auth.PermSettingsEdit, h))))
	}
	handle("GET /api/v1/settings", s.readSettings)
	mux.HandleFunc("/api/v1/settings", s.methodNotAllowed)
	handle("PUT /api/v1/settings/venue", s.updateVenueDetails)
	mux.HandleFunc("/api/v1/settings/venue", s.methodNotAllowed)
	s.mountTaxSettings(mux)
	s.mountNumberingSettings(mux)
	s.mountRestores(mux)
	s.mountRulesSettings(mux)
	s.mountReceiptSettings(mux)
	s.mountPaymentSettings(mux)
	s.mountTillSettings(mux)
	s.mountBackupSettings(mux)
}

func (s *Server) readVenueName(w http.ResponseWriter, r *http.Request) {
	id, err := s.settings.Identity(r.Context(), Meta(r).VenueID)
	if err != nil {
		s.writeSettingsError(w, r, err)
		return
	}
	writeJSON(w, s.log, http.StatusOK, venueNameResponse{
		Name: id.Name, Timezone: id.Timezone, TipsMaxPercent: id.TipsMaxPercent, DayStart: id.DayStart,
		EBills: s.guestApp() != "", UPICode: id.UPICode, GSTR1: id.GSTR1,
	})
}

func (s *Server) readSettings(w http.ResponseWriter, r *http.Request) {
	s.writeSettings(w, r, http.StatusOK)
}

func (s *Server) updateVenueDetails(w http.ResponseWriter, r *http.Request) {
	var req venueDetailsRequest
	if !s.decode(w, r, &req) {
		return
	}
	err := s.settings.UpdateDetails(r.Context(), Meta(r).VenueID, settings.Details(req))
	if err != nil {
		s.writeSettingsError(w, r, err)
		return
	}
	s.writeSettings(w, r, http.StatusOK)
}

// writeSettings answers with the settings as they now stand, so a screen
// redraws from the server after every save.
func (s *Server) writeSettings(w http.ResponseWriter, r *http.Request, status int) {
	o, err := s.settings.Read(r.Context(), Meta(r).VenueID)
	if err != nil {
		s.writeSettingsError(w, r, err)
		return
	}
	out := settingsResponse{
		Venue:    settingsVenueResponse(o.Venue),
		Settings: make([]settingEntryResponse, len(o.Entries)),
	}
	for i, e := range o.Entries {
		out.Settings[i] = settingEntryResponse(e)
	}
	writeJSON(w, s.log, status, out)
}

func (s *Server) writeSettingsError(w http.ResponseWriter, r *http.Request, err error) {
	var invalid *settings.Invalid
	if s.writeSettingsRefusal(w, err) {
		return
	}
	switch {
	case errors.As(err, &invalid):
		writeFieldError(w, s.log, http.StatusUnprocessableEntity, CodeInvalidSetting, invalid.Message, invalid.Field)
	case errors.Is(err, settings.ErrNoVenue):
		writeError(w, s.log, http.StatusNotFound, CodeVenueNotFound, "No such venue.")
	default:
		s.internalError(w, r, "a venue settings request failed", err)
	}
}
