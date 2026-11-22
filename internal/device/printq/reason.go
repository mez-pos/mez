package printq

import (
	"errors"
	"fmt"
	"net"

	"github.com/mez-pos/mez/internal/domain/printjob"
)

// Unreachable is the reason a job is kept with when its printer did not
// take the bytes. It is all the queue screen and the printers list say about
// such a send: what the transport said, such as a dial error naming an
// address and how the network answered it, reads as the result of a scan of
// the venue's network, so it goes to the server's log only (ADR-259).
const Unreachable = "Could not reach the printer"

// shownError is a failed send whose own text is fit for the queue screen:
// one the queue or a transport wrote itself, naming nothing the network said.
type shownError struct{ err error }

func (e *shownError) Error() string { return e.err.Error() }
func (e *shownError) Unwrap() error { return e.err }

// shown marks err as fit for the queue screen as it is.
func shown(err error) error { return &shownError{err} }

// Reason is what a job is kept with, for the screens, after a send failed
// with err: the text of an error marked shown, or Unreachable.
func Reason(err error) string {
	var s *shownError
	if errors.As(err, &s) {
		return s.Error()
	}
	return Unreachable
}

// notAnswered is whether a send failed before any bytes went: the printer
// did not take the connection (off, unplugged, a wrong address). Only such
// a printer is asked whether it answers now (ADR-590); one that took the
// connection and failed after (paper out, a reset mid-job) answered, and
// asking it again says nothing new.
func notAnswered(err error) bool {
	var op *net.OpError
	return errors.As(err, &op) && op.Op == "dial"
}

// RetiredReason is what a job is kept with, dead, when its printer has been
// retired. A retry of it takes the printer set up for it now (ADR-508), so it
// does not say a retry will fail, as printjob.ErrPermanent's own words do.
func RetiredReason(printer string) string {
	return fmt.Sprintf("printer %q has been retired", printer)
}

// permanent is a failure no further try of the same send mends, in words of
// its own: printjob.After reads it as ErrPermanent.
type permanent struct{ msg string }

func (e permanent) Error() string { return e.msg }
func (e permanent) Unwrap() error { return printjob.ErrPermanent }
