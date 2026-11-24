package main

import (
	"bytes"
	"errors"
	"flag"
	"fmt"
	"runtime"
	"strings"
	"testing"

	"github.com/mez-pos/mez/internal/config"
)

// TestHelpListsEveryCommand is ES-5's "-h omits unlock, reset-pin and
// open": help is printed from the table main dispatches from, so a
// command cannot be served and not listed.
func TestHelpListsEveryCommand(t *testing.T) {
	var out bytes.Buffer
	writeHelp(&out)
	text := out.String()

	for _, c := range commandList() {
		if !strings.Contains(text, "\n  "+c.name+" ") {
			t.Errorf("help does not list %q:\n%s", c.name, text)
		}
		if c.summary == "" || !strings.Contains(text, c.summary) {
			t.Errorf("help does not say what %q does", c.name)
		}
	}
	for _, want := range []string{"--test-print ADDRESS", "mez help COMMAND", "-listen-addr", "(default :7777)", "MEZ_DATA_DIR", "config.toml"} {
		if !strings.Contains(text, want) {
			t.Errorf("help does not say %q:\n%s", want, text)
		}
	}
	if !strings.HasPrefix(text, "mez "+buildInfo().Version) {
		t.Errorf("help does not open with the build: %q", firstLine(text))
	}
}

// TestEveryCommandIsFound: the words main dispatches on are the table's.
func TestEveryCommandIsFound(t *testing.T) {
	for _, c := range commandList() {
		found, ok := findCommand(c.name)
		if !ok || found.name != c.name || found.run == nil {
			t.Errorf("findCommand(%q) = %v, %v", c.name, found.name, ok)
		}
	}
	for _, word := range []string{"", "-h", "serve", "Setup"} {
		if _, ok := findCommand(word); ok {
			t.Errorf("findCommand(%q) found a command", word)
		}
	}
}

func TestVersion(t *testing.T) {
	for _, args := range [][]string{nil, {}} {
		var out bytes.Buffer
		if err := runVersion(args, &out); err != nil {
			t.Fatal(err)
		}
		text := out.String()
		if !strings.HasPrefix(text, "mez "+buildInfo().Version+"\n") {
			t.Errorf("version says %q, want the build first", firstLine(text))
		}
		if !strings.Contains(text, runtime.Version()) || !strings.Contains(text, runtime.GOOS+"/"+runtime.GOARCH) {
			t.Errorf("version does not say the Go it was built with and for:\n%s", text)
		}
	}
	var out bytes.Buffer
	var usage *usageError
	if err := runVersion([]string{"now"}, &out); !errors.As(err, &usage) {
		t.Errorf("version now = %v, want a usage error", err)
	}
}

// TestVersionLines: a commit and a date are said when the build has them,
// and left out, not printed empty, when it has not.
func TestVersionLines(t *testing.T) {
	tests := []struct {
		name string
		info buildLines
		want string
	}{
		{"stamped", buildLines{version: "v0.2.0", commit: "abc1234", date: "2026-11-20T10:00:00Z"}, "mez v0.2.0\ncommit abc1234, built 2026-11-20T10:00:00Z\n"},
		{"commit only", buildLines{version: "dev", commit: "abc1234"}, "mez dev\ncommit abc1234\n"},
		{"nothing", buildLines{version: "dev"}, "mez dev\n"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var out bytes.Buffer
			tt.info.write(&out)
			if got := out.String(); !strings.HasPrefix(got, tt.want) {
				t.Errorf("got %q, want it to start %q", got, tt.want)
			}
		})
	}
}

