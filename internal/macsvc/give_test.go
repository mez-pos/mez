package macsvc

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
)

// newMacAnswers is a Mac that never had mez, as an install asks it.
func newMacAnswers() map[string][]result {
	return map[string][]result{
		askPrint:  {notFound},
		askUsers:  {{output: someUsers}},
		askGroups: {{output: someGroups}},
	}
}

// TestInstallAsksWhatTheAccountCanReach: the binary, to run, and the data
// directory and the config file, to get to.
func TestInstallAsksWhatTheAccountCanReach(t *testing.T) {
	f := newFakeMac(newMacAnswers())
	s := fakeService(t, f)
	s.opts.ConfigFile = filepath.Join(t.TempDir(), "config.toml")

	if err := s.Install(); err != nil {
		t.Fatalf("install: %v", err)
	}

	want := []reachAsk{{s.opts.Program, true}, {s.opts.DataDir, false}, {s.opts.ConfigFile, false}}
	if !slices.Equal(f.reached, want) {
		t.Errorf("asked the account's reach of %v, want %v", f.reached, want)
	}
}

// TestInstallRefusesWhatIsNotTheVenuesToGive: each folder or file the
// install must not hand the account, and that nothing at all is handed or
// written when it refuses.
func TestInstallRefusesWhatIsNotTheVenuesToGive(t *testing.T) {
	tests := []struct {
		name    string
		prepare func(t *testing.T, s *Service, f *fakeMac)
		wantErr string
	}{
		{
			// A person's home folder, or a binary in Downloads: launchd
			// would see it fail every ten seconds and say nothing.
			name: "a path the account cannot reach",
			prepare: func(_ *testing.T, _ *Service, f *fakeMac) {
				f.unreachable = errors.New("/Users/joel is shut to other accounts")
			},
			wantErr: "/Users/joel is shut",
		},
		{
			// "/Library/Application Support" with its "mez" forgotten.
			name: "a folder that holds other things and no venue",
			prepare: func(t *testing.T, s *Service, _ *fakeMac) {
				mkdir(t, filepath.Join(s.opts.DataDir, "Preferences"))
				writeFile(t, filepath.Join(s.opts.DataDir, "Preferences", "other.plist"))
			},
			wantErr: "holds other things and no venue",
		},
		{
			name:    "a file where the folder should be",
			prepare: func(t *testing.T, s *Service, _ *fakeMac) { writeFile(t, s.opts.DataDir) },
			wantErr: "is a file, not a folder",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newFakeMac(newMacAnswers())
			s := fakeService(t, f)
			tt.prepare(t, s, f)

			err := s.Install()

			if !errorSays(err, tt.wantErr) {
				t.Fatalf("err = %v, want %q in it", err, tt.wantErr)
			}
			if len(f.chowned) > 0 {
				t.Errorf("gave %v to the account, want nothing", f.chowned)
			}
			if _, err := os.Stat(s.plist); !os.IsNotExist(err) {
				t.Errorf("a plist was written (%v), want none", err)
			}
			if slices.Contains(f.asked, askEnable) {
				t.Error("the daemon was enabled, want nothing done")
			}
		})
	}
}

// TestInstallTakesAnEmptyFolderAsMez: a folder made in Finder, with
// nothing in it but Finder's note, is the venue's to have.
func TestInstallTakesAnEmptyFolderAsMez(t *testing.T) {
	f := newFakeMac(newMacAnswers())
	s := fakeService(t, f)
	mkdir(t, s.opts.DataDir)
	writeFile(t, filepath.Join(s.opts.DataDir, ".DS_Store"))

	if err := s.Install(); err != nil {
		t.Fatalf("install: %v", err)
	}
}

// TestInstallRefusesAHardLink: a file of root's linked into the data
// directory by a server not to be trusted is not handed to the account by
// the next install, and neither is anything else.
func TestInstallRefusesAHardLink(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("a file's count of names is a Mac's and Linux's here")
	}
	f := newFakeMac(newMacAnswers())
	s := fakeService(t, f)
	mkdir(t, s.opts.DataDir)
	writeFile(t, filepath.Join(s.opts.DataDir, VenueFile))
	roots := filepath.Join(t.TempDir(), "sudoers")
	writeFile(t, roots)
	if err := os.Link(roots, filepath.Join(s.opts.DataDir, "innocent.db")); err != nil {
		t.Fatal(err)
	}

	err := s.Install()

	if !errorSays(err, "another name elsewhere on the disk") {
		t.Fatalf("err = %v, want the hard link said", err)
	}
	if len(f.chowned) > 0 {
		t.Errorf("gave %v to the account, want nothing", f.chowned)
	}
}

