package api

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/mez-pos/mez/internal/auth"
)

// pairAnother pairs one more device at venue 1 and returns its token and id.
func (w *till) pairAnother(t *testing.T, name string, kind auth.DeviceKind) (token, id string) {
	t.Helper()
	code, err := w.devices.CreatePairingCode(context.Background(), auth.NewCode{VenueID: 1, DeviceName: name, DeviceKind: kind})
	if err != nil {
		t.Fatal(err)
	}
	p := pairOK(t, w.handler, code.Code)
	return p.Token, p.Device.ID
}

func (w *till) deviceList(t *testing.T, headers map[string]string) deviceListResponse {
	t.Helper()
	rec := send(w.handler, http.MethodGet, "/api/v1/devices", "", headers)
	if rec.Code != http.StatusOK || rec.Header().Get("Cache-Control") != "no-store" {
		t.Fatalf("list: %d %s (cache %q)", rec.Code, rec.Body, rec.Header().Get("Cache-Control"))
	}
	var out deviceListResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatal(err)
	}
	return out
}

// TestAWaitingCodeCancelledOverHTTP: a code made and not used is cancelled
// by the id it was made with; the answer is the list without it, it pairs
// nothing after, and a second cancel is told it is gone (EB-18, ADR-677).
func TestAWaitingCodeCancelledOverHTTP(t *testing.T) {
	w := newTill(t)
	owner := w.asStaff(w.signInAs(t, "stf_PRIYA001", "2468").Token)
	rec := send(w.handler, http.MethodPost, "/api/v1/devices/codes", `{"name":"Bar tablet","kind":"terminal"}`, owner)
	var made pairingCodeResponse
	if rec.Code != http.StatusCreated || json.Unmarshal(rec.Body.Bytes(), &made) != nil || made.ID == 0 {
		t.Fatalf("a code: %d %s", rec.Code, rec.Body)
	}
	if list := w.deviceList(t, owner); len(list.Waiting) != 1 || list.Waiting[0].ID != made.ID {
		t.Fatalf("waiting = %+v, want the code made, by its id", list.Waiting)
	}
	cancel := fmt.Sprintf("/api/v1/devices/codes/%d/cancel", made.ID)
	rec = send(w.handler, http.MethodPost, cancel, "", owner)
	var after deviceListResponse
	if rec.Code != http.StatusOK || json.Unmarshal(rec.Body.Bytes(), &after) != nil || len(after.Waiting) != 0 {
		t.Fatalf("cancel: %d %s, want the list with nothing waiting", rec.Code, rec.Body)
	}
	if rec := send(w.handler, http.MethodPost, "/api/v1/devices/pair", `{"code":"`+made.Code+`"}`, nil); rec.Code < 400 {
		t.Errorf("a cancelled code paired: %d %s", rec.Code, rec.Body)
	}
	for _, path := range []string{cancel, "/api/v1/devices/codes/0/cancel", "/api/v1/devices/codes/soon/cancel"} {
		rec := send(w.handler, http.MethodPost, path, "", owner)
		if e := errorOf(t, rec); rec.Code != http.StatusNotFound || e.Code != CodePairingCodeGone {
			t.Errorf("%s: %d %s, want 404 %s", path, rec.Code, rec.Body, CodePairingCodeGone)
		}
	}
}

// TestDevicesOverHTTP: the owner lists the venue's devices, renames one and
// revokes another, and what each answers with is the list as it now stands.
func TestDevicesOverHTTP(t *testing.T) {
	w := newTill(t)
	owner := w.asStaff(w.signInAs(t, "stf_PRIYA001", "2468").Token)
	kitchenToken, kitchenID := w.pairAnother(t, "Pass", auth.KindKitchen)

	// A code made and not used is waiting.
	if rec := send(w.handler, http.MethodPost, "/api/v1/devices/codes", `{"name":"Bar tablet","kind":"terminal"}`, owner); rec.Code != http.StatusCreated {
		t.Fatalf("a code: %d %s", rec.Code, rec.Body)
	}

	list := w.deviceList(t, owner)
	if len(list.Devices) != 2 || list.Devices[0].Name != "Counter 1" || !list.Devices[0].This || list.Devices[0].Kind != auth.KindTerminal ||
		list.Devices[1].ID != kitchenID || list.Devices[1].This || list.Devices[1].RevokedAt != nil || list.Devices[1].PairedAt.IsZero() {
		t.Fatalf("devices = %+v", list.Devices)
	}
	if len(list.Waiting) != 1 || list.Waiting[0].Name != "Bar tablet" || list.Waiting[0].Kind != auth.KindTerminal || list.Waiting[0].ExpiresAt.IsZero() {
		t.Fatalf("waiting = %+v", list.Waiting)
	}
	// The code itself is nowhere in the answer.
	if rec := send(w.handler, http.MethodGet, "/api/v1/devices", "", owner); strings.Contains(rec.Body.String(), "code") {
		t.Errorf("the list mentions a code: %s", rec.Body)
	}

	// Rename: the answer is the list.
	rec := send(w.handler, http.MethodPost, "/api/v1/devices/"+kitchenID+"/rename", `{"name":"  Kitchen pass  "}`, owner)
	var renamed deviceListResponse
	if rec.Code != http.StatusOK || json.Unmarshal(rec.Body.Bytes(), &renamed) != nil || renamed.Devices[1].Name != "Kitchen pass" {
		t.Fatalf("rename: %d %s", rec.Code, rec.Body)
	}

	// Revoke: it stops working, and is listed last as revoked.
	rec = send(w.handler, http.MethodPost, "/api/v1/devices/"+kitchenID+"/revoke", "", owner)
	var revoked deviceListResponse
	if rec.Code != http.StatusOK || json.Unmarshal(rec.Body.Bytes(), &revoked) != nil || len(revoked.Devices) != 2 ||
		revoked.Devices[1].ID != kitchenID || revoked.Devices[1].RevokedAt == nil {
		t.Fatalf("revoke: %d %s", rec.Code, rec.Body)
	}
	if rec := send(w.handler, http.MethodGet, "/api/v1/devices/me", "", bearerOf(kitchenToken)); rec.Code != http.StatusUnauthorized || errorOf(t, rec).Code != CodeDeviceRevoked {
		t.Errorf("the revoked device: %d", rec.Code)
	}
	// Revoking again changes nothing and is not an error.
	if rec = send(w.handler, http.MethodPost, "/api/v1/devices/"+kitchenID+"/revoke", "", owner); rec.Code != http.StatusOK {
		t.Errorf("revoking again: %d %s", rec.Code, rec.Body)
	}
}

