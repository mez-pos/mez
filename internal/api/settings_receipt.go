package api

import (
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"net/http"

	"github.com/mez-pos/mez/internal/auth"
	"github.com/mez-pos/mez/internal/service/settings"
)

// receiptRequest is what a venue adds to its receipts and credit notes:
// header lines under its name, footer lines at the bottom, and three parts it
// may leave off, each hidden when true. Lines are plain text the printer can
// print (ASCII, with accents spelled plainly); blank ones are dropped.
type receiptRequest struct {
	Header        []string `json:"header"`
	Footer        []string `json:"footer"`
	HideBarcode   bool     `json:"hide_barcode"`
	HideOrderRef  bool     `json:"hide_order_ref"`
	HideModifiers bool     `json:"hide_modifiers"`
}

// receiptResponse is the template as it stands, with the limits a form
// should hold to: at most max_lines lines each of header and footer, each
// max_line_chars long.
type receiptResponse struct {
	receiptRequest
	// PrinterPaperMM and PrinterColumns are the receipt printer's line, for
	// the preview to start at (ADR-458); 0 with no receipt printer.
	PrinterPaperMM int `json:"printer_paper_mm"`
	PrinterColumns int `json:"printer_columns"`
	MaxLines       int `json:"max_lines"`
	MaxLineChars   int `json:"max_line_chars"`
	// Logo is the venue's logo above its name on paper, absent for none.
	Logo *logoResponse `json:"logo,omitempty"`
}

// receiptPreviewRequest is a draft template and the paper to lay a sample
// receipt out for: paper_mm is 80 or 58, and columns the characters its
// line holds, 48 or 42 on 80mm (Phase 19 Task 15b2); left out, the paper's
// usual.
type receiptPreviewRequest struct {
	receiptRequest
	PaperMM int `json:"paper_mm"`
	Columns int `json:"columns,omitempty"`
	// Bill lays out the bill before payment in place of the paid invoice:
	// no number, and the venue's UPI QR (Phase 19 Task 15c).
	Bill bool `json:"bill,omitempty"`
}

// receiptPreviewResponse is a sample receipt as the printer would lay it out
// at that width, line by line, for the settings screen to draw.
type receiptPreviewResponse struct {
	Columns int                  `json:"columns"`
	Dots    int                  `json:"dots"` // the printer's line, in dots: how wide a QR is drawn
	Lines   []receiptPreviewLine `json:"lines"`
}

type receiptPreviewLine struct {
	Text    string `json:"text"`
	Align   string `json:"align"`
	Width   int    `json:"width"`
	Height  int    `json:"height"`
	Bold    bool   `json:"bold"`
	Barcode bool   `json:"barcode"`
	// FontB is a line printed in the printer's smaller face, which holds
	// four characters to Font A's three (Phase 19 Task 15b1).
	FontB bool `json:"font_b"`
	// QR is a QR code, its data the text, QRDots wide (Phase 19 Task 15c).
	QR     bool `json:"qr"`
	QRDots int  `json:"qr_dots"`
	// Image is a raster line, the logo (Phase 19 Task 16b1): a black and
	// white PNG as a data address, ImageDots wide and ImageRows tall.
	Image     string `json:"image,omitempty"`
	ImageDots int    `json:"image_dots,omitempty"`
	ImageRows int    `json:"image_rows,omitempty"`
}

// logoResponse is the venue's logo as it prints (Phase 19 Task 16b1,
// ADR-468): width by height dots, and a black and white PNG of it as a
// data address for a screen to show.
type logoResponse struct {
	Width  int    `json:"width"`
	Height int    `json:"height"`
	Image  string `json:"image"`
}

func (s *Server) mountReceiptSettings(mux *http.ServeMux) {
	handle := func(pattern string, h http.HandlerFunc) {
		mux.Handle(pattern, s.requireDevice(s.requireStaff(s.requirePermission(auth.PermSettingsEdit, h))))
	}
	handle("GET /api/v1/settings/receipt", s.readReceipt)
	handle("PUT /api/v1/settings/receipt", s.updateReceipt)
	handle("POST /api/v1/settings/receipt/preview", s.previewReceipt)
	mux.HandleFunc("/api/v1/settings/receipt/preview", s.methodNotAllowed)
	// The logo above the venue's name (ADR-468): a PNG or JPEG as the body.
	handle("PUT /api/v1/settings/receipt/logo", s.putLogo)
	handle("DELETE /api/v1/settings/receipt/logo", s.deleteLogo)
	mux.HandleFunc("/api/v1/settings/receipt/logo", s.methodNotAllowed)
	mux.HandleFunc("/api/v1/settings/receipt", s.methodNotAllowed)
}

