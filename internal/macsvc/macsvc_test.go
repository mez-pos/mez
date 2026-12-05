package macsvc

import (
	"os"
	"slices"
	"strings"
	"testing"
	"time"
)

func TestStatus(t *testing.T) {
	tests := []struct {
		name    string
		print   result
		plist   bool
		want    Status
		wantErr string
	}{
		{"running", upAndAbout, true, StatusRunning, ""},
		// A server that cannot start is here between each try: not
		// stopped, since a stop must still unload it.
		{"loaded, between starts", inBetween, true, StatusWaiting, ""},
		{"a pid and no state line", result{output: "system/com.mezpos.mez = {\n\tpid = 412\n}\n"}, true, StatusRunning, ""},
		// launchctl's words changed: said, not guessed.
		{"neither state nor pid", result{output: "system/com.mezpos.mez = {\n\tpath = x\n}\n"}, true, "", "said nothing of whether"},
		{"stopped: its plist and nothing loaded", notFound, true, StatusStopped, ""},
		{"not installed", notFound, false, StatusNotInstalled, ""},
		// Its plist taken away by hand, it still holds the port.
		{"loaded with no plist", upAndAbout, false, StatusRunning, ""},
		{"launchd told by its words alone", result{output: `Could not find service "com.mezpos.mez"`, code: 1}, false, StatusNotInstalled, ""},
		{"any other refusal", result{output: "Operation not permitted", code: 1}, true, "", "Operation not permitted"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newFakeMac(map[string][]result{askPrint: {tt.print}})
			s := fakeService(t, f)
			if tt.plist {
				writeFile(t, s.plist)
			}

			got, err := s.Status()

			if !errorSays(err, tt.wantErr) {
				t.Fatalf("err = %v, want %q in it", err, tt.wantErr)
			}
			if got != tt.want {
				t.Errorf("status = %q, want %q", got, tt.want)
			}
			if !slices.Equal(f.asked, []string{askPrint}) {
				t.Errorf("asked %q, want only print", f.asked)
			}
		})
	}
}

func TestStart(t *testing.T) {
	tests := []struct {
		name    string
		answers map[string][]result
		want    func(s *Service) []string
		wantErr string
	}{
		{
			name:    "running asks nothing more",
			answers: map[string][]result{askPrint: {upAndAbout}},
			want:    func(*Service) []string { return []string{askPrint} },
		},
		{
			name:    "loaded and between starts is started now",
			answers: map[string][]result{askPrint: {inBetween}},
			want:    func(*Service) []string { return []string{askPrint, askKickstart} },
		},
		{
			// Enabled first: a daemon disabled by hand is refused by
			// bootstrap, and not loaded at the Mac's start.
			name:    "stopped is enabled and loaded",
			answers: map[string][]result{askPrint: {notFound}},
			want:    func(s *Service) []string { return []string{askPrint, askEnable, bootstrapLine(s)} },
		},
		{
			name:    "a refused enable loads nothing",
			answers: map[string][]result{askPrint: {notFound}, askEnable: {{output: "Not privileged to set domain overrides.", code: 1}}},
			want:    func(*Service) []string { return []string{askPrint, askEnable} },
			wantErr: "Not privileged",
		},
		{
			name:    "a refused print starts nothing",
			answers: map[string][]result{askPrint: {{code: 5}}},
			want:    func(*Service) []string { return []string{askPrint} },
			wantErr: "launchctl print ended with code 5",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newFakeMac(tt.answers)
			s := fakeService(t, f)

			err := s.Start()

			if !errorSays(err, tt.wantErr) {
				t.Fatalf("err = %v, want %q in it", err, tt.wantErr)
			}
			if want := tt.want(s); !slices.Equal(f.asked, want) {
				t.Errorf("asked %q, want %q", f.asked, want)
			}
		})
	}
}

// TestStartSaysBootstrapsWords: launchctl's refusal reaches the person in
// its own words, the plist named in them.
func TestStartSaysBootstrapsWords(t *testing.T) {
	f := newFakeMac(map[string][]result{askPrint: {notFound}})
	s := fakeService(t, f)
	f.answers[bootstrapLine(s)] = []result{{output: "Bootstrap failed: 5: Input/output error", code: 5}}

	err := s.Start()

	if !errorSays(err, "Bootstrap failed: 5: Input/output error") {
		t.Errorf("err = %v, want launchctl's words", err)
	}
}

