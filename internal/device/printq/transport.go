package printq

import (
	"context"

	"github.com/mez-pos/mez/internal/device/escpos"
)

// Transport sends a job's bytes to a printer at address, whose meaning is
// the transport's: "host:port" for TCP, a Windows printer name for the
// spooler. An error wrapping printjob.ErrPermanent is not retried.
type Transport interface {
	Send(ctx context.Context, address string, data []byte) error
}

// TransportFunc adapts a function to a Transport.
type TransportFunc func(ctx context.Context, address string, data []byte) error

// Send implements Transport.
func (f TransportFunc) Send(ctx context.Context, address string, data []byte) error {
	return f(ctx, address, data)
}

// Prober is a transport that can ask whether a printer answers without
// printing anything: the queue asks a printer that did not answer a send,
// and tries its jobs as soon as it does (EK-7, ADR-590). The spooler cannot,
// so a USB printer's jobs keep their backoff.
type Prober interface {
	Probe(ctx context.Context, address string) error
}

// The transports, by the value printers.transport stores.
const (
	TCP     = "tcp"
	Windows = "windows"
)

// tcp is the raw port 9100: it sends, and it can ask.
type tcp struct{}

func (tcp) Send(ctx context.Context, address string, data []byte) error {
	return escpos.Send(ctx, address, data)
}

func (tcp) Probe(ctx context.Context, address string) error { return escpos.Probe(ctx, address) }

// DefaultTransports are TCP 9100, the primary, and the Windows RAW spooler,
// the fallback for a USB printer. The spooler is in every build so a job
// for it fails the same way everywhere; off Windows it fails permanently.
func DefaultTransports() map[string]Transport {
	return map[string]Transport{
		TCP:     tcp{},
		Windows: TransportFunc(sendSpooler),
	}
}
