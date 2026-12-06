package config

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
	"unicode/utf16"

	"github.com/mez-pos/mez/internal/cloud"
)

// TestLoadPrecedence is the point of this package. Four layers, and the one an
// operator reached for most recently has to win: a flag beats the environment,
// which beats the file, which beats the defaults.
//
// It gets that wrong quietly, and a venue runs on a port nobody chose.
func TestLoadPrecedence(t *testing.T) {
	tests := []struct {
		name  string
		file  string
		env   map[string]string
		args  []string
		goos  string
		check func(t *testing.T, c Config)
	}{
		{
			name: "bare machine, nothing configured",
			goos: "linux",
			check: func(t *testing.T, c Config) {
				equal(t, "listen_addr", c.ListenAddr, ":7777")
				equal(t, "data_dir", c.DataDir, mustAbs(t, filepath.Join(".", "data")))
				equal(t, "log_level", c.LogLevel, slog.LevelInfo)
				equal(t, "log_format", c.LogFormat, LogFormatAuto)
				equal(t, "venue_id", c.VenueID, "")
				equal(t, "relay_url", c.RelayURL, "")
				equal(t, "relay_enabled", c.RelayEnabled(), false)
				equal(t, "dev_origin", c.DevOrigin, "")
				equal(t, "cors_enabled", c.CORSEnabled(), false)
				equal(t, "timezone", c.Timezone, time.Local)
				equal(t, "log_dir", c.LogDir(), filepath.Join(c.DataDir, "logs"))
			},
		},
		{
			name: "windows puts data in ProgramData",
			goos: "windows",
			env:  map[string]string{"PROGRAMDATA": filepath.Join("C:", "ProgramData")},
			check: func(t *testing.T, c Config) {
				equal(t, "data_dir", c.DataDir,
					mustAbs(t, filepath.Join("C:", "ProgramData", "mez")))
			},
		},
		{
			name: "windows without PROGRAMDATA still lands somewhere sane",
			goos: "windows",
			check: func(t *testing.T, c Config) {
				if !strings.Contains(c.DataDir, "mez") {
					t.Errorf("data_dir = %q, want it to contain %q", c.DataDir, "mez")
				}
			},
		},
		{
			name: "file beats defaults",
			goos: "linux",
			file: strings.Join([]string{
				"# the venue's own settings",
				`listen_addr = ":8080"`,
				`log_level   = "debug"`,
				`venue_id    = "blr-koramangala-01"`,
				`timezone    = "Asia/Kolkata"`,
			}, "\n"),
			check: func(t *testing.T, c Config) {
				equal(t, "listen_addr", c.ListenAddr, ":8080")
				equal(t, "log_level", c.LogLevel, slog.LevelDebug)
				equal(t, "venue_id", c.VenueID, "blr-koramangala-01")
				equal(t, "timezone", c.Timezone.String(), "Asia/Kolkata")
			},
		},
		{
			name: "environment beats file",
			goos: "linux",
			file: `listen_addr = ":8080"` + "\n" + `log_level = "debug"`,
			env: map[string]string{
				"MEZ_LISTEN_ADDR": ":9090",
			},
			check: func(t *testing.T, c Config) {
				equal(t, "listen_addr", c.ListenAddr, ":9090")
				equal(t, "log_level", c.LogLevel, slog.LevelDebug) // untouched by env
			},
		},
		{
			name: "flag beats environment and file",
			goos: "linux",
			file: `listen_addr = ":8080"`,
			env:  map[string]string{"MEZ_LISTEN_ADDR": ":9090"},
			args: []string{"-listen-addr", ":7000"},
			check: func(t *testing.T, c Config) {
				equal(t, "listen_addr", c.ListenAddr, ":7000")
			},
		},
		{
			name: "an unset flag does not overwrite a lower layer",
			goos: "linux",
			file: `venue_id = "blr-01"`,
			args: []string{"-log-level", "warn"},
			check: func(t *testing.T, c Config) {
				equal(t, "venue_id", c.VenueID, "blr-01")
				equal(t, "log_level", c.LogLevel, slog.LevelWarn)
			},
		},
		{
			name: "an empty environment value turns the relay back off",
			goos: "linux",
			file: `relay_url = "wss://relay.example.com/v1"`,
			env:  map[string]string{"MEZ_RELAY_URL": ""},
			check: func(t *testing.T, c Config) {
				equal(t, "relay_url", c.RelayURL, "")
				equal(t, "relay_enabled", c.RelayEnabled(), false)
			},
		},
		{
			name: "a relay in the file is accepted and enabled",
			goos: "linux",
			file: `relay_url = "wss://relay.example.com/v1"`,
			check: func(t *testing.T, c Config) {
				equal(t, "relay_url", c.RelayURL, "wss://relay.example.com/v1")
				equal(t, "relay_enabled", c.RelayEnabled(), true)
			},
		},
		{
			name: "data_dir is made absolute",
			goos: "linux",
			args: []string{"-data-dir", filepath.Join("var", "mez")},
			check: func(t *testing.T, c Config) {
				if !filepath.IsAbs(c.DataDir) {
					t.Errorf("data_dir = %q, want an absolute path", c.DataDir)
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			if tt.file != "" {
				writeConfig(t, dir, tt.file)
			}

			cfg, err := load(tt.args, lookupFrom(tt.env), dir, tt.goos)
			if err != nil {
				t.Fatalf("load: %v", err)
			}
			tt.check(t, cfg)
		})
	}
}

// TestLoadRejects covers the other half of the job. A configuration this
// package accepts is one the rest of the binary stops checking, so anything it
// cannot honour has to be an error here, with a message that names the setting.
func TestLoadRejects(t *testing.T) {
	tests := []struct {
		name string
		file string
		env  map[string]string
		args []string
		want string // substring the message must contain
	}{
		{
			name: "unknown key in the file",
			file: `listen_add = ":8080"`,
			want: `unknown key "listen_add"`,
		},
		{
			name: "table header",
			file: "[server]\nlisten_addr = \":8080\"",
			want: "tables are not supported",
		},
		{
			name: "duplicate key",
			file: "log_level = \"info\"\nlog_level = \"debug\"",
			want: "duplicate key",
		},
		{
			name: "line without an equals sign",
			file: "log_level debug",
			want: "want key = value",
		},
		{
			name: "array value",
			file: `venue_id = ["a", "b"]`,
			want: "arrays and inline tables are not supported",
		},
		{
			name: "missing value",
			file: "venue_id =",
			want: "missing value",
		},
		{
			name: "explicit config file that is not there",
			args: []string{"-config", filepath.Join("nowhere", "config.toml")},
			want: "reading config",
		},
		{
			name: "address without a port",
			args: []string{"-listen-addr", "localhost"},
			want: "want host:port",
		},
		{
			name: "named port",
			args: []string{"-listen-addr", ":http"},
			want: "port must be a number",
		},
		{
			name: "port out of range",
			args: []string{"-listen-addr", ":70000"},
			want: "port must be a number",
		},
		{
			name: "empty listen address",
			env:  map[string]string{"MEZ_LISTEN_ADDR": ""},
			want: "must not be empty",
		},
		{
			name: "unknown log format",
			env:  map[string]string{"MEZ_LOG_FORMAT": "xml"},
			want: "want auto, json or text",
		},
		{
			name: "unknown log level",
			env:  map[string]string{"MEZ_LOG_LEVEL": "chatty"},
			want: "want debug, info, warn or error",
		},
		{
			name: "relay with a scheme we cannot dial",
			env:  map[string]string{"MEZ_RELAY_URL": "ftp://relay.example.com"},
			want: "scheme must be wss or https",
		},
		{
			// The venue's key is a bearer token on the dial; in clear it is
			// anyone's on the path.
			name: "relay over plain ws to another machine",
			env:  map[string]string{"MEZ_RELAY_URL": "ws://relay.example.com"},
			want: "must be wss or https",
		},
		{
			name: "relay over plain http to another machine",
			env:  map[string]string{"MEZ_RELAY_URL": "http://10.0.0.5:8080"},
			want: "must be wss or https",
		},
		{
			name: "relay without a host",
			env:  map[string]string{"MEZ_RELAY_URL": "wss://"},
			want: "missing host",
		},
		{
			name: "dev origin with a path",
			env:  map[string]string{"MEZ_DEV_ORIGIN": "http://localhost:5173/app"},
			want: "want an origin with no path",
		},
		{
			name: "dev origin with a trailing slash never matches a browser",
			env:  map[string]string{"MEZ_DEV_ORIGIN": "http://localhost:5173/"},
			want: "want an origin with no path",
		},
		{
			name: "dev origin with a scheme a browser will not send",
			env:  map[string]string{"MEZ_DEV_ORIGIN": "ws://localhost:5173"},
			want: "scheme must be http or https",
		},
		{
			name: "unknown timezone",
			env:  map[string]string{"MEZ_TIMEZONE": "Mars/Olympus"},
			want: "unknown timezone",
		},
		{
			name: "empty data_dir",
			env:  map[string]string{"MEZ_DATA_DIR": "  "},
			want: "must not be empty",
		},
		{
			name: "unknown flag",
			args: []string{"-port", "8080"},
			want: "parsing flags",
		},
		{
			name: "stray positional argument",
			args: []string{"start"},
			want: `unexpected argument "start"`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			if tt.file != "" {
				writeConfig(t, dir, tt.file)
			}

			_, err := load(tt.args, lookupFrom(tt.env), dir, "linux")
			if err == nil {
				t.Fatal("load succeeded, want an error")
			}
			if !strings.Contains(err.Error(), tt.want) {
				t.Errorf("error = %q, want it to contain %q", err, tt.want)
			}
		})
	}
}

