package dirlock

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"testing"
	"time"
)

var t0 = time.Date(2026, 11, 17, 16, 0, 0, 0, time.UTC)

func TestTakeHoldsAndSaysWho(t *testing.T) {
	dir := t.TempDir()
	first, err := Take(dir, Holder{Release: "v0.3.0", Service: ServiceWindows}, t0)
	if err != nil {
		t.Fatalf("Take: %v", err)
	}
	defer first.Release()
	if err := first.Serving("[::]:7777"); err != nil {
		t.Fatalf("Serving: %v", err)
	}

	// The record, as another reads it.
	raw, err := os.ReadFile(filepath.Join(dir, FileName))
	if err != nil {
		t.Fatal(err)
	}
	var rec Holder
	if err := json.Unmarshal(raw, &rec); err != nil {
		t.Fatalf("the record is not one: %v: %q", err, raw)
	}
	if rec.PID != os.Getpid() || rec.Release != "v0.3.0" || !rec.Started.Equal(t0) || rec.Address != "[::]:7777" || rec.Host == "" {
		t.Errorf("record = %+v", rec)
	}

	// A second, in this process as in another: the lock is the open
	// file's.
	_, err = Take(dir, Holder{Release: "v0.3.1"}, t0.Add(2*time.Hour))
	var held *HeldError
	if !errors.As(err, &held) || !errors.Is(err, ErrHeld) {
		t.Fatalf("second Take: %v, want a HeldError", err)
	}
	if held.Holder == nil || held.Holder.PID != os.Getpid() {
		t.Fatalf("holder = %+v, unread %v", held.Holder, held.Unread)
	}
	for _, want := range []string{
		"mez is already running on this data directory, " + dir,
		"process " + strconv.Itoa(os.Getpid()), "mez v0.3.0", "the Windows service", "started 2 hours ago", "serving on port 7777",
		"This one has not started, and nothing is changed",
		"Stop it first, with `mez service stop`, then start this again",
	} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("the words want %q:\n%s", want, err)
		}
	}

	// Let go, it is the next one's, and the record is cleared.
	if err := first.Release(); err != nil {
		t.Fatalf("Release: %v", err)
	}
	if err := first.Release(); err != nil {
		t.Errorf("a second Release: %v", err)
	}
	if raw, _ := os.ReadFile(filepath.Join(dir, FileName)); len(raw) != 0 {
		t.Errorf("a released lock still says %q", raw)
	}
	if first.Holds(dir) {
		t.Error("a released lock still holds its directory")
	}
	next, err := Take(dir, Holder{Command: "go-back"}, t0)
	if err != nil {
		t.Fatalf("Take after Release: %v", err)
	}
	if err := next.Release(); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir, FileName)); err != nil {
		t.Errorf("the lock's file is gone after a release (%v): it is never removed", err)
	}
}

func TestHolds(t *testing.T) {
	dir := t.TempDir()
	other := t.TempDir()
	if err := os.Mkdir(filepath.Join(dir, "sub"), 0o750); err != nil {
		t.Fatal(err)
	}
	l, err := Take(dir, Holder{}, t0)
	if err != nil {
		t.Fatal(err)
	}
	defer l.Release()

	tests := []struct {
		name string
		dir  string
		want bool
	}{
		{"the directory", dir, true},
		{"spelled another way", dir + string(os.PathSeparator) + "sub" + string(os.PathSeparator) + "..", true},
		{"another directory", other, false},
		{"one that is not there", filepath.Join(dir, "absent"), false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := l.Holds(tt.dir); got != tt.want {
				t.Errorf("Holds(%s) = %v, want %v", tt.dir, got, tt.want)
			}
		})
	}
	var none *Lock
	if none.Holds(dir) {
		t.Error("a nil lock holds a directory")
	}
}

func TestARecordThatCannotBeRead(t *testing.T) {
	tests := []struct {
		name   string
		record string
		want   string
	}{
		{"none yet", "", "it has not written who it is"},
		{"not a record", "{\"pid\": 12", "what it wrote is not a record"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			l, err := Take(dir, Holder{}, t0)
			if err != nil {
				t.Fatal(err)
			}
			defer l.Release()
			// Written over the holder's own record, as a reader between
			// its write and its cut, or a start a moment old, would see.
			if err := os.WriteFile(filepath.Join(dir, FileName), []byte(tt.record), 0o600); err != nil {
				t.Fatal(err)
			}
			_, err = Take(dir, Holder{}, t0)
			var held *HeldError
			if !errors.As(err, &held) || held.Holder != nil {
				t.Fatalf("Take: %v (holder %+v), want a HeldError naming nobody", err, held)
			}
			for _, want := range []string{"another mez holds this data directory", tt.want, "Stop the mez that is running on it, then start this again"} {
				if !strings.Contains(err.Error(), want) {
					t.Errorf("the words want %q:\n%s", want, err)
				}
			}
		})
	}
}

