package tax

import (
	"errors"
	"strings"
	"testing"
)

// gstinOf is a GSTIN with its check character worked out, so a test names
// the fourteen it means and never a check digit by hand.
func gstinOf(t *testing.T, first14 string) string {
	t.Helper()
	c, ok := GSTINCheckChar(first14)
	if !ok {
		t.Fatalf("%q is not fourteen of a GSTIN's characters", first14)
	}
	return first14 + string(c)
}

// TestBuyerRegistrationLabel (ADR-633, 3): what a buyer's registration is
// called is the profile's word, and a profile with none has no word.
func TestBuyerRegistrationLabel(t *testing.T) {
	tests := []struct {
		code string
		want string
	}{
		{CodeGST, "GSTIN"},
		{CodeGSTComposition, "GSTIN"},
		{CodeVAT, "VAT No."},
		{CodeSales, ""},
		{CodeNone, ""},
		{"", ""},
		{"gst_mars", ""},
	}
	for _, tt := range tests {
		if got := BuyerRegistrationLabel(tt.code); got != tt.want {
			t.Errorf("BuyerRegistrationLabel(%q) = %q, want %q", tt.code, got, tt.want)
		}
	}
}

// TestCleanBuyerRegistration: a number typed in small letters or in groups
// is the same number.
func TestCleanBuyerRegistration(t *testing.T) {
	tests := []struct{ in, want string }{
		{"27abcde1234f1z5", "27ABCDE1234F1Z5"},
		{" 27 ABCDE 1234 F 1Z5 ", "27ABCDE1234F1Z5"},
		{"gb 123 4567 89", "GB123456789"},
		{"\t27ABCDE1234F1Z5\n", "27ABCDE1234F1Z5"},
		{"", ""},
		{"   ", ""},
	}
	for _, tt := range tests {
		if got := CleanBuyerRegistration(tt.in); got != tt.want {
			t.Errorf("CleanBuyerRegistration(%q) = %q, want %q", tt.in, got, tt.want)
		}
	}
}

// TestCheckBuyerRegistration (ADR-633, 2 and 3): a GSTIN is held to its
// check digit and its State, with no way past; the venue's own number is
// never a buyer's; a VAT number is letters and digits, unchecked; a profile
// with no registration refuses one. No registration at all is always fine:
// a guest may be named with none.
func TestCheckBuyerRegistration(t *testing.T) {
	buyer := gstinOf(t, "27AAACB1234C1Z")
	seller := gstinOf(t, "29ABCDE1234F1Z")
	wrongCheck := buyer[:14] + "0"
	if wrongCheck == buyer {
		wrongCheck = buyer[:14] + "1"
	}
	tests := []struct {
		name         string
		code         string
		registration string
		sellers      string
		want         error
	}{
		{"none given, under GST", CodeGST, "", seller, nil},
		{"none given, under no tax", CodeNone, "", "", nil},
		{"none given, under a code nobody knows", "gst_mars", "", "", nil},

		{"a GSTIN that agrees", CodeGST, buyer, seller, nil},
		{"under the composition scheme too", CodeGSTComposition, buyer, seller, nil},
		{"a buyer of the venue's own State", CodeGST, gstinOf(t, "29AAACB1234C1Z"), seller, nil},
		{"the venue with no number kept", CodeGST, buyer, "", nil},
		{"a wrong check digit", CodeGST, wrongCheck, seller, ErrBuyerRegistration},
		{"fourteen characters", CodeGST, buyer[:14], seller, ErrBuyerRegistration},
		{"sixteen characters", CodeGST, buyer + "5", seller, ErrBuyerRegistration},
		{"small letters, not tidied", CodeGST, "27aaacb1234c1z" + buyer[14:], seller, ErrBuyerRegistration},
		{"a space inside", CodeGST, buyer[:2] + " " + buyer[2:], seller, ErrBuyerRegistration},
		{"State 00", CodeGST, gstinOf(t, "00AAACB1234C1Z"), seller, ErrBuyerRegistration},
		{"State 39", CodeGST, gstinOf(t, "39AAACB1234C1Z"), seller, ErrBuyerRegistration},
		{"other territory, 97", CodeGST, gstinOf(t, "97AAACB1234C1Z"), seller, nil},
		{"the venue's own", CodeGST, seller, seller, ErrBuyerIsSeller},
		{"the venue's own, kept in groups", CodeGST, seller, "29 abcde 1234 f 1z" + seller[14:], ErrBuyerIsSeller},

		{"a VAT number", CodeVAT, "GB123456789", "GB999999973", nil},
		{"a VAT number of four", CodeVAT, "AB12", "", nil},
		{"a VAT number of three", CodeVAT, "AB1", "", ErrBuyerRegistration},
		{"a VAT number of fifteen", CodeVAT, "ABCDEFGHIJ12345", "", nil},
		{"a VAT number of sixteen", CodeVAT, "ABCDEFGHIJ123456", "", ErrBuyerRegistration},
		{"a VAT number with a space", CodeVAT, "GB 123456789", "", ErrBuyerRegistration},
		{"a VAT number in small letters", CodeVAT, "gb123456789", "", ErrBuyerRegistration},
		{"a VAT number with a hyphen", CodeVAT, "GB-123456789", "", ErrBuyerRegistration},
		{"the venue's own VAT number", CodeVAT, "GB123456789", "GB 123 4567 89", ErrBuyerIsSeller},
		{"a GSTIN under VAT is only letters and digits", CodeVAT, buyer, "", nil},

		{"a number under US sales tax", CodeSales, "12-3456789", "", ErrNoBuyerRegistration},
		{"a number under no tax", CodeNone, buyer, "", ErrNoBuyerRegistration},
		{"a number under a code nobody knows", "gst_mars", buyer, "", ErrNoBuyerRegistration},
		{"a number under no code", "", buyer, "", ErrNoBuyerRegistration},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := CheckBuyerRegistration(tt.code, tt.registration, tt.sellers)
			if !errors.Is(err, tt.want) || (tt.want == nil && err != nil) {
				t.Errorf("CheckBuyerRegistration(%q, %q, %q) = %v, want %v", tt.code, tt.registration, tt.sellers, err, tt.want)
			}
		})
	}
}

