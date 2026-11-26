package api

import (
	"net/http"
	"slices"

	"github.com/mez-pos/mez/internal/auth"
)

// approvable is every permission the till's approval sheet asks for: the
// overrides a till screen carries (permissions.go's authorise). Reopening is
// an override too, with no sheet yet; the one that asks adds its own. Cash
// moved has its sheet since Phase 20 Task 45b (ADR-663). Who holds any other
// is not the till's to ask.
var approvable = []auth.Permission{
	auth.PermLineVoid, auth.PermLineComp, auth.PermDiscountGive, auth.PermPaymentVoid,
	auth.PermRefundGive, auth.PermTipApprove, auth.PermInvoiceReprint, auth.PermCashMove,
}

// approvalResponse is who approved, once their PIN and permission are checked.
type approvalResponse struct {
	ApprovedBy staffResponse `json:"approved_by"`
}

// mountApprovals serves the till's approval sheet (ADR-570): who may give an
// approval, so the sheet lists only them, and a check of one at Approve,
// before the till asks for anything a refusal could not take back (a card
// keyed with a tip, ET-1). The check acts on nothing: the command the
// approval is for checks it again, and only that check counts. Both are the
// venue's, with someone signed in at the till; neither is among the relay's
// routes.
func (s *Server) mountApprovals(mux *http.ServeMux) {
	if s.devices == nil || s.staff == nil {
		return
	}
	mux.Handle("GET /api/v1/approvals/{permission}", s.requireDevice(s.requireStaff(http.HandlerFunc(s.approvers))))
	mux.Handle("POST /api/v1/approvals/{permission}", s.requireDevice(s.requireStaff(http.HandlerFunc(s.checkApproval))))
	mux.HandleFunc("/api/v1/approvals/{permission}", s.methodNotAllowed)
}

// approvalFor is the permission in the path, if it is one an approval gives.
// Any other is answered as no such thing: the till never asks for it.
func (s *Server) approvalFor(w http.ResponseWriter, r *http.Request) (auth.Permission, bool) {
	p := auth.Permission(r.PathValue("permission"))
	if !slices.Contains(approvable, p) {
		writeFieldError(w, s.log, http.StatusNotFound, CodeNotFound, "no approval is given for that", "permission")
		return "", false
	}
	return p, true
}

// approvers is the active staff whose role holds the permission: the names
// the approval sheet offers, and nobody else (ET-8, TILL-26).
func (s *Server) approvers(w http.ResponseWriter, r *http.Request) {
	p, ok := s.approvalFor(w, r)
	if !ok {
		return
	}
	staff, err := s.staff.WithPermission(r.Context(), Meta(r).VenueID, p)
	if err != nil {
		s.internalError(w, r, "listing who may approve failed", err)
		return
	}
	out := make([]staffResponse, len(staff))
	for i, member := range staff {
		out[i] = toStaffResponse(member)
	}
	writeJSON(w, s.log, http.StatusOK, staffListResponse{Staff: out})
}

// checkApproval checks the PIN of the staff member named, for the
// permission, through the same gauntlet as every override: a wrong PIN
// counts toward their lockout, and someone without the permission is told
// apart from a mistyped PIN. Nothing is recorded but the attempt.
func (s *Server) checkApproval(w http.ResponseWriter, r *http.Request) {
	p, ok := s.approvalFor(w, r)
	if !ok {
		return
	}
	var o Override
	if err := decodeJSON(w, r, &o); err != nil {
		writeError(w, s.log, http.StatusBadRequest, CodeInvalidRequest, err.Error())
		return
	}
	by, ok := s.authorise(w, r, o, p)
	if !ok {
		return
	}
	s.log.Info("an approval was checked", "request_id", RequestID(r.Context()), "venue_id", Meta(r).VenueID,
		"device_id", Meta(r).DeviceID, "actor_id", Meta(r).ActorID, "approver_id", by.ID, "permission", string(p))
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, s.log, http.StatusOK, approvalResponse{ApprovedBy: toStaffResponse(by)})
}
