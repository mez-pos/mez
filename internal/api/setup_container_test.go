package api

import (
	"bytes"
	"log/slog"
	"net/http"
	"strings"
	"testing"

	"github.com/mez-pos/mez/internal/auth"
	"github.com/mez-pos/mez/internal/config"
)

// inAContainer is the server's settings as the image gives them (ADR-739).
func inAContainer() config.Config {
	cfg := testConfig()
	cfg.Container = true
	return cfg
}

// throughDocker is the browser on the computer Docker runs on, at the port
// it publishes: the request arrives from the container's gateway, never
// from loopback, though the browser asked for localhost.
func throughDocker() caller {
	return caller{remote: "172.17.0.1:51000", host: "localhost:7777"}
}

// TestAContainerIsSetUpFromItsLink: in a container any browser that holds
// the setup link may make the venue, since none is at loopback there; one
// through a proxy or the relay, another site's page, and one without the
// token are still refused. Without the setting nothing is changed: a
// browser that is not at loopback is not here, whatever it holds (ADR-266).
func TestAContainerIsSetUpFromItsLink(t *testing.T) {
	const wrong = "00000000000000000000000000000000"
	tests := []struct {
		name string
		who  func(token string) caller
		// What it is answered in a container, and what without the setting:
		// "" is the venue made.
		inContainer, elsewhere ErrorCode
	}{
		{"the host's browser, through Docker's port", func(tok string) caller { return throughDocker().with(HeaderSetupToken, tok) }, "", CodeSetupNotHere},
		{"the same, as its own page says", func(tok string) caller {
			return throughDocker().with(HeaderSetupToken, tok).with("Origin", "http://localhost:7777").with("Sec-Fetch-Site", "same-origin")
		}, "", CodeSetupNotHere},
		{"Docker Desktop's gateway", func(tok string) caller {
			return caller{remote: "192.168.65.1:40112", host: "localhost:7777"}.with(HeaderSetupToken, tok)
		}, "", CodeSetupNotHere},
		{"a tablet on the network, holding the link", func(tok string) caller {
			return caller{remote: "192.168.1.23:40112", host: "192.168.1.10:7777"}.with(HeaderSetupToken, tok)
		}, "", CodeSetupNotHere},
		{"a browser at loopback, holding the link", func(tok string) caller { return atTheTill().with(HeaderSetupToken, tok) }, "", ""},

		{"the host's browser without the token", func(string) caller { return throughDocker() }, CodeSetupLocked, CodeSetupNotHere},
		{"one that guesses", func(string) caller { return throughDocker().with(HeaderSetupToken, wrong) }, CodeSetupLocked, CodeSetupNotHere},
		{"a site whose name points at the container", func(string) caller {
			return caller{remote: "192.168.1.23:40112", host: "evil.example:7777"}.with("Origin", "http://evil.example:7777")
		}, CodeSetupLocked, CodeSetupNotHere},
		{"through a proxy, holding the link", func(tok string) caller {
			return throughDocker().with(HeaderSetupToken, tok).with("X-Forwarded-For", "203.0.113.9")
		}, CodeSetupNotHere, CodeSetupNotHere},
		{"through a proxy that says only Via", func(tok string) caller { return throughDocker().with(HeaderSetupToken, tok).with("Via", "1.1 caddy") }, CodeSetupNotHere, CodeSetupNotHere},
		// The relay's own gate refuses it first; the setup's would too.
		{"through the relay, holding the link", func(tok string) caller { return throughDocker().with(HeaderSetupToken, tok).with(HeaderVia, ViaRelay) }, CodeRemoteNotAllowed, CodeRemoteNotAllowed},
		{"another site's page, holding the link", func(tok string) caller {
			return throughDocker().with(HeaderSetupToken, tok).with("Origin", "https://evil.example")
		}, CodeSetupNotHere, CodeSetupNotHere},
		{"another site's page, by what the browser says of it", func(tok string) caller {
			return throughDocker().with(HeaderSetupToken, tok).with("Sec-Fetch-Site", "cross-site")
		}, CodeSetupNotHere, CodeSetupNotHere},
		{"a sibling site's page, by what the browser says of it", func(tok string) caller {
			return throughDocker().with(HeaderSetupToken, tok).with("Sec-Fetch-Site", "same-site")
		}, CodeSetupNotHere, CodeSetupNotHere},
		{"another port's page on the same computer", func(tok string) caller {
			return throughDocker().with(HeaderSetupToken, tok).with("Origin", "http://localhost:8080")
		}, CodeSetupNotHere, CodeSetupNotHere},
		{"a sandboxed page", func(tok string) caller { return throughDocker().with(HeaderSetupToken, tok).with("Origin", "null") }, CodeSetupNotHere, CodeSetupNotHere},
	}
	for _, tt := range tests {
		for _, container := range []bool{true, false} {
			want, cfg := tt.elsewhere, testConfig()
			if container {
				want, cfg = tt.inContainer, inAContainer()
			}
			t.Run(tt.name+map[bool]string{true: "/in a container", false: "/not"}[container], func(t *testing.T) {
				h, d, _, token, logs := lockedServerWith(t, cfg, nil)
				who := tt.who(token)

				st := statusOf(t, from(h, who, http.MethodGet, "/api/v1/setup", ""))
				relayedCaller := who.header[HeaderVia] != ""
				if !st.Needed || st.Unlocked != (want == "") || st.Container != (container && !relayedCaller) {
					t.Errorf("status = %+v, want needed, unlocked=%v and container=%v", st, want == "", container && !relayedCaller)
				}
				// Here is a browser on mez's own computer, in a container too:
				// what is told to that computer alone is not told to the rest.
				if loopback := who.remote == atTheTill().remote; st.Here != loopback || (!loopback && (st.System != "" || st.Unpaired)) {
					t.Errorf("status = %+v, want here=%v and nothing of this computer's told elsewhere", st, loopback)
				}

				rec := from(h, who, http.MethodPost, "/api/v1/setup", setupBody)
				if want == "" {
					if rec.Code != http.StatusCreated || venuesIn(t, d) != 1 {
						t.Fatalf("status %d with %d venues, want 201 and 1: %s", rec.Code, venuesIn(t, d), rec.Body)
					}
				} else if rec.Code != http.StatusForbidden || errorOf(t, rec).Code != want || venuesIn(t, d) != 0 {
					t.Errorf("status %d with %d venues, body %s, want 403 %s and none", rec.Code, venuesIn(t, d), rec.Body, want)
				}
				if strings.Contains(rec.Body.String(), token) || strings.Contains(logs.String(), token) {
					t.Errorf("the token is in the response or the log")
				}
			})
		}
	}
}