// TestCommandsRefuseAWrongFlagPlainly is ES-5's "any mistyped flag print the
// whole usage": a command given a flag it does not have, or a word it does
// not take, prints nothing and returns a usage error that says which; -h
// prints its flags and is not a failure. Nothing here reaches a database:
// every command reads its flags first.
func TestCommandsRefuseAWrongFlagPlainly(t *testing.T) {
	for _, c := range commandList() {
		t.Run(c.name, func(t *testing.T) {
			var out bytes.Buffer
			err := c.run([]string{"-bogus"}, &out)
			var usage *usageError
			if !errors.As(err, &usage) {
				t.Fatalf("%s -bogus = %v, want a usage error", c.name, err)
			}
			if !strings.Contains(usage.problem, "-bogus") {
				t.Errorf("%s -bogus says %q, not which flag", c.name, usage.problem)
			}
			if out.Len() != 0 {
				t.Errorf("%s -bogus printed its usage:\n%s", c.name, out.String())
			}

			out.Reset()
			if err := c.run([]string{"stray"}, &out); !errors.As(err, &usage) {
				t.Errorf("%s stray = %v, want a usage error", c.name, err)
			}

			out.Reset()
			if err := c.run([]string{"-h"}, &out); !errors.Is(err, flag.ErrHelp) {
				t.Fatalf("%s -h = %v, want flag.ErrHelp", c.name, err)
			}
			if out.Len() == 0 {
				t.Errorf("%s -h printed nothing", c.name)
			}
		})
	}
}

// TestTestPrintRefusesAWrongFlagPlainly: the printer test is not in the
// table (it is a flag, not a word) and is held to the same.
func TestTestPrintRefusesAWrongFlagPlainly(t *testing.T) {
	var out bytes.Buffer
	_, err := parseTestPrintFlags([]string{"--test-print", "10.0.0.5", "-bogus"}, &out)
	var usage *usageError
	if !errors.As(err, &usage) || usage.command != "mez --test-print" || out.Len() != 0 {
		t.Errorf("--test-print -bogus = %v, printed %q", err, out.String())
	}
}

// TestHelpForOneCommand: mez help setup is mez setup -h.
func TestHelpForOneCommand(t *testing.T) {
	var help, direct bytes.Buffer
	if err := runHelp([]string{"pair"}, &help); !errors.Is(err, flag.ErrHelp) {
		t.Fatalf("help pair = %v", err)
	}
	if _, err := parsePairFlags([]string{"-h"}, &direct); !errors.Is(err, flag.ErrHelp) {
		t.Fatal(err)
	}
	if help.String() != direct.String() || help.Len() == 0 {
		t.Errorf("help pair printed %q, pair -h %q", help.String(), direct.String())
	}

	help.Reset()
	if err := runHelp([]string{"test-print"}, &help); !errors.Is(err, flag.ErrHelp) || !strings.Contains(help.String(), "-paper") {
		t.Errorf("help test-print = %v:\n%s", err, help.String())
	}

	var usage *usageError
	if err := runHelp([]string{"pear"}, &help); !errors.As(err, &usage) || !strings.Contains(usage.problem, `"pear"`) || usage.suggest != "mez help pair" {
		t.Errorf("help pear = %v (suggest %q)", err, usage.suggest)
	}
}