// TestOnlyCapitalsAreMadeOfSmallLetters: tidying a registration makes a to
// z capitals and nothing else. A letter of another alphabet that Unicode
// would fold to a Latin capital (a dotless i to I, a long s to S) is left
// as it is, so the check after it refuses the number, not takes it as one
// nobody typed.
func TestOnlyCapitalsAreMadeOfSmallLetters(t *testing.T) {
	for _, stray := range []rune{0x131, 0x17f} {
		typed := "gb" + string(stray) + "23456789"
		clean := CleanBuyerRegistration(typed)
		if want := "GB" + string(stray) + "23456789"; clean != want {
			t.Errorf("CleanBuyerRegistration(%q) = %q, want %q", typed, clean, want)
		}
		if err := CheckBuyerRegistration(CodeVAT, clean, ""); !errors.Is(err, ErrBuyerRegistration) {
			t.Errorf("%q was taken as a VAT number: %v", clean, err)
		}
	}
}

// TestAGSTINsRefusalSaysWhatIsWrong: a number of a State that is none says
// so, and not that its check digit is off, which it is not.
func TestAGSTINsRefusalSaysWhatIsWrong(t *testing.T) {
	state := CheckBuyerRegistration(CodeGST, gstinOf(t, "39AAACB1234C1Z"), "")
	if state == nil || !strings.Contains(state.Error(), "State") || strings.Contains(state.Error(), "check digit") {
		t.Errorf("a GSTIN of State 39: %v", state)
	}
	good := gstinOf(t, "27AAACB1234C1Z")
	slip := CheckBuyerRegistration(CodeGST, good[:5]+"X"+good[6:], "")
	if slip == nil || !strings.Contains(slip.Error(), "check digit") {
		t.Errorf("a GSTIN one character off: %v", slip)
	}
}

// TestASlipOfOneCharacterIsCaught: any one character of a good GSTIN typed
// wrong, anywhere in it, is refused: the check digit catches each, which is
// what makes a number keyed at a till safe to hold to it with no way past
// (the owner's own may be kept past the check, ADR-603; a buyer's may not).
func TestASlipOfOneCharacterIsCaught(t *testing.T) {
	good := gstinOf(t, "27AAACB1234C1Z")
	for i := 0; i < len(good); i++ {
		for _, c := range gstinAlphabet {
			if byte(c) == good[i] {
				continue
			}
			slip := good[:i] + string(c) + good[i+1:]
			if err := CheckBuyerRegistration(CodeGST, slip, ""); !errors.Is(err, ErrBuyerRegistration) {
				t.Fatalf("%q, one character off %q, was taken: %v", slip, good, err)
			}
		}
	}
}
