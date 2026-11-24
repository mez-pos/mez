package menu

import "testing"

// TestDietMarks: the four marks and none are the only values a dish's mark
// may hold (ADR-147, ADR-623). Egg is a mark of its own, as stored: "egg".
func TestDietMarks(t *testing.T) {
	tests := []struct {
		d    Diet
		want bool
	}{
		{DietNone, true}, {DietVeg, true}, {DietNonVeg, true}, {DietEgg, true}, {DietVegan, true},
		{"keto", false}, {"Egg", false}, {"eggetarian", false}, {"non-veg", false},
	}
	for _, tt := range tests {
		if got := tt.d.Valid(); got != tt.want {
			t.Errorf("Diet(%q).Valid() = %v, want %v", tt.d, got, tt.want)
		}
	}
	if DietEgg != "egg" {
		t.Errorf("the egg mark is stored as %q", DietEgg)
	}
}

// TestEveryMarkComesBackFromItsExport: a mark exported to the sheet is read
// back as itself, so an export imported again changes no dish's mark.
func TestEveryMarkComesBackFromItsExport(t *testing.T) {
	for _, d := range []Diet{DietNone, DietVeg, DietNonVeg, DietEgg, DietVegan} {
		t.Run(string(d), func(t *testing.T) {
			plan := ReadImport([]byte(importHeader+"Coffee,Latte,180,GST 5%,2106,Kitchen,Drinks,,"+exportDiet(d)+",,\n"), importVenue())
			if len(plan.Problems) != 0 || len(plan.Rows) != 1 || plan.Rows[0].Diet != d {
				t.Errorf("exported as %q: rows %+v, problems %+v", exportDiet(d), plan.Rows, plan.Problems)
			}
		})
	}
}
