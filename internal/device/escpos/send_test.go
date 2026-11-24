package escpos

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net"
	"testing"
	"time"
)

// TestSend delivers a stream to a listener standing in for a printer, and
// fails cleanly when nothing is listening.
func TestSend(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	got := make(chan []byte, 1)
	go func() {
		conn, err := ln.Accept()
		if err != nil {
			got <- nil
			return
		}
		defer conn.Close()
		data, _ := io.ReadAll(conn)
		got <- data
	}()

	want, _ := TestPage(Paper80, time.Now(), "", DrawerOnFlag)
	if err := Send(context.Background(), ln.Addr().String(), want); err != nil {
		t.Fatalf("Send: %v", err)
	}
	select {
	case data := <-got:
		if !bytes.Equal(data, want) {
			t.Errorf("printer got %d bytes, want %d", len(data), len(want))
		}
	case <-time.After(5 * time.Second):
		t.Fatal("the printer never got the bytes")
	}

	// A port nobody listens on: the listener is closed and its port freed.
	addr := ln.Addr().String()
	ln.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	if err := Send(ctx, addr, want); err == nil {
		t.Error("Send to a closed port succeeded")
	}
}

// TestProbe: a printer that listens answers, and is sent nothing; one that
// does not refuses the dial, which the queue reads as not answering
// (ADR-590).
func TestProbe(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	got := make(chan int, 1)
	go func() {
		conn, err := ln.Accept()
		if err != nil {
			got <- -1
			return
		}
		defer conn.Close()
		data, _ := io.ReadAll(conn)
		got <- len(data)
	}()
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	if err := Probe(ctx, ln.Addr().String()); err != nil {
		t.Fatalf("Probe of a printer that listens: %v", err)
	}
	select {
	case n := <-got:
		if n != 0 {
			t.Errorf("asking sent the printer %d bytes", n)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("the printer was never asked")
	}

	addr := ln.Addr().String()
	ln.Close()
	var op *net.OpError
	if err := Probe(ctx, addr); !errors.As(err, &op) || op.Op != "dial" {
		t.Errorf("Probe of a closed port = %v, want a dial error", err)
	}
}

func TestWithPort(t *testing.T) {
	tests := map[string]string{
		"192.168.1.50":      "192.168.1.50:9100",
		"192.168.1.50:9101": "192.168.1.50:9101",
		" printer.local ":   "printer.local:9100",
		"fe80::1":           "[fe80::1]:9100",
		"[fe80::1]:9100":    "[fe80::1]:9100",
	}
	for in, want := range tests {
		if got := withPort(in); got != want {
			t.Errorf("withPort(%q) = %q, want %q", in, got, want)
		}
	}
}