func TestTheWords(t *testing.T) {
	server := func(service, host, addr string) *Holder {
		return &Holder{PID: 4312, Host: host, Release: "v0.3.0", Service: service, Started: t0, Address: addr}
	}
	tests := []struct {
		name   string
		holder *Holder
		wanted string
		want   []string
		not    []string
	}{
		{
			name: "a server by hand, refusing a server", holder: server("", "till", "192.168.1.5:7777"),
			want: []string{"run by hand", "serving at 192.168.1.5:7777", "a kitchen screen on one misses the orders taken on the other",
				"Stop it first: Ctrl+C in the window it runs in, or, where it has none, end process 4312, then start this again", "(-data-dir, -listen-addr)"},
			not: []string{" on till"},
		},
		{
			name: "the systemd service, refusing go-back", holder: server(ServiceSystemd, "till", ""), wanted: "go-back",
			want: []string{"the systemd service", "`mez go-back` has not run, and nothing is changed", "Stop it first, with `sudo systemctl stop mez`, then run this again"},
			not:  []string{"This one has not started", "-listen-addr", "serving"},
		},
		{
			name: "a server on another computer", holder: server(ServiceWindows, "COUNTER-PC", ""),
			want: []string{"process 4312 on COUNTER-PC", "Stop it on COUNTER-PC first, then start this again"},
			not:  []string{"mez service stop"},
		},
		{
			name: "go-back, refusing a server", holder: &Holder{PID: 77, Host: "till", Release: "v0.3.0", Command: "go-back", Started: t0.Add(-30 * time.Second)},
			want: []string{"`mez go-back` is working on this data directory", "process 77, mez v0.3.0, started a moment ago.",
				"This one has not started, and nothing is changed. ", "Wait for it to finish, then start this again"},
			not: []string{"by hand", "kitchen screen"},
		},
		{
			name: "restore, refusing go-back", holder: &Holder{PID: 78, Command: "restore", Started: t0}, wanted: "go-back",
			want: []string{"`mez restore` is working", "Wait for it to finish, then run this again"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			e := &HeldError{Dir: "/var/lib/mez", Holder: tt.holder, Wanted: tt.wanted, Now: t0, host: "till"}
			words := e.Error()
			for _, want := range tt.want {
				if !strings.Contains(words, want) {
					t.Errorf("want %q in:\n%s", want, words)
				}
			}
			for _, not := range tt.not {
				if strings.Contains(words, not) {
					t.Errorf("do not want %q in:\n%s", not, words)
				}
			}
			if strings.ContainsRune(words, '\u2014') {
				t.Errorf("an em dash in:\n%s", words)
			}
		})
	}
}

func TestAgoAndServing(t *testing.T) {
	agos := []struct {
		d    time.Duration
		want string
	}{
		{0, "a moment ago"},
		{59 * time.Second, "a moment ago"},
		{time.Minute, "1 minute ago"},
		{59 * time.Minute, "59 minutes ago"},
		{time.Hour, "1 hour ago"},
		{47 * time.Hour, "47 hours ago"},
		{48 * time.Hour, "2 days ago"},
		{-time.Hour, "a moment ago"}, // a clock moved back
	}
	for _, tt := range agos {
		if got := ago(tt.d); got != tt.want {
			t.Errorf("ago(%s) = %q, want %q", tt.d, got, tt.want)
		}
	}
	addrs := []struct{ addr, want string }{
		{"[::]:7777", "serving on port 7777"},
		{"0.0.0.0:7777", "serving on port 7777"},
		{":7777", "serving on port 7777"},
		{"127.0.0.1:7778", "serving at 127.0.0.1:7778"},
		{"not an address", "serving at not an address"},
	}
	for _, tt := range addrs {
		if got := serving(tt.addr); got != tt.want {
			t.Errorf("serving(%q) = %q, want %q", tt.addr, got, tt.want)
		}
	}
}

