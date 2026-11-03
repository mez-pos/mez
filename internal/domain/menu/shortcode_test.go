package menu

import "testing"

func TestCleanShortcode(t *testing.T) {
	tests := []struct {
		name, raw, want string
		ok              bool
	}{
		{"none", "", "", true},
		{"spaces are none", "   ", "", true},
		{"letters", "fc", "fc", true},
		{"upper case is kept lowercase", "FC", "fc", true},
		{"mixed case", "Cap", "cap", true},
		{"trimmed", "  md ", "md", true},
		{"letters and digits", "c2", "c2", true},
		{"a digit first", "2x", "2x", true},
		{"one letter", "a", "a", true},
		{"the longest", "abcdefgh", "abcdefgh", true},
		{"too long", "abcdefghi", "abcdefghi", false},
		{"only digits", "12", "12", false},
		{"one digit", "7", "7", false},
		{"a space inside", "f c", "f c", false},
		{"a hyphen", "f-c", "f-c", false},
		{"a dot", "fc.", "fc.", false},
		{"an accent", "café", "café", false},
		{"another script", "चाय", "चाय", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := CleanShortcode(tt.raw)
			if got != tt.want || ok != tt.ok {
				t.Errorf("CleanShortcode(%q) = %q, %v; want %q, %v", tt.raw, got, ok, tt.want, tt.ok)
			}
		})
	}
}