// TestLoadHelpIsNotAFailure keeps -h distinguishable from a bad flag, so main
// can exit 0 on it rather than printing an error to an operator who only asked
// what the options are.
func TestLoadHelpIsNotAFailure(t *testing.T) {
	_, err := load([]string{"-h"}, lookupFrom(nil), t.TempDir(), "linux")
	if !errors.Is(err, flag.ErrHelp) {
		t.Fatalf("error = %v, want it to wrap flag.ErrHelp", err)
	}
}

// TestNamedTimezoneResolves is the test for the embedded tzdata. Without the
// blank import in config.go this passes on a developer machine with Go
// installed and fails on the Windows box under a counter, which is the worst
// possible place to find out. See ADR-017.
func TestNamedTimezoneResolves(t *testing.T) {
	cfg, err := load([]string{"-timezone", "Asia/Kolkata"}, lookupFrom(nil), t.TempDir(), "linux")
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	// 2026-01-01 12:00 UTC is 17:30 in Kolkata. If tzdata were missing this
	// would either have errored above or silently be UTC.
	got := time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC).In(cfg.Timezone).Format("15:04")
	equal(t, "kolkata time", got, "17:30")
}

func TestParseTOML(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  map[string]string
	}{
		{
			name:  "empty file",
			input: "",
			want:  map[string]string{},
		},
		{
			name:  "comments and blank lines",
			input: "# a note\n\n   # indented note\nlog_level = \"warn\"\n",
			want:  map[string]string{"log_level": "warn"},
		},
		{
			name:  "a hash inside a quoted value is not a comment",
			input: `venue_id = "cafe #2"  # the second one`,
			want:  map[string]string{"venue_id": "cafe #2"},
		},
		{
			name:  "trailing comment on a bare value",
			input: "listen_addr = :7777 # default",
			want:  map[string]string{"listen_addr": ":7777"},
		},
		{
			name:  "escaped quote inside a value",
			input: `venue_id = "the \"blue\" door"`,
			want:  map[string]string{"venue_id": `the "blue" door`},
		},
		{
			name:  "whitespace around the equals sign",
			input: "log_level    =   \"debug\"   ",
			want:  map[string]string{"log_level": "debug"},
		},
		{
			name:  "bare boolean and number stay strings",
			input: "a = true\nb = 42",
			want:  map[string]string{"a": "true", "b": "42"},
		},
		// ES-6: a Windows path as an owner types it.
		{
			name:  "a Windows path in double quotes, as typed",
			input: `data_dir = "D:\mez-data"`,
			want:  map[string]string{"data_dir": `D:\mez-data`},
		},
		{
			name:  "a backslash before t or n is not a TAB or a newline",
			input: `data_dir = "D:\temp\new"`,
			want:  map[string]string{"data_dir": `D:\temp\new`},
		},
		{
			name:  "a path written with its backslashes doubled, as TOML has them",
			input: `data_dir = "C:\\ProgramData\\mez"`,
			want:  map[string]string{"data_dir": `C:\ProgramData\mez`},
		},
		{
			name:  "a path ending in a doubled backslash",
			input: `data_dir = "D:\mez\\"`,
			want:  map[string]string{"data_dir": `D:\mez\`},
		},
		{
			name:  "a network path with its backslashes doubled",
			input: `data_dir = "\\\\nas\\mez"`,
			want:  map[string]string{"data_dir": `\\nas\mez`},
		},
		{
			name:  "single quotes, read exactly",
			input: `data_dir = 'D:\temp\new' # literal`,
			want:  map[string]string{"data_dir": `D:\temp\new`},
		},
		{
			name:  "a network path in single quotes",
			input: `data_dir = '\\nas\mez'`,
			want:  map[string]string{"data_dir": `\\nas\mez`},
		},
		{
			name:  "a bare Windows path",
			input: `data_dir = D:\mez-data`,
			want:  map[string]string{"data_dir": `D:\mez-data`},
		},
		{
			name:  "lines ended the Windows way",
			input: "log_level = \"warn\"\r\ndata_dir = 'D:\\mez'\r\n",
			want:  map[string]string{"log_level": "warn", "data_dir": `D:\mez`},
		},
		{
			name:  "a UTF-8 file with a BOM, as Notepad may save it",
			input: "\ufefflog_level = \"warn\"\n",
			want:  map[string]string{"log_level": "warn"},
		},
		{
			name:  "UTF-16, little-endian, as PowerShell 5 saves it",
			input: utf16Text("log_level = \"warn\"\r\ndata_dir = \"D:\\mez\"\r\n", false),
			want:  map[string]string{"log_level": "warn", "data_dir": `D:\mez`},
		},
		{
			name:  "UTF-16, big-endian",
			input: utf16Text("venue_id = \"café\"\n", true),
			want:  map[string]string{"venue_id": "café"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := parseTOML(strings.NewReader(tt.input))
			if err != nil {
				t.Fatalf("parseTOML: %v", err)
			}
			if len(got) != len(tt.want) {
				t.Fatalf("got %v, want %v", got, tt.want)
			}
			for k, v := range tt.want {
				equal(t, k, got[k], v)
			}
		})
	}
}

