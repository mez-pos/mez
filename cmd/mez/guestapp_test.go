package main

import "testing"

// TestGuestAppAt (Phase 19 Task 15d2a): the guest app at the venue's public
// address, read when asked, so a venue paired while running has one from
// then; none while it has no public address.
func TestGuestAppAt(t *testing.T) {
	public := ""
	at := guestAppAt(func() string { return public })
	if got := at(); got != "" {
		t.Errorf("with no public address: %q", got)
	}
	public = "https://nofiltr.mezpos.com/"
	if got := at(); got != "https://nofiltr.mezpos.com/order/" {
		t.Errorf("paired: %q", got)
	}
	public = "https://cafe.example"
	if got := at(); got != "https://cafe.example/order/" {
		t.Errorf("from the settings file: %q", got)
	}
}