func TestDeviceManagementRefusals(t *testing.T) {
	w := newTill(t)
	owner := w.asStaff(w.signInAs(t, "stf_PRIYA001", "2468").Token)
	_, kitchenID := w.pairAnother(t, "Pass", auth.KindKitchen)
	self := w.deviceList(t, owner).Devices[0].ID
	if _, err := w.devices.Roster(context.Background(), 2); err != nil {
		t.Fatal(err)
	}

	// Revoked, then renamed.
	if rec := send(w.handler, http.MethodPost, "/api/v1/devices/"+kitchenID+"/revoke", "", owner); rec.Code != http.StatusOK {
		t.Fatal(rec.Body)
	}

	refusals := []struct {
		name, path, body string
		status           int
		code             ErrorCode
		field            string
	}{
		{"revoking the device in use", "/api/v1/devices/" + self + "/revoke", "", 409, CodeCannotRevokeSelf, ""},
		{"a device that is not there", "/api/v1/devices/dev_NOSUCH01/revoke", "", 404, CodeDeviceNotFound, ""},
		{"renaming one that is not there", "/api/v1/devices/dev_NOSUCH01/rename", `{"name":"x"}`, 404, CodeDeviceNotFound, ""},
		{"renaming a revoked device", "/api/v1/devices/" + kitchenID + "/rename", `{"name":"Again"}`, 409, CodeDeviceUnpaired, ""},
		{"an empty name", "/api/v1/devices/" + self + "/rename", `{"name":"  "}`, 422, CodeInvalidRequest, "name"},
		{"a name too long", "/api/v1/devices/" + self + "/rename", `{"name":"` + strings.Repeat("a", 65) + `"}`, 422, CodeInvalidRequest, "name"},
		{"an unknown field", "/api/v1/devices/" + self + "/rename", `{"name":"x","kind":"kitchen"}`, 400, CodeInvalidRequest, ""},
	}
	for _, tt := range refusals {
		t.Run(tt.name, func(t *testing.T) {
			rec := send(w.handler, http.MethodPost, tt.path, tt.body, owner)
			if apiErr := errorOf(t, rec); rec.Code != tt.status || apiErr.Code != tt.code || apiErr.Field != tt.field {
				t.Errorf("%d %s %q, want %d %s %q", rec.Code, apiErr.Code, apiErr.Field, tt.status, tt.code, tt.field)
			}
		})
	}
	if list := w.deviceList(t, owner); list.Devices[0].Name != "Counter 1" {
		t.Errorf("a refused rename changed the name: %q", list.Devices[0].Name)
	}
	// The device in use still works after the refusal.
	if rec := send(w.handler, http.MethodGet, "/api/v1/devices/me", "", owner); rec.Code != http.StatusOK {
		t.Errorf("the device in use stopped working: %d", rec.Code)
	}
}

// A pairing code refused for its name says so under the name, not the kind.
func TestAPairingCodeRefusalNamesItsField(t *testing.T) {
	w := newTill(t)
	owner := w.asStaff(w.signInAs(t, "stf_PRIYA001", "2468").Token)
	for body, field := range map[string]string{`{"name":" ","kind":"terminal"}`: "name", `{"name":"Toaster","kind":"toaster"}`: "kind"} {
		rec := send(w.handler, http.MethodPost, "/api/v1/devices/codes", body, owner)
		if apiErr := errorOf(t, rec); rec.Code != http.StatusBadRequest || apiErr.Field != field {
			t.Errorf("%s: %d %q, want field %q", body, rec.Code, apiErr.Field, field)
		}
	}
}