func TestParseTOMLRejects(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{"unterminated string", `venue_id = "blr-01`, `the value has no closing "`},
		{"unterminated single quotes", `venue_id = 'blr-01`, "the value has no closing '"},
		{"text after a string", `venue_id = "a" b`, "unexpected text after value"},
		{"text after single quotes", `venue_id = 'a' b`, "unexpected text after value"},
		{"inline table", `venue_id = {a = 1}`, "arrays and inline tables"},
		{"key with a space", `venue id = "x"`, "only letters, digits"},
		{"empty key", `= "x"`, "empty key"},
		{"a table", "[server]", "take the [server] line out"},
		{"a table with a comment", "[server] # the box", "take the [server] line out"},
		{"a network path ending in a backslash", `data_dir = "\\nas\mez\"`, `write it in single quotes, '\\nas\mez\'`},
		{"a UTF-8 file with a NUL in it", "\ufeffvenue_id = \"a\x00b\"", "NUL"},
		{"a multi-line string", `venue_id = """a`, "one line"},
		{"a multi-line literal", `venue_id = '''a`, "one line"},
		// The backslash before the closing quote keeps it in the value, as
		// TOML has it; the owner is told so, and how to write it.
		{"a path ending in a backslash", `data_dir = "D:\mez\"`, `leave the last backslash off ("D:\mez") or use single quotes`},
		// A network path in double quotes, its first two backslashes read as
		// one, would name a folder on this drive's root: refused, not read.
		{"a network path in double quotes", `data_dir = "\\nas\mez"`, `write it in single quotes, '\\nas\mez'`},
		{"text not UTF-8", "venue_id = \"caf\xe9\"", "not UTF-8"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := parseTOML(strings.NewReader(tt.input))
			if err == nil {
				t.Fatal("parseTOML succeeded, want an error")
			}
			if !strings.Contains(err.Error(), tt.want) {
				t.Errorf("error = %q, want it to contain %q", err, tt.want)
			}
			if !strings.Contains(err.Error(), "line 1") {
				t.Errorf("error = %q, want it to name the line", err)
			}
		})
	}
}

// TestParseTOMLRefusesAnEncoding: a file that is not text mez can read is
// refused saying how to save it, not read as one long key.
func TestParseTOMLRefusesAnEncoding(t *testing.T) {
	tests := []struct {
		name  string
		input string
	}{
		{"UTF-16 with no mark", "l\x00o\x00g\x00_\x00l\x00"},
		{"UTF-16 cut short", "\xff\xfel\x00o"},
		{"UTF-32, little-endian", "\xff\xfe\x00\x00l\x00\x00\x00"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := parseTOML(strings.NewReader(tt.input))
			if err == nil || !strings.Contains(err.Error(), "save it as UTF-8") {
				t.Errorf("error = %v, want it to say how to save the file", err)
			}
		})
	}
}

// TestParseTOMLMessages: what a refusal says is advice, so it is checked
// whole where it could mislead.
func TestParseTOMLMessages(t *testing.T) {
	tests := []struct {
		name, input, want, not string
	}{
		// The quote kept by a backslash is not the last one on the line
		// here, so there is no trailing backslash to take off.
		{"an escaped quote mid-value", `venue_id = "say \"hi`, `the value has no closing "`, "last backslash"},
		{"a trailing backslash before a comment", `data_dir = "D:\mez\" # mine`, `leave the last backslash off ("D:\mez") or use single quotes ('D:\mez\')`, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := parseTOML(strings.NewReader(tt.input))
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("error = %v, want %q", err, tt.want)
			}
			if tt.not != "" && strings.Contains(err.Error(), tt.not) {
				t.Errorf("error = %v, should not say %q", err, tt.not)
			}
		})
	}
	// A line as long as the file may be is read, not refused as too long.
	long := "venue_id = \"" + strings.Repeat("a", maxFileSize-20) + "\"\n"
	if got, err := parseTOML(strings.NewReader(long)); err != nil || len(got["venue_id"]) != maxFileSize-20 {
		t.Errorf("a long line: %v", err)
	}
}

// TestAMissingConfigFileSaysSoOnce: -config naming no file says the path
// once and the reason, not the OS's sentence with the path in it again.
func TestAMissingConfigFileSaysSoOnce(t *testing.T) {
	path := filepath.Join(t.TempDir(), "nowhere", FileName)
	_, err := load([]string{"-config", path}, lookupFrom(nil), t.TempDir(), "windows")
	var fileErr *FileError
	if !errors.As(err, &fileErr) || fileErr.Path != path || fileErr.Line != 0 {
		t.Fatalf("err = %v, want a FileError for %s", err, path)
	}
	if strings.Contains(fileErr.Err.Error(), path) {
		t.Errorf("the reason repeats the path: %q", fileErr.Err)
	}
}

