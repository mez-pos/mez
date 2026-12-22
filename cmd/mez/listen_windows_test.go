//go:build windows

package main

import (
	"context"
	"log/slog"
	"net"
	"os"
	"testing"
	"time"

	"golang.org/x/sys/windows"
)

// kept reads whether a listener's socket keeps its port to itself.
func kept(t *testing.T, l net.Listener) bool {
	t.Helper()
	raw, err := l.(*net.TCPListener).SyscallConn()
	if err != nil {
		t.Fatal(err)
	}
	var value int
	var opErr error
	if err := raw.Control(func(fd uintptr) {
		value, opErr = windows.GetsockoptInt(windows.Handle(fd), windows.SOL_SOCKET, soExclusiveAddrUse)
	}); err != nil || opErr != nil {
		t.Fatal(err, opErr)
	}
	return value != 0
}

// TestThePortIsThisProgramsAlone: the server's listener keeps its port to
// itself (ADR-746), which a plain listener on Windows does not.
func TestThePortIsThisProgramsAlone(t *testing.T) {
	plain, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer plain.Close() //nolint:errcheck // a test's
	if kept(t, plain) {
		t.Fatal("a plain listener keeps its port already: the test reads the wrong thing")
	}
	log := slog.New(slog.NewTextHandler(discardWriter{}, nil))
	ours, err := bindPatiently(context.Background(), log, "127.0.0.1:0", time.Second, time.Second, 0)
	if err != nil {
		t.Fatal(err)
	}
	defer ours.Close() //nolint:errcheck // a test's
	if !kept(t, ours) {
		t.Error("the server's listener shares its port")
	}
}

// TestNobodyTakesLocalhostUnderTheServer is what keeping the port is for: a
// server on every address, and a second program binding the same port at
// 127.0.0.1 and ::1, which Windows gives a plain listener's and then sends
// the till at localhost to. Run with MEZ_TEST_EVERY_ADDRESS=1: listening on
// every address makes Windows Firewall ask about the test's binary, so it
// is not run by default.
func TestNobodyTakesLocalhostUnderTheServer(t *testing.T) {
	if os.Getenv("MEZ_TEST_EVERY_ADDRESS") == "" {
		t.Skip("set MEZ_TEST_EVERY_ADDRESS=1 to listen on every address")
	}
	second := func(l net.Listener) (taken []string) {
		_, port, err := net.SplitHostPort(l.Addr().String())
		if err != nil {
			t.Fatal(err)
		}
		for _, host := range []string{"127.0.0.1", "::1"} {
			if got, err := net.Listen("tcp", net.JoinHostPort(host, port)); err == nil {
				taken = append(taken, host)
				_ = got.Close()
			} else if !portTaken(err) {
				t.Errorf("a second program at %s: %v, want the port taken", host, err)
			}
		}
		return taken
	}

	plain, err := net.Listen("tcp", ":0")
	if err != nil {
		t.Fatal(err)
	}
	if len(second(plain)) == 0 {
		t.Log("this Windows refuses a second program under a plain listener too")
	}
	_ = plain.Close()

	log := slog.New(slog.NewTextHandler(discardWriter{}, nil))
	ours, err := bindPatiently(context.Background(), log, ":0", time.Second, time.Second, 0)
	if err != nil {
		t.Fatal(err)
	}
	defer ours.Close() //nolint:errcheck // a test's
	if taken := second(ours); len(taken) > 0 {
		t.Errorf("a second program took the server's port at %v", taken)
	}
}

// TestAKeptPortIsBoundAgainAtOnce: a server stopping to start again, after
// a restore or a venue brought back, closes its connections and binds its
// port again while a till has not yet closed its own end of one. Every
// time, and within a second: the wait (portPatience) is a margin this does
// not need here, on one computer.
func TestAKeptPortIsBoundAgainAtOnce(t *testing.T) {
	log := slog.New(slog.NewTextHandler(discardWriter{}, nil))
	l, err := bindPatiently(context.Background(), log, "127.0.0.1:0", time.Second, time.Second, 0)
	if err != nil {
		t.Fatal(err)
	}
	addr := l.Addr().String()
	for i := range 40 {
		accepted := make(chan net.Conn, 1)
		go func() {
			c, _ := l.Accept()
			accepted <- c
		}()
		till, err := net.Dial("tcp", addr)
		if err != nil {
			t.Fatalf("start %d: %v", i, err)
		}
		served := <-accepted
		_ = l.Close()
		if served != nil {
			_ = served.Close()
		}
		start := time.Now()
		l, err = bindPatiently(context.Background(), log, addr, time.Second, time.Second, portPatience)
		_ = till.Close()
		if err != nil {
			t.Fatalf("start %d: the port was not bound again: %v", i, err)
		}
		if waited := time.Since(start); waited > time.Second {
			t.Errorf("start %d: bound again after %s", i, waited)
		}
	}
	_ = l.Close()
}
