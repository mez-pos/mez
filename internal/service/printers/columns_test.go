package printers

import (
	"bytes"
	"context"
	"errors"
	"testing"

	"github.com/mez-pos/mez/internal/device/escpos"
	"github.com/mez-pos/mez/internal/device/printq"
	"github.com/mez-pos/mez/internal/domain/printjob"
)

// TestALineOf42 (Phase 19 Task 15b2): an 80mm printer saved at 42
// characters keeps them, its jobs are laid out for them, and its test page
// rules 42 columns; one saved without a width takes its paper's usual, and
// an edit can move it between 48 and 42.
func TestALineOf42(t *testing.T) {
	s, d, q := newService(t)
	ctx := context.Background()
	counter, err := s.Create(ctx, 1, Settings{Name: "Counter", Transport: Network, Address: "10.0.0.5", PaperMM: 80, Columns: 42})
	if err != nil {
		t.Fatal(err)
	}
	bar, err := s.Create(ctx, 1, Settings{Name: "Bar", Transport: Network, Address: "10.0.0.6", PaperMM: 58})
	if err != nil {
		t.Fatal(err)
	}
	if err := s.SetReceipt(ctx, 1, counter); err != nil {
		t.Fatal(err)
	}
	columnsOf := func() map[int64]int64 {
		t.Helper()
		o, err := s.List(ctx, 1)
		if err != nil {
			t.Fatal(err)
		}
		out := map[int64]int64{}
		for _, p := range o.Printers {
			out[p.ID] = p.LineColumns
		}
		return out
	}
	if got := columnsOf(); got[counter] != 42 || got[bar] != 32 {
		t.Fatalf("columns %v, want the counter at 42 and the bar at its 58mm's 32", got)
	}

	r, err := printq.RouteFor(ctx, d.Queries(), 1, printjob.Receipt, "")
	if err != nil {
		t.Fatal(err)
	}
	if r.PrinterID != counter || r.Paper() != escpos.Paper80x42 {
		t.Errorf("the receipt route %+v lays out at %+v, want the counter at 42", r, r.Paper())
	}

	if _, err := s.TestPage(ctx, 1, counter); err != nil {
		t.Fatal(err)
	}
	page := q.jobs[len(q.jobs)-1].Payload
	if !bytes.Contains(page, []byte("42 columns")) || !bytes.Contains(page, []byte("123456789012345678901234567890123456789012\n")) {
		t.Errorf("the test page does not rule 42 columns:\n%s", page)
	}

	if err := s.Update(ctx, 1, counter, Settings{Name: "Counter", Transport: Network, Address: "10.0.0.5", PaperMM: 80, Columns: 48}); err != nil {
		t.Fatal(err)
	}
	if got := columnsOf(); got[counter] != 48 {
		t.Errorf("after the edit the counter is at %d, want 48", got[counter])
	}
}

// TestAnEditThatLeavesTheLineOut (the review's): settings with no columns,
// from a screen from before them or the setup wizard, keep an 80mm
// printer's 42 while its paper stays 80mm, and take the new paper's usual
// when it changes. A line no printer has is refused, a negative one too.
func TestAnEditThatLeavesTheLineOut(t *testing.T) {
	s, _, _ := newService(t)
	ctx := context.Background()
	id, err := s.Create(ctx, 1, Settings{Name: "Counter", Transport: Network, Address: "10.0.0.5", PaperMM: 80, Columns: 42})
	if err != nil {
		t.Fatal(err)
	}
	lineOf := func() int64 {
		t.Helper()
		o, err := s.List(ctx, 1)
		if err != nil {
			t.Fatal(err)
		}
		return o.Printers[0].LineColumns
	}
	if err := s.Update(ctx, 1, id, Settings{Name: "Front", Transport: Network, Address: "10.0.0.5", PaperMM: 80}); err != nil {
		t.Fatal(err)
	}
	if got := lineOf(); got != 42 {
		t.Errorf("renamed with no line given, it is at %d, want its 42", got)
	}
	if err := s.Update(ctx, 1, id, Settings{Name: "Front", Transport: Network, Address: "10.0.0.5", PaperMM: 58}); err != nil {
		t.Fatal(err)
	}
	if got := lineOf(); got != 32 {
		t.Errorf("moved to 58mm with no line given, it is at %d, want 32", got)
	}
	if err := s.Update(ctx, 1, id, Settings{Name: "Front", Transport: Network, Address: "10.0.0.5", PaperMM: 80}); err != nil {
		t.Fatal(err)
	}
	if got := lineOf(); got != 48 {
		t.Errorf("back to 80mm with no line given, it is at %d, want 48", got)
	}
	var inv *Invalid
	if err := s.Update(ctx, 1, id, Settings{Name: "Front", Transport: Network, Address: "10.0.0.5", PaperMM: 80, Columns: -42}); !errors.As(err, &inv) || inv.Field != "columns" {
		t.Errorf("a negative line: %v", err)
	}
}