// TestUnknownKeySaysTheRightName: a key written the way the flag or the
// environment spells it is told the file's spelling, with its line.
func TestUnknownKeySaysTheRightName(t *testing.T) {
	tests := []struct {
		name, line, want string
	}{
		{"the flag's spelling", `data-dir = "D:\mez"`, `line 2: unknown key "data-dir": in the file it is data_dir`},
		{"the environment's spelling", `MEZ_DATA_DIR = "D:\mez"`, `line 2: unknown key "MEZ_DATA_DIR": in the file it is data_dir`},
		{"in capitals", `Log_Level = "warn"`, `line 2: unknown key "Log_Level": in the file it is log_level`},
		{"a key mez has not", `colour = "blue"`, `line 2: unknown key "colour" (known keys: `},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			writeConfig(t, dir, "# mez\n"+tt.line+"\n")
			_, err := load(nil, lookupFrom(nil), dir, "windows")
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Errorf("error = %v, want it to say %q", err, tt.want)
			}
		})
	}
}

// TestAWindowsFileLoads is ES-6 end to end: the file as Notepad and as
// PowerShell 5 save it, with the path written as the owner would.
func TestAWindowsFileLoads(t *testing.T) {
	dataDir := filepath.Join(t.TempDir(), "mez data")
	text := "# the cafe\r\ndata_dir = \"" + dataDir + "\"\r\nlog_level = 'warn'\r\n"
	for name, contents := range map[string]string{
		"UTF-8 with a BOM": "\ufeff" + text,
		"UTF-16 LE":        utf16Text(text, false),
	} {
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			writeConfig(t, dir, contents)
			cfg, err := load(nil, lookupFrom(nil), dir, "windows")
			if err != nil {
				t.Fatal(err)
			}
			if cfg.DataDir != mustAbs(t, dataDir) || cfg.LogLevel != slog.LevelWarn {
				t.Errorf("data dir %q, level %v; want %q and warn", cfg.DataDir, cfg.LogLevel, dataDir)
			}
		})
	}
}

// parseTOML is readSettings as a map, as the tests want it.
func parseTOML(r io.Reader) (map[string]string, error) {
	settings, err := readSettings(r)
	if err != nil {
		return nil, err
	}
	values := make(map[string]string, len(settings))
	for _, s := range settings {
		values[s.key] = s.value
	}
	return values, nil
}

// utf16Text is s saved as UTF-16 with its byte order mark.
func utf16Text(s string, bigEndian bool) string {
	units := utf16.Encode([]rune("\ufeff" + s))
	out := make([]byte, 0, 2*len(units))
	for _, u := range units {
		if bigEndian {
			out = append(out, byte(u>>8), byte(u))
		} else {
			out = append(out, byte(u), byte(u>>8))
		}
	}
	return string(out)
}

// TestEveryKeyIsReachable guards the three transforms - file key, environment
// variable, flag - against drifting apart when a setting is added. It walks the
// key list rather than restating it, so a new key is covered the moment it
// exists.
func TestEveryKeyIsReachable(t *testing.T) {
	// Values that pass validation for every key, so the only thing under test
	// is whether the layer was read at all.
	sample := map[string]string{
		keyListenAddr: ":7001",
		keyDataDir:    filepath.Join("tmp", "mez"),
		keyLogLevel:   "warn",
		keyLogFormat:  "text",
		keyVenueID:    "blr-01",
		keyRelayURL:   "wss://relay.example.com/v1",
		keyRelayKey:   "mzr_blr-01.0123456789ab.c2lnbmF0dXJl",
		keyTimezone:   "Asia/Kolkata",
		keyDevOrigin:  "http://localhost:5173",

		keyGateway:          "razorpay",
		keyGatewayKeyID:     "rzp_test_AbCdEf123456",
		keyGatewayKeySecret: "not-a-real-secret",
		keyPublicURL:        "https://cafe.example",

		keyGatewayWebhookSecret: "not-a-real-webhook-secret",

		keyRemoteBackoffice: "true",

		keyBackupSyncInterval: "45s",

		keyCloudURL: "https://cloud.example.com",

		keyContainer: "true",
		keyLANURL:    "http://192.168.1.20:7777",
	}
	if len(sample) != len(keys) {
		t.Fatalf("sample covers %d keys, the package has %d: add the new one here", len(sample), len(keys))
	}

	for _, key := range keys {
		want := sample[key]

		t.Run(key+"/file", func(t *testing.T) {
			dir := t.TempDir()
			writeConfig(t, dir, key+" = "+quote(want))
			cfg, err := load(nil, lookupFrom(nil), dir, "linux")
			assertKey(t, key, want, cfg, err)
		})

		t.Run(key+"/env", func(t *testing.T) {
			env := map[string]string{envPrefix + strings.ToUpper(key): want}
			cfg, err := load(nil, lookupFrom(env), t.TempDir(), "linux")
			assertKey(t, key, want, cfg, err)
		})

		t.Run(key+"/flag", func(t *testing.T) {
			cfg, err := load([]string{"-" + flagName(key), want}, lookupFrom(nil), t.TempDir(), "linux")
			assertKey(t, key, want, cfg, err)
		})
	}
}

func assertKey(t *testing.T, key, want string, cfg Config, err error) {
	t.Helper()
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	switch key {
	case keyListenAddr:
		equal(t, key, cfg.ListenAddr, want)
	case keyDataDir:
		equal(t, key, cfg.DataDir, mustAbs(t, want))
	case keyLogLevel:
		equal(t, key, cfg.LogLevel, slog.LevelWarn)
	case keyLogFormat:
		equal(t, key, cfg.LogFormat, want)
	case keyVenueID:
		equal(t, key, cfg.VenueID, want)
	case keyRelayURL:
		equal(t, key, cfg.RelayURL, want)
	case keyRelayKey:
		equal(t, key, cfg.RelayKey, want)
	case keyTimezone:
		equal(t, key, cfg.Timezone.String(), want)
	case keyDevOrigin:
		equal(t, key, cfg.DevOrigin, want)
	case keyGateway:
		equal(t, key, cfg.Gateway, want)
	case keyGatewayKeyID:
		equal(t, key, cfg.GatewayKeyID, want)
	case keyGatewayKeySecret:
		equal(t, key, cfg.GatewayKeySecret, want)
	case keyPublicURL:
		equal(t, key, cfg.PublicURL, want)
	case keyGatewayWebhookSecret:
		equal(t, key, cfg.GatewayWebhookSecret, want)
	case keyRemoteBackoffice:
		equal(t, key, cfg.RemoteBackoffice, true)
	case keyBackupSyncInterval:
		equal(t, key, cfg.BackupSyncInterval, 45*time.Second)
	case keyCloudURL:
		equal(t, key, cfg.CloudURL, want)
	case keyContainer:
		equal(t, key, cfg.Container, true)
	case keyLANURL:
		equal(t, key, cfg.LANURL, want)
	default:
		t.Fatalf("key %q has no assertion: add one", key)
	}
}