// TestInstallGivesTheConfig: a config.toml outside the data directory is
// given by its own name; one inside was given with the folder; a link is
// refused, not followed.
func TestInstallGivesTheConfig(t *testing.T) {
	t.Run("outside the data directory", func(t *testing.T) {
		f := newFakeMac(newMacAnswers())
		s := fakeService(t, f)
		s.opts.ConfigFile = filepath.Join(t.TempDir(), "config.toml")
		writeFile(t, s.opts.ConfigFile)

		if err := s.Install(); err != nil {
			t.Fatalf("install: %v", err)
		}
		if got := f.chowned[s.opts.ConfigFile]; got != [2]int{499, 499} {
			t.Errorf("config.toml given to %v, want _mez's 499", got)
		}
	})

	t.Run("not there", func(t *testing.T) {
		f := newFakeMac(newMacAnswers())
		s := fakeService(t, f)
		s.opts.ConfigFile = filepath.Join(t.TempDir(), "config.toml")

		if err := s.Install(); err != nil {
			t.Fatalf("install: %v", err)
		}
		if _, ok := f.chowned[s.opts.ConfigFile]; ok {
			t.Error("a config.toml that is not there was given")
		}
	})

	t.Run("a link", func(t *testing.T) {
		f := newFakeMac(newMacAnswers())
		s := fakeService(t, f)
		roots := filepath.Join(t.TempDir(), "sudoers")
		writeFile(t, roots)
		s.opts.ConfigFile = filepath.Join(t.TempDir(), "config.toml")
		if err := os.Symlink(roots, s.opts.ConfigFile); err != nil {
			t.Skipf("no links here: %v", err)
		}

		err := s.Install()

		if !errorSays(err, "is a link or not a file") {
			t.Fatalf("err = %v, want the link refused", err)
		}
		if _, ok := f.chowned[roots]; ok {
			t.Error("the file the link points at was given to the account")
		}
	})
}

// TestInstallGivesTheLog: launchd's file for the server's standard error
// is made in a folder of root's and given to the account; anything in its
// place that is not a plain file is taken away, not followed.
func TestInstallGivesTheLog(t *testing.T) {
	t.Run("made", func(t *testing.T) {
		f := newFakeMac(newMacAnswers())
		s := fakeService(t, f)

		if err := s.Install(); err != nil {
			t.Fatalf("install: %v", err)
		}
		if got := f.chowned[s.errorLog]; got != [2]int{499, 499} {
			t.Errorf("the log given to %v, want _mez's 499", got)
		}
		if _, ok := f.chowned[filepath.Dir(s.errorLog)]; ok {
			t.Error("the log's folder was given to the account, want it root's")
		}
		if runtime.GOOS != "windows" && mode(t, s.errorLog) != 0o644 {
			t.Errorf("the log is %o, want 644", mode(t, s.errorLog))
		}
	})

	t.Run("a link in its place", func(t *testing.T) {
		f := newFakeMac(newMacAnswers())
		s := fakeService(t, f)
		roots := filepath.Join(t.TempDir(), "sudoers")
		writeFile(t, roots)
		mkdir(t, filepath.Dir(s.errorLog))
		if err := os.Symlink(roots, s.errorLog); err != nil {
			t.Skipf("no links here: %v", err)
		}

		if err := s.Install(); err != nil {
			t.Fatalf("install: %v", err)
		}
		info, err := os.Lstat(s.errorLog)
		if err != nil || !info.Mode().IsRegular() {
			t.Errorf("the log is %v (%v), want a plain file", info, err)
		}
		if got, err := os.ReadFile(roots); err != nil || string(got) != "<plist/>" {
			t.Errorf("the file the link pointed at is %q (%v), want it untouched", got, err)
		}
	})
}

// TestInstallWritesThePlistWhole: an upgrade's plist replaces the one
// before by a rename, root's and 0644 whatever the old one was, with
// nothing left beside it.
func TestInstallWritesThePlistWhole(t *testing.T) {
	f := newFakeMac(newMacAnswers())
	s := fakeService(t, f)
	if err := os.WriteFile(s.plist, []byte("<plist>the old one</plist>"), 0o600); err != nil {
		t.Fatal(err)
	}

	if err := s.Install(); err != nil {
		t.Fatalf("install: %v", err)
	}

	if got, _ := os.ReadFile(s.plist); string(got) != string(plist(s.opts, s.errorLog)) {
		t.Errorf("the plist is:\n%s\nwant the new one", got)
	}
	entries, err := os.ReadDir(filepath.Dir(s.plist))
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 {
		t.Errorf("the plist's folder holds %d files, want the plist alone", len(entries))
	}
	rootOwned := false
	for p, ids := range f.chowned {
		if strings.HasPrefix(filepath.Base(p), "."+Label+".") && ids == [2]int{0, 0} {
			rootOwned = true
		}
	}
	if !rootOwned {
		t.Errorf("the plist was not given to root before it was put in place: %v", f.chowned)
	}
	if runtime.GOOS != "windows" && mode(t, s.plist) != 0o644 {
		t.Errorf("the plist is %o, want 644: launchd refuses one others may write", mode(t, s.plist))
	}
}

