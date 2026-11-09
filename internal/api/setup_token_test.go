package api

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/mez-pos/mez/internal/auth"
	"github.com/mez-pos/mez/internal/db"
	"github.com/mez-pos/mez/internal/service/firstrun"
)

// lockedServer is a new install as cmd/mez builds it: first run over HTTP,
// and the setup token it asks for. token is the one on disk.
func lockedServer(t *testing.T, opts ...Option) (h http.Handler, d *db.DB, dir, token string, logs *bytes.Buffer) {
	t.Helper()
	ctx := context.Background()
	dir = t.TempDir()
	d, err := db.Open(ctx, db.Options{Path: filepath.Join(dir, db.FileName)})
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	t.Cleanup(func() { _ = d.Close(context.Background()) })
	if err := d.Migrate(ctx); err != nil {
		t.Fatalf("Migrate: %v", err)
	}
	devices, err := auth.NewDevices(auth.DevicesOptions{DB: d})
	if err != nil {
		t.Fatal(err)
	}
	first, err := firstrun.New(d, devices, nil)
	if err != nil {
		t.Fatal(err)
	}
	tok, err := firstrun.OpenToken(dir, true)
	if err != nil {
		t.Fatalf("OpenToken: %v", err)
	}
	if token, err = firstrun.ReadToken(dir); err != nil {
		t.Fatalf("ReadToken: %v", err)
	}
	logs = &bytes.Buffer{}
	log := slog.New(slog.NewJSONHandler(logs, &slog.HandlerOptions{Level: slog.LevelDebug}))
	srv := New(testConfig(), log, BuildInfo{Version: "1.2.3"}, append([]Option{WithDevices(devices), WithFirstRun(first), WithSetupToken(tok)}, opts...)...)
	return srv.Handler(), d, dir, token, logs
}

// TestSetupNeedsTheToken: on the machine is not enough. Every other user of
// it, and every program on it, is on the machine too.
func TestSetupNeedsTheToken(t *testing.T) {
	const wrong = "00000000000000000000000000000000"
	tests := []struct {
		name string
		who  func(token string) caller
		ok   bool
	}{
		{"the browser the installer opened", func(token string) caller { return atTheTill().with(HeaderSetupToken, token) }, true},
		{"a program on this machine with no token", func(string) caller { return atTheTill() }, false},
		{"one that guesses", func(string) caller { return atTheTill().with(HeaderSetupToken, wrong) }, false},
		{"one that sends half of it", func(token string) caller { return atTheTill().with(HeaderSetupToken, token[:16]) }, false},
		{"one that sends it in capitals", func(token string) caller { return atTheTill().with(HeaderSetupToken, strings.ToUpper(token)+"X") }, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h, d, _, token, logs := lockedServer(t)
			who := tt.who(token)

			if st := statusOf(t, from(h, who, http.MethodGet, "/api/v1/setup", "")); !st.Needed || !st.Here || st.Unlocked != tt.ok {
				t.Errorf("status = %+v, want needed, here and unlocked=%v", st, tt.ok)
			}
			rec := from(h, who, http.MethodPost, "/api/v1/setup", setupBody)
			if tt.ok {
				if rec.Code != http.StatusCreated || venuesIn(t, d) != 1 {
					t.Fatalf("status %d with %d venues: %s", rec.Code, venuesIn(t, d), rec.Body)
				}
			} else {
				if rec.Code != http.StatusForbidden || errorOf(t, rec).Code != CodeSetupLocked || venuesIn(t, d) != 0 {
					t.Errorf("status %d with %d venues, want 403 %s and none: %s", rec.Code, venuesIn(t, d), CodeSetupLocked, rec.Body)
				}
			}
			// Said to nobody: not in an answer, not in the log.
			if strings.Contains(rec.Body.String(), token) || strings.Contains(logs.String(), token) {
				t.Errorf("the token is in the response or the log")
			}
		})
	}
}