func equal[T comparable](t *testing.T, field string, got, want T) {
	t.Helper()
	if got != want {
		t.Errorf("%s = %v, want %v", field, got, want)
	}
}

func lookupFrom(env map[string]string) func(string) (string, bool) {
	return func(name string) (string, bool) {
		v, ok := env[name]
		return v, ok
	}
}

func writeConfig(t *testing.T, dir, contents string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, FileName), []byte(contents), 0o600); err != nil {
		t.Fatalf("writing %s: %v", FileName, err)
	}
}

func mustAbs(t *testing.T, path string) string {
	t.Helper()
	abs, err := filepath.Abs(path)
	if err != nil {
		t.Fatalf("abs %q: %v", path, err)
	}
	return abs
}

func quote(s string) string { return `"` + strings.ReplaceAll(s, `\`, `\\`) + `"` }

// TestUsageDocumentsEverySetting guards the answer to -h.
//
// The flag package's output is captured so an unknown flag becomes an error
// rather than a print from inside a library, and that capture once swallowed
// the usage text entirely: -h printed nothing at all and exited 0. This is the
// test that keeps it printed, and keeps it complete when a setting is added.
func TestUsageDocumentsEverySetting(t *testing.T) {
	text := Usage()

	if text == "" {
		t.Fatal("Usage is empty: -h would print nothing")
	}
	for _, key := range keys {
		flag := "-" + flagName(key)
		if !strings.Contains(text, flag) {
			t.Errorf("usage does not mention %s:\n%s", flag, text)
		}
		if !strings.Contains(text, usage[key]) {
			t.Errorf("usage does not describe %s", flag)
		}
	}
	if !strings.Contains(text, "-config") {
		t.Error("usage does not mention -config, the flag that points at the file")
	}
}

// TestUsageSaysEachDefault is ES-5's "and every default": the flags are
// registered with none, so -h once said none. A Windows path is said as it
// is typed, not with its backslashes doubled.
func TestUsageSaysEachDefault(t *testing.T) {
	text := usageWith(defaults(lookupFrom(map[string]string{"PROGRAMDATA": `C:\ProgramData`}), t.TempDir(), "windows"))
	for _, want := range []string{
		"-listen-addr string\n    \taddress to listen on",
		"(default :7777)",
		// Joined as this system joins a path, as TestLoadPrecedence has it: C:\ProgramData\mez on
		// Windows, where it is ever used; worked out on Linux in CI, C:\ProgramData/mez.
		"(default " + filepath.Join(`C:\ProgramData`, "mez") + ")",
		"(default info)",
		"(default auto)",
		"(default 30s)",
		"(default false)",
		"(default this computer's own)",
		"(default " + cloud.DefaultURL + ")",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("usage does not say %q:\n%s", want, text)
		}
	}
	if strings.Contains(text, `\\`) {
		t.Errorf("usage doubles a backslash:\n%s", text)
	}
	// A setting whose default is empty says no default at all.
	for line := range strings.SplitSeq(text, "\n") {
		if strings.Contains(line, "(default )") {
			t.Errorf("an empty default is said: %q", line)
		}
	}
}

// TestFlagError: a command line the server cannot read comes back typed,
// with the flag package's complaint or the word left over, and nothing of
// the usage inside it.
func TestFlagError(t *testing.T) {
	tests := []struct {
		name string
		args []string
		err  string
		rest []string
	}{
		{"no such flag", []string{"-port", "8080"}, "flag provided but not defined: -port", nil},
		{"no value", []string{"-data-dir"}, "flag needs an argument: -data-dir", nil},
		{"a word left over", []string{"-log-level", "debug", "version", "-x"}, "", []string{"version", "-x"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := load(tt.args, lookupFrom(nil), t.TempDir(), "linux")
			var flagErr *FlagError
			if !errors.As(err, &flagErr) {
				t.Fatalf("load(%q) = %v, want a FlagError", tt.args, err)
			}
			if tt.err != "" && (flagErr.Err == nil || flagErr.Err.Error() != tt.err) {
				t.Errorf("Err = %v, want %q", flagErr.Err, tt.err)
			}
			if !slices.Equal(flagErr.Rest, tt.rest) {
				t.Errorf("Rest = %q, want %q", flagErr.Rest, tt.rest)
			}
			if strings.Contains(err.Error(), "Usage") || strings.Contains(err.Error(), "\n") {
				t.Errorf("the error carries the usage: %q", err.Error())
			}
		})
	}
	if _, err := load([]string{"-h"}, lookupFrom(nil), t.TempDir(), "linux"); !errors.Is(err, flag.ErrHelp) {
		t.Errorf("-h = %v, want flag.ErrHelp", err)
	}
	if names := FlagNames(); !slices.Contains(names, "data-dir") || !slices.Contains(names, "config") {
		t.Errorf("FlagNames = %q", names)
	}
}

// TestGateway: no gateway is the default and is fine; one this build has
// no adapter for stops the start; and the name is not fussy about case.
func TestGateway(t *testing.T) {
	cfg, err := load(nil, lookupFrom(nil), t.TempDir(), "linux")
	if err != nil {
		t.Fatal(err)
	}
	if cfg.GatewayEnabled() || cfg.Gateway != "" || cfg.GatewayKeyID != "" || cfg.GatewayKeySecret != "" {
		t.Errorf("a machine with nothing set has a gateway: %q", cfg.Gateway)
	}

	cfg, err = load(nil, lookupFrom(map[string]string{"MEZ_GATEWAY": " Razorpay "}), t.TempDir(), "linux")
	if err != nil || !cfg.GatewayEnabled() || cfg.Gateway != GatewayRazorpay {
		t.Errorf("gateway = %q, %v", cfg.Gateway, err)
	}

	cfg, err = load(nil, lookupFrom(map[string]string{"MEZ_GATEWAY": "Stripe"}), t.TempDir(), "linux")
	if err != nil || !cfg.GatewayEnabled() || cfg.Gateway != GatewayStripe {
		t.Errorf("gateway = %q, %v", cfg.Gateway, err)
	}

	_, err = load(nil, lookupFrom(map[string]string{"MEZ_GATEWAY": "paypal"}), t.TempDir(), "linux")
	if err == nil || !strings.Contains(err.Error(), "razorpay") || !strings.Contains(err.Error(), "stripe") {
		t.Errorf("an unknown gateway: %v, want it refused and the known ones named", err)
	}
	// A refusal names the setting, never a key that happens to be set too.
	_, err = load(nil, lookupFrom(map[string]string{"MEZ_GATEWAY": "paypal", "MEZ_GATEWAY_KEY_SECRET": "hunter2"}), t.TempDir(), "linux")
	if err == nil || strings.Contains(err.Error(), "hunter2") {
		t.Errorf("the secret is in the error: %v", err)
	}
}

// TestPublicURL: the address alone. Anything after it, or anything that is
// not an address, stops the start.
func TestPublicURL(t *testing.T) {
	tests := []struct {
		in   string
		want string
		ok   bool
	}{
		{"", "", true},
		{"https://cafe.example", "https://cafe.example", true},
		{" https://cafe.example/ ", "https://cafe.example", true},
		{"http://192.168.1.20:7777", "http://192.168.1.20:7777", true},
		{"cafe.example", "", false},
		{"ftp://cafe.example", "", false},
		{"https://", "", false},
		{"https://cafe.example/order", "", false},
		{"https://cafe.example?x=1", "", false},
		{"https://cafe.example#bill", "", false},
		{"https://user:pass@cafe.example", "", false},
	}
	for _, tt := range tests {
		cfg, err := load(nil, lookupFrom(map[string]string{"MEZ_PUBLIC_URL": tt.in}), t.TempDir(), "linux")
		if (err == nil) != tt.ok || (tt.ok && cfg.PublicURL != tt.want) {
			t.Errorf("public_url %q: got %q, %v; want %q, ok %v", tt.in, cfg.PublicURL, err, tt.want, tt.ok)
		}
	}
}

// TestLANURLIsAnAddressATabletOpens: where the venue's devices open mez
// (ADR-741), the address alone, and one another device can open: this
// computer's own name or loopback, or the listener's "every address", stops
// the start rather than drawing a QR code that opens the tablet itself.
func TestLANURLIsAnAddressATabletOpens(t *testing.T) {
	tests := []struct {
		in   string
		want string
		ok   bool
	}{
		{"", "", true},
		{"http://192.168.1.20:7777", "http://192.168.1.20:7777", true},
		{" http://192.168.1.20:7777/ ", "http://192.168.1.20:7777", true},
		{"http://Priyas-MacBook.local:7777", "http://Priyas-MacBook.local:7777", true},
		{"https://till.cafe.lan", "https://till.cafe.lan", true},
		{"http://[fd00::20]:7777", "http://[fd00::20]:7777", true},
		{"192.168.1.20:7777", "", false},
		{"ftp://192.168.1.20", "", false},
		{"http://", "", false},
		{"http://:7777", "", false},
		{"http://192.168.1.20:7777/backoffice/", "", false},
		{"http://192.168.1.20:7777?x=1", "", false},
		{"http://192.168.1.20:7777#code=ABCD-EFGH", "", false},
		{"http://owner:pin@192.168.1.20:7777", "", false},
		{"http://192.168.1.20:77777", "", false},
		{"http://localhost:7777", "", false},
		{"http://LOCALHOST:7777", "", false},
		{"http://mez.localhost:7777", "", false},
		{"http://127.0.0.1:7777", "", false},
		{"http://127.1.2.3:7777", "", false},
		{"http://[::1]:7777", "", false},
		{"http://0.0.0.0:7777", "", false},
		{"http://[::]:7777", "", false},
		{"http://192.168.1.20:0", "", false},
		{"http://192.168.1.20:7777?", "", false},
		{"http://192.168.1.20:7777#", "", false},
		{"http://localhost.:7777", "", false},
		{"http://2130706433:7777", "", false},
		{"http://127.1:7777", "", false},
		{"http://0x7f.0.0.1:7777", "", false},
		{"http://192.168.001.020:7777", "", false},
		{"http://[::ffff:127.0.0.1]:7777", "", false},
		{"http://[::ffff:0.0.0.0]:7777", "", false},
		{"http://[fe80::1%25eth0]:7777", "", false},
		{"http://mez-till.lan:7777", "http://mez-till.lan:7777", true},
		{"http://cafe2:7777", "http://cafe2:7777", true},
	}
	for _, tt := range tests {
		cfg, err := load(nil, lookupFrom(map[string]string{"MEZ_LAN_URL": tt.in}), t.TempDir(), "linux")
		if (err == nil) != tt.ok || (tt.ok && cfg.LANURL != tt.want) {
			t.Errorf("lan_url %q: got %q, %v; want %q, ok %v", tt.in, cfg.LANURL, err, tt.want, tt.ok)
		}
		if err != nil && !strings.Contains(err.Error(), keyLANURL) {
			t.Errorf("lan_url %q: the error does not name the setting: %v", tt.in, err)
		}
	}
}

// TestRemoteBackofficeIsOffUnlessSaidPlainly: the back office crosses the
// relay only for a venue that wrote true (ADR-306). Anything that is not one
// of the two words stops the start, and nothing set at all is off.
func TestRemoteBackofficeIsOffUnlessSaidPlainly(t *testing.T) {
	tests := []struct {
		value   string
		set     bool
		want    bool
		wantErr bool
	}{
		{"", false, false, false},
		{"false", true, false, false},
		{"true", true, true, false},
		{" TRUE ", true, true, false},
		{"", true, false, false},
		{"1", true, false, true},
		{"yes", true, false, true},
		{"on", true, false, true},
		{"enabled", true, false, true},
	}
	for _, tt := range tests {
		t.Run(fmt.Sprintf("%q set=%v", tt.value, tt.set), func(t *testing.T) {
			env := map[string]string{}
			if tt.set {
				env[envPrefix+strings.ToUpper(keyRemoteBackoffice)] = tt.value
			}
			cfg, err := load(nil, lookupFrom(env), t.TempDir(), "linux")
			if tt.wantErr {
				if err == nil || !strings.Contains(err.Error(), keyRemoteBackoffice) {
					t.Fatalf("load = %v, want an error naming %s", err, keyRemoteBackoffice)
				}
				return
			}
			if err != nil {
				t.Fatalf("load: %v", err)
			}
			if cfg.RemoteBackoffice != tt.want {
				t.Errorf("RemoteBackoffice = %v, want %v", cfg.RemoteBackoffice, tt.want)
			}
		})
	}
}

// TestContainerIsOnlyWhatTheImageSays: off unless written true, as the
// image does (ADR-739), since on it the wizard takes a browser that is not
// at loopback; a word that is not one of the two stops the start.
func TestContainerIsOnlyWhatTheImageSays(t *testing.T) {
	tests := []struct {
		value   string
		set     bool
		want    bool
		wantErr bool
	}{
		{"", false, false, false},
		{"false", true, false, false},
		{"true", true, true, false},
		{" True ", true, true, false},
		{"1", true, false, true},
		{"docker", true, false, true},
	}
	for _, tt := range tests {
		t.Run(fmt.Sprintf("%q set=%v", tt.value, tt.set), func(t *testing.T) {
			env := map[string]string{}
			if tt.set {
				env["MEZ_CONTAINER"] = tt.value
			}
			cfg, err := load(nil, lookupFrom(env), t.TempDir(), "linux")
			if tt.wantErr {
				if err == nil || !strings.Contains(err.Error(), keyContainer) {
					t.Fatalf("load = %v, want an error naming %s", err, keyContainer)
				}
				return
			}
			if err != nil {
				t.Fatalf("load: %v", err)
			}
			if cfg.Container != tt.want {
				t.Errorf("Container = %v, want %v", cfg.Container, tt.want)
			}
		})
	}
}

// TestBackupSyncInterval: half a minute unless said, a length of time with
// its unit, and within what the backup allows (ADR-315).
func TestBackupSyncInterval(t *testing.T) {
	tests := []struct {
		value   string
		set     bool
		want    time.Duration
		wantErr bool
	}{
		{"", false, 30 * time.Second, false},
		{"", true, 30 * time.Second, false},
		{"30s", true, 30 * time.Second, false},
		{" 2m ", true, 2 * time.Minute, false},
		{"5s", true, 5 * time.Second, false},
		{"10m", true, 10 * time.Minute, false},
		{"1m30s", true, 90 * time.Second, false},
		{"4s", true, 0, true},
		{"1s", true, 0, true},
		{"11m", true, 0, true},
		{"30", true, 0, true},
		{"-30s", true, 0, true},
		{"0", true, 0, true},
		{"soon", true, 0, true},
	}
	for _, tt := range tests {
		t.Run(fmt.Sprintf("%q set=%v", tt.value, tt.set), func(t *testing.T) {
			env := map[string]string{}
			if tt.set {
				env[envPrefix+strings.ToUpper(keyBackupSyncInterval)] = tt.value
			}
			cfg, err := load(nil, lookupFrom(env), t.TempDir(), "linux")
			if tt.wantErr {
				if err == nil || !strings.Contains(err.Error(), keyBackupSyncInterval) {
					t.Fatalf("load = %v, want an error naming %s", err, keyBackupSyncInterval)
				}
				return
			}
			if err != nil {
				t.Fatalf("load: %v", err)
			}
			if cfg.BackupSyncInterval != tt.want {
				t.Errorf("BackupSyncInterval = %v, want %v", cfg.BackupSyncInterval, tt.want)
			}
		})
	}
}

// TestCloudURL: mez Cloud's own unless said, and never an address a pairing
// code and what it buys should not travel to (ADR-318).
func TestCloudURL(t *testing.T) {
	tests := []struct {
		value   string
		want    string
		wantErr bool
	}{
		{"", "https://api.mezpos.com", false},
		{"https://cloud.example.com", "https://cloud.example.com", false},
		{" https://cloud.example.com/ ", "https://cloud.example.com", false},
		{"http://localhost:8787", "http://localhost:8787", false},
		{"http://cloud.example.com", "", true},
		{"cloud.example.com", "", true},
		{"https://cloud.example.com/v1", "", true},
		{"https://user:pw@cloud.example.com", "", true},
	}
	for _, tt := range tests {
		t.Run(fmt.Sprintf("%q", tt.value), func(t *testing.T) {
			env := map[string]string{envPrefix + strings.ToUpper(keyCloudURL): tt.value}
			cfg, err := load(nil, lookupFrom(env), t.TempDir(), "linux")
			if tt.wantErr {
				if err == nil || !strings.Contains(err.Error(), keyCloudURL) {
					t.Fatalf("load = %v, want an error naming %s", err, keyCloudURL)
				}
				return
			}
			if err != nil {
				t.Fatalf("load: %v", err)
			}
			if cfg.CloudURL != tt.want {
				t.Errorf("CloudURL = %q, want %q", cfg.CloudURL, tt.want)
			}
		})
	}
}

// TestLoadWithoutFile: for the person who may not read config.toml (ADR-731),
// the settings are the defaults, the environment and the command line, in
// that order, and a flag misspelt is still refused.
func TestLoadWithoutFile(t *testing.T) {
	tests := []struct {
		name     string
		args     []string
		env      map[string]string
		wantAddr string
		wantErr  bool
	}{
		{name: "nothing set is the usual address", wantAddr: ":7777"},
		{name: "the environment is read", env: map[string]string{"MEZ_LISTEN_ADDR": ":8001"}, wantAddr: ":8001"},
		{name: "a flag wins over the environment", args: []string{"-listen-addr", ":8002"}, env: map[string]string{"MEZ_LISTEN_ADDR": ":8001"}, wantAddr: ":8002"},
		{name: "a flag it does not have is refused", args: []string{"-bogus"}, wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg, err := loadWithoutFile(tt.args, lookupFrom(tt.env), t.TempDir(), "windows")
			if tt.wantErr {
				if err == nil {
					t.Fatal("no error")
				}
				return
			}
			if err != nil {
				t.Fatalf("err = %v", err)
			}
			if cfg.ListenAddr != tt.wantAddr {
				t.Errorf("listen address = %q, want %q", cfg.ListenAddr, tt.wantAddr)
			}
		})
	}
}