// TestAContainerSaysTheCommandForTheLink: a refusal in a container names the
// command that prints the link, where elsewhere it names the installer.
func TestAContainerSaysTheCommandForTheLink(t *testing.T) {
	for _, tt := range []struct {
		name string
		who  caller
		code ErrorCode
	}{
		{"without the token", throughDocker(), CodeSetupLocked},
		{"through a proxy", throughDocker().with("X-Forwarded-For", "203.0.113.9"), CodeSetupNotHere},
	} {
		t.Run(tt.name, func(t *testing.T) {
			h, _, _, _, _ := lockedServerWith(t, inAContainer(), nil)
			rec := from(h, tt.who, http.MethodPost, "/api/v1/setup", setupBody)
			if got := errorOf(t, rec); got.Code != tt.code || !strings.Contains(got.Message, containerLinkCommand) || strings.Contains(got.Message, "installer") {
				t.Errorf("refusal = %+v, want %s naming %q and no installer", got, tt.code, containerLinkCommand)
			}
		})
	}
}

// TestNoDeviceSpendsTheOwnersTries: every browser in a container arrives
// from its gateway's one address, and every program on the computer from
// loopback, so the limit counts only a caller that holds the token, whose
// answers are hashed: a device without it, however often it asks, leaves
// the owner's Create untouched, and the owner still has a form's worth.
func TestNoDeviceSpendsTheOwnersTries(t *testing.T) {
	bad := strings.Replace(setupBody, `"Filter Coffee House"`, `""`, 1)
	for _, tt := range []struct {
		name  string
		cfg   config.Config
		owner caller
		other caller
	}{
		{"in a container, a tablet through the same gateway", inAContainer(), throughDocker(), throughDocker()},
		{"on this computer, another program", testConfig(), atTheTill(), atTheTill()},
	} {
		t.Run(tt.name, func(t *testing.T) {
			h, d, _, token, _ := lockedServerWith(t, tt.cfg, nil)
			for i := range 3 * setupLimit.requests {
				if rec := from(h, tt.other, http.MethodPost, "/api/v1/setup", setupBody); rec.Code != http.StatusForbidden {
					t.Fatalf("a caller without the token, try %d: status %d %s", i+1, rec.Code, rec.Body)
				}
			}
			owner := tt.owner.with(HeaderSetupToken, token)
			for i := range setupLimit.requests - 1 {
				if rec := from(h, owner, http.MethodPost, "/api/v1/setup", bad); rec.Code != http.StatusUnprocessableEntity {
					t.Fatalf("the owner's try %d: status %d %s", i+1, rec.Code, rec.Body)
				}
			}
			createdBy(t, h, owner, setupBody)
			if n := venuesIn(t, d); n != 1 {
				t.Errorf("%d venues, want the owner's", n)
			}
		})
	}
	t.Run("the owner's tries are still a form's worth", func(t *testing.T) {
		h, _, _, token, _ := lockedServerWith(t, inAContainer(), nil)
		owner := throughDocker().with(HeaderSetupToken, token)
		for i := range setupLimit.requests {
			if rec := from(h, owner, http.MethodPost, "/api/v1/setup", bad); rec.Code != http.StatusUnprocessableEntity {
				t.Fatalf("try %d: status %d %s", i+1, rec.Code, rec.Body)
			}
		}
		if rec := from(h, owner, http.MethodPost, "/api/v1/setup", setupBody); rec.Code != http.StatusTooManyRequests {
			t.Errorf("try %d: status %d, want 429", setupLimit.requests+1, rec.Code)
		}
	})
}

