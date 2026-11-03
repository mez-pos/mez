package settings

import (
	"context"
	"errors"
	"testing"

	"github.com/mez-pos/mez/internal/domain/menu"
)

// TestTillPhotosTravelWithTheMenu: "Show photos on the till" is off for a
// new venue; turning it on bumps the menu's version in the same write and
// tells the tills, so an open till reads the menu again and redraws; off
// takes the key away again (ADR-430).
func TestTillPhotosTravelWithTheMenu(t *testing.T) {
	s, d := newService(t)
	ctx := context.Background()
	var told []int64
	s.onChange = func(v int64) { told = append(told, v) }

	menuOf := func() menu.Menu {
		t.Helper()
		m, err := d.Menu(ctx, 1)
		if err != nil {
			t.Fatal(err)
		}
		return m
	}
	before := menuOf()
	if got, err := s.Till(ctx, 1); err != nil || got.ShowPhotos {
		t.Fatalf("a new venue: %+v, %v", got, err)
	}
	if before.TillPhotos {
		t.Fatal("a new venue's menu shows photos")
	}

	// A save that changes nothing moves nothing: every till would read the
	// whole menu again for no reason.
	steps := []struct {
		name  string
		on    bool
		moves bool
	}{
		{"on", true, true},
		{"on again", true, false},
		{"off", false, true},
		{"off again", false, false},
	}
	version, moves := before.Version, 0
	for _, step := range steps {
		if err := s.UpdateTill(ctx, 1, TillInput{ShowPhotos: step.on}); err != nil {
			t.Fatalf("%s: %v", step.name, err)
		}
		got, err := s.Till(ctx, 1)
		if err != nil || got.ShowPhotos != step.on {
			t.Fatalf("%s: read back %+v, %v", step.name, got, err)
		}
		m := menuOf()
		if m.TillPhotos != step.on {
			t.Errorf("%s: the menu says photos %v", step.name, m.TillPhotos)
		}
		want := version
		if step.moves {
			want, moves = version+1, moves+1
		}
		if m.Version != want {
			t.Errorf("%s: the menu's version went from %d to %d, want %d", step.name, version, m.Version, want)
		}
		version = m.Version
	}
	if len(told) != moves || told[0] != 1 {
		t.Errorf("the tills were told %v, want venue 1 once per change", told)
	}

	// Off is the default, stored as no key, so the list shows it unset.
	o, err := s.Read(ctx, 1)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range o.Entries {
		if e.Key == menu.SettingTillPhotos && (e.Set || e.Default != "false") {
			t.Errorf("after off: %+v", e)
		}
	}
}

func TestTillOfAnUnknownVenue(t *testing.T) {
	s, d := newService(t)
	ctx := context.Background()
	s.onChange = func(int64) { t.Error("the tills were told of a refused save") }
	if _, err := s.Till(ctx, 99); !errors.Is(err, ErrNoVenue) {
		t.Errorf("reading: %v", err)
	}
	if err := s.UpdateTill(ctx, 99, TillInput{ShowPhotos: true}); !errors.Is(err, ErrNoVenue) {
		t.Errorf("saving: %v", err)
	}
	if v, err := d.Queries().MenuVersion(ctx, 99); err != nil || v != 1 {
		t.Errorf("a refused save moved venue 99's menu to %d, %v", v, err)
	}
}

// TestTillPhotosKey: the key takes only true and false, so a value typed by
// hand cannot leave the till guessing.
func TestTillPhotosKey(t *testing.T) {
	s, _ := newService(t)
	ctx := context.Background()
	cases := []struct {
		value string
		ok    bool
	}{
		{"true", true},
		{"false", true},
		{"yes", false},
		{"1", false},
	}
	for _, tc := range cases {
		err := s.Set(ctx, 1, map[string]string{menu.SettingTillPhotos: tc.value})
		var inv *Invalid
		if tc.ok != (err == nil) || (!tc.ok && !errors.As(err, &inv)) {
			t.Errorf("%q: %v", tc.value, err)
		}
	}
}
