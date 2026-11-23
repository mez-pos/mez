package order

import (
	"strings"
	"unicode/utf8"
)

// The venue's address, phone and email, as its documents name it (Phase 20
// Task 28a). A GST tax invoice names the supplier's address (CGST Rule
// 46(a)), and a VAT invoice its own; none of it is tax's, so any profile
// carries it, and a venue that has given none prints none.
const (
	// MaxAddressLines is how many lines an address prints on.
	MaxAddressLines = 3
	// MaxAddressLineChars is the longest of them: one full line of 80mm
	// paper, as a receipt's header line is. A narrower line wraps it.
	MaxAddressLineChars = 48
	// MaxPhoneChars is the longest phone number, as written.
	MaxPhoneChars = 24
	// MinPhoneDigits and MaxPhoneDigits are how many digits a number dialled
	// has: a short local one, and E.164's longest.
	MinPhoneDigits = 6
	MaxPhoneDigits = 15
	// MaxEmailChars is the longest email address.
	MaxEmailChars = 80
)

// AddressLines is an address as it is kept and printed: a line for each line
// typed, trimmed and its runs of spaces made one, the empty lines left out.
// A line may end in a newline, a CRLF (a browser's textarea) or a CR. More
// lines than MaxAddressLines are kept, for the setting's check to refuse.
func AddressLines(s string) []string {
	var out []string
	for _, l := range strings.FieldsFunc(s, func(r rune) bool { return r == '\n' || r == '\r' }) {
		if l = strings.Join(strings.Fields(l), " "); l != "" {
			out = append(out, l)
		}
	}
	return out
}

// CleanAddress is an address as its setting keeps it: AddressLines, one to a
// line.
func CleanAddress(s string) string {
	return strings.Join(AddressLines(s), "\n")
}

// CleanPhone is a phone number as it is kept: trimmed, its runs of spaces
// made one.
func CleanPhone(s string) string {
	return strings.Join(strings.Fields(s), " ")
}

// ValidPhone reports whether s is one phone number as a guest would dial it:
// digits, with the spaces, hyphens and brackets people group them by, and a
// "+" before a country code; MinPhoneDigits to MaxPhoneDigits of them. It
// cannot say whether anyone answers.
func ValidPhone(s string) bool {
	if s == "" || len(s) > MaxPhoneChars {
		return false
	}
	digits := 0
	for i := 0; i < len(s); i++ {
		switch c := s[i]; {
		case c >= '0' && c <= '9':
			digits++
		case c == '+' && i == 0:
		case c == ' ' || c == '-' || c == '(' || c == ')':
		default:
			return false
		}
	}
	return digits >= MinPhoneDigits && digits <= MaxPhoneDigits
}

// CleanEmail is an email address as it is kept: trimmed, and otherwise as
// typed.
func CleanEmail(s string) string {
	return strings.TrimSpace(s)
}

// ValidEmail reports whether s has an email address's shape: printable
// ASCII with no spaces, something before one "@", and after it a domain
// with a dot inside. It reads the shape only: whether mail reaches it is
// not a thing a till can know.
func ValidEmail(s string) bool {
	if s == "" || utf8.RuneCountInString(s) > MaxEmailChars {
		return false
	}
	for i := 0; i < len(s); i++ {
		if s[i] <= ' ' || s[i] > '~' || s[i] == '<' || s[i] == '>' {
			return false
		}
	}
	at := strings.IndexByte(s, '@')
	if at < 1 || at != strings.LastIndexByte(s, '@') {
		return false
	}
	domain := s[at+1:]
	dot := strings.LastIndexByte(domain, '.')
	return dot > 0 && dot < len(domain)-1 && domain[0] != '.'
}