// TestInBundle: mez installed on a Mac is the binary inside mez.app
// (ADR-732, 3), known by where it is run from. Nothing else is one: a bare
// binary on a Mac, or a folder that only looks like a bundle on another
// system.
func TestInBundle(t *testing.T) {
	tests := []struct {
		name   string
		exeDir string
		goos   string
		want   bool
	}{
		{"inside the app, as the package installs it", "/Applications/mez.app/Contents/MacOS", "darwin", true},
		{"with a slash after it", "/Applications/mez.app/Contents/MacOS/", "darwin", true},
		{"as a terminal on a Mac may spell it", "/applications/mez.app/contents/macos", "darwin", true},
		{"a bundle moved somewhere else is still one", "/Users/priya/Desktop/mez.app/Contents/MacOS", "darwin", true},
		{"a bare binary in a clone", "/Users/priya/src/mez/bin", "darwin", false},
		{"a folder named MacOS that is in no bundle", "/Users/priya/MacOS", "darwin", false},
		{"the same folders on Linux are only folders", "/opt/mez.app/Contents/MacOS", "linux", false},
		{"and on Windows", `C:\mez.app\Contents\MacOS`, "windows", false},
		{"the working directory, when the binary cannot be found", ".", "darwin", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := inBundle(tt.exeDir, tt.goos); got != tt.want {
				t.Errorf("inBundle(%q, %q) = %v, want %v", tt.exeDir, tt.goos, got, tt.want)
			}
		})
	}
}

