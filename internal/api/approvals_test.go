package api

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"github.com/mez-pos/mez/internal/auth"
	"github.com/mez-pos/mez/internal/db/gen"
)

// TestApproversAreThoseWhoMayApprove: the approval sheet lists the staff
// whose role holds the permission and nobody else, so the cashier asking is
// not among them (ET-8, TILL-26, ADR-570).
func TestApproversAreThoseWhoMayApprove(t *testing.T) {
	w := newTill(t)
	asha := w.signIn(t, "2468")
	for _, permission := range []string{"line.void", "discount.give", "tip.approve", "refund.give", "invoice.reprint", "cash.move"} {
		t.Run(permission, func(t *testing.T) {
			rec := send(w.handler, http.MethodGet, "/api/v1/approvals/"+permission, "", w.asStaff(asha.Token))
			if rec.Code != http.StatusOK {
				t.Fatalf("status %d, body %s", rec.Code, rec.Body)
			}
			var list staffListResponse
			if err := json.Unmarshal(rec.Body.Bytes(), &list); err != nil {
				t.Fatalf("list: %v", err)
			}
			if len(list.Staff) != 1 || list.Staff[0].ID != "stf_PRIYA001" || list.Staff[0].Role != "owner" {
				t.Errorf("who may approve = %+v, want Priya the owner alone", list.Staff)
			}
		})
	}
}

// TestApproversFollowTheRoles: the list is whoever the roles make an
// approver, now: a second manager is offered, one deactivated is not, and a
// role given the permission brings its people in.
func TestApproversFollowTheRoles(t *testing.T) {
	w := newTill(t)
	ctx := context.Background()
	err := w.db.WriteTx(ctx, func(q *gen.Queries) error {
		v, err := q.VenueByPublicID(ctx, "ven_AAAAAAAA")
		if err != nil {
			return err
		}
		roles, err := q.RolesForVenue(ctx, v.ID)
		if err != nil {
			return err
		}
		byName := map[string]gen.Role{}
		for _, r := range roles {
			byName[r.Name] = r
		}
		for _, m := range []struct {
			id, name string
			active   bool
		}{{"stf_RAVI0001", "Ravi", true}, {"stf_SAM00001", "Sam", false}} {
			if _, err := q.CreateStaff(ctx, gen.CreateStaffParams{
				PublicID: m.id, VenueID: v.ID, RoleID: byName["manager"].ID, Name: m.name,
				PinHash: "x", Active: m.active, CreatedAt: seededAt, UpdatedAt: seededAt,
			}); err != nil {
				return err
			}
		}
		// The cashier's role is given refunds.
		cashier := byName["cashier"]
		set, err := auth.NewPermissionSet(append(permissionKeys(nil), "refund.give", "order.open"))
		if err != nil {
			return err
		}
		raw, err := set.JSON()
		if err != nil {
			return err
		}
		_, err = q.UpdateRole(ctx, gen.UpdateRoleParams{Name: cashier.Name, Permissions: raw, VenueID: v.ID, ID: cashier.ID})
		return err
	})
	if err != nil {
		t.Fatalf("seeding: %v", err)
	}
	asha := w.signIn(t, "2468")
	who := func(permission string) []string {
		t.Helper()
		rec := send(w.handler, http.MethodGet, "/api/v1/approvals/"+permission, "", w.asStaff(asha.Token))
		var list staffListResponse
		if err := json.Unmarshal(rec.Body.Bytes(), &list); err != nil {
			t.Fatalf("%s: status %d, %v", permission, rec.Code, err)
		}
		names := make([]string, len(list.Staff))
		for i, m := range list.Staff {
			names[i] = m.Name
		}
		return names
	}
	if got := strings.Join(who("line.void"), ","); got != "Priya,Ravi" {
		t.Errorf("who may void = %s, want Priya,Ravi: a second manager, and nobody deactivated", got)
	}
	if got := strings.Join(who("refund.give"), ","); got != "Asha,Priya,Ravi" {
		t.Errorf("who may refund = %s, want Asha,Priya,Ravi once the cashier's role may", got)
	}
}

// TestAnApprovalIsCheckedWhenItIsGiven: a manager's PIN is checked at
// Approve, for the permission asked, and who approved is answered; the PIN
// is in neither the answer nor the log (ET-1).
func TestAnApprovalIsCheckedWhenItIsGiven(t *testing.T) {
	w := newTill(t)
	asha := w.signIn(t, "2468")
	rec := send(w.handler, http.MethodPost, "/api/v1/approvals/tip.approve", `{"authorised_by":"stf_PRIYA001","pin":"2468"}`, w.asStaff(asha.Token))
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d, body %s", rec.Code, rec.Body)
	}
	if rec.Header().Get("Cache-Control") != "no-store" {
		t.Error("an answer to a PIN may be cached")
	}
	var out approvalResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatalf("approval: %v", err)
	}
	if out.ApprovedBy.ID != "stf_PRIYA001" || out.ApprovedBy.Name != "Priya" {
		t.Errorf("approved by %+v, want Priya", out.ApprovedBy)
	}
	// The PIN as a value, quoted: its four digits bare turn up in a random
	// request id or a timestamp's fraction every few hundred runs.
	logged := w.log.String()
	if !strings.Contains(logged, "an approval was checked") || !strings.Contains(logged, "tip.approve") ||
		strings.Contains(logged, `"2468"`) || strings.Contains(logged, `"pin"`) || strings.Contains(rec.Body.String(), "2468") {
		t.Errorf("the log does not say what was checked, or carries the PIN:\n%s", logged)
	}
}