// TestSetupTokenIsNotAnOracleOffTheMachine: a caller on the LAN who somehow
// has the token is told nothing by it, and can do nothing with it.
func TestSetupTokenIsNotAnOracleOffTheMachine(t *testing.T) {
	h, d, _, token, _ := lockedServer(t)
	tablet := caller{remote: "192.168.1.23:40112", host: "192.168.1.10:7777"}.with(HeaderSetupToken, token)
	if st := statusOf(t, from(h, tablet, http.MethodGet, "/api/v1/setup", "")); st.Here || st.Unlocked {
		t.Errorf("status for a tablet holding the token = %+v, want neither here nor unlocked", st)
	}
	rec := from(h, tablet, http.MethodPost, "/api/v1/setup", setupBody)
	if rec.Code != http.StatusForbidden || errorOf(t, rec).Code != CodeSetupNotHere || venuesIn(t, d) != 0 {
		t.Errorf("status %d, body %s", rec.Code, rec.Body)
	}
}

// TestSetupSpendsTheToken: once the venue exists the token is gone from the
// disk and opens nothing, so it cannot be found later and tried.
func TestSetupSpendsTheToken(t *testing.T) {
	h, _, dir, token, _ := lockedServer(t)
	holder := atTheTill().with(HeaderSetupToken, token)
	if rec := from(h, holder, http.MethodPost, "/api/v1/setup", setupBody); rec.Code != http.StatusCreated {
		t.Fatalf("setup: %d %s", rec.Code, rec.Body)
	}
	if _, err := firstrun.ReadToken(dir); !errors.Is(err, firstrun.ErrNoToken) {
		t.Errorf("after setup the token file reads %v, want ErrNoToken", err)
	}
	if st := statusOf(t, from(h, holder, http.MethodGet, "/api/v1/setup", "")); st.Needed || st.Unlocked {
		t.Errorf("status after setup = %+v, want neither needed nor unlocked", st)
	}
	// With the token as it was, a second venue is refused for there being
	// one, not for the token: what the caller is told is to pair (SET-16).
	rec := from(h, holder, http.MethodPost, "/api/v1/setup", setupBody)
	if rec.Code != http.StatusConflict || errorOf(t, rec).Code != CodeAlreadySetUp {
		t.Errorf("a second setup with the spent token: %d %s", rec.Code, rec.Body)
	}
}

// TestASecondTabIsToldTheVenueIsSetUp: two tabs of the wizard, both opened
// by the setup link. Once one has made the venue, the other's Create is told
// the venue is set up, and pairs this device from there, where it was sent
// to run the installer again for a token the first had spent (SET-16). So is
// any caller on this machine, token or none. Off it, the refusal is still
// for being off it.
func TestASecondTabIsToldTheVenueIsSetUp(t *testing.T) {
	h, d, _, token, _ := lockedServer(t)
	if rec := from(h, atTheTill().with(HeaderSetupToken, token), http.MethodPost, "/api/v1/setup", withAttempt("tab-one")); rec.Code != http.StatusCreated {
		t.Fatalf("the first tab: %d %s", rec.Code, rec.Body)
	}
	for name, who := range map[string]caller{
		"the second tab, with the token it was opened with": atTheTill().with(HeaderSetupToken, token),
		"a tab with no token":                               atTheTill(),
		"one with a token that never was":                   atTheTill().with(HeaderSetupToken, strings.Repeat("0", 32)),
	} {
		t.Run(name, func(t *testing.T) {
			rec := from(h, who, http.MethodPost, "/api/v1/setup", withAttempt("tab-two"))
			if rec.Code != http.StatusConflict || errorOf(t, rec).Code != CodeAlreadySetUp {
				t.Errorf("status %d, body %s, want 409 %s", rec.Code, rec.Body, CodeAlreadySetUp)
			}
			if strings.Contains(rec.Body.String(), "pairing_code") || venuesIn(t, d) != 1 {
				t.Errorf("a refused setup made something: %s, %d venues", rec.Body, venuesIn(t, d))
			}
		})
	}
	tablet := caller{remote: "192.168.1.23:40112", host: "192.168.1.10:7777"}.with(HeaderSetupToken, token)
	if rec := from(h, tablet, http.MethodPost, "/api/v1/setup", setupBody); rec.Code != http.StatusForbidden || errorOf(t, rec).Code != CodeSetupNotHere {
		t.Errorf("a tablet: %d %s, want 403 %s", rec.Code, rec.Body, CodeSetupNotHere)
	}
}

