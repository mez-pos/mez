package firstrun

import (
	"context"
	"crypto/sha256"
	"crypto/subtle"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/mez-pos/mez/internal/auth"
	"github.com/mez-pos/mez/internal/db/gen"
)

// A lost answer to Create given again (SET-27, ADR-520), after a restart too
// (SET-41, ADR-729). When mez stops inside Create, after the venue is
// written and before its answer reaches the wizard's tab, the tab's Try
// again holds the setup token Create spent and an attempt nobody else has.
// First run keeps a hash of each with the venue, in the same transaction,
// so the tab is answered as it was: the venue, its owner and the device it
// named, for which the caller makes a fresh code. Never the token, the
// attempt or a code: a hash cannot be presented.

// Proof is what the wizard's tab that asked for Create holds: the setup
// token it sent, which Create spends, and its attempt, a random name the tab
// gives its Create and keeps across its tries. With either missing nothing
// is kept, and nothing is answered.
type Proof struct {
	Token   string
	Attempt string
}

// MinAttempt is the shortest attempt kept or answered: the wizard's are 32
// hex characters, and one a caller could guess would make its holder's
// answer one too.
const MinAttempt = 32

// KeepFor is how long an answer is kept at most. Until a device first pairs
// with the venue, which ends what it is for, or this long after Create: a
// restart, and an owner noticing one, are well inside a day.
const KeepFor = 24 * time.Hour

// usable reports whether p names a tab's Create at all.
func (p Proof) usable() bool {
	return p.Token != "" && len(p.Attempt) >= MinAttempt
}

// Again is the venue a Proof's Create made, and the device its tab named.
type Again struct {
	VenueID       int64
	VenuePublicID string
	OwnerID       int64
	OwnerPublicID string
	DeviceName    string
	DeviceKind    auth.DeviceKind
}

// digest is a secret as it is kept: SHA-256, in hex.
func digest(secret string) string {
	sum := sha256.Sum256([]byte(secret))
	return hex.EncodeToString(sum[:])
}

// keep writes a's answer with the venue, in Run's transaction, so the two
// exist together or not at all. Check has passed the device's name and kind,
// so nothing here can refuse it and take the venue down with it.
func keep(ctx context.Context, q *gen.Queries, venueID, ownerID int64, a Answers, now time.Time) error {
	if !a.Proof.usable() {
		return nil
	}
	err := q.KeepSetupAnswer(ctx, gen.KeepSetupAnswerParams{
		VenueID: venueID, OwnerID: ownerID,
		TokenHash: digest(a.Proof.Token), AttemptHash: digest(a.Proof.Attempt),
		DeviceName: strings.TrimSpace(a.DeviceName), DeviceKind: string(a.DeviceKind),
		CreatedAt: now, ExpiresAt: now.Add(KeepFor),
	})
	if err != nil {
		return fmt.Errorf("firstrun: keeping the answer: %w", err)
	}
	return nil
}

// Again is the venue p's Create made, if it was p's and its answer is still
// kept: no device has paired with the venue since, and its day is not over.
// An answer found past either is removed, as nothing of it is kept longer
// than it is used; the first pairing removes it too (Redeem). Where an
// answer is kept, both hashes are compared, in constant time; where none
// is, nothing is.
//
// The caller makes the code after this read, in a write of its own, so a
// pairing between the two gives this tab a code for a venue just paired:
// it holds the proof, and the code pairs one more device, as `mez pair`'s
// would.
func (s *Service) Again(ctx context.Context, p Proof) (Again, bool, error) {
	if !p.usable() {
		return Again{}, false, nil
	}
	row, err := s.db.Queries().SetupAnswer(ctx)
	if errors.Is(err, sql.ErrNoRows) {
		return Again{}, false, nil
	}
	if err != nil {
		return Again{}, false, fmt.Errorf("firstrun: reading the kept answer: %w", err)
	}
	if row.Paired != 0 || !s.clock.Now().UTC().Before(row.ExpiresAt) {
		err := s.db.WriteTx(ctx, func(q *gen.Queries) error { return q.ForgetSetupAnswer(ctx, row.VenueID) })
		if err != nil {
			return Again{}, false, fmt.Errorf("firstrun: removing an answer past its use: %w", err)
		}
		return Again{}, false, nil
	}
	same := subtle.ConstantTimeCompare([]byte(row.TokenHash), []byte(digest(p.Token))) &
		subtle.ConstantTimeCompare([]byte(row.AttemptHash), []byte(digest(p.Attempt)))
	if same != 1 {
		return Again{}, false, nil
	}
	return Again{
		VenueID: row.VenueID, VenuePublicID: row.VenuePublicID, OwnerID: row.OwnerID, OwnerPublicID: row.OwnerPublicID,
		DeviceName: row.DeviceName, DeviceKind: auth.DeviceKind(row.DeviceKind),
	}, true, nil
}
