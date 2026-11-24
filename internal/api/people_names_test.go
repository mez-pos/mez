package api

import (
	"net/http"
	"testing"
)

// TestStaffNamesInUseOverHTTP: a person whose name reads as another active
// person's is 409 name_in_use on the name field, naming the other; sent with
// same_name they are saved (Task 29c2, ADR-607).
func TestStaffNamesInUseOverHTTP(t *testing.T) {
	w, owner := newPeopleTill(t)
	cashier := itoa(roleID(t, w.people(t, owner), "cashier"))
	const words = "There is already someone called Asha. On the sign-in screen and in the reports the two would read the same."

	refusals := []struct {
		name, method, path, body string
	}{
		{"a new person", http.MethodPost, "/api/v1/people/staff", `{"name":"asha","role_id":` + cashier + `,"pin":"1357"}`},
		{"a person renamed", http.MethodPut, "/api/v1/people/staff/stf_PRIYA001", `{"name":"ASHA","role_id":` + itoa(roleID(t, w.people(t, owner), "owner")) + `}`},
	}
	for _, tt := range refusals {
		t.Run(tt.name, func(t *testing.T) {
			rec := send(w.handler, tt.method, tt.path, tt.body, owner)
			got := errorOf(t, rec)
			if rec.Code != http.StatusConflict || got.Code != CodeNameInUse || got.Field != "name" || got.Message != words {
				t.Errorf("%d %+v, want 409 name_in_use on name saying %q", rec.Code, got, words)
			}
		})
	}

	kept := `{"name":"asha","role_id":` + cashier + `,"pin":"1357","same_name":true}`
	if rec := send(w.handler, http.MethodPost, "/api/v1/people/staff", kept, owner); rec.Code != http.StatusCreated {
		t.Fatalf("kept: %d %s", rec.Code, rec.Body)
	}
	if got := len(w.people(t, owner).Staff); got != 3 {
		t.Errorf("%d people, want 3 with the one kept", got)
	}
}
