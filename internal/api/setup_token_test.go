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
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/mez-pos/mez/internal/auth"
	"github.com/mez-pos/mez/internal/config"
	"github.com/mez-pos/mez/internal/db"
	"github.com/mez-pos/mez/internal/service/firstrun"
)

// lockedServer is a new install as cmd/mez builds it: first run over HTTP,
// and the setup token it asks for. token is the one on disk.
func lockedServer(t *testing.T, opts ...Option) (h http.Handler, d *db.DB, dir, token string, logs *bytes.Buffer) {
	t.Helper()
	return lockedServerAt(t, nil, opts...)
}

// clockAt is first run's clock, read from at each time it is asked.
type clockAt struct{ at *time.Time }

func (c clockAt) Now() time.Time { return *c.at }

// restarted is the same install after mez restarts, as cmd/mez builds it
// with the venue there: the database closed and opened again from its
// file, a new server over it and the same folder, the token's file gone,
// nothing of the last Create in memory. The server before it is not used
// again; what it answers with is the new server and its database.
func restarted(t *testing.T, was *db.DB, dir string, clock firstrun.Clock) (http.Handler, *db.DB) {
	t.Helper()
	ctx := context.Background()
	if err := was.Close(ctx); err != nil {
		t.Fatalf("closing the database: %v", err)
	}
	d, err := db.Open(ctx, db.Options{Path: filepath.Join(dir, db.FileName)})
	if err != nil {
		t.Fatalf("Open again: %v", err)
	}
	t.Cleanup(func() { _ = d.Close(context.Background()) })
	if err := d.Migrate(ctx); err != nil {
		t.Fatalf("Migrate: %v", err)
	}
	devices, err := auth.NewDevices(auth.DevicesOptions{DB: d})
	if err != nil {
		t.Fatal(err)
	}
	first, err := firstrun.New(d, devices, clock)
	if err != nil {
		t.Fatal(err)
	}
	tok, err := firstrun.OpenToken(dir, false)
	if err != nil {
		t.Fatalf("OpenToken: %v", err)
	}
	return New(testConfig(), slog.New(slog.DiscardHandler), BuildInfo{Version: "1.2.3"}, WithDevices(devices), WithFirstRun(first), WithSetupToken(tok)).Handler(), d
}

// lockedServerAt is lockedServer with first run on clock; nil is the real one.
func lockedServerAt(t *testing.T, clock firstrun.Clock, opts ...Option) (h http.Handler, d *db.DB, dir, token string, logs *bytes.Buffer) {
	t.Helper()
	return lockedServerWith(t, testConfig(), clock, opts...)
}