// TestTheLockGoesWithAKilledProcess is the reason it is the operating
// system's lock and not a file that says a process: a holder killed
// outright leaves nothing to clear.
func TestTheLockGoesWithAKilledProcess(t *testing.T) {
	if os.Getenv("DIRLOCK_HOLD") != "" {
		return // the child, in holdAndWait
	}
	dir := t.TempDir()
	child := exec.Command(os.Args[0], "-test.run=^TestHoldAndWait$")
	child.Env = append(os.Environ(), "DIRLOCK_HOLD="+dir)
	out, err := child.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := child.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() { _ = child.Process.Kill(); _ = child.Wait() }()
	if line, err := bufio.NewReader(out).ReadString('\n'); err != nil || !strings.HasPrefix(line, "holding") {
		t.Fatalf("the child said %q (%v), want holding", line, err)
	}

	_, err = Take(dir, Holder{}, t0)
	var held *HeldError
	if !errors.As(err, &held) || held.Holder == nil || held.Holder.PID != child.Process.Pid {
		t.Fatalf("Take beside the child: %v (holder %+v), want the child, process %d", err, held, child.Process.Pid)
	}

	if err := child.Process.Kill(); err != nil {
		t.Fatal(err)
	}
	_ = child.Wait()
	// Windows lets go of a dead process's locks when it gets to them.
	deadline := time.Now().Add(5 * time.Second)
	for {
		l, err := Take(dir, Holder{}, t0)
		if err == nil {
			_ = l.Release()
			return
		}
		if !errors.Is(err, ErrHeld) || time.Now().After(deadline) {
			t.Fatalf("Take after the holder was killed: %v", err)
		}
		time.Sleep(50 * time.Millisecond)
	}
}

// TestHoldAndWait is the child of TestTheLockGoesWithAKilledProcess: it
// holds the directory it is given until it is killed.
func TestHoldAndWait(t *testing.T) {
	dir := os.Getenv("DIRLOCK_HOLD")
	if dir == "" {
		t.Skip("run by TestTheLockGoesWithAKilledProcess")
	}
	l, err := Take(dir, Holder{Release: "v0.3.0"}, time.Now())
	if err != nil {
		fmt.Println("refused:", err)
		os.Exit(1)
	}
	fmt.Println("holding")
	time.Sleep(time.Minute)
	_ = l.Release()
	os.Exit(0)
}

func TestALockThatIsNotAFile(t *testing.T) {
	dir := t.TempDir()
	if err := os.Mkdir(filepath.Join(dir, FileName), 0o750); err != nil {
		t.Fatal(err)
	}
	_, err := Take(dir, Holder{}, t0)
	if err == nil || errors.Is(err, ErrHeld) {
		t.Fatalf("Take with a directory at the lock's name: %v, want a refusal of its own", err)
	}
	if !strings.Contains(err.Error(), "Nothing is changed") {
		t.Errorf("the words do not say nothing is changed:\n%s", err)
	}
	if info, statErr := os.Stat(filepath.Join(dir, FileName)); statErr != nil || !info.IsDir() {
		t.Errorf("the directory in the way was changed: %v", statErr)
	}
}

