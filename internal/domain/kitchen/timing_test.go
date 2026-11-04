package kitchen

import "testing"

func TestDefaultTiming(t *testing.T) {
	tests := []struct {
		code string
		want Timing
	}{
		{"bar", Timing{3, 6}},
		{"kitchen", Timing{8, 15}},
		{"grill", Timing{8, 15}},
		// A code is chosen by its owner: only "bar" itself is the bar's.
		{"barbecue", Timing{8, 15}},
		{"", Timing{8, 15}},
	}
	for _, tt := range tests {
		if got := DefaultTiming(tt.code); got != tt.want {
			t.Errorf("DefaultTiming(%q) = %+v, want %+v", tt.code, got, tt.want)
		}
	}
	for _, d := range []Timing{KitchenTiming, BarTiming} {
		if p := d.Check(); p != nil {
			t.Errorf("a default is refused: %+v: %v", d, p)
		}
	}
}

func TestTimingCheck(t *testing.T) {
	tests := []struct {
		name  string
		t     Timing
		field string
	}{
		{"a kitchen's", Timing{8, 15}, ""},
		{"the least there is", Timing{1, 2}, ""},
		{"late at the most", Timing{1, MaxTimingMinutes}, ""},
		{"waiting at once", Timing{0, 15}, "warn_minutes"},
		{"waiting before it is sent", Timing{-3, 15}, "warn_minutes"},
		{"late with waiting", Timing{8, 8}, "late_minutes"},
		{"late before waiting", Timing{15, 8}, "late_minutes"},
		{"late past four hours", Timing{8, MaxTimingMinutes + 1}, "late_minutes"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := tt.t.Check()
			switch {
			case tt.field == "" && p != nil:
				t.Errorf("refused: %v", p)
			case tt.field != "" && (p == nil || p.Field != tt.field):
				t.Errorf("problem = %v, want one on %q", p, tt.field)
			case p != nil && p.Error() == "":
				t.Error("a problem must say something")
			}
		})
	}
}

func TestDefaultFlow(t *testing.T) {
	tests := []struct {
		code string
		want Flow
	}{
		{"bar", Flow{SkipPreparing: true}},
		{"kitchen", Flow{}},
		{"barbecue", Flow{}},
		{"", Flow{}},
	}
	for _, tt := range tests {
		if got := DefaultFlow(tt.code); got != tt.want {
			t.Errorf("DefaultFlow(%q) = %+v, want %+v", tt.code, got, tt.want)
		}
		if got := DefaultSettings(tt.code); got.Flow != tt.want || got.Timing != DefaultTiming(tt.code) {
			t.Errorf("DefaultSettings(%q) = %+v", tt.code, got)
		}
	}
}

func TestStationKinds(t *testing.T) {
	for _, k := range StationKinds() {
		if !k.Valid() {
			t.Errorf("%q is listed and not valid", k)
		}
	}
	for _, k := range []StationKind{"", "Prep", "bar", "expedite"} {
		if k.Valid() {
			t.Errorf("%q is valid", k)
		}
	}
	if !StationPrep.Makes() || StationExpo.Makes() {
		t.Error("a prep station makes items, an expo makes none")
	}
}
