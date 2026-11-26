package tax

import (
	"fmt"
	"testing"
)

func TestPlaceOfSupply(t *testing.T) {
	for code, want := range map[string]string{
		"29": "29-Karnataka", "07": "07-Delhi", "36": "36-Telangana", "37": "37-Andhra Pradesh", "38": "38-Ladakh",
		"26": "26-Dadra and Nagar Haveli and Daman and Diu", "97": "97-Other Territory", "98": "98", "": "",
	} {
		if got := PlaceOfSupply(code); got != want {
			t.Errorf("PlaceOfSupply(%q) = %q, want %q", code, got, want)
		}
	}
	if len(stateNames) != 39 {
		t.Errorf("%d states and territories, want 39 (37 and the two old codes)", len(stateNames))
	}
}

// Every code a GST venue may have has its name: the summary never falls
// back to a bare code for a state the profile accepts.
func TestEveryValidStateHasAName(t *testing.T) {
	for n := 0; n <= 99; n++ {
		code := fmt.Sprintf("%02d", n)
		if _, named := stateNames[code]; validStateCode(code) != named {
			t.Errorf("state %s: valid %v, named %v", code, validStateCode(code), named)
		}
	}
}
