package api

import "testing"

// TestTheGuestApp (Phase 19 Task 15d2a): the guest app at the venue's
// public address, as the order service is given it, or none without one.
func TestTheGuestApp(t *testing.T) {
	for _, tt := range []struct{ public, mount, want string }{
		{"https://nofiltr.mezpos.com", "/order/", "https://nofiltr.mezpos.com/order/"},
		{"", "/order/", ""},
		{"https://cafe.example", "", ""},
		{"https://cafe.example/", "/order/", "https://cafe.example/order/"},
	} {
		s := &Server{publicURL: tt.public, guestMount: tt.mount}
		if got := s.guestApp(); got != tt.want {
			t.Errorf("public %q, mount %q: %q, want %q", tt.public, tt.mount, got, tt.want)
		}
	}
	paired := "https://nofiltr.mezpos.com/"
	s := &Server{guestMount: "/order/", publicURLNow: func() string { return paired }}
	if got := s.guestApp(); got != "https://nofiltr.mezpos.com/order/" {
		t.Errorf("paired: %q", got)
	}
}