// TestExitCode: what main does with what a command returned.
func TestExitCode(t *testing.T) {
	var logged []error
	logFailure := func(err error) { logged = append(logged, err) }

	tests := []struct {
		name       string
		err        error
		code       int
		stderr     []string
		wantLogged bool
	}{
		{name: "done", err: nil, code: 0},
		{name: "help asked", err: fmt.Errorf("wrapped: %w", flag.ErrHelp), code: 0},
		{
			name:   "a wrong flag",
			err:    &usageError{command: "mez setup", problem: "there is no flag -bogus"},
			code:   2,
			stderr: []string{"mez setup: there is no flag -bogus.\n", "Usage: mez setup [flags]. Run \"mez setup -h\" for its flags.\n"},
		},
		{
			name:   "a wrong word, with a guess",
			err:    &usageError{command: "mez", problem: `there is no command "versoin"`, suggest: "mez version"},
			code:   2,
			stderr: []string{"mez: there is no command \"versoin\". Did you mean mez version?\n", "Usage: mez [flags], or mez COMMAND [flags]. Run \"mez help\" for the commands and the flags.\n"},
		},
		{
			name:   "a problem that is a sentence already",
			err:    &usageError{command: "mez setup", problem: "the GSTIN does not agree. If it is right, add -keep-gstin."},
			code:   2,
			stderr: []string{"mez setup: the GSTIN does not agree. If it is right, add -keep-gstin.\n", "Usage: mez setup [flags]. Run \"mez setup -h\" for its flags.\n"},
		},
		{name: "a failure", err: errors.New("pair: no venue"), code: 1, wantLogged: true},
		// ES-7: a command declining, for a reason the person can act on,
		// is one plain line, its path as typed, and exit 1.
		{
			name:   "a refusal",
			err:    fmt.Errorf("wrapped: %w", &refusal{command: "mez setup", reason: `this machine has its venue already, in D:\mez\mez.db: run "mez pair" at this machine for a code`, err: ErrAlreadySetUp}),
			code:   1,
			stderr: []string{"mez setup: this machine has its venue already, in D:\\mez\\mez.db: run \"mez pair\" at this machine for a code.\n"},
		},
		// ES-6: config.toml refused is said as it is, its path and its
		// advice with single backslashes, not escaped inside a log line.
		{
			name:   "config.toml refused at a line",
			err:    &config.FileError{Path: `C:\mez\config.toml`, Line: 2, Err: errors.New(`data_dir: leave the last backslash off ("D:\mez")`)},
			code:   1,
			stderr: []string{"mez: C:\\mez\\config.toml, line 2: data_dir: leave the last backslash off (\"D:\\mez\").\n"},
		},
		// The command's own words before it stay: an owner is told it was
		// the install that was refused.
		{
			name:   "config.toml refused under a command",
			err:    fmt.Errorf("service install: the server would not start with these settings: %w", &config.FileError{Path: `C:\mez\config.toml`, Line: 1, Err: errors.New("it is not UTF-8 text")}),
			code:   1,
			stderr: []string{"mez: service install: the server would not start with these settings: C:\\mez\\config.toml, line 1: it is not UTF-8 text.\n"},
		},
		{
			name:   "config.toml refused whole, its reason already stopped",
			err:    &config.FileError{Path: `D:\other.toml`, Err: errors.New("The system cannot find the path specified.")},
			code:   1,
			stderr: []string{"mez: D:\\other.toml: The system cannot find the path specified.\n"},
		},
		{
			name:   "a reason that asks",
			err:    &config.FileError{Path: `D:\big.toml`, Err: errors.New("is it the right file?")},
			code:   1,
			stderr: []string{"mez: D:\\big.toml: is it the right file?\n"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			logged = nil
			var stderr bytes.Buffer
			if got := exitCode(tt.err, &stderr, logFailure); got != tt.code {
				t.Errorf("exitCode = %d, want %d", got, tt.code)
			}
			if got, want := stderr.String(), strings.Join(tt.stderr, ""); got != want {
				t.Errorf("stderr:\n%q\nwant:\n%q", got, want)
			}
			if (len(logged) > 0) != tt.wantLogged {
				t.Errorf("logged %v, want logged %v", logged, tt.wantLogged)
			}
			if strings.Contains(stderr.String(), "time=") || strings.Contains(stderr.String(), `\n`) {
				t.Errorf("a usage error came out as a log line: %q", stderr.String())
			}
		})
	}
}