// TestSetupTokenSurvivesARefusedAnswer: a form sent back for a mistake is
// still the owner's to correct and send again.
func TestSetupTokenSurvivesARefusedAnswer(t *testing.T) {
	h, d, dir, token, _ := lockedServer(t)
	holder := atTheTill().with(HeaderSetupToken, token)
	bad := strings.Replace(setupBody, `246813`, `2468`, 1)
	if rec := from(h, holder, http.MethodPost, "/api/v1/setup", bad); rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("a short PIN: %d %s", rec.Code, rec.Body)
	}
	if got, err := firstrun.ReadToken(dir); err != nil || got != token {
		t.Fatalf("a refused answer changed the token: %q, %v", got, err)
	}
	if rec := from(h, holder, http.MethodPost, "/api/v1/setup", setupBody); rec.Code != http.StatusCreated || venuesIn(t, d) != 1 {
		t.Errorf("the corrected answers: %d %s", rec.Code, rec.Body)
	}
}

// TestCORSAllowsTheSetupTokenHeader: the dev server's page sends it, and a
// header the preflight does not name is one the browser will not send.
func TestCORSAllowsTheSetupTokenHeader(t *testing.T) {
	cfg := testConfig()
	cfg.DevOrigin = "http://localhost:5173"
	h := newTestServer(t, cfg).Handler()
	rec := send(h, http.MethodOptions, "/api/v1/setup", "", map[string]string{
		"Origin": cfg.DevOrigin, "Access-Control-Request-Method": "POST", "Access-Control-Request-Headers": "x-setup-token",
	})
	if allowed := rec.Header().Get("Access-Control-Allow-Headers"); !strings.Contains(allowed, HeaderSetupToken) {
		t.Errorf("Access-Control-Allow-Headers = %q, want %s in it", allowed, HeaderSetupToken)
	}
}

// withAttempt is setupBody as a tab of the wizard sends it, naming its
// attempt: 32 characters, as the wizard's are, from name.
func withAttempt(name string) string {
	attempt := (name + strings.Repeat("0", minAttempt))[:minAttempt]
	return strings.Replace(setupBody, `"device_kind":"terminal"}`, `"device_kind":"terminal","attempt":"`+attempt+`"}`, 1)
}

