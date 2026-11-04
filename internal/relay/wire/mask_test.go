package wire

import "testing"

func TestMaskCodes(t *testing.T) {
	tests := []struct {
		name, path, want string
	}{
		{"host mode, a table", "/order/api/t/ABC123/menu", "/order/api/t/[code]/menu"},
		{"host mode, a counter", "/order/api/c/XYZ/orders", "/order/api/c/[code]/orders"},
		{"host mode, a pickup", "/order/api/p/PK99", "/order/api/p/[code]"},
		{"path mode, a table", "/v/cafe/t/ABC123/menu", "/v/cafe/t/[code]/menu"},
		{"path mode, a counter", "/v/cafe/c/XYZ", "/v/cafe/c/[code]"},
		{"path mode, a pickup with a slash after", "/v/cafe/p/PK99/", "/v/cafe/p/[code]/"},
		{"the marker at the end has nothing to mask", "/order/api/t", "/order/api/t"},
		{"an empty segment after the marker is not a code", "/order/api/t//menu", "/order/api/t//menu"},
		{"a code that is itself a marker is still masked once", "/v/cafe/t/c/menu", "/v/cafe/t/[code]/menu"},
		{"no code", "/v/cafe/", "/v/cafe/"},
		{"a venue called t is a venue, not a marker, when nothing follows", "/v/t", "/v/t"},
		// The app's page holds the code as its API does, and an e-bill link
		// opens the receipt by itself (ADR-463).
		{"host mode, a table's page", "/order/t/ABC123", "/order/t/[code]"},
		{"host mode, an e-bill's page", "/order/r/0001abcdef10203040ff", "/order/r/[link]"},
		{"host mode, an e-bill's API", "/order/api/r/0001abcdef10203040ff", "/order/api/r/[link]"},
		{"path mode, an e-bill", "/v/cafe/r/0001abcdef10203040ff", "/v/cafe/r/[link]"},
		{"a code and a link in one path are both masked", "/order/api/t/ABC123/r/0001abcdef", "/order/api/t/[code]/r/[link]"},
		// A venue's name is never a marker, whatever it is called.
		{"a venue called t, with a table's code after it", "/v/t/t/ABC123/menu", "/v/t/t/[code]/menu"},
		{"a venue called r, with a table's code after it", "/v/r/t/ABC123", "/v/r/t/[code]"},
		{"a venue called v", "/v/v/r/0001abcdef", "/v/v/r/[link]"},
		{"a longer segment is not a link's marker", "/order/api/receipts/5", "/order/api/receipts/5"},
		{"a longer segment is not a marker", "/order/api/tables/5", "/order/api/tables/5"},
		{"the health probe", "/healthz", "/healthz"},
		{"empty", "", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := MaskCodes(tt.path); got != tt.want {
				t.Errorf("MaskCodes(%q) = %q, want %q", tt.path, got, tt.want)
			}
		})
	}
}
