package order_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/mez-pos/mez/internal/domain/order"
)

// TestAddressLines (Phase 20 Task 28a): an address is kept a line for each
// line typed, each trimmed and its runs of spaces made one, the empty lines
// left out, whatever ends a line (a browser's textarea sends CRLF). A space
// is Go's unicode.IsSpace, which the venue card copies: a next line and a
// no-break space are spaces, a byte order mark is not (the setting's check
// refuses it as a character the printer cannot print).
func TestAddressLines(t *testing.T) {
	nextLine, noBreak, byteOrderMark := string(rune(0x85)), string(rune(0xa0)), string(rune(0xfeff))
	for _, c := range []struct {
		name, in string
		want     []string
	}{
		{"empty", "", nil},
		{"only spaces and breaks", "  \n \r\n\t\n", nil},
		{"one line", "12, MG Road", []string{"12, MG Road"}},
		{"three lines", "12, MG Road\nIndiranagar\nBengaluru 560038", []string{"12, MG Road", "Indiranagar", "Bengaluru 560038"}},
		{"CRLF from a textarea", "12, MG Road\r\nBengaluru 560038\r\n", []string{"12, MG Road", "Bengaluru 560038"}},
		{"a lone CR", "12, MG Road\rBengaluru", []string{"12, MG Road", "Bengaluru"}},
		{"blank lines between", "\n12, MG Road\n\n\nBengaluru\n", []string{"12, MG Road", "Bengaluru"}},
		{"spaces inside made one", "  12,   MG  Road \t", []string{"12, MG Road"}},
		{"four lines are kept, for the check to refuse", "a\nb\nc\nd", []string{"a", "b", "c", "d"}},
		{"a next line and a no-break space are spaces", "12," + nextLine + "MG" + noBreak + "Road", []string{"12, MG Road"}},
		{"a byte order mark is not", byteOrderMark + "12, MG Road", []string{byteOrderMark + "12, MG Road"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			got := order.AddressLines(c.in)
			if !slices.Equal(got, c.want) {
				t.Errorf("AddressLines(%q) = %q, want %q", c.in, got, c.want)
			}
			if clean := order.CleanAddress(c.in); clean != strings.Join(c.want, "\n") {
				t.Errorf("CleanAddress(%q) = %q, want the lines joined by newlines", c.in, clean)
			}
			if again := order.AddressLines(order.CleanAddress(c.in)); !slices.Equal(again, c.want) {
				t.Errorf("an address kept clean reads back as %q, want %q", again, c.want)
			}
		})
	}
}

// TestPhone: one number, as a guest would dial it. Digits, and the spaces,
// hyphens and brackets people write them with, a "+" before a country code;
// 6 to 15 digits (E.164's longest). Not two numbers, not letters.
func TestPhone(t *testing.T) {
	for _, c := range []struct {
		name, in, clean string
		valid           bool
	}{
		{"a Bengaluru landline", "080 4123 4567", "080 4123 4567", true},
		{"a mobile with India's code", "+91 98450 12345", "+91 98450 12345", true},
		{"hyphens", "080-41234567", "080-41234567", true},
		{"a US number in brackets", "(415) 555-0123", "(415) 555-0123", true},
		{"a UK number", "+44 20 7946 0958", "+44 20 7946 0958", true},
		{"trimmed, spaces made one", "  080   4123 4567 ", "080 4123 4567", true},
		{"six digits", "234567", "234567", true},
		{"fifteen digits", "+123456789012345", "+123456789012345", true},
		{"empty", "", "", false},
		{"five digits", "23456", "23456", false},
		{"sixteen digits", "1234567890123456", "1234567890123456", false},
		{"a plus inside", "91+9845012345", "91+9845012345", false},
		{"two numbers", "080 4123 4567 / 98450 12345", "080 4123 4567 / 98450 12345", false},
		{"a letter", "080 4123 456O", "080 4123 456O", false},
		{"an extension word", "080 4123 4567 ext 2", "080 4123 4567 ext 2", false},
		{"Devanagari digits", "०८० ४१२३ ४५६७", "०८० ४१२३ ४५६७", false},
		{"too long with spaces", "+91 9 8 4 5 0 1 2 3 4 5 6 7", "+91 9 8 4 5 0 1 2 3 4 5 6 7", false},
	} {
		t.Run(c.name, func(t *testing.T) {
			got := order.CleanPhone(c.in)
			if got != c.clean {
				t.Errorf("CleanPhone(%q) = %q, want %q", c.in, got, c.clean)
			}
			if v := order.ValidPhone(got); v != c.valid {
				t.Errorf("ValidPhone(%q) = %v, want %v", got, v, c.valid)
			}
		})
	}
}

// TestEmail: an address a guest could write to. Its shape only: something,
// one "@", and a domain with a dot inside it; printable ASCII, no spaces.
func TestEmail(t *testing.T) {
	for _, c := range []struct {
		name, in, clean string
		valid           bool
	}{
		{"plain", "hello@bluedoor.in", "hello@bluedoor.in", true},
		{"trimmed", "  hello@bluedoor.in ", "hello@bluedoor.in", true},
		{"a plus and a subdomain", "orders+web@mail.blue-door.co.uk", "orders+web@mail.blue-door.co.uk", true},
		{"capitals kept as typed", "Hello@BlueDoor.in", "Hello@BlueDoor.in", true},
		{"empty", "", "", false},
		{"no at", "hello.bluedoor.in", "hello.bluedoor.in", false},
		{"two ats", "hello@blue@door.in", "hello@blue@door.in", false},
		{"nothing before the at", "@bluedoor.in", "@bluedoor.in", false},
		{"no dot in the domain", "hello@localhost", "hello@localhost", false},
		{"a dot first in the domain", "hello@.bluedoor.in", "hello@.bluedoor.in", false},
		{"a dot last", "hello@bluedoor.", "hello@bluedoor.", false},
		{"a space inside", "hello there@bluedoor.in", "hello there@bluedoor.in", false},
		{"a name and brackets", "Blue Door <hello@bluedoor.in>", "Blue Door <hello@bluedoor.in>", false},
		{"not ASCII", "नमस्ते@bluedoor.in", "नमस्ते@bluedoor.in", false},
		{"eighty characters", strings.Repeat("a", 68) + "@bluedoor.in", strings.Repeat("a", 68) + "@bluedoor.in", true},
		{"eighty-one characters", strings.Repeat("a", 69) + "@bluedoor.in", strings.Repeat("a", 69) + "@bluedoor.in", false},
	} {
		t.Run(c.name, func(t *testing.T) {
			got := order.CleanEmail(c.in)
			if got != c.clean {
				t.Errorf("CleanEmail(%q) = %q, want %q", c.in, got, c.clean)
			}
			if v := order.ValidEmail(got); v != c.valid {
				t.Errorf("ValidEmail(%q) = %v, want %v", got, v, c.valid)
			}
		})
	}
}