// TestInstallEnableRefusedWritesNoPlist: a refusal leaves no plist, so an
// install that says it failed has not half happened at the Mac's next
// start.
func TestInstallEnableRefusedWritesNoPlist(t *testing.T) {
	answers := newMacAnswers()
	answers[askEnable] = []result{{output: "Not privileged to set domain overrides.", code: 1}}
	f := newFakeMac(answers)
	s := fakeService(t, f)

	err := s.Install()

	if !errorSays(err, "Not privileged") {
		t.Fatalf("err = %v, want launchctl's words", err)
	}
	if _, err := os.Stat(s.plist); !os.IsNotExist(err) {
		t.Errorf("a plist was written (%v), want none", err)
	}
}

// TestReachable: the account may pass through a folder open to others,
// its own, or its group's, and not one shut to it; a binary must be one it
// may run.
func TestReachable(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("a folder's owner and mode are a Mac's and Linux's here")
	}
	me, us := os.Getuid(), os.Getgid()
	const other, otherGroup = 499, 499

	tests := []struct {
		name     string
		folder   os.FileMode
		binary   os.FileMode
		uid, gid int
		run      bool
		wantErr  string
	}{
		{"open to others", 0o755, 0o755, other, otherGroup, true, ""},
		{"a person's home, shut", 0o750, 0o755, other, otherGroup, false, "is shut to other accounts"},
		{"shut, but the account's own", 0o700, 0o755, me, otherGroup, false, ""},
		{"shut to others, open to its group", 0o750, 0o755, other, us, false, ""},
		{"a binary others may not run", 0o755, 0o700, other, otherGroup, true, "may not run"},
		{"a binary not run is not asked to be", 0o755, 0o600, other, otherGroup, false, ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			base := openTempDir(t)
			folder := filepath.Join(base, "home")
			mkdir(t, folder)
			binary := filepath.Join(folder, "mez")
			writeFile(t, binary)
			if err := os.Chmod(binary, tt.binary); err != nil {
				t.Fatal(err)
			}
			if err := os.Chmod(folder, tt.folder); err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { _ = os.Chmod(folder, 0o755) })

			err := reachable(binary, tt.uid, tt.gid, tt.run)

			if !errorSays(err, tt.wantErr) {
				t.Errorf("err = %v, want %q", err, tt.wantErr)
			}
		})
	}
}

// TestReachableSkipsWhatIsNotThereYet: a data directory the install is to
// make, in folders it is to make, is judged by the folders that are there.
func TestReachableSkipsWhatIsNotThereYet(t *testing.T) {
	base := openTempDir(t)

	if err := reachable(filepath.Join(base, "Application Support", "mez"), 499, 499, false); err != nil {
		t.Errorf("err = %v, want none", err)
	}
}

