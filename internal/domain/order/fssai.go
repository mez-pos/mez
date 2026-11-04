package order

import "strings"

// FSSAIDigits is how long a food business's FSSAI licence or registration
// number is. FSSAI's order of 8 June 2021 puts it on every bill an Indian
// food business issues (Phase 19 Task 15a). It is a food licence, not tax:
// any tax profile carries one, and a venue outside India has none.
const FSSAIDigits = 14

// CleanFSSAI is a licence number as the owner typed it, with the spaces the
// certificate groups its digits by taken out.
func CleanFSSAI(s string) string {
	return strings.ReplaceAll(strings.TrimSpace(s), " ", "")
}

// ValidFSSAI reports whether s has the shape of a licence number: fourteen
// ASCII digits. It cannot say whether the licence exists or is current, and
// it does not read the digits' parts (the kind, the state, the year), so a
// number FSSAI issues in a new pattern is not refused.
func ValidFSSAI(s string) bool {
	if len(s) != FSSAIDigits {
		return false
	}
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return true
}
