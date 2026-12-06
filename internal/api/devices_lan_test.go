package api

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"testing"

	"github.com/mez-pos/mez/internal/auth"
	"github.com/mez-pos/mez/internal/config"
	"github.com/mez-pos/mez/internal/device/discover"
	"github.com/mez-pos/mez/internal/domain/qr"
)

// inDocker is what a container's adapters look like from inside it: its own
// address on Docker's network, which no tablet reaches (Phase 21, what was
// found).
func inDocker() ([]discover.Address, error) {
	return []discover.Address{{URL: "http://172.17.0.2:7777", Adapter: "eth0"}}, nil
}

// onAPC is a PC's adapters: Wi-Fi, and a virtual machine's.
func onAPC() ([]discover.Address, error) {
	return []discover.Address{
		{URL: "http://192.168.1.10:7777", Adapter: "Wi-Fi"},
		{URL: "http://172.25.224.1:7777/", Adapter: "vEthernet (WSL)", Virtual: true},
	}, nil
}

// lanWorld is a till whose server has the settings given, finds the
// adapters given and listens on listen, signed in as the owner.
func lanWorld(t *testing.T, cfg config.Config, adapters func() ([]discover.Address, error), listen string) (*till, map[string]string) {
	t.Helper()
	w := newTill(t)
	w.rebuildWith(t, cfg,
		WithAddresses(adapters),
		WithNamedAddress(func() string { return "http://mez.local:7777/" }),
		WithListenAddr(func() string { return listen }),
	)
	return w, w.asStaff(w.signInAs(t, "stf_PRIYA001", "2468").Token)
}

// codeFor makes a pairing code for a device of kind and reads the answer.
func codeFor(t *testing.T, w *till, owner map[string]string, kind string) (pairingCodeResponse, string) {
	t.Helper()
	rec := send(w.handler, http.MethodPost, "/api/v1/devices/codes", `{"name":"Second","kind":"`+kind+`"}`, owner)
	if rec.Code != http.StatusCreated {
		t.Fatalf("a code: %d %s", rec.Code, rec.Body)
	}
	var out pairingCodeResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatal(err)
	}
	return out, rec.Body.String()
}

// TestLANURLIsWhereDevicesOpenMez: where the owner has said the address the
// venue's devices open (lan_url, ADR-741), it is the one address offered, in
// or out of a container: by the addresses' answer, by a pairing code and
// its QR, which carries the code, and by the tables' codes on the Wi-Fi. The
// adapters' own are not offered beside it. The name is offered beside it on
// a PC and never in a container.
func TestLANURLIsWhereDevicesOpenMez(t *testing.T) {
	const lan = "http://192.168.29.40:7777"
	for name, tt := range map[string]struct {
		container bool
		adapters  func() ([]discover.Address, error)
		named     int
	}{
		"in a container": {true, inDocker, 0},
		"on a PC":        {false, onAPC, 3},
	} {
		t.Run(name, func(t *testing.T) {
			cfg := testConfig()
			cfg.Container, cfg.LANURL = tt.container, lan
			w, owner := lanWorld(t, cfg, tt.adapters, ":7777")

			status, out, body := addressesOf(t, w, owner)
			if status != http.StatusOK || len(out.Addresses) != 1 || out.Container != tt.container || len(out.Named) != tt.named {
				t.Fatalf("status %d, want one address, container %v and %d named: %s", status, tt.container, tt.named, body)
			}
			only := out.Addresses[0]
			if only.Adapter != "" || only.Virtual {
				t.Errorf("lan_url's address is on adapter %q (virtual %v), want none", only.Adapter, only.Virtual)
			}
			want := map[auth.DeviceKind]string{
				auth.KindTerminal:   lan,
				auth.KindKitchen:    lan + "/kitchen",
				auth.KindBackOffice: lan + "/backoffice/",
			}
			for _, app := range only.Apps {
				drawn, err := qr.Encode([]byte(want[app.Kind]))
				if err != nil {
					t.Fatal(err)
				}
				if app.URL != want[app.Kind] || app.SVG != drawn.SVG(qrQuiet) {
					t.Errorf("a %s opens %q, want %q with its QR", app.Kind, app.URL, want[app.Kind])
				}
			}
			if strings.Contains(body, "172.17.0.2") || strings.Contains(body, "192.168.1.10") {
				t.Errorf("an adapter's own address is offered beside lan_url's: %s", body)
			}

			code, body := codeFor(t, w, owner, "kitchen")
			if len(code.Open) != 1 || code.Open[0].URL != lan+"/kitchen" || code.Container != tt.container {
				t.Fatalf("the code's places = %+v, container %v: %s", code.Open, code.Container, body)
			}
			drawn, err := qr.Encode([]byte(lan + "/kitchen#code=" + code.Code))
			if err != nil {
				t.Fatal(err)
			}
			if code.Open[0].SVG != drawn.SVG(qrQuiet) {
				t.Errorf("the code's QR is not of %q", lan+"/kitchen#code="+code.Code)
			}
			if (code.NamedURL != "") == tt.container {
				t.Errorf("the code's address by name = %q in a container: %v", code.NamedURL, tt.container)
			}

			// The tables' codes on the venue's Wi-Fi lead there too (ADR-682).
			if got := w.srv.localBase(); got != lan {
				t.Errorf("a table's code leads to %q, want %q", got, lan)
			}
		})
	}
}