func (s *Server) readReceipt(w http.ResponseWriter, r *http.Request) {
	s.writeReceipt(w, r)
}

func (s *Server) updateReceipt(w http.ResponseWriter, r *http.Request) {
	var req receiptRequest
	if !s.decode(w, r, &req) {
		return
	}
	if err := s.settings.UpdateReceipt(r.Context(), Meta(r).VenueID, settings.ReceiptInput(req)); err != nil {
		s.writeSettingsError(w, r, err)
		return
	}
	s.writeReceipt(w, r)
}

// previewReceipt lays a sample receipt out under a draft template, with the
// code that prints a real one, and saves nothing. A draft a save would refuse
// is refused the same way.
func (s *Server) previewReceipt(w http.ResponseWriter, r *http.Request) {
	var req receiptPreviewRequest
	if !s.decode(w, r, &req) {
		return
	}
	p, err := s.settings.PreviewReceipt(r.Context(), Meta(r).VenueID, settings.ReceiptInput(req.receiptRequest), settings.PreviewOptions{
		PaperMM: req.PaperMM, Columns: req.Columns, Bill: req.Bill, GuestApp: s.guestApp(),
	})
	if err != nil {
		s.writeSettingsError(w, r, err)
		return
	}
	out := receiptPreviewResponse{Columns: p.Columns, Dots: p.Dots, Lines: make([]receiptPreviewLine, len(p.Lines))}
	for i, l := range p.Lines {
		out.Lines[i] = receiptPreviewLine(l)
	}
	writeJSON(w, s.log, http.StatusOK, out)
}

// putLogo makes the venue's logo from the picture in the body, a PNG or a
// JPEG, and answers with the receipt as it now stands.
func (s *Server) putLogo(w http.ResponseWriter, r *http.Request) {
	if ct := r.Header.Get("Content-Type"); ct != "image/png" && ct != "image/jpeg" {
		writeFieldError(w, s.log, http.StatusUnsupportedMediaType, CodeInvalidSetting, "Send the logo as a PNG or a JPEG picture.", "logo")
		return
	}
	data, err := io.ReadAll(http.MaxBytesReader(w, r.Body, settings.MaxLogoBytes))
	var tooBig *http.MaxBytesError
	switch {
	case errors.As(err, &tooBig):
		writeFieldError(w, s.log, http.StatusRequestEntityTooLarge, CodeInvalidSetting,
			fmt.Sprintf("That picture is over %d MB. A logo needs far less: save it smaller and try again.", settings.MaxLogoBytes>>20), "logo")
		return
	case err != nil:
		writeError(w, s.log, http.StatusBadRequest, CodeInvalidRequest, "the picture could not be read")
		return
	}
	if _, err := s.settings.SetLogo(r.Context(), Meta(r).VenueID, data); err != nil {
		s.writeSettingsError(w, r, err)
		return
	}
	s.writeReceipt(w, r)
}

// deleteLogo takes the logo off the venue's paper.
func (s *Server) deleteLogo(w http.ResponseWriter, r *http.Request) {
	if err := s.settings.ClearLogo(r.Context(), Meta(r).VenueID); err != nil {
		s.writeSettingsError(w, r, err)
		return
	}
	s.writeReceipt(w, r)
}

// writeReceipt answers with the template as it now stands.
func (s *Server) writeReceipt(w http.ResponseWriter, r *http.Request) {
	t, err := s.settings.Receipt(r.Context(), Meta(r).VenueID)
	if err != nil {
		s.writeSettingsError(w, r, err)
		return
	}
	out := receiptResponse{
		receiptRequest: receiptRequest(t.ReceiptInput), MaxLines: t.MaxLines, MaxLineChars: t.MaxLineChars,
		PrinterPaperMM: t.PaperMM, PrinterColumns: t.Columns,
	}
	if t.Logo != nil {
		out.Logo = &logoResponse{Width: t.Logo.Width, Height: t.Logo.Height, Image: "data:image/png;base64," + base64.StdEncoding.EncodeToString(t.Logo.PNG)}
	}
	writeJSON(w, s.log, http.StatusOK, out)
}