// TestServerArgs is ES-5's server half: "mez version" was "startup failed:
// unexpected argument", and -version the whole usage as one escaped log line.
func TestServerArgs(t *testing.T) {
	tests := []struct {
		name    string
		args    []string
		problem string
		suggest string
	}{
		{"a word that is no command", []string{"versoin"}, `there is no command "versoin"`, "mez version"},
		{"a word far from any", []string{"frobnicate"}, `there is no command "frobnicate"`, ""},
		{"a flag that is no flag", []string{"-listen-adr", ":80"}, "there is no flag -listen-adr", "-listen-addr"},
		{"a flag with no value", []string{"-data-dir"}, "-data-dir needs a value after it", ""},
		{"a command after the flags", []string{"-data-dir", "D:/mez", "setup"}, `"setup" comes after the flags: a command goes first, as in mez setup -data-dir D:/mez`, ""},
		{"a command after a quoted path", []string{"-data-dir", "D:/my data", "setup"}, `"setup" comes after the flags: a command goes first, as in mez setup -data-dir "D:/my data"`, ""},
		{"a command after --", []string{"-data-dir", "D:/mez", "--", "setup"}, `"setup" comes after the flags: a command goes first, as in mez setup -data-dir D:/mez`, ""},
		{"a word after -- alone", []string{"--", "versoin"}, `there is no command "versoin"`, "mez version"},
		{"a path with a space, unquoted", []string{"-data-dir", "D:/my", "data"}, `"data" is not a flag: a value with a space in it goes in quotes`, ""},
		// A Windows path is said as it was typed, not with its backslashes doubled.
		{"a path for a command", []string{`D:\mez-data`}, `there is no command "D:\mez-data"`, ""},
		{"the printer test without its dashes", []string{"test-print", "10.0.0.5"}, `there is no command "test-print"`, "mez --test-print ADDRESS"},
		{"version as a flag misspelt", []string{"-verison"}, "there is no flag -verison", "mez version"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := config.LoadArgs(tt.args)
			var flagErr *config.FlagError
			if !errors.As(err, &flagErr) {
				t.Fatalf("LoadArgs(%q) = %v, want a FlagError", tt.args, err)
			}
			usage := serverUsageError(flagErr, tt.args)
			if usage.command != "mez" || usage.problem != tt.problem || usage.suggest != tt.suggest {
				t.Errorf("got %q (suggest %q), want %q (suggest %q)", usage.problem, usage.suggest, tt.problem, tt.suggest)
			}
		})
	}
}

// TestASwitchGivenAValue: `mez setup -demo-menu true` leaves "true" over,
// and it is a switch's value, not a stray word.
func TestASwitchGivenAValue(t *testing.T) {
	var out bytes.Buffer
	_, err := parseSetupFlags([]string{"-name", "Cafe", "-demo-menu", "true"}, &out)
	var usage *usageError
	if !errors.As(err, &usage) {
		t.Fatalf("got %v, want a usage error", err)
	}
	if want := `-demo-menu is a switch and takes no value: give it alone, or as -demo-menu=true`; usage.problem != want {
		t.Errorf("got %q, want %q", usage.problem, want)
	}
	if _, err := parseSetupFlags([]string{"-name", "Cafe", "-demo-menu=true"}, &out); err != nil {
		t.Errorf("-demo-menu=true refused: %v", err)
	}
}

// TestHelpHelp: help is a command, and its own help is the list.
func TestHelpHelp(t *testing.T) {
	var out bytes.Buffer
	if err := runHelp([]string{"help"}, &out); !errors.Is(err, flag.ErrHelp) || !strings.Contains(out.String(), "Commands:") {
		t.Errorf("help help = %v:\n%s", err, out.String())
	}
}

func TestClosest(t *testing.T) {
	names := []string{"setup", "setup-link", "pair", "version", "help"}
	tests := []struct{ word, want string }{
		{"versoin", "version"},
		{"setpu", "setup"},
		{"setup-lnik", "setup-link"},
		{"pari", "pair"},
		{"hlep", "help"},
		{"x", ""},
		{"restore", ""},
	}
	for _, tt := range tests {
		if got := closest(tt.word, names); got != tt.want {
			t.Errorf("closest(%q) = %q, want %q", tt.word, got, tt.want)
		}
	}
}

func firstLine(s string) string {
	line, _, _ := strings.Cut(s, "\n")
	return line
}
