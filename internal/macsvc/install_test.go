package macsvc

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
)

// A Mac's account lists as dscl gives them, with a few of macOS's own.
const (
	someUsers  = "_mbsetupuser          248\n_oahd                 441\nnobody                -2\nroot                  0\njoel                  501\n"
	someGroups = "_mbsetupuser          248\n_oahd                 441\nnogroup               -1\nwheel                 0\nstaff                 20\n"
)

// madeGroup and madeUser are the steps that make the group and the account
// with the ids given.
func madeGroup(gid string) []string {
	return []string{
		"dscl . -create /Groups/_mez",
		"dscl . -create /Groups/_mez PrimaryGroupID " + gid,
		"dscl . -create /Groups/_mez RealName mez point of sale",
		"dscl . -create /Groups/_mez Password *",
	}
}

func madeUser(uid, gid string) []string {
	return []string{
		"dscl . -create /Users/_mez",
		"dscl . -create /Users/_mez PrimaryGroupID " + gid,
		"dscl . -create /Users/_mez UniqueID " + uid,
		"dscl . -create /Users/_mez UserShell /usr/bin/false",
		"dscl . -create /Users/_mez NFSHomeDirectory /var/empty",
		"dscl . -create /Users/_mez RealName mez point of sale",
		"dscl . -create /Users/_mez Password *",
		"dscl . -create /Users/_mez IsHidden 1",
	}
}

// steps joins the command lines of an install, in order.
func steps(parts ...[]string) []string { return slices.Concat(parts...) }

// TestInstallAsks: the commands an install asks, in order, and the ids the
// data is given to, for each Mac it may find.
func TestInstallAsks(t *testing.T) {
	tests := []struct {
		name      string
		users     string
		groups    string
		primary   string
		wantAsked []string
		wantOwner [2]int
	}{
		{
			name:      "a Mac that never had mez",
			users:     someUsers,
			groups:    someGroups,
			wantAsked: steps([]string{askPrint, askUsers, askGroups}, madeGroup("499"), madeUser("499", "499"), []string{askEnable}),
			wantOwner: [2]int{499, 499},
		},
		{
			// Made by the install before this one: used as it is, since
			// it owns the venue's data.
			name:      "an account already there",
			users:     someUsers + "_mez                  455\n",
			primary:   "_mez                  456\nroot                  0\n",
			wantAsked: []string{askPrint, askUsers, askPrimary, askEnable},
			wantOwner: [2]int{455, 456},
		},
		{
			name:      "its group there, the account not",
			users:     someUsers,
			groups:    someGroups + "_mez                  470\n",
			wantAsked: steps([]string{askPrint, askUsers, askGroups}, madeUser("470", "470"), []string{askEnable}),
			wantOwner: [2]int{470, 470},
		},
		{
			// The group's id is another account's: the account takes the
			// next one free of both.
			name:      "its group there, its id an account's",
			users:     someUsers + "_other                470\n",
			groups:    someGroups + "_mez                  470\n",
			wantAsked: steps([]string{askPrint, askUsers, askGroups}, madeUser("499", "470"), []string{askEnable}),
			wantOwner: [2]int{499, 470},
		},
		{
			// 499 is an account's and 498 a group's: neither is given.
			name:      "the highest ids taken, one by each",
			users:     someUsers + "_a                    499\n",
			groups:    someGroups + "_b                    498\n",
			wantAsked: steps([]string{askPrint, askUsers, askGroups}, madeGroup("497"), madeUser("497", "497"), []string{askEnable}),
			wantOwner: [2]int{497, 497},
		},
		{
			// A record dscl lists with no id was left half made by a
			// failure: made whole, not taken as the account.
			name:      "an account left half made",
			users:     someUsers + "_mez\n",
			groups:    someGroups + "_mez                  499\n",
			wantAsked: steps([]string{askPrint, askUsers, askGroups}, madeUser("499", "499"), []string{askEnable}),
			wantOwner: [2]int{499, 499},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newFakeMac(map[string][]result{
				askPrint:   {notFound},
				askUsers:   {{output: tt.users}},
				askGroups:  {{output: tt.groups}},
				askPrimary: {{output: tt.primary}},
			})
			s := fakeService(t, f)

			if err := s.Install(); err != nil {
				t.Fatalf("install: %v", err)
			}

			if !slices.Equal(f.asked, tt.wantAsked) {
				t.Errorf("asked:\n%q\nwant:\n%q", f.asked, tt.wantAsked)
			}
			root := realPath(t, s.opts.DataDir)
			if got := f.chowned[root]; got != tt.wantOwner {
				t.Errorf("the data directory was given to %v, want %v", got, tt.wantOwner)
			}
			got, err := os.ReadFile(s.plist)
			if err != nil {
				t.Fatalf("reading the plist: %v", err)
			}
			if string(got) != string(plist(s.opts, s.errorLog)) {
				t.Errorf("the plist written:\n%s\nwant:\n%s", got, plist(s.opts, s.errorLog))
			}
		})
	}
}