// lockedServerWith is lockedServerAt with the server's settings cfg.
func lockedServerWith(t *testing.T, cfg config.Config, clock firstrun.Clock, opts ...Option) (h http.Handler, d *db.DB, dir, token string, logs *bytes.Buffer) {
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
	first, err := firstrun.New(d, devices, clock)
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
	srv := New(cfg, log, BuildInfo{Version: "1.2.3"}, append([]Option{WithDevices(devices), WithFirstRun(first), WithSetupToken(tok)}, opts...)...)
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

// TestUnpairedIsToldToThisComputerAlone: from Create to the first pairing
// the venue is one nothing can reach but its computer, which is told so,
// and the shortcut pairs it (ADR-729, 3 and 4). A device on the network
// is told nothing of it, nor is anyone before the venue is made or after.
func TestUnpairedIsToldToThisComputerAlone(t *testing.T) {
	h, _, _, token, _ := lockedServer(t)
	here := atTheTill()
	tablet := caller{remote: "192.168.1.23:40112", host: "192.168.1.10:7777"}
	if st := statusOf(t, from(h, here, http.MethodGet, "/api/v1/setup", "")); st.Unpaired {
		t.Errorf("before the venue is made: %+v, want not unpaired", st)
	}
	made := createdBy(t, h, here.with(HeaderSetupToken, token), setupBody)
	if st := statusOf(t, from(h, here, http.MethodGet, "/api/v1/setup", "")); !st.Unpaired || st.Needed || !st.Here {
		t.Errorf("at this computer, made and nothing paired: %+v, want unpaired", st)
	}
	if st := statusOf(t, from(h, tablet, http.MethodGet, "/api/v1/setup", "")); st.Unpaired || st.Here {
		t.Errorf("a tablet on the network: %+v, want told nothing of it", st)
	}
	pairOK(t, h, made.PairingCode)
	if st := statusOf(t, from(h, here, http.MethodGet, "/api/v1/setup", "")); st.Unpaired {
		t.Errorf("once a device paired: %+v, want not unpaired", st)
	}
}

// TestTheSystemIsToldToThisComputerAlone: the wizard and the pair screen
// at the computer say where setting up starts in its system's words (a
// Mac's package, Windows' installer), so the system is told there, with
// the venue made or not. A device on the network is told nothing of it: it
// is sent to the computer in words that hold on each (ADR-738).
func TestTheSystemIsToldToThisComputerAlone(t *testing.T) {
	h, _, _, token, _ := lockedServer(t)
	here := atTheTill()
	tablet := caller{remote: "192.168.1.23:40112", host: "192.168.1.10:7777"}
	if st := statusOf(t, from(h, here, http.MethodGet, "/api/v1/setup", "")); st.System != runtime.GOOS {
		t.Errorf("at this computer, without the token: %+v, want the system %q", st, runtime.GOOS)
	}
	if st := statusOf(t, from(h, tablet, http.MethodGet, "/api/v1/setup", "")); st.System != "" {
		t.Errorf("a tablet on the network: %+v, want no system", st)
	}
	createdBy(t, h, here.with(HeaderSetupToken, token), setupBody)
	if st := statusOf(t, from(h, here, http.MethodGet, "/api/v1/setup", "")); st.System != runtime.GOOS {
		t.Errorf("at this computer, made: %+v, want the system %q", st, runtime.GOOS)
	}
	rec := from(h, tablet, http.MethodGet, "/api/v1/setup", "")
	if strings.Contains(rec.Body.String(), `"system"`) {
		t.Errorf("a tablet on the network, made: %s, want no system said at all", rec.Body)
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
	attempt := (name + strings.Repeat("0", firstrun.MinAttempt))[:firstrun.MinAttempt]
	return strings.Replace(setupBody, `"device_kind":"terminal"}`, `"device_kind":"terminal","attempt":"`+attempt+`"}`, 1)
}

// answeredAgain is a try of Create answered as the first was: the same
// venue and owner, and a fresh code.
func answeredAgain(t *testing.T, rec *httptest.ResponseRecorder, made setupResponse) setupResponse {
	t.Helper()
	if rec.Code != http.StatusCreated || rec.Header().Get("Cache-Control") != "no-store" {
		t.Fatalf("tried again: %d %s", rec.Code, rec.Body)
	}
	var answered setupResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &answered); err != nil {
		t.Fatal(err)
	}
	if answered.VenueID != made.VenueID || answered.OwnerID != made.OwnerID || answered.PairingCode == "" || answered.PairingCode == made.PairingCode {
		t.Errorf("answered again %+v, first %+v: want the same venue and owner and a new code", answered, made)
	}
	return answered
}

// keptAnswers counts the answers to Create first run keeps.
func keptAnswers(t *testing.T, d *db.DB) int {
	t.Helper()
	var n int
	if err := d.Reader().QueryRowContext(context.Background(), "SELECT count(*) FROM setup_answers").Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

// createdBy is Create from caller, its answer read.
func createdBy(t *testing.T, h http.Handler, who caller, body string) setupResponse {
	t.Helper()
	rec := from(h, who, http.MethodPost, "/api/v1/setup", body)
	if rec.Code != http.StatusCreated {
		t.Fatalf("Create: %d %s", rec.Code, rec.Body)
	}
	var made setupResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &made); err != nil {
		t.Fatal(err)
	}
	return made
}

// TestALostAnswerIsGivenAgain: Create made the venue and its answer never
// reached the tab. Tried again, holding the token it spent and naming the
// same attempt, the tab is answered as it was: the same venue and owner, and
// a fresh code that pairs its device, so the wizard goes on (SET-27). Not a
// second tab's attempt, not without the token, not off this computer; and
// not once a device has paired with the venue (ADR-729).
func TestALostAnswerIsGivenAgain(t *testing.T) {
	h, d, _, token, logs := lockedServer(t)
	holder := atTheTill().with(HeaderSetupToken, token)
	made := createdBy(t, h, holder, withAttempt("lost-one"))
	answered := answeredAgain(t, from(h, holder, http.MethodPost, "/api/v1/setup", withAttempt("lost-one")), made)
	if venuesIn(t, d) != 1 {
		t.Errorf("%d venues, want 1", venuesIn(t, d))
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

	if paired := pairOK(t, h, answered.PairingCode); paired.Device.Name != "Counter 1" || paired.Device.Kind != auth.KindTerminal {
		t.Errorf("the second code paired %+v", paired.Device)
	}
	if strings.Contains(logs.String(), answered.PairingCode) || strings.Contains(logs.String(), token) {
		t.Errorf("the log carries the code or the token")
	}
	// Paired: what the answer was kept for is done, and it is not given again.
	rec := from(h, holder, http.MethodPost, "/api/v1/setup", withAttempt("lost-one"))
	if rec.Code != http.StatusConflict || errorOf(t, rec).Code != CodeAlreadySetUp {
		t.Errorf("after a device paired: %d %s, want 409 %s", rec.Code, rec.Body, CodeAlreadySetUp)
	}
	if n := keptAnswers(t, d); n != 0 {
		t.Errorf("%d answers kept after a device paired, want none", n)
	}
}

// TestALostAnswerIsGivenAgainAfterARestart: mez stopped inside Create,
// after the venue was written and before its answer reached the tab, and
// started again (SET-41, ADR-729). The tab's Try again, holding the token
// its Create spent and its attempt, is answered as before the restart and
// pairs its device; a second tab, and the tab after a day, are told the
// venue is set up, and the answer found past its day is removed.
func TestALostAnswerIsGivenAgainAfterARestart(t *testing.T) {
	at := time.Now()
	h, d, dir, token, _ := lockedServerAt(t, clockAt{&at})
	holder := atTheTill().with(HeaderSetupToken, token)
	made := createdBy(t, h, holder, withAttempt("lost-one"))

	again, _ := restarted(t, d, dir, clockAt{&at})
	if _, err := firstrun.ReadToken(dir); err == nil {
		t.Fatal("the setup token's file is still there after the restart")
	}
	for name, tt := range map[string]struct {
		who  caller
		body string
	}{
		"a second tab, holding the token":     {holder, withAttempt("lost-two")},
		"the attempt and its token elsewhere": {caller{remote: "192.168.1.23:40112", host: "192.168.1.10:7777"}.with(HeaderSetupToken, token), withAttempt("lost-one")},
	} {
		t.Run(name, func(t *testing.T) {
			rec := from(again, tt.who, http.MethodPost, "/api/v1/setup", tt.body)
			if rec.Code == http.StatusCreated || strings.Contains(rec.Body.String(), "pairing_code") {
				t.Errorf("status %d, body %s: want no code", rec.Code, rec.Body)
			}
		})
	}
	answered := answeredAgain(t, from(again, holder, http.MethodPost, "/api/v1/setup", withAttempt("lost-one")), made)
	if paired := pairOK(t, again, answered.PairingCode); paired.Device.Name != "Counter 1" || paired.Device.Kind != auth.KindTerminal {
		t.Errorf("the code after the restart paired %+v", paired.Device)
	}

	t.Run("after a day", func(t *testing.T) {
		at := time.Now()
		h, d, dir, token, _ := lockedServerAt(t, clockAt{&at})
		holder := atTheTill().with(HeaderSetupToken, token)
		createdBy(t, h, holder, withAttempt("lost-one"))
		later := at.Add(firstrun.KeepFor)
		again, d := restarted(t, d, dir, clockAt{&later})
		rec := from(again, holder, http.MethodPost, "/api/v1/setup", withAttempt("lost-one"))
		if rec.Code != http.StatusConflict || errorOf(t, rec).Code != CodeAlreadySetUp {
			t.Errorf("a day after Create: %d %s, want 409 %s", rec.Code, rec.Body, CodeAlreadySetUp)
		}
		if n := keptAnswers(t, d); n != 0 {
			t.Errorf("%d answers kept a day after Create, want none", n)
		}
	})
}

// TestAnAnswerThatCannotBeReadIsAFault: a Create from the tab that made the
// venue, whose kept answer cannot be read, is told mez failed, not that the
// venue is set up: trying again may yet be answered.
func TestAnAnswerThatCannotBeReadIsAFault(t *testing.T) {
	disk := errors.New("disk I/O error at C:\\ProgramData\\mez")
	h, _, _, token, _ := lockedServer(t, WithFirstRun(brokenFirstRun{made: true, again: disk}))
	rec := from(h, atTheTill().with(HeaderSetupToken, token), http.MethodPost, "/api/v1/setup", withAttempt("lost-one"))
	if rec.Code != http.StatusInternalServerError || errorOf(t, rec).Code != CodeInternal {
		t.Errorf("status %d, body %s, want 500 %s", rec.Code, rec.Body, CodeInternal)
	}
	if strings.Contains(rec.Body.String(), "ProgramData") {
		t.Errorf("the response says where the data is: %s", rec.Body)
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
