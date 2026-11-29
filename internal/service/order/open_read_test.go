package order

import (
	"context"
	"database/sql"
	"strings"
	"testing"

	"github.com/mez-pos/mez/internal/db/gen"
	"github.com/mez-pos/mez/internal/domain/order"
)

// closesAfterTheList is a read that, once the open orders are listed and
// before the first of them is read, lets a bill close on the writer: the
// moment the crash run's four sellers found twice (EC-18).
type closesAfterTheList struct {
	gen.DBTX
	listed bool
	close  func()
}

func (c *closesAfterTheList) before() {
	if c.listed && c.close != nil {
		closeBill := c.close
		c.close = nil
		closeBill()
	}
}

func (c *closesAfterTheList) QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error) {
	c.before()
	rows, err := c.DBTX.QueryContext(ctx, query, args...)
	if strings.Contains(query, "name: UnclosedOrdersForVenue ") {
		c.listed = true
	}
	return rows, err
}

func (c *closesAfterTheList) QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row {
	c.before()
	return c.DBTX.QueryRowContext(ctx, query, args...)
}

// TestTheOpenOrdersAreReadAtOneMoment (ADR-700): a bill that closes after
// the open orders are listed and before they are read comes back as it
// stood when the list was made, open, and not as closed in a list of the
// open; the next read leaves it out.
func TestTheOpenOrdersAreReadAtOneMoment(t *testing.T) {
	s, d, _ := newService(t)
	ctx := context.Background()
	m := must(t)
	staying := open(t, s)
	leaving := m(s.Open(ctx, cashier(""), OpenOrder{Channel: order.ChannelCounter, TableID: 3, Covers: 2}))
	due := m(s.AddLine(ctx, cashier(""), leaving.OrderID, coffee(1))).State.Totals.BalanceDue
	closeBill := func() {
		paid := m(s.TenderPayment(ctx, cashier(""), leaving.OrderID, TenderPayment{Method: order.PaymentCash, Amount: due}))
		if paid.State.Status != order.StatusClosed {
			m(s.Close(ctx, cashier(""), leaving.OrderID))
		}
	}

	tx, err := d.Reader().BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback() }()
	read := &closesAfterTheList{DBTX: tx, close: closeBill}
	got, err := s.OpenOrdersIn(ctx, gen.New(read), 1)
	if err != nil {
		t.Fatal(err)
	}
	if read.close != nil {
		t.Fatal("the bill was not closed between the list and the reads")
	}
	if len(got.Orders) != 2 {
		t.Fatalf("listed %d open orders, want the 2 open when the list was made", len(got.Orders))
	}
	for _, o := range got.Orders {
		if o.State.Status == order.StatusClosed {
			t.Errorf("%s is listed open and read closed", o.PublicID)
		}
	}

	again, err := s.OpenOrders(ctx, 1)
	if err != nil {
		t.Fatal(err)
	}
	if len(again.Orders) != 1 || again.Orders[0].OrderID != staying.OrderID {
		t.Errorf("read again: %+v, want only %s", again.Orders, staying.PublicID)
	}
}