// TestInstallRefuses: each install that must not go ahead, and how far it
// went: nothing is written that a refusal came before.
func TestInstallRefuses(t *testing.T) {
	tests := []struct {
		name      string
		answers   map[string][]result
		opts      func(o *Options)
		wantAsked []string
		wantErr   string
		wantIs    error
	}{
		{
			// Written under a loaded daemon, a change would show at the
			// Mac's next start with nobody to connect it.
			name:      "a daemon loaded",
			answers:   map[string][]result{askPrint: {upAndAbout}},
			wantAsked: []string{askPrint},
			wantIs:    ErrLoaded,
		},
		{
			name:      "a daemon loaded and between starts",
			answers:   map[string][]result{askPrint: {inBetween}},
			wantAsked: []string{askPrint},
			wantIs:    ErrLoaded,
		},
		{
			name:    "a binary not in full",
			answers: map[string][]result{askPrint: {notFound}},
			opts:    func(o *Options) { o.Program = "mez" },
			wantErr: "the binary is not a path in full",
		},
		{
			// launchd starts it in the data directory: a relative one
			// is a second venue.
			name:    "a data directory not in full",
			answers: map[string][]result{askPrint: {notFound}},
			opts:    func(o *Options) { o.DataDir = "data" },
			wantErr: "the data directory is not a path in full",
		},
		{
			name: "every id taken",
			answers: map[string][]result{
				askPrint:  {notFound},
				askUsers:  {{output: idsFrom(firstID, lastID)}},
				askGroups: {{output: someGroups}},
			},
			wantAsked: []string{askPrint, askUsers, askGroups},
			wantErr:   "no id from 400 to 499 is free",
		},
		{
			name: "an account with no group",
			answers: map[string][]result{
				askPrint:   {notFound},
				askUsers:   {{output: someUsers + "_mez  455\n"}},
				askPrimary: {{output: "root 0\n"}},
			},
			wantAsked: []string{askPrint, askUsers, askPrimary},
			wantErr:   "sudo dscl . -delete /Users/_mez",
		},
		{
			name: "dscl refused",
			answers: map[string][]result{
				askPrint: {notFound},
				askUsers: {{output: "eDSPermissionError", code: 1}},
			},
			wantAsked: []string{askPrint, askUsers},
			wantErr:   "eDSPermissionError",
		},
		{
			name: "the group not made",
			answers: map[string][]result{
				askPrint:                      {notFound},
				askUsers:                      {{output: someUsers}},
				askGroups:                     {{output: someGroups}},
				"dscl . -create /Groups/_mez": {{output: "DS Error: -14120 (eDSPermissionError)", code: 40}},
			},
			wantAsked: []string{askPrint, askUsers, askGroups, "dscl . -create /Groups/_mez"},
			wantErr:   "making /Groups/_mez",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newFakeMac(tt.answers)
			s := fakeService(t, f)
			if tt.opts != nil {
				tt.opts(&s.opts)
			}

			err := s.Install()

			if err == nil {
				t.Fatal("install: no error, want a refusal")
			}
			if tt.wantIs != nil && !errors.Is(err, tt.wantIs) {
				t.Errorf("err = %v, want %v", err, tt.wantIs)
			}
			if !errorSays(err, tt.wantErr) && tt.wantErr != "" {
				t.Errorf("err = %v, want %q in it", err, tt.wantErr)
			}
			if !slices.Equal(f.asked, tt.wantAsked) {
				t.Errorf("asked %q, want %q", f.asked, tt.wantAsked)
			}
			if _, err := os.Stat(s.plist); !os.IsNotExist(err) {
				t.Errorf("a plist was written (%v), want none", err)
			}
			if len(f.chowned) > 0 {
				t.Errorf("gave %v to the account, want nothing", f.chowned)
			}
		})
	}
}

