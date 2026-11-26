package release

import (
	"strings"
	"testing"
)

// TestParse: the forms a mez is named by. A release's tag, with or without
// its v; a build git describe named after its tag; build metadata, which
// semantic versioning does not order by. Anything else is no version.
func TestParse(t *testing.T) {
	tests := []struct {
		in    string
		want  string // the version as said, or "" for none
		after bool   // built after its tag
	}{
		{"v0.2.0-beta.4", "0.2.0-beta.4", false},
		{"0.2.0-beta.4", "0.2.0-beta.4", false},
		{"v1.0.0", "1.0.0", false},
		{"1.10.3", "1.10.3", false},
		{"v0.2.0-beta.4-151-gf584a5fe", "0.2.0-beta.4", true},
		{"v0.2.0-beta.4-151-gf584a5fe-dirty", "0.2.0-beta.4", true},
		{"v0.2.0-beta.4-dirty", "0.2.0-beta.4", false},
		{"v0.2.0-beta.4+devclock", "0.2.0-beta.4", false},
		{"v0.2.0-beta.4-3-g1234567+devclock", "0.2.0-beta.4", true},
		{"v1.0.0-1-gabcdef0", "1.0.0", true},
		{" v0.2.0 ", "0.2.0", false},

		{"", "", false},
		{"dev", "", false},
		{"f584a5f", "", false},
		{"f584a5f-dirty", "", false},
		{"unknown", "", false},
		{"v1", "", false},
		{"v1.2", "", false},
		{"1.2.3.4", "", false},
		{"01.2.3", "", false},
		{"1.02.3", "", false},
		{"1.2.3-beta.01", "", false},
		{"1.2.3-", "", false},
		{"1.2.3-beta..1", "", false},
		{"1.2.3-béta", "", false},
		{"-1.2.3", "", false},
		{"1.2.3<script>", "", false},
		{"v99999999999999999999.0.0", "", false},
		{"v1.0.0-" + strings.Repeat("a", 64), "", false},
	}
	for _, tt := range tests {
		v, ok := Parse(tt.in)
		if tt.want == "" {
			if ok {
				t.Errorf("Parse(%q) = %q, want no version", tt.in, v)
			}
			continue
		}
		if !ok || v.String() != tt.want || v.after != tt.after {
			t.Errorf("Parse(%q) = %q (after %v, ok %v), want %q (after %v)", tt.in, v, v.after, ok, tt.want, tt.after)
		}
	}
}

// TestOrder: semantic versioning's precedence, which the tags follow.
func TestOrder(t *testing.T) {
	// Each is older than the one after it.
	ordered := []string{
		"0.1.0-alpha.2",
		"0.1.0-alpha.3",
		"0.1.0-alpha.10",
		"0.1.0",
		"0.2.0-alpha",
		"0.2.0-alpha.1",
		"0.2.0-alpha.beta",
		"0.2.0-beta",
		"0.2.0-beta.2",
		"0.2.0-beta.4",
		"0.2.0-beta.11",
		"0.2.0-rc.1",
		"0.2.0",
		"0.2.1",
		"0.10.0",
		"1.0.0",
	}
	for i := range ordered {
		for j := range ordered {
			a, _ := Parse(ordered[i])
			b, _ := Parse(ordered[j])
			got := compare(a, b)
			want := 0
			if i < j {
				want = -1
			} else if i > j {
				want = 1
			}
			if got != want {
				t.Errorf("compare(%s, %s) = %d, want %d", ordered[i], ordered[j], got, want)
			}
		}
	}
}

// TestNewer: whether the venue is told a newer mez is out. Never on a
// version either side cannot read: a build with no tag, "dev", words.
func TestNewer(t *testing.T) {
	tests := []struct {
		name            string
		running, newest string
		want            bool
	}{
		{"the next beta", "v0.2.0-beta.4", "v0.2.0-beta.5", true},
		{"the release after its betas", "v0.2.0-beta.4", "v0.2.0", true},
		{"a minor version", "v0.2.0", "0.3.0", true},
		{"a patch, the cloud saying no v", "0.2.0", "0.2.1", true},
		{"the same", "v0.2.0-beta.4", "v0.2.0-beta.4", false},
		{"the same, said without its v", "v0.2.0-beta.4", "0.2.0-beta.4", false},
		{"an older one", "v0.2.0-beta.4", "v0.2.0-beta.3", false},
		{"a beta of what runs already", "v0.2.0", "v0.2.0-beta.9", false},
		{"a build after the newest tag", "v0.2.0-beta.4-151-gf584a5fe", "v0.2.0-beta.4", false},
		{"a build after a tag, and a newer one out", "v0.2.0-beta.4-151-gf584a5fe-dirty", "v0.2.0-beta.5", true},
		{"a sim build", "v0.2.0-beta.4+devclock", "v0.2.0-beta.5", true},
		{"this computer's own version unread", "dev", "v0.2.0-beta.5", false},
		{"a build with no tag", "f584a5f", "v0.2.0-beta.5", false},
		{"nothing said", "v0.2.0-beta.4", "", false},
		{"words in place of a version", "v0.2.0-beta.4", "the latest", false},
		{"a newest that is itself a build", "v0.2.0-beta.4", "v0.2.0-beta.5-2-gabcdef0", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Newer(tt.running, tt.newest); got != tt.want {
				t.Errorf("Newer(%q, %q) = %v, want %v", tt.running, tt.newest, got, tt.want)
			}
		})
	}
}