// TestALinkIsNotFollowed: a link at the lock's name, put there by an
// account that writes in the data directory, is refused, and what it
// points at is left as it was, by root as by anyone.
func TestALinkIsNotFollowed(t *testing.T) {
	dir, elsewhere := t.TempDir(), t.TempDir()
	target := filepath.Join(elsewhere, "important")
	if err := os.WriteFile(target, []byte("not mez's"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(target, filepath.Join(dir, FileName)); err != nil {
		t.Skipf("no links here: %v", err)
	}
	l, err := Take(dir, Holder{}, t0)
	if l != nil {
		_ = l.Release()
	}
	if raw, _ := os.ReadFile(target); string(raw) != "not mez's" {
		t.Errorf("the file the link points at now says %q", raw)
	}
	if err == nil || !strings.Contains(err.Error(), "is a link") {
		t.Errorf("Take through a link: %v, want it refused as a link", err)
	}
}

// TestRootGivesTheLockToTheDirectorysOwner: a lock made by `sudo mez
// go-back` belongs to the data directory's owner, so that the service can
// open it next.
func TestRootGivesTheLockToTheDirectorysOwner(t *testing.T) {
	if runtime.GOOS == "windows" || os.Geteuid() != 0 {
		t.Skip("only root can give a file away")
	}
	dir := t.TempDir()
	const uid, gid = 4321, 4321
	if err := os.Chown(dir, uid, gid); err != nil {
		t.Fatal(err)
	}
	l, err := Take(dir, Holder{Command: "go-back"}, t0)
	if err != nil {
		t.Fatal(err)
	}
	defer l.Release()
	info, err := os.Stat(filepath.Join(dir, FileName))
	if err != nil {
		t.Fatal(err)
	}
	if got := ownerOf(info); got != [2]int{uid, gid} {
		t.Errorf("the lock belongs to %v, want the directory's owner %v", got, [2]int{uid, gid})
	}
}

func TestADiskThatCannotLock(t *testing.T) {
	err := lockError(filepath.Join("/mnt/share", FileName), noLocks)
	for _, want := range []string{"cannot lock a file", "move the data directory to one (-data-dir)"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("the words want %q:\n%s", want, err)
		}
	}
	if !errors.Is(err, noLocks) {
		t.Errorf("the words lose the system's error: %v", err)
	}
}

func TestTheContainerWords(t *testing.T) {
	e := &HeldError{Dir: "/data", Holder: &Holder{PID: 1, Host: "3f9a1c2b7d4e", Release: "v0.3.0", Service: ServiceContainer, Started: t0}, Wanted: "restore", Now: t0, host: "8b2e0d1c4a5f"}
	words := e.Error()
	for _, want := range []string{"process 1 in the container 3f9a1c2b7d4e", "Stop its container first, with `docker compose stop` where it was started, or `docker stop 3f9a1c2b7d4e` (`podman stop 3f9a1c2b7d4e` under Podman), then run this again"} {
		if !strings.Contains(words, want) {
			t.Errorf("want %q in:\n%s", want, words)
		}
	}
	for _, not := range []string{"on 3f9a1c2b7d4e", "run by hand"} {
		if strings.Contains(words, not) {
			t.Errorf("do not want %q in:\n%s", not, words)
		}
	}
}

// TestAHardLinkIsNotTaken: a second name for another file at the lock's
// name passes as a plain file of its own, and is that file: refused, and
// the file left as it was.
func TestAHardLinkIsNotTaken(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "not-mez")
	if err := os.WriteFile(target, []byte("not mez's"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Link(target, filepath.Join(dir, FileName)); err != nil {
		t.Skipf("no hard links here: %v", err)
	}
	l, err := Take(dir, Holder{}, t0)
	if l != nil {
		_ = l.Release()
	}
	if err == nil || !strings.Contains(err.Error(), "hard link") {
		t.Errorf("Take on a hard link: %v, want it refused as one", err)
	}
	if raw, _ := os.ReadFile(target); string(raw) != "not mez's" {
		t.Errorf("the file the hard link names now says %q", raw)
	}
}

// TestAddress (ES-7): where the server holding a directory serves, for
// `mez setup-link` to print the port it was given by flag, read without
// taking the lock, so asking never refuses a server starting just then.
func TestAddress(t *testing.T) {
	addressOf := func(t *testing.T, dir string) string {
		t.Helper()
		addr, err := Address(dir)
		if err != nil {
			t.Fatalf("Address: %v", err)
		}
		return addr
	}

	t.Run("no server has started here", func(t *testing.T) {
		if got := addressOf(t, t.TempDir()); got != "" {
			t.Errorf("Address = %q, want none", got)
		}
	})

	t.Run("a server serving, then stopped", func(t *testing.T) {
		dir := t.TempDir()
		l, err := Take(dir, Holder{Release: "v0.3.0"}, t0)
		if err != nil {
			t.Fatal(err)
		}
		defer l.Release()
		if got := addressOf(t, dir); got != "" {
			t.Errorf("before its port is bound: Address = %q, want none", got)
		}
		if err := l.Serving("[::]:8123"); err != nil {
			t.Fatal(err)
		}
		if got := addressOf(t, dir); got != "[::]:8123" {
			t.Errorf("serving: Address = %q, want [::]:8123", got)
		}
		// Asking did not take the lock: the server still holds it, and a
		// second start is still refused.
		if _, err := Take(dir, Holder{}, t0); !errors.Is(err, ErrHeld) {
			t.Errorf("a second start after asking: %v, want ErrHeld", err)
		}
		if err := l.Release(); err != nil {
			t.Fatal(err)
		}
		if got := addressOf(t, dir); got != "" {
			t.Errorf("stopped: Address = %q, want none", got)
		}
	})

	t.Run("a server killed outright left where it served", func(t *testing.T) {
		dir := t.TempDir()
		rec := `{"pid":4242,"started":"2026-11-17T16:00:00Z","address":"0.0.0.0:9000"}`
		if err := os.WriteFile(filepath.Join(dir, FileName), []byte(rec), 0o600); err != nil {
			t.Fatal(err)
		}
		if got := addressOf(t, dir); got != "0.0.0.0:9000" {
			t.Errorf("Address = %q, want the address it served at last", got)
		}
	})

	t.Run("a file that is not a record says nothing", func(t *testing.T) {
		dir := t.TempDir()
		if err := os.WriteFile(filepath.Join(dir, FileName), []byte(`{"pid":`), 0o600); err != nil {
			t.Fatal(err)
		}
		if got := addressOf(t, dir); got != "" {
			t.Errorf("Address = %q, want none", got)
		}
	})
}