// TestALostAnswerIsGivenAgain: Create made the venue and its answer never
// reached the tab. Tried again, holding the token it spent and naming the
// same attempt, the tab is answered as it was: the same venue and owner, and
// a fresh code that pairs its device, so the wizard goes on (SET-27). Not a
// second tab's attempt, not without the token, not off this computer, and
// not once the first code would have run out.
func TestALostAnswerIsGivenAgain(t *testing.T) {
	// The code's own life is on the devices' clock, which is the real one.
	at := time.Now()
	clock := &at
	h, d, _, token, logs := lockedServer(t, WithClock(func() time.Time { return *clock }))
	holder := atTheTill().with(HeaderSetupToken, token)

	first := from(h, holder, http.MethodPost, "/api/v1/setup", withAttempt("lost-one"))
	if first.Code != http.StatusCreated {
		t.Fatalf("Create: %d %s", first.Code, first.Body)
	}
	var made setupResponse
	if err := json.Unmarshal(first.Body.Bytes(), &made); err != nil {
		t.Fatal(err)
	}

	again := from(h, holder, http.MethodPost, "/api/v1/setup", withAttempt("lost-one"))
	if again.Code != http.StatusCreated || again.Header().Get("Cache-Control") != "no-store" {
		t.Fatalf("tried again: %d %s", again.Code, again.Body)
	}
	var answered setupResponse
	if err := json.Unmarshal(again.Body.Bytes(), &answered); err != nil {
		t.Fatal(err)
	}
	if answered.VenueID != made.VenueID || answered.OwnerID != made.OwnerID || answered.PairingCode == "" || answered.PairingCode == made.PairingCode {
		t.Errorf("answered again %+v, first %+v: want the same venue and owner and a new code", answered, made)
	}
	if venuesIn(t, d) != 1 {
		t.Errorf("%d venues, want 1", venuesIn(t, d))
	}
	if paired := pairOK(t, h, answered.PairingCode); paired.Device.Name != "Counter 1" || paired.Device.Kind != auth.KindTerminal {
		t.Errorf("the second code paired %+v", paired.Device)
	}
	if strings.Contains(logs.String(), answered.PairingCode) || strings.Contains(logs.String(), token) {
		t.Errorf("the log carries the code or the token")
	}

	refused := map[string]struct {
		who  caller
		body string
	}{
		"another tab's attempt":           {holder, withAttempt("lost-two")},
		"no attempt":                      {holder, setupBody},
		"a short attempt":                 {holder, strings.Replace(setupBody, `"device_kind":"terminal"}`, `"device_kind":"terminal","attempt":"lost-one"}`, 1)},
		"the attempt without the token":   {atTheTill(), withAttempt("lost-one")},
		"the attempt with a wrong token":  {atTheTill().with(HeaderSetupToken, strings.Repeat("0", 32)), withAttempt("lost-one")},
		"the attempt and token elsewhere": {caller{remote: "192.168.1.23:40112", host: "192.168.1.10:7777"}.with(HeaderSetupToken, token), withAttempt("lost-one")},
	}
	for name, tt := range refused {
		t.Run(name, func(t *testing.T) {
			rec := from(h, tt.who, http.MethodPost, "/api/v1/setup", tt.body)
			if rec.Code == http.StatusCreated || strings.Contains(rec.Body.String(), "pairing_code") {
				t.Errorf("status %d, body %s: want no venue and no code", rec.Code, rec.Body)
			}
		})
	}

	// Once the first code would have run out, the attempt is told the venue is set up.
	later := made.ExpiresAt.Add(time.Second)
	clock = &later
	rec := from(h, holder, http.MethodPost, "/api/v1/setup", withAttempt("lost-one"))
	if rec.Code != http.StatusConflict || errorOf(t, rec).Code != CodeAlreadySetUp {
		t.Errorf("after the first code's life: %d %s, want 409 %s", rec.Code, rec.Body, CodeAlreadySetUp)
	}
}

// TestATryAgainWhileTheFirstIsWritingIsAnswered: the wizard's first Create
// is slow and its answer is given up on; its try again arrives while the
// first is still writing the venue. It waits for it and is answered as it
// was, not told the venue is set up (SET-27).
func TestATryAgainWhileTheFirstIsWritingIsAnswered(t *testing.T) {
	h, d, _, token, _ := lockedServer(t)
	holder := atTheTill().with(HeaderSetupToken, token)
	answers := make(chan *httptest.ResponseRecorder, 2)
	for range 2 {
		go func() { answers <- from(h, holder, http.MethodPost, "/api/v1/setup", withAttempt("slow-one")) }()
	}
	venues := map[string]bool{}
	for range 2 {
		rec := <-answers
		var made setupResponse
		if rec.Code != http.StatusCreated || json.Unmarshal(rec.Body.Bytes(), &made) != nil {
			t.Fatalf("a try: %d %s", rec.Code, rec.Body)
		}
		venues[made.VenueID] = true
	}
	if len(venues) != 1 || venuesIn(t, d) != 1 {
		t.Errorf("answered with %d venues, %d made: want one", len(venues), venuesIn(t, d))
	}
}