func TestStop(t *testing.T) {
	tests := []struct {
		name      string
		answers   map[string][]result
		wantAsked []string
		wantSlept int
		wantErr   string
	}{
		{
			name:      "not loaded asks nothing more",
			answers:   map[string][]result{askPrint: {notFound}},
			wantAsked: []string{askPrint},
		},
		{
			name:      "booted out and gone",
			answers:   map[string][]result{askPrint: {upAndAbout, notFound}},
			wantAsked: []string{askPrint, askBootout, askPrint},
		},
		{
			// The server drains for a while: launchd is asked until it
			// no longer has it.
			name:      "booted out early, waited for",
			answers:   map[string][]result{askPrint: {upAndAbout, upAndAbout, inBetween, notFound}, askBootout: {{output: "Boot-out failed: 36: Operation now in progress", code: codeInProgress}}},
			wantAsked: []string{askPrint, askBootout, askPrint, askPrint, askPrint},
			wantSlept: 2,
		},
		{
			name:      "a refusal that left it gone anyway",
			answers:   map[string][]result{askPrint: {upAndAbout, notFound}, askBootout: {{output: "Boot-out failed: 3: No such process", code: 3}}},
			wantAsked: []string{askPrint, askBootout, askPrint},
		},
		{
			// Given a moment in case it went all the same, then said in
			// launchctl's words: not waited out to ExitTimeout.
			name:      "a refusal is said after a moment",
			answers:   map[string][]result{askPrint: {upAndAbout}, askBootout: {{output: "Boot-out failed: 1: Operation not permitted", code: 1}}},
			wantAsked: []string{askPrint, askBootout, askPrint, askPrint, askPrint, askPrint, askPrint},
			wantSlept: 4,
			wantErr:   "Operation not permitted",
		},
		{
			// Reported while a daemon is torn down: it is gone a poll later.
			name:      "a refusal while it was going",
			answers:   map[string][]result{askPrint: {upAndAbout, upAndAbout, notFound}, askBootout: {{output: "Boot-out failed: 5: Input/output error", code: 5}}},
			wantAsked: []string{askPrint, askBootout, askPrint, askPrint},
			wantSlept: 1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newFakeMac(tt.answers)
			s := fakeService(t, f)

			err := s.Stop()

			if !errorSays(err, tt.wantErr) {
				t.Fatalf("err = %v, want %q in it", err, tt.wantErr)
			}
			if !slices.Equal(f.asked, tt.wantAsked) {
				t.Errorf("asked %q, want %q", f.asked, tt.wantAsked)
			}
			if f.slept != stopPoll*time.Duration(tt.wantSlept) {
				t.Errorf("slept %s, want %d polls", f.slept, tt.wantSlept)
			}
		})
	}
}

// TestStopGivesUp: a server launchd still has past its ExitTimeout and
// some is said, not waited for for ever.
func TestStopGivesUp(t *testing.T) {
	f := newFakeMac(map[string][]result{askPrint: {upAndAbout}})
	s := fakeService(t, f)

	err := s.Stop()

	if !errorSays(err, "still had it") {
		t.Fatalf("err = %v, want it said that launchd still had it", err)
	}
	if f.slept < ExitTimeout || f.slept > ExitTimeout+stopSlack {
		t.Errorf("waited %s, want between %s and %s", f.slept, ExitTimeout, ExitTimeout+stopSlack)
	}
}

func TestUninstall(t *testing.T) {
	tests := []struct {
		name      string
		print     []result
		plist     bool
		wantAsked []string
	}{
		{"loaded: booted out, then its plist taken", []result{upAndAbout, notFound}, true, []string{askPrint, askBootout, askPrint}},
		{"stopped: its plist taken", []result{notFound}, true, []string{askPrint}},
		{"no plist is not an error", []result{notFound}, false, []string{askPrint}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newFakeMac(map[string][]result{askPrint: tt.print})
			s := fakeService(t, f)
			if tt.plist {
				writeFile(t, s.plist)
			}

			if err := s.Uninstall(); err != nil {
				t.Fatalf("uninstall: %v", err)
			}

			if !slices.Equal(f.asked, tt.wantAsked) {
				t.Errorf("asked %q, want %q", f.asked, tt.wantAsked)
			}
			if _, err := os.Stat(s.plist); !os.IsNotExist(err) {
				t.Errorf("the plist is still there (%v)", err)
			}
		})
	}
}

// TestUninstallKeepsAPlistItCouldNotStop: a daemon still loaded keeps its
// plist, so the next try finds it installed.
func TestUninstallKeepsAPlistItCouldNotStop(t *testing.T) {
	f := newFakeMac(map[string][]result{askPrint: {upAndAbout}, askBootout: {{code: 1}}})
	s := fakeService(t, f)
	writeFile(t, s.plist)

	if err := s.Uninstall(); err == nil {
		t.Fatal("uninstall: no error, want the refused stop")
	}

	if _, err := os.Stat(s.plist); err != nil {
		t.Errorf("the plist is gone (%v), want it kept", err)
	}
}

// errorSays is whether err is what a case wants: none for "", or one with
// want in its words.
func errorSays(err error, want string) bool {
	if want == "" {
		return err == nil
	}
	return err != nil && strings.Contains(err.Error(), want)
}

func writeFile(t *testing.T, path string) {
	t.Helper()
	if err := os.WriteFile(path, []byte("<plist/>"), 0o644); err != nil {
		t.Fatal(err)
	}
}
