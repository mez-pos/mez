package api

import (
	"bytes"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/mez-pos/mez/internal/domain/order"
	svcorder "github.com/mez-pos/mez/internal/service/order"
)

// inTransaction wraps an error as the database's transaction does.
func inTransaction(err error) error { return fmt.Errorf("db: in transaction: %w", err) }

// TestARefusalIsSaidInAPersonsWords (Phase 20 Task 51, EC-12): what a
// refusal answers is what was wrong, as a sentence, never the chain of
// where it happened: the database's transaction, the event being
// projected, its seq. A refusal's own detail after its reason stays; a
// reason that is the server's jargon gives way to the detail it carries.
func TestARefusalIsSaidInAPersonsWords(t *testing.T) {
	for _, tt := range []struct {
		name string
		err  error
		want string
	}{
		{"the audit's own: a tender in dollars",
			inTransaction(&order.ProjectionError{Seq: 3, Type: "payment.tendered", Err: fmt.Errorf("%w: tender is in %q, the order is in %q", order.ErrInvalidPayload, "USD", "INR")}),
			`Tender is in "USD", the order is in "INR".`},
		{"a reason with its detail",
			inTransaction(fmt.Errorf("%w: line 3 has 2 left to credit, asked for 3", order.ErrOverCredit)),
			"Credit exceeds what is left to credit: line 3 has 2 left to credit, asked for 3."},
		{"a reason alone",
			inTransaction(order.ErrNotInvoiced),
			"The bill has no invoice to credit."},
		{"where in the domain it was, too",
			inTransaction(&order.ProjectionError{Seq: 9, Type: "line.added", Err: fmt.Errorf("pricing line 9: %w", order.ErrLineBelowZero)}),
			"The choices take the line below zero."},
		{"a sentence that ends already",
			inTransaction(fmt.Errorf("%w: a void needs a reason.", svcorder.ErrInvalidCommand)),
			"A void needs a reason."},
		{"jargon with nothing after it",
			inTransaction(order.ErrInvalidPayload),
			"That cannot be done to this order."},
		// The order that was to join another's bill is named by a second
		// reason in front (join.go's other): the refusal is what it wraps.
		{"the order that was to join",
			inTransaction(fmt.Errorf("%w: %w", svcorder.ErrOtherOrder, &order.ProjectionError{Seq: 5, Type: "line.added", Err: order.ErrOrderClosed})),
			"Order is closed."},
		// A rollback that failed after the refusal is joined to it: the
		// refusal is the person's, the rollback the log's.
		{"a rollback that failed too",
			errors.Join(inTransaction(fmt.Errorf("%w: need a reason", svcorder.ErrInvalidCommand)), errors.New("db: rolling back: disk I/O error")),
			"Need a reason."},
		{"a reason that ends in a colon",
			inTransaction(errors.New("the note says:")),
			"The note says."},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if got := errorWords(tt.err); got != tt.want {
				t.Errorf("errorWords = %q, want %q", got, tt.want)
			}
		})
	}
	if got := errorWords(errors.New("")); got != "That cannot be done to this order." {
		t.Errorf("no words at all: %q", got)
	}
}

// TestPayingInDollarsIsRefusedInWords: the audit's request, through the
// till's route: 422 invalid_payload, and nothing of the server's insides.
func TestPayingInDollarsIsRefusedInWords(t *testing.T) {
	r := newRegister(t)
	id := r.openOrder(t)
	path := "/api/v1/orders/" + id
	r.ok(t, http.MethodPost, path+"/lines",
		`{"item_id":1,"name":"Masala dosa","qty":1,"unit_price":{"minor":12000,"currency":"INR"},"station":"kitchen","tax_rate":500,"hsn":"996331"}`)
	status, _, apiErr := r.call(t, http.MethodPost, path+"/payments", `{"method":"card","amount":{"minor":12060,"currency":"USD"}}`)
	if status != http.StatusUnprocessableEntity || apiErr.Code != CodeInvalidPayload {
		t.Fatalf("%d %s, want 422 %s", status, apiErr.Code, CodeInvalidPayload)
	}
	for _, inside := range []string{"db:", "in transaction", "projecting", "seq", "payload"} {
		if strings.Contains(apiErr.Message, inside) {
			t.Errorf("the message %q carries %q", apiErr.Message, inside)
		}
	}
	if !strings.Contains(apiErr.Message, `"USD"`) || !strings.HasSuffix(apiErr.Message, ".") {
		t.Errorf("the message %q does not say what was wrong, as a sentence", apiErr.Message)
	}
}

// TestARefusalsChainGoesToTheLog: what the answer leaves out is the log's,
// at Info, with the code and the request: whoever reads the log after a
// cashier asks what went wrong finds where it happened.
func TestARefusalsChainGoesToTheLog(t *testing.T) {
	var buf bytes.Buffer
	s := &Server{log: slog.New(slog.NewTextHandler(&buf, &slog.HandlerOptions{Level: slog.LevelDebug}))}
	r := httptest.NewRequest(http.MethodPost, "/api/v1/orders/ord_TEST0001/payments", nil)
	w := httptest.NewRecorder()
	s.writeOrderError(w, r, inTransaction(&order.ProjectionError{Seq: 3, Type: "payment.tendered", Err: fmt.Errorf("%w: tender is in %q, the order is in %q", order.ErrInvalidPayload, "USD", "INR")}))
	if w.Code != http.StatusUnprocessableEntity || strings.Contains(w.Body.String(), "seq 3") {
		t.Errorf("answer %d %s", w.Code, w.Body)
	}
	for _, want := range []string{"level=INFO", "msg=refused", "code=invalid_payload", "projecting payment.tendered at seq 3", "path=/api/v1/orders/ord_TEST0001/payments"} {
		if !strings.Contains(buf.String(), want) {
			t.Errorf("the log has no %q: %s", want, buf.String())
		}
	}
}
