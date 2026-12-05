package macsvc

import (
	"os"
	"path"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// The command lines a fake Mac is asked, as a test writes them.
const (
	askPrint     = "launchctl print system/com.mezpos.mez"
	askEnable    = "launchctl enable system/com.mezpos.mez"
	askKickstart = "launchctl kickstart system/com.mezpos.mez"
	askBootout   = "launchctl bootout system/com.mezpos.mez"
	askUsers     = "dscl . -list /Users UniqueID"
	askGroups    = "dscl . -list /Groups PrimaryGroupID"
	askPrimary   = "dscl . -list /Users PrimaryGroupID"
)

// launchd's answers to print, as launchctl gives them.
var (
	notFound   = result{output: `Could not find service "com.mezpos.mez" in domain for system`, code: codeNotFound}
	upAndAbout = result{output: "system/com.mezpos.mez = {\n\tactive count = 1\n\tpath = /Library/LaunchDaemons/com.mezpos.mez.plist\n\ttype = LaunchDaemon\n\tstate = running\n\tpid = 412\n}\n"}
	inBetween  = result{output: "system/com.mezpos.mez = {\n\tactive count = 0\n\ttype = LaunchDaemon\n\tstate = not running\n\tlast exit code = 1\n}\n"}
)

// fakeMac stands in for a Mac: it writes down each command it is asked, by
// its name and arguments, and answers from a script. A command line asked
// more often than it has answers keeps its last; one with none succeeds and
// says nothing.
type fakeMac struct {
	answers map[string][]result
	asked   []string
	chowned map[string][2]int
	slept   time.Duration
	// reached is each path the account's reach was asked of, with run;
	// unreachable, when set, is the refusal for every one.
	reached     []reachAsk
	unreachable error
	// trusted is each folder asked whether it is root's alone; untrusted,
	// when set, is the refusal for every one.
	trusted   []string
	untrusted error
}

type reachAsk struct {
	path string
	run  bool
}

func newFakeMac(answers map[string][]result) *fakeMac {
	if answers == nil {
		answers = map[string][]result{}
	}
	return &fakeMac{answers: answers, chowned: map[string][2]int{}}
}

func (f *fakeMac) run(name string, args ...string) (result, error) {
	line := strings.Join(append([]string{path.Base(name)}, args...), " ")
	f.asked = append(f.asked, line)
	rs := f.answers[line]
	if len(rs) == 0 {
		return result{}, nil
	}
	if len(rs) > 1 {
		f.answers[line] = rs[1:]
	}
	return rs[0], nil
}

// chown writes down the open file given, by the name it was opened by.
func (f *fakeMac) chown(file *os.File, uid, gid int) error {
	f.chowned[filepath.Clean(file.Name())] = [2]int{uid, gid}
	return nil
}

func (f *fakeMac) trust(dir string) error {
	f.trusted = append(f.trusted, dir)
	return f.untrusted
}

func (f *fakeMac) sleep(d time.Duration) { f.slept += d }

func (f *fakeMac) reach(p string, _, _ int, run bool) error {
	f.reached = append(f.reached, reachAsk{p, run})
	return f.unreachable
}

// fakeService is a daemon on f, its plist and its log in folders of the
// test's own and its data directory another.
func fakeService(t *testing.T, f *fakeMac) *Service {
	t.Helper()
	dir := t.TempDir()
	s := New(Options{
		Program:   filepath.Join(dir, "mez.app", "Contents", "MacOS", "mez"),
		Arguments: []string{"-data-dir", filepath.Join(dir, "data")},
		DataDir:   filepath.Join(dir, "data"),
	})
	s.plist = filepath.Join(dir, "LaunchDaemons", Label+".plist")
	if err := os.Mkdir(filepath.Dir(s.plist), 0o755); err != nil {
		t.Fatal(err)
	}
	s.errorLog = filepath.Join(dir, "Logs", "mez", "launchd.log")
	s.mac = mac{run: f.run, chown: f.chown, sleep: f.sleep, reach: f.reach, trust: f.trust}
	return s
}

// bootstrapLine is the command that loads s's plist.
func bootstrapLine(s *Service) string {
	return "launchctl bootstrap system " + s.plist
}
