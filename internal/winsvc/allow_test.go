package winsvc

import (
	"strings"
	"testing"
)

func TestWithStartByUsers(t *testing.T) {
	const windowsDefault = "D:(A;;CCLCSWRPWPDTLOCRRC;;;SY)(A;;CCDCLCSWRPWPDTLOCRSDRCWDWO;;;BA)(A;;CCLCSWLOCRRC;;;IU)(A;;CCLCSWLOCRRC;;;SU)S:(AU;FA;CCDCLCSWRPWPDTLOCRSDRCWDWO;;WD)"
	tests := []struct {
		name string
		in   string
		want string
	}{
		{
			name: "the right goes at the end of the discretionary list, before the audit list",
			in:   windowsDefault,
			want: "D:(A;;CCLCSWRPWPDTLOCRRC;;;SY)(A;;CCDCLCSWRPWPDTLOCRSDRCWDWO;;;BA)(A;;CCLCSWLOCRRC;;;IU)(A;;CCLCSWLOCRRC;;;SU)" + startByUsersACE + "S:(AU;FA;CCDCLCSWRPWPDTLOCRSDRCWDWO;;WD)",
		},
		{
			name: "with no audit list it goes at the end",
			in:   "D:(A;;CCLCSWRPWPDTLOCRRC;;;SY)",
			want: "D:(A;;CCLCSWRPWPDTLOCRRC;;;SY)" + startByUsersACE,
		},
		{
			name: "sc sdshow's blank lines around it are dropped",
			in:   "\r\n" + windowsDefault + "\r\n",
			want: withStartByUsers(windowsDefault),
		},
		{
			name: "a descriptor that grants it already is left alone",
			in:   withStartByUsers(windowsDefault),
			want: withStartByUsers(windowsDefault),
		},
		{
			name: "an empty descriptor becomes one list with the right",
			in:   "",
			want: "D:" + startByUsersACE,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := withStartByUsers(tt.in)
			if got != tt.want {
				t.Errorf("got  %s\nwant %s", got, tt.want)
			}
			if strings.Count(got, startByUsersACE) != 1 {
				t.Errorf("the right appears %d times", strings.Count(got, startByUsersACE))
			}
		})
	}
}

// sddlRights is a service's rights in SDDL's letters, as the Service Control
// Manager counts them.
var sddlRights = map[string]uint32{
	"CC": 0x0001, "DC": 0x0002, "LC": 0x0004, "SW": 0x0008, "RP": 0x0010,
	"WP": 0x0020, "DT": 0x0040, "LO": 0x0080, "CR": 0x0100, "RC": 0x20000,
}

// granted is the rights the entry for every signed-in user gives.
func granted(t *testing.T) uint32 {
	t.Helper()
	letters := strings.TrimSuffix(strings.TrimPrefix(startByUsersACE, "(A;;"), ";;;AU)")
	if len(letters)%2 != 0 || letters == startByUsersACE {
		t.Fatalf("the entry is not an allow for signed-in users: %s", startByUsersACE)
	}
	var mask uint32
	for i := 0; i < len(letters); i += 2 {
		bit, ok := sddlRights[letters[i:i+2]]
		if !ok {
			t.Fatalf("an unknown right %q in %s", letters[i:i+2], startByUsersACE)
		}
		mask |= bit
	}
	return mask
}

// TestStartAsksOnlyForWhatUsersAreGiven: Windows refuses a service's handle
// unless every right asked for is granted, so Start may ask for no more than
// the entry gives. The service library asks for the right to stop as well,
// which is why a person at the till could never start a stopped mez through
// it, and the shortcut asked for an administrator every time.
func TestStartAsksOnlyForWhatUsersAreGiven(t *testing.T) {
	have := granted(t)
	if missing := startRights &^ have; missing != 0 {
		t.Errorf("Start asks for rights %#x that %s does not give: Windows would refuse it to everyone but an administrator", missing, startByUsersACE)
	}
	const start, stop = 0x0010, 0x0020
	if startRights&start == 0 {
		t.Error("Start does not ask for the right to start")
	}
	if have&stop != 0 {
		t.Error("every signed-in user may stop the service: only an administrator should")
	}
	// What github.com/kardianos/service v1.3.0 opens the service with.
	const library = 0x0001 | 0x0004 | 0x0010 | 0x0020
	if library&^have == 0 {
		t.Error("the library's rights are all granted now: Start could go through it again")
	}
}
