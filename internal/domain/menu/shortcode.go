package menu

import "strings"

// MaxShortcodeLength is the longest an item's shortcode may be, in
// characters (Phase 19 Task 8): a few keystrokes, quicker than finding the
// tile. The items table holds it to the same.
const MaxShortcodeLength = 8

// ShortcodeRule is what a shortcode may be, in the words the editor shows
// when one is not.
const ShortcodeRule = "A shortcode is up to 8 letters and digits, not only digits."

// CleanShortcode is a shortcode as it is kept: trimmed and lowercase, so "FC"
// and "fc" are one code and a venue cannot hold both. ok is whether it may be
// one: empty (no code), or 1 to MaxShortcodeLength of a-z and 0-9 with at
// least one letter. Only digits is refused because the till's search reads a
// run of digits as a quantity: "2 12" must be two of something, not a dish.
func CleanShortcode(raw string) (code string, ok bool) {
	code = strings.ToLower(strings.TrimSpace(raw))
	if code == "" {
		return "", true
	}
	if len(code) > MaxShortcodeLength {
		return code, false
	}
	letter := false
	for _, r := range code {
		switch {
		case r >= 'a' && r <= 'z':
			letter = true
		case r >= '0' && r <= '9':
		default:
			return code, false
		}
	}
	return code, letter
}