// openTempDir is a folder of the test's own that another account can reach:
// the test's folders are made shut (0700) and are opened; a temporary
// folder kept in a folder shut to others (a TMPDIR in a home) skips.
func openTempDir(t *testing.T) string {
	t.Helper()
	base := t.TempDir()
	if runtime.GOOS == "windows" {
		return base
	}
	for _, dir := range []string{filepath.Dir(base), base} {
		if err := os.Chmod(dir, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if err := reachable(filepath.Join(base, "x"), 499, 499, false); err != nil {
		t.Skipf("this machine's temporary folder is out of another account's reach: %v", err)
	}
	return base
}

// TestInstallAsksWhoElseCouldChangeIt: the folders above the data
// directory, the config file's folder and the log's folder are each asked
// whether they are root's alone, before anything in them is given.
func TestInstallAsksWhoElseCouldChangeIt(t *testing.T) {
	f := newFakeMac(newMacAnswers())
	s := fakeService(t, f)
	s.opts.ConfigFile = filepath.Join(t.TempDir(), "config.toml")
	writeFile(t, s.opts.ConfigFile)

	if err := s.Install(); err != nil {
		t.Fatalf("install: %v", err)
	}

	want := []string{
		filepath.Dir(realPath(t, s.opts.DataDir)),
		realPath(t, filepath.Dir(s.opts.ConfigFile)),
		filepath.Dir(s.errorLog) + string(filepath.Separator),
	}
	if !slices.Equal(f.trusted, want) {
		t.Errorf("asked whether %q are root's alone, want %q", f.trusted, want)
	}
}

// TestInstallRefusesAFolderAnotherCouldChange: a folder above the data
// directory that another account owns could be swapped for a link during
// the walk; nothing is given and nothing written.
func TestInstallRefusesAFolderAnotherCouldChange(t *testing.T) {
	f := newFakeMac(newMacAnswers())
	f.untrusted = errors.New("/opt/joel belongs to an account that is not root")
	s := fakeService(t, f)

	err := s.Install()

	if !errorSays(err, "belongs to an account that is not root") {
		t.Fatalf("err = %v, want the folder said", err)
	}
	if len(f.chowned) > 0 {
		t.Errorf("gave %v to the account, want nothing", f.chowned)
	}
	if _, err := os.Stat(s.plist); !os.IsNotExist(err) {
		t.Errorf("a plist was written (%v), want none", err)
	}
}

// TestGiveTreeLooksAgainThroughTheFile: a hard link that appears after the
// look before the giving (a server left running past its stop could make
// one) is refused by the walk itself, through the file it opened, and not
// handed to the account.
func TestGiveTreeLooksAgainThroughTheFile(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("a file's count of names is a Mac's and Linux's here")
	}
	f := newFakeMac(nil)
	s := fakeService(t, f)
	mkdir(t, s.opts.DataDir)
	roots := filepath.Join(t.TempDir(), "sudoers")
	writeFile(t, roots)
	linked := filepath.Join(s.opts.DataDir, "innocent.db")
	if err := os.Link(roots, linked); err != nil {
		t.Fatal(err)
	}

	err := s.giveTree(realPath(t, s.opts.DataDir), 499, 499)

	if !errorSays(err, "another name elsewhere on the disk") {
		t.Fatalf("err = %v, want the hard link refused", err)
	}
	if _, ok := f.chowned[realPath(t, linked)]; ok {
		t.Error("the hard-linked file was given to the account")
	}
}

// TestGiveTreeLeavesLinks: a link in the data directory is not given, and
// neither is what it points at outside it.
func TestGiveTreeLeavesLinks(t *testing.T) {
	f := newFakeMac(nil)
	s := fakeService(t, f)
	mkdir(t, s.opts.DataDir)
	writeFile(t, filepath.Join(s.opts.DataDir, VenueFile))
	roots := filepath.Join(t.TempDir(), "sudoers")
	writeFile(t, roots)
	if err := os.Symlink(roots, filepath.Join(s.opts.DataDir, "logs")); err != nil {
		t.Skipf("no links here: %v", err)
	}
	root := realPath(t, s.opts.DataDir)

	if err := s.giveTree(root, 499, 499); err != nil {
		t.Fatalf("giveTree: %v", err)
	}

	if _, ok := f.chowned[filepath.Join(root, "logs")]; ok {
		t.Error("the link was given to the account")
	}
	if _, ok := f.chowned[realPath(t, roots)]; ok {
		t.Error("what the link points at was given to the account")
	}
	if _, ok := f.chowned[filepath.Join(root, VenueFile)]; !ok {
		t.Errorf("the venue's database was not given (%v)", f.chowned)
	}
}

// TestRootsAlone: a folder of root's, open to no one else to write, passes
// with every folder above it; one of another account's, or a link, does
// not.
func TestRootsAlone(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("a folder's owner is a Mac's and Linux's here")
	}
	if os.Getuid() == 0 {
		t.Skip("run as root, the test's own folders are root's")
	}
	if err := rootsAlone("/"); err != nil {
		t.Errorf("rootsAlone(/) = %v, want none", err)
	}
	if err := rootsAlone(t.TempDir()); !errorSays(err, "belongs to an account that is not root") {
		t.Errorf("rootsAlone(a folder of the test's own) = %v, want it refused", err)
	}
	link := filepath.Join(t.TempDir(), "link")
	if err := os.Symlink("/", link); err != nil {
		t.Fatal(err)
	}
	if err := rootsAlone(link); !errorSays(err, "is a link") {
		t.Errorf("rootsAlone(a link) = %v, want it refused", err)
	}
}

func mkdir(t *testing.T, dir string) {
	t.Helper()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
}