// TestDefaultFile: the config.toml a binary reads when none is named is
// with the data for the app, and beside the binary for any other.
func TestDefaultFile(t *testing.T) {
	tests := []struct {
		name   string
		exeDir string
		goos   string
		want   string
	}{
		{"the app", "/Applications/mez.app/Contents/MacOS", "darwin", filepath.Join(MacDataDir, FileName)},
		{"a bare binary on a Mac", "/opt/mez", "darwin", filepath.Join("/opt/mez", FileName)},
		{"on Windows", `C:\mez`, "windows", filepath.Join(`C:\mez`, FileName)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := DefaultFile(tt.exeDir, tt.goos); got != tt.want {
				t.Errorf("DefaultFile(%q, %q) = %q, want %q", tt.exeDir, tt.goos, got, tt.want)
			}
		})
	}
}

// TestABundledBinaryKeepsItsDataInTheLibrary: the binary inside mez.app
// keeps its data in /Library/Application Support/mez and looks for
// config.toml there, since beside it is inside the bundle, which an upgrade
// replaces whole; a bare binary on a Mac is as on Linux, so a clone still
// runs with nothing set up (ADR-732, 6).
func TestABundledBinaryKeepsItsDataInTheLibrary(t *testing.T) {
	bundle := filepath.Join(t.TempDir(), "mez.app", "Contents", "MacOS")
	if err := os.MkdirAll(bundle, 0o755); err != nil {
		t.Fatal(err)
	}
	// A file beside the binary, which a bundled one must not read.
	writeConfig(t, bundle, `listen_addr = ":9999"`)
	// On a Mac that has mez installed, the bundled cases would read its own
	// config.toml: they are skipped there, and only they.
	_, statErr := os.Stat(filepath.Join(MacDataDir, FileName))
	skipInstalled := func(t *testing.T) {
		t.Helper()
		if statErr == nil {
			t.Skip("this computer has mez installed as a Mac does: its own config.toml would be read")
		}
	}

	t.Run("bundled: the Library, and no file beside the binary", func(t *testing.T) {
		skipInstalled(t)
		cfg, err := load(nil, lookupFrom(nil), bundle, "darwin")
		if err != nil {
			t.Fatalf("load: %v", err)
		}
		equal(t, "data_dir", cfg.DataDir, mustAbs(t, MacDataDir))
		equal(t, "listen_addr", cfg.ListenAddr, ":7777")
	})
	t.Run("bundled: the environment and a flag still win", func(t *testing.T) {
		skipInstalled(t)
		cfg, err := load([]string{"-listen-addr", ":8002"}, lookupFrom(map[string]string{"MEZ_DATA_DIR": filepath.Join("var", "mez")}), bundle, "darwin")
		if err != nil {
			t.Fatalf("load: %v", err)
		}
		equal(t, "data_dir", cfg.DataDir, mustAbs(t, filepath.Join("var", "mez")))
		equal(t, "listen_addr", cfg.ListenAddr, ":8002")
	})
	t.Run("bundled, the file unread: the Library all the same", func(t *testing.T) {
		cfg, err := loadWithoutFile(nil, lookupFrom(nil), bundle, "darwin")
		if err != nil {
			t.Fatalf("loadWithoutFile: %v", err)
		}
		equal(t, "data_dir", cfg.DataDir, mustAbs(t, MacDataDir))
	})
	t.Run("the same folders on Linux: beside the binary, as ever", func(t *testing.T) {
		cfg, err := load(nil, lookupFrom(nil), bundle, "linux")
		if err != nil {
			t.Fatalf("load: %v", err)
		}
		equal(t, "data_dir", cfg.DataDir, mustAbs(t, filepath.Join(".", "data")))
		equal(t, "listen_addr", cfg.ListenAddr, ":9999")
	})
	t.Run("a bare binary on a Mac: ./data and the file beside it", func(t *testing.T) {
		bare := t.TempDir()
		writeConfig(t, bare, `listen_addr = ":9998"`)
		cfg, err := load(nil, lookupFrom(nil), bare, "darwin")
		if err != nil {
			t.Fatalf("load: %v", err)
		}
		equal(t, "data_dir", cfg.DataDir, mustAbs(t, filepath.Join(".", "data")))
		equal(t, "listen_addr", cfg.ListenAddr, ":9998")
	})
	t.Run("-h says the Library as the default, for a bundled binary", func(t *testing.T) {
		text := usageWith(defaults(lookupFrom(nil), bundle, "darwin"))
		if !strings.Contains(text, "(default "+MacDataDir+")") {
			t.Errorf("usage does not name %s as the data directory's default:\n%s", MacDataDir, text)
		}
	})
}

