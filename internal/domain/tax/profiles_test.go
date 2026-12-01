package tax

import "testing"

func TestProfileByCode(t *testing.T) {
	tests := []struct {
		code  string
		known bool
		// charges: the code has a regime that computes tax.
		charges bool
		gst     bool
		// byPlace: the rate is the place's, not a class's (ADR-602).
		byPlace bool
	}{
		{CodeNone, true, false, false, false},
		{CodeGST, true, true, true, false},
		// The composition scheme charges nothing, and its bill is GST's (ADR-401).
		{CodeGSTComposition, true, false, true, false},
		{CodeVAT, true, true, false, false},
		{CodeSales, true, true, false, true},
		{"gst", false, false, false, false},
		{"", false, false, false, false},
	}
	for _, tt := range tests {
		t.Run(tt.code, func(t *testing.T) {
			p, ok := ProfileByCode(tt.code)
			if ok != tt.known || (p != nil) != tt.charges {
				t.Errorf("ProfileByCode(%q) = %v, %v; want known %v, charging %v", tt.code, p, ok, tt.known, tt.charges)
			}
			if got := UnderGST(tt.code); got != tt.gst {
				t.Errorf("UnderGST(%q) = %v, want %v", tt.code, got, tt.gst)
			}
			if got := RatesByPlace(tt.code); got != tt.byPlace {
				t.Errorf("RatesByPlace(%q) = %v, want %v", tt.code, got, tt.byPlace)
			}
		})
	}
}

// TestGSTINAgrees (ES-2, ADR-603): a GSTIN's last character is GST's
// mod-36 check of the fourteen before it. The audit's typo, 29ABCDE1234F1Z9,
// fails it; its true form ends in W. A number of the wrong shape never
// agrees, and the shape check alone still takes either.
func TestGSTINAgrees(t *testing.T) {
	tests := []struct {
		gstin  string
		agrees bool
	}{
		{"29ABCDE1234F1ZW", true},
		{"29ABCDE1234F1Z9", false},
		{"29ABCDE1234F1Z5", false},
		{"27ABCDE1234F1Z0", true},
		{"07ABCDE1234F1Z2", true},
		{"29AABCU9603R1ZJ", true},
		{"29AABCU9603R1ZX", false},
		// A transposition, the commonest typo: two characters swapped.
		{"29ABCED1234F1ZW", false},
		{"29abcde1234f1zw", false},
		{"29ABCDE1234F1Z", false},
		{"", false},
	}
	for _, tt := range tests {
		t.Run(tt.gstin, func(t *testing.T) {
			if got := GSTINAgrees(tt.gstin); got != tt.agrees {
				t.Errorf("GSTINAgrees(%q) = %v, want %v", tt.gstin, got, tt.agrees)
			}
		})
	}
	if !ValidGSTIN("29ABCDE1234F1Z9") {
		t.Error("the shape check refuses a number only its check digit gets wrong: a kept one would stop the venue selling")
	}
	if c, ok := GSTINCheckChar("29ABCDE1234F1Z"); !ok || c != 'W' {
		t.Errorf("GSTINCheckChar = %q, %v; want W", c, ok)
	}
	for _, bad := range []string{"29ABCDE1234F1", "29ABCDE1234F1z", "29ABCDE1234F1-"} {
		if _, ok := GSTINCheckChar(bad); ok {
			t.Errorf("GSTINCheckChar(%q) answered", bad)
		}
	}
}

func TestValidGSTIN(t *testing.T) {
	for s, want := range map[string]bool{
		"29AABCU9603R1ZX":  true,
		"29aabcu9603r1zx":  false,
		"29AABCU9603R1Z":   false,
		"AB29CU9603R1ZXQ":  false,
		"29AABCU9603R1ZX ": false,
		"":                 false,
	} {
		if got := ValidGSTIN(s); got != want {
			t.Errorf("ValidGSTIN(%q) = %v, want %v", s, got, want)
		}
	}
}

// TestGSTINStateKnown (RS-9, ADR-722): a venue's GSTIN begins with a code
// the tax engine takes as a State's, 01 to 38 or 97, or no sale can be
// priced. Each number here agrees with its check digit, so the state is the
// only thing judged; the shape is ValidGSTIN's, apart.
func TestGSTINStateKnown(t *testing.T) {
	tests := []struct {
		gstin string
		known bool
	}{
		{"29ABCDE1234F1ZW", true},
		{"01ABCDE1234F1ZE", true},
		{"38ABCDE1234F1ZX", true},
		{"97ABCDE1234F1ZT", true},
		{"00ABCDE1234F1ZG", false},
		{"39ABCDE1234F1ZV", false},
		{"96ABCDE1234F1ZV", false},
		{"98ABCDE1234F1ZR", false},
		{"99ABCDE1234F1ZP", false},
		{"AB", false},
		{"2", false},
		{"", false},
	}
	for _, tt := range tests {
		t.Run(tt.gstin, func(t *testing.T) {
			if got := GSTINStateKnown(tt.gstin); got != tt.known {
				t.Errorf("GSTINStateKnown(%q) = %v, want %v", tt.gstin, got, tt.known)
			}
		})
	}
	// The same rule the engine holds a venue to: one it refuses is refused here.
	for _, tt := range tests {
		if len(tt.gstin) != 15 {
			continue
		}
		_, err := GST{}.Compute(nil, VenueContext{Currency: "INR", Pricing: Exclusive, GSTIN: tt.gstin, StateCode: tt.gstin[:2]})
		if (err == nil) != tt.known {
			t.Errorf("%s: the engine says %v, GSTINStateKnown %v", tt.gstin, err, tt.known)
		}
	}
}

// The rule's own words, which a bill of supply must print (CGST Rule 5(1)(g)).
func TestCompositionDeclaration(t *testing.T) {
	if CompositionDeclaration != "Composition taxable person, not eligible to collect tax on supplies" {
		t.Errorf("the declaration is %q", CompositionDeclaration)
	}
}
