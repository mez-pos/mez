package order

import (
	"encoding/json"
	"testing"
)

func TestModifierKind(t *testing.T) {
	tests := []struct {
		kind   ModifierKind
		valid  bool
		onLine ModifierKind
		alert  bool
	}{
		{"", true, "", false},
		{ModifierChoice, true, "", false},
		{ModifierRemoval, true, ModifierRemoval, true},
		{ModifierAllergy, true, ModifierAllergy, true},
		{"Allergy", false, "Allergy", false},
		{"omission", false, "omission", false},
	}
	for _, tt := range tests {
		t.Run(string(tt.kind), func(t *testing.T) {
			if got := tt.kind.Valid(); got != tt.valid {
				t.Errorf("Valid() = %v, want %v", got, tt.valid)
			}
			if got := tt.kind.OnLine(); got != tt.onLine {
				t.Errorf("OnLine() = %q, want %q", got, tt.onLine)
			}
			if got := tt.kind.Alert(); got != tt.alert {
				t.Errorf("Alert() = %v, want %v", got, tt.alert)
			}
		})
	}
}

// A line rung before kinds existed has no kind on disk, and one rung today
// with a plain choice is written the same way: neither reads differently
// later, and a modify that echoes the line's choices still matches them.
func TestModifierKindOnDisk(t *testing.T) {
	old := []byte(`{"modifier_id":4,"name":"Extra chutney","price":{"minor":0,"currency":"INR"}}`)
	var m Modifier
	if err := json.Unmarshal(old, &m); err != nil {
		t.Fatal(err)
	}
	if m.Kind != "" || m.Kind.Alert() {
		t.Errorf("an old modifier reads as kind %q", m.Kind)
	}
	plain, err := json.Marshal(Modifier{ModifierID: 4, Name: "Extra chutney", Price: inr(0), Kind: ModifierChoice.OnLine()})
	if err != nil {
		t.Fatal(err)
	}
	if string(plain) != string(old) {
		t.Errorf("a plain choice today is written\n %s\nnot as before\n %s", plain, old)
	}
	removal, err := json.Marshal(Modifier{ModifierID: 5, Name: "No onion", Price: inr(0), Kind: ModifierRemoval})
	if err != nil {
		t.Fatal(err)
	}
	if want := `{"modifier_id":5,"name":"No onion","price":{"minor":0,"currency":"INR"},"kind":"removal"}`; string(removal) != want {
		t.Errorf("a removal is written %s, want %s", removal, want)
	}
}

func TestLineKeepsItsModifiersKinds(t *testing.T) {
	s := mustProject(t, opened(), LineAdded{Name: "Masala dosa", Qty: 1, UnitPrice: inr(12000), Station: "kitchen", Modifiers: []Modifier{
		{ModifierID: 1, Name: "Extra chutney", Price: inr(0)},
		{ModifierID: 2, Name: "No onion", Price: inr(0), Kind: ModifierRemoval},
		{ModifierID: 3, Name: "Nut allergy", Price: inr(0), Kind: ModifierAllergy},
	}})
	got := s.Lines[0].Modifiers
	if len(got) != 3 || got[0].Kind != "" || got[1].Kind != ModifierRemoval || got[2].Kind != ModifierAllergy {
		t.Errorf("the line keeps %+v", got)
	}
}