// TestAContainerOffersNoAddressOfItsOwn: in a container that was not told
// lan_url, its adapters are the container's own and its name is announced
// on Docker's network, neither of which a tablet reaches: neither is
// offered, and the answers say it is a container, so the screens say how to
// set the address (ADR-741). The port is still told, for the words that say
// to open the host's address. A table's code has nowhere to lead.
func TestAContainerOffersNoAddressOfItsOwn(t *testing.T) {
	cfg := testConfig()
	cfg.Container = true
	w, owner := lanWorld(t, cfg, inDocker, ":7777")

	status, out, body := addressesOf(t, w, owner)
	if status != http.StatusOK || !out.Container || out.ThisComputerOnly || len(out.Addresses) != 0 || len(out.Named) != 0 ||
		!strings.Contains(body, `"addresses":[]`) || !strings.Contains(body, `"named":[]`) {
		t.Fatalf("status %d, want a container with no address and no name: %s", status, body)
	}
	if strings.Contains(body, "172.17.0.2") || strings.Contains(body, "mez.local") {
		t.Errorf("the container's own address or its name is offered: %s", body)
	}

	code, body := codeFor(t, w, owner, "terminal")
	if !code.Container || len(code.Open) != 0 || code.NamedURL != "" || code.Port != "7777" || code.Code == "" {
		t.Errorf("the code = %s, want a container's, no place, no name, port 7777", body)
	}
	if got := w.srv.localBase(); got != "" {
		t.Errorf("a table's code leads to %q, want nowhere", got)
	}
}

// TestNotAContainerSaysNothingOfOne: a server not in a container keeps the
// answers it had, with no container key at all, and its adapters offered.
func TestNotAContainerSaysNothingOfOne(t *testing.T) {
	w, owner := lanWorld(t, testConfig(), onAPC, ":7777")
	status, out, body := addressesOf(t, w, owner)
	if status != http.StatusOK || len(out.Addresses) != 2 || len(out.Named) != 3 || strings.Contains(body, `"container"`) {
		t.Errorf("status %d, want two addresses, the name, and no container key: %s", status, body)
	}
	code, body := codeFor(t, w, owner, "terminal")
	if len(code.Open) != 2 || code.NamedURL == "" || strings.Contains(body, `"container"`) {
		t.Errorf("the code = %s, want both places, the name, and no container key", body)
	}
}

// TestLANURLDoesNotOpenALoopbackListener: a server listening on this
// computer alone is opened by nothing else, so lan_url offers nothing
// there either, by the addresses' answer or a code's (SET-19).
func TestLANURLDoesNotOpenALoopbackListener(t *testing.T) {
	for _, container := range []bool{false, true} {
		cfg := testConfig()
		cfg.Container, cfg.LANURL = container, "http://192.168.29.40:7777"
		w, owner := lanWorld(t, cfg, onAPC, "127.0.0.1:7777")
		status, out, body := addressesOf(t, w, owner)
		if status != http.StatusOK || !out.ThisComputerOnly || len(out.Addresses) != 0 || len(out.Named) != 0 {
			t.Errorf("container %v: status %d, want this computer alone and nothing offered: %s", container, status, body)
		}
		code, body := codeFor(t, w, owner, "terminal")
		if len(code.Open) != 0 || code.NamedURL != "" {
			t.Errorf("container %v: the code = %s, want no place and no name", container, body)
		}
		if got := w.srv.localBase(); got != "" {
			t.Errorf("container %v: a table's code leads to %q, want nowhere", container, got)
		}
	}
}

// TestLANURLNeedsNoAdapters: the address the owner said is offered when the
// adapters could not be read at all, since it is not read from them.
func TestLANURLNeedsNoAdapters(t *testing.T) {
	cfg := testConfig()
	cfg.LANURL = "http://192.168.29.40:7777"
	w, owner := lanWorld(t, cfg, func() ([]discover.Address, error) { return nil, errors.New("netlink: permission denied") }, ":7777")
	status, out, body := addressesOf(t, w, owner)
	if status != http.StatusOK || len(out.Addresses) != 1 || out.Addresses[0].Apps[0].URL != cfg.LANURL {
		t.Errorf("status %d, want lan_url's address alone: %s", status, body)
	}
	code, body := codeFor(t, w, owner, "terminal")
	if len(code.Open) != 1 || code.Open[0].URL != cfg.LANURL {
		t.Errorf("the code = %s, want lan_url's place", body)
	}
	if got := w.srv.localBase(); got != cfg.LANURL {
		t.Errorf("a table's code leads to %q, want %q", got, cfg.LANURL)
	}
}