// TestDirOfFollowsALinkOnAMac: a link to the binary inside mez.app, in
// /usr/local/bin say, is still that binary. Told by the link's own folder it
// would keep a second venue in ./data and nobody would be told (ADR-733, 6).
// Elsewhere a link's folder is where config.toml has always been looked for,
// and stays so.
func TestDirOfFollowsALinkOnAMac(t *testing.T) {
	const link, real = "/usr/local/bin/mez", "/Applications/mez.app/Contents/MacOS/mez"
	follow := func(path string) (string, error) {
		if path == link {
			return real, nil
		}
		return path, nil
	}
	broken := func(string) (string, error) { return "", errors.New("a link to nothing") }
	tests := []struct {
		name   string
		exe    string
		goos   string
		follow func(string) (string, error)
		want   string
	}{
		{"a link on a Mac is followed to the bundle", link, "darwin", follow, "/Applications/mez.app/Contents/MacOS"},
		{"the binary itself on a Mac", real, "darwin", follow, "/Applications/mez.app/Contents/MacOS"},
		{"a link that cannot be followed is taken as it is", link, "darwin", broken, "/usr/local/bin"},
		{"a link on Linux is not followed", link, "linux", follow, "/usr/local/bin"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := filepath.ToSlash(dirOf(tt.exe, tt.goos, tt.follow))
			if got != tt.want {
				t.Errorf("dirOf(%q, %q) = %q, want %q", tt.exe, tt.goos, got, tt.want)
			}
			if wantIn := strings.HasSuffix(tt.want, "/MacOS"); inBundle(got, tt.goos) != wantIn {
				t.Errorf("inBundle(%q, %q) = %v, want %v", got, tt.goos, !wantIn, wantIn)
			}
		})
	}
}
