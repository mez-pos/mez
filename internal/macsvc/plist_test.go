package macsvc

import (
	"encoding/xml"
	"io"
	"strings"
	"testing"
)

// TestPlist: the daemon's plist, whole, for the app the package installs
// and for a bare binary given flags of its own.
func TestPlist(t *testing.T) {
	tests := []struct {
		name string
		opts Options
		want string
	}{
		{
			name: "the app",
			opts: Options{
				Program:   "/Applications/mez.app/Contents/MacOS/mez",
				Arguments: []string{"-data-dir", "/Library/Application Support/mez"},
				DataDir:   "/Library/Application Support/mez",
			},
			want: `<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
	<key>Label</key>
	<string>com.mezpos.mez</string>
	<key>ProgramArguments</key>
	<array>
		<string>/Applications/mez.app/Contents/MacOS/mez</string>
		<string>-data-dir</string>
		<string>/Library/Application Support/mez</string>
	</array>
	<key>UserName</key>
	<string>_mez</string>
	<key>WorkingDirectory</key>
	<string>/Library/Application Support/mez</string>
	<key>RunAtLoad</key>
	<true/>
	<key>KeepAlive</key>
	<true/>
	<key>ExitTimeOut</key>
	<integer>30</integer>
	<key>StandardErrorPath</key>
	<string>/Library/Logs/mez/launchd.log</string>
</dict>
</plist>
`,
		},
		{
			// A venue's folder may have any name; unescaped, launchd
			// would not read the plist at all.
			name: "a bare binary, a folder with an ampersand",
			opts: Options{
				Program:   "/opt/mez/mez",
				Arguments: []string{"-listen-addr", ":8080", "-data-dir", "/opt/Bar & Grill/data"},
				DataDir:   "/opt/Bar & Grill/data",
			},
			want: `<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
	<key>Label</key>
	<string>com.mezpos.mez</string>
	<key>ProgramArguments</key>
	<array>
		<string>/opt/mez/mez</string>
		<string>-listen-addr</string>
		<string>:8080</string>
		<string>-data-dir</string>
		<string>/opt/Bar &amp; Grill/data</string>
	</array>
	<key>UserName</key>
	<string>_mez</string>
	<key>WorkingDirectory</key>
	<string>/opt/Bar &amp; Grill/data</string>
	<key>RunAtLoad</key>
	<true/>
	<key>KeepAlive</key>
	<true/>
	<key>ExitTimeOut</key>
	<integer>30</integer>
	<key>StandardErrorPath</key>
	<string>/Library/Logs/mez/launchd.log</string>
</dict>
</plist>
`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := string(plist(tt.opts, ErrorLog))
			if got != tt.want {
				t.Errorf("plist:\n%s\nwant:\n%s", got, tt.want)
			}
			if err := wellFormed(got); err != nil {
				t.Errorf("the plist is not well-formed XML: %v", err)
			}
		})
	}
}

// TestPlistEscapes: every string a person can choose is escaped, the
// binary's path and each flag as well as the folder.
func TestPlistEscapes(t *testing.T) {
	got := string(plist(Options{
		Program:   "/Users/a<b>/mez",
		Arguments: []string{"-public-url", `https://x.example/?a=1&b="2"`},
		DataDir:   "/tmp/it's",
	}, "/tmp/x&y.log"))
	for _, raw := range []string{"a<b>", `&b=`, `"2"`, "it's", "x&y"} {
		if strings.Contains(got, raw) {
			t.Errorf("the plist holds %q as it was typed:\n%s", raw, got)
		}
	}
	if err := wellFormed(got); err != nil {
		t.Errorf("the plist is not well-formed XML: %v", err)
	}
}

// wellFormed reads doc through to its end as XML, its DOCTYPE not fetched.
func wellFormed(doc string) error {
	d := xml.NewDecoder(strings.NewReader(doc))
	for {
		if _, err := d.Token(); err == io.EOF {
			return nil
		} else if err != nil {
			return err
		}
	}
}
