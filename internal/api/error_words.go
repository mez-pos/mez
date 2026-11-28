package api

import (
	"errors"
	"net/http"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/mez-pos/mez/internal/domain/order"
	svcorder "github.com/mez-pos/mez/internal/service/order"
)

// A refusal in a person's words (Phase 20 Task 51, EC-12). A refusal's
// error carries the chain of where it happened ("db: in transaction:
// projecting payment.tendered at seq 3: ..."), which is the log's, not the
// answer's: a till shows the message of a code it has no words of its own
// for, and a cashier read the server's insides there.

// vagueReasons are reasons whose own words are the server's jargon: where
// one is followed by its detail, the detail is what was wrong.
var vagueReasons = []error{order.ErrInvalidPayload, svcorder.ErrInvalidCommand}

// errorWords is what was wrong, as a sentence. The wrappers that only say
// where it happened are taken off: each whose words are a place, then the
// words of what it wraps (the database's transaction, the event being
// projected, a line being priced). What is left is the reason and the
// detail after it, as the domain wrote them; a vague reason gives way to its
// detail. Never empty.
func errorWords(err error) string {
	e := err
	for inner := wrapped(e); inner != nil; inner = wrapped(e) {
		e = inner
	}
	text := strings.TrimSpace(e.Error())
	for _, vague := range vagueReasons {
		if errors.Is(e, vague) {
			if rest, ok := strings.CutPrefix(text, vague.Error()); ok {
				text = strings.TrimSpace(strings.TrimPrefix(rest, ":"))
			}
		}
	}
	return sentence(text)
}

// wrapped is the error e only says where of, or nil where e's own words are
// the reason. A wrapper of one error whose text is a place, then the text of
// what it wraps; a wrapper of two whose text ends with the last's (the
// order that was to join another's bill, then why it could not, join.go's
// other); and errors joined after a refusal (a rollback that failed too,
// db's Tx), whose first is the refusal and the rest the log's.
func wrapped(e error) error {
	text := e.Error()
	switch w := e.(type) {
	case interface{ Unwrap() error }:
		if in := w.Unwrap(); in != nil && strings.HasSuffix(text, ": "+in.Error()) {
			return in
		}
	case interface{ Unwrap() []error }:
		errs := w.Unwrap()
		if len(errs) == 0 {
			return nil
		}
		if last := errs[len(errs)-1]; strings.HasSuffix(text, ": "+last.Error()) {
			return last
		}
		if strings.HasPrefix(text, errs[0].Error()+"\n") {
			return errs[0]
		}
	}
	return nil
}

// refused logs a refusal whole, the chain of where it happened with it, for
// whoever reads the log after a cashier asks what went wrong. It is not an
// error of the server's: Info.
func (s *Server) refused(r *http.Request, code ErrorCode, err error) {
	s.log.Info("refused", "request_id", RequestID(r.Context()), "method", r.Method, "path", s.loggedPath(r), "code", code, "error", err)
}

// sentence starts text with a capital and ends it with a full stop, or says
// that nothing more is known.
func sentence(text string) string {
	if text == "" {
		return "That cannot be done to this order."
	}
	first, size := utf8.DecodeRuneInString(text)
	text = string(unicode.ToUpper(first)) + text[size:]
	text = strings.TrimRight(text, ":; ")
	if last, _ := utf8.DecodeLastRuneInString(text); !strings.ContainsRune(".!?…", last) {
		text += "."
	}
	return text
}