// TestAContainerWithNoTokenIsNotOpen: the setting without a setup token to
// ask for opens nothing to the network. cmd/mez always gives one; a server
// without one would otherwise take any browser's answers.
func TestAContainerWithNoTokenIsNotOpen(t *testing.T) {
	h, d, _ := setupServer(t, inAContainer())
	tablet := caller{remote: "192.168.1.23:40112", host: "192.168.1.10:7777"}
	if st := statusOf(t, from(h, tablet, http.MethodGet, "/api/v1/setup", "")); st.Unlocked || st.Here {
		t.Errorf("status = %+v, want neither here nor unlocked", st)
	}
	rec := from(h, tablet, http.MethodPost, "/api/v1/setup", setupBody)
	if rec.Code != http.StatusForbidden || errorOf(t, rec).Code != CodeSetupNotHere || venuesIn(t, d) != 0 {
		t.Errorf("status %d with %d venues, body %s, want 403 %s and none", rec.Code, venuesIn(t, d), rec.Body, CodeSetupNotHere)
	}
}

// TestAContainerIsToldAfterTheVenueToo: the wizard's words for a lost
// answer are said after the venue is made, so the setting is still told
// then; through the relay it is told to nobody.
func TestAContainerIsToldAfterTheVenueToo(t *testing.T) {
	h, _, _, token, _ := lockedServerWith(t, inAContainer(), nil)
	createdBy(t, h, throughDocker().with(HeaderSetupToken, token), setupBody)
	// The link is spent with the venue: it unlocks nothing now.
	if st := statusOf(t, from(h, throughDocker().with(HeaderSetupToken, token), http.MethodGet, "/api/v1/setup", "")); st.Needed || !st.Container || st.Unlocked {
		t.Errorf("made: %+v, want not needed, container and not unlocked", st)
	}
	rec := from(h, throughDocker().with(HeaderVia, ViaRelay), http.MethodGet, "/api/v1/setup", "")
	if strings.Contains(rec.Body.String(), `"container"`) {
		t.Errorf("through the relay: %s, want no container said at all", rec.Body)
	}
	// Not in a container, the key is not in the answer at all.
	h, _, _, _, _ = lockedServer(t)
	if rec := from(h, atTheTill(), http.MethodGet, "/api/v1/setup", ""); strings.Contains(rec.Body.String(), `"container"`) {
		t.Errorf("not in a container: %s, want no container said", rec.Body)
	}
}

// TestAVenueIsBroughtBackInAContainer: the wizard's other errand has the
// same door: from the host's browser holding the link in a container, and
// refused there without the setting or through a proxy.
func TestAVenueIsBroughtBackInAContainer(t *testing.T) {
	for _, tt := range []struct {
		name string
		cfg  config.Config
		who  caller
		ok   bool
	}{
		{"in a container", inAContainer(), throughDocker().with(HeaderSetupToken, wizardToken), true},
		{"in a container, through a proxy", inAContainer(), throughDocker().with(HeaderSetupToken, wizardToken).with("X-Forwarded-For", "203.0.113.9"), false},
		{"in a container, without the token", inAContainer(), throughDocker(), false},
		{"not in a container", testConfig(), throughDocker().with(HeaderSetupToken, wizardToken), false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			r := &fakeRecovery{}
			_, d, _ := setupServer(t, tt.cfg)
			devices, err := auth.NewDevices(auth.DevicesOptions{DB: d})
			if err != nil {
				t.Fatal(err)
			}
			log := slog.New(slog.NewJSONHandler(&bytes.Buffer{}, nil))
			h := New(tt.cfg, log, BuildInfo{Version: "1.2.3"}, WithDevices(devices), WithSetupToken(fixedToken(wizardToken)), WithRecovery(r, nil)).Handler()
			rec := from(h, tt.who, http.MethodPost, startPath, `{"phone":"`+recoverPhone+`"}`)
			if tt.ok != (rec.Code == http.StatusOK) || tt.ok != (len(r.asked) == 1) {
				t.Errorf("status %d, asked %q, want ok=%v", rec.Code, r.asked, tt.ok)
			}
		})
	}
}