func TestApprovalRefusals(t *testing.T) {
	w := newTill(t)
	asha := w.signIn(t, "2468")
	staff := w.asStaff(asha.Token)
	tests := []struct {
		name   string
		method string
		path   string
		body   string
		header map[string]string
		status int
		code   ErrorCode
	}{
		{"a cashier approving", http.MethodPost, "/api/v1/approvals/tip.approve", `{"authorised_by":"stf_ASHA0001","pin":"2468"}`, staff, http.StatusForbidden, CodeForbidden},
		{"a wrong PIN", http.MethodPost, "/api/v1/approvals/tip.approve", `{"authorised_by":"stf_PRIYA001","pin":"1111"}`, staff, http.StatusUnauthorized, CodeInvalidPIN},
		{"nobody named", http.MethodPost, "/api/v1/approvals/line.void", `{"authorised_by":"","pin":"2468"}`, staff, http.StatusUnauthorized, CodeInvalidPIN},
		{"not JSON", http.MethodPost, "/api/v1/approvals/line.void", `pin=2468`, staff, http.StatusBadRequest, CodeInvalidRequest},
		{"a field it does not know", http.MethodPost, "/api/v1/approvals/line.void", `{"authorised_by":"stf_PRIYA001","pin":"2468","for":"x"}`, staff, http.StatusBadRequest, CodeInvalidRequest},
		{"reopening, which no till sheet asks for", http.MethodGet, "/api/v1/approvals/order.reopen", "", staff, http.StatusNotFound, CodeNotFound},
		{"a permission no approval gives", http.MethodPost, "/api/v1/approvals/staff.manage", `{"authorised_by":"stf_PRIYA001","pin":"2468"}`, staff, http.StatusNotFound, CodeNotFound},
		{"who holds one no approval gives", http.MethodGet, "/api/v1/approvals/device.manage", "", staff, http.StatusNotFound, CodeNotFound},
		{"no such permission", http.MethodGet, "/api/v1/approvals/nothing", "", staff, http.StatusNotFound, CodeNotFound},
		{"nobody signed in", http.MethodPost, "/api/v1/approvals/tip.approve", `{"authorised_by":"stf_PRIYA001","pin":"2468"}`, w.asDevice(), http.StatusUnauthorized, CodeSignInRequired},
		{"nobody signed in, asking who", http.MethodGet, "/api/v1/approvals/tip.approve", "", w.asDevice(), http.StatusUnauthorized, CodeSignInRequired},
		{"no till", http.MethodGet, "/api/v1/approvals/tip.approve", "", nil, http.StatusUnauthorized, CodeUnauthenticated},
		{"through the relay", http.MethodPost, "/api/v1/approvals/tip.approve", `{"authorised_by":"stf_PRIYA001","pin":"2468"}`, viaRelay(staff), http.StatusForbidden, CodeRemoteNotAllowed},
		{"another method", http.MethodDelete, "/api/v1/approvals/tip.approve", "", staff, http.StatusMethodNotAllowed, CodeMethodNotAllowed},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := send(w.handler, tt.method, tt.path, tt.body, tt.header)
			if rec.Code != tt.status || errorOf(t, rec).Code != tt.code {
				t.Errorf("status %d, body %s, want %d %s", rec.Code, rec.Body, tt.status, tt.code)
			}
		})
	}
}

// TestAWrongPINAtApproveCountsTowardTheLockout: the check is the override's
// own gauntlet, so guessing a manager's PIN through it is stopped as
// guessing it at an action is.
func TestAWrongPINAtApproveCountsTowardTheLockout(t *testing.T) {
	w := newTill(t)
	asha := w.signIn(t, "2468")
	var last int
	for range 12 {
		rec := send(w.handler, http.MethodPost, "/api/v1/approvals/line.void", `{"authorised_by":"stf_PRIYA001","pin":"1111"}`, w.asStaff(asha.Token))
		last = rec.Code
		if last == http.StatusTooManyRequests {
			break
		}
	}
	if last != http.StatusTooManyRequests {
		t.Errorf("twelve wrong PINs at Approve ended %d, want %d: the check does not count toward the lockout", last, http.StatusTooManyRequests)
	}
	rec := send(w.handler, http.MethodPost, "/api/v1/approvals/line.void", `{"authorised_by":"stf_PRIYA001","pin":"2468"}`, w.asStaff(asha.Token))
	if rec.Code != http.StatusTooManyRequests {
		t.Errorf("the right PIN while locked out: status %d, want %d", rec.Code, http.StatusTooManyRequests)
	}
}