// TestADeviceLockOverHTTP (EO-8): twenty wrong PINs on a second till lock
// it; the list says until when, nobody signs in on it, and the owner's
// Unlock from the counter lifts it at once.
func TestADeviceLockOverHTTP(t *testing.T) {
	w := newTill(t)
	owner := w.asStaff(w.signInAs(t, "stf_PRIYA001", "2468").Token)
	tillToken, tillID := w.pairAnother(t, "Till 2", auth.KindTerminal)
	lockedUntil := func(id string) *time.Time {
		t.Helper()
		for _, d := range w.deviceList(t, owner).Devices {
			if d.ID == id {
				return d.LockedUntil
			}
		}
		t.Fatalf("no device %s", id)
		return nil
	}

	before := time.Now()
	for i := range auth.DefaultDeviceLockout.MaxFailures {
		body := fmt.Sprintf(`{"staff_id":"stf_GUESS%03d","pin":"9753"}`, i)
		if rec := send(w.handler, http.MethodPost, "/api/v1/sessions", body, bearerOf(tillToken)); rec.Code != http.StatusUnauthorized {
			t.Fatalf("guess %d: %d %s", i, rec.Code, rec.Body)
		}
	}
	until := lockedUntil(tillID)
	if lo, hi := before.Add(auth.DefaultDeviceLockout.Window), time.Now().Add(auth.DefaultDeviceLockout.Window); until == nil || until.Before(lo.Add(-time.Second)) || until.After(hi) {
		t.Fatalf("Till 2 locked until %v, want about fifteen minutes from now", until)
	}
	for _, d := range w.deviceList(t, owner).Devices {
		if d.This && d.LockedUntil != nil {
			t.Errorf("the counter, never guessed on: locked until %v", d.LockedUntil)
		}
	}
	if rec := send(w.handler, http.MethodPost, "/api/v1/sessions", `{"staff_id":"stf_PRIYA001","pin":"2468"}`, bearerOf(tillToken)); rec.Code != http.StatusTooManyRequests {
		t.Fatalf("the owner's right PIN on the locked till: %d %s, want 429", rec.Code, rec.Body)
	}

	if rec := send(w.handler, http.MethodPost, "/api/v1/devices/dev_NOBODY01/unlock", "", owner); rec.Code != http.StatusNotFound {
		t.Errorf("unlock of no device: %d %s", rec.Code, rec.Body)
	}
	rec := send(w.handler, http.MethodPost, "/api/v1/devices/"+tillID+"/unlock", "", owner)
	var list deviceListResponse
	if rec.Code != http.StatusOK || json.Unmarshal(rec.Body.Bytes(), &list) != nil {
		t.Fatalf("unlock: %d %s", rec.Code, rec.Body)
	}
	for _, d := range list.Devices {
		if d.LockedUntil != nil {
			t.Errorf("after Unlock, the answer: %s locked until %v", d.Name, d.LockedUntil)
		}
	}
	if rec := send(w.handler, http.MethodPost, "/api/v1/sessions", `{"staff_id":"stf_PRIYA001","pin":"2468"}`, bearerOf(tillToken)); rec.Code != http.StatusCreated {
		t.Errorf("the owner's right PIN on the cleared till: %d %s", rec.Code, rec.Body)
	}
}

func TestDeviceManagementNeedsDeviceManage(t *testing.T) {
	w := newTill(t)
	cashier := w.asStaff(w.signIn(t, "2468").Token)
	_, kitchenID := w.pairAnother(t, "Pass", auth.KindKitchen)
	for _, r := range []struct{ method, path, body string }{
		{http.MethodGet, "/api/v1/devices", ""},
		{http.MethodPost, "/api/v1/devices/" + kitchenID + "/rename", `{"name":"x"}`},
		{http.MethodPost, "/api/v1/devices/" + kitchenID + "/revoke", ""},
		{http.MethodPost, "/api/v1/devices/" + kitchenID + "/unlock", ""},
	} {
		if rec := send(w.handler, r.method, r.path, r.body, cashier); rec.Code != http.StatusForbidden {
			t.Errorf("a cashier %s %s: %d", r.method, r.path, rec.Code)
		}
	}
	// No staff session at all, and no device: refused before anything is read.
	if rec := send(w.handler, http.MethodGet, "/api/v1/devices", "", w.asDevice()); rec.Code != http.StatusUnauthorized {
		t.Errorf("a device with no staff signed in: %d", rec.Code)
	}
	if rec := send(w.handler, http.MethodGet, "/api/v1/devices", "", nil); rec.Code != http.StatusUnauthorized {
		t.Errorf("no device at all: %d", rec.Code)
	}
	// And the wrong verbs are not allowed.
	owner := w.asStaff(w.signInAs(t, "stf_PRIYA001", "2468").Token)
	if rec := send(w.handler, http.MethodDelete, "/api/v1/devices", "", owner); rec.Code != http.StatusMethodNotAllowed {
		t.Errorf("DELETE /devices: %d", rec.Code)
	}
}