// TestInstallGivesTheData: the data directory is made, and it and every
// file in it given to the account, a venue made before the install by
// root among them; the folders above it are left open to pass through; a
// config.toml named with -config is given too.
func TestInstallGivesTheData(t *testing.T) {
	f := newFakeMac(map[string][]result{
		askPrint:  {notFound},
		askUsers:  {{output: someUsers}},
		askGroups: {{output: someGroups}},
	})
	s := fakeService(t, f)
	base := t.TempDir()
	s.opts.DataDir = filepath.Join(base, "venue", "data")
	if err := os.MkdirAll(filepath.Join(s.opts.DataDir, "logs"), 0o755); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"mez.db", filepath.Join("logs", "mez.log")} {
		writeFile(t, filepath.Join(s.opts.DataDir, name))
	}
	s.opts.ConfigFile = filepath.Join(base, "config.toml")
	writeFile(t, s.opts.ConfigFile)

	if err := s.Install(); err != nil {
		t.Fatalf("install: %v", err)
	}

	root := realPath(t, s.opts.DataDir)
	for _, name := range []string{"", "mez.db", "logs", filepath.Join("logs", "mez.log")} {
		if got := f.chowned[filepath.Join(root, name)]; got != [2]int{499, 499} {
			t.Errorf("%q given to %v, want _mez's 499", name, got)
		}
	}
	if got := f.chowned[s.opts.ConfigFile]; got != [2]int{499, 499} {
		t.Errorf("config.toml given to %v, want _mez's 499", got)
	}
	if _, ok := f.chowned[realPath(t, filepath.Join(base, "venue"))]; ok {
		t.Error("the folder above the data directory was given to _mez, want it left")
	}
	if runtime.GOOS == "windows" {
		return // a mode is a Mac's and Linux's; Windows keeps an ACL
	}
	if got := mode(t, s.opts.DataDir); got != 0o700 {
		t.Errorf("the data directory is %o, want 700", got)
	}
	if got := mode(t, s.plist); got != 0o644 {
		t.Errorf("the plist is %o, want 644: launchd refuses one others may write", got)
	}
}

// TestInstallMakesTheFoldersAbove: on a Mac that never had mez the data
// directory and the folders above it are made, those open to pass through.
func TestInstallMakesTheFoldersAbove(t *testing.T) {
	f := newFakeMac(map[string][]result{
		askPrint:  {notFound},
		askUsers:  {{output: someUsers}},
		askGroups: {{output: someGroups}},
	})
	s := fakeService(t, f)
	above := filepath.Join(t.TempDir(), "Application Support")
	s.opts.DataDir = filepath.Join(above, "mez")

	if err := s.Install(); err != nil {
		t.Fatalf("install: %v", err)
	}

	if info, err := os.Stat(s.opts.DataDir); err != nil || !info.IsDir() {
		t.Fatalf("the data directory was not made (%v)", err)
	}
	if runtime.GOOS == "windows" {
		return
	}
	if got := mode(t, above); got != 0o755 {
		t.Errorf("the folder above is %o, want 755: shut, _mez could not reach its own data", got)
	}
}

// TestInstallRefusesAFileForTheData: a file where the data directory
// should be is said, and given to no one.
func TestInstallRefusesAFileForTheData(t *testing.T) {
	f := newFakeMac(map[string][]result{
		askPrint:  {notFound},
		askUsers:  {{output: someUsers}},
		askGroups: {{output: someGroups}},
	})
	s := fakeService(t, f)
	writeFile(t, s.opts.DataDir)

	err := s.Install()

	if !errorSays(err, "is a file, not a folder") {
		t.Fatalf("err = %v, want the file said", err)
	}
	if len(f.chowned) > 0 {
		t.Errorf("gave %v to the account, want nothing", f.chowned)
	}
}

// idsFrom is a dscl list with an account at every id from first to last.
func idsFrom(first, last int) string {
	var b strings.Builder
	for id := first; id <= last; id++ {
		fmt.Fprintf(&b, "_taken%d %d\n", id, id)
	}
	return b.String()
}

// realPath is p with its links followed, as the install gives it.
func realPath(t *testing.T, p string) string {
	t.Helper()
	real, err := filepath.EvalSymlinks(p)
	if err != nil {
		t.Fatal(err)
	}
	return real
}

func mode(t *testing.T, p string) os.FileMode {
	t.Helper()
	info, err := os.Stat(p)
	if err != nil {
		t.Fatal(err)
	}
	return info.Mode().Perm()
}
