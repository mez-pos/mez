package firstrun

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/mez-pos/mez/internal/auth"
	"github.com/mez-pos/mez/internal/db"
	"github.com/mez-pos/mez/internal/db/gen"
)

// proof is a wizard's tab: the token it sent and its own attempt, 32
// characters as the wizard's are.
var proof = Proof{Token: "6f1c0b9e2d7a4c58a3e1f09b7d2c6e4a", Attempt: "0f9e8d7c6b5a49382716a5b4c3d2e1f0"}

// withProof are the answers as the wizard's tab sends them.
func withProof(p Proof) Answers {
	a := answers()
	a.Proof = p
	return a
}

// kept is every column of the kept answers, as text, one row a line.
func kept(t *testing.T, d *db.DB) []string {
	t.Helper()
	rows, err := d.Reader().QueryContext(context.Background(),
		`SELECT venue_id || '|' || owner_id || '|' || token_hash || '|' || attempt_hash || '|' || device_name || '|' || device_kind || '|' || created_at || '|' || expires_at FROM setup_answers`)
	if err != nil {
		t.Fatalf("reading setup_answers: %v", err)
	}
	defer func() { _ = rows.Close() }()
	var out []string
	for rows.Next() {
		var line string
		if err := rows.Scan(&line); err != nil {
			t.Fatal(err)
		}
		out = append(out, line)
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	return out
}

// TestRunKeepsTheAnswerWithTheVenue: a Create from the wizard's tab keeps
// its answer in the venue's own transaction, as hashes: nothing in the row
// is the token, the attempt or the code, which could be presented.
func TestRunKeepsTheAnswerWithTheVenue(t *testing.T) {
	d := emptyDB(t)
	s, _ := service(t, d)
	res, err := s.Run(context.Background(), withProof(proof))
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	rows := kept(t, d)
	if len(rows) != 1 {
		t.Fatalf("%d kept answers, want 1: %v", len(rows), rows)
	}
	row := rows[0]
	for _, secret := range []string{proof.Token, proof.Attempt, res.Code.Code, strings.ReplaceAll(res.Code.Code, "-", "")} {
		if strings.Contains(row, secret) {
			t.Errorf("the kept answer carries %q: %s", secret, row)
		}
	}
	cols := strings.Split(row, "|")
	if cols[2] != digest(proof.Token) || cols[3] != digest(proof.Attempt) || cols[4] != "Counter 1" || cols[5] != string(auth.KindTerminal) {
		t.Errorf("kept %v, want the two hashes and the device named", cols)
	}
	if want := at.Add(KeepFor).Format("2006-01-02 15:04:05"); !strings.HasPrefix(cols[7], want) {
		t.Errorf("kept until %s, want %s", cols[7], want)
	}
}

// TestRunKeepsNoAnswerItHasNoProofOf: `mez setup`, a server that asks for
// no token, and a tab with no attempt or a short one keep nothing.
func TestRunKeepsNoAnswerItHasNoProofOf(t *testing.T) {
	for name, p := range map[string]Proof{
		"no proof (mez setup)": {},
		"no token":             {Attempt: proof.Attempt},
		"no attempt":           {Token: proof.Token},
		"a short attempt":      {Token: proof.Token, Attempt: proof.Attempt[:MinAttempt-1]},
	} {
		t.Run(name, func(t *testing.T) {
			d := emptyDB(t)
			s, _ := service(t, d)
			if _, err := s.Run(context.Background(), withProof(p)); err != nil {
				t.Fatalf("Run: %v", err)
			}
			if rows := kept(t, d); len(rows) != 0 {
				t.Errorf("kept %v", rows)
			}
		})
	}
}

// TestAFailedRunKeepsNoAnswer: the answer and the venue are one write.
func TestAFailedRunKeepsNoAnswer(t *testing.T) {
	d := emptyDB(t)
	s, _ := service(t, d)
	boom := errors.New("the menu would not write")
	_, err := s.Run(context.Background(), withProof(proof), func(context.Context, *gen.Queries, int64, map[string]int64, time.Time) error {
		return boom
	})
	if !errors.Is(err, boom) {
		t.Fatalf("Run = %v, want the extra's error", err)
	}
	if n, rows := venueCount(t, d), kept(t, d); n != 0 || len(rows) != 0 {
		t.Errorf("%d venues and answers %v after a failed Run", n, rows)
	}
}

// TestAgainAnswersTheTabThatMadeIt: a service made anew over the same
// database, as after a restart, knows the tab by its token and attempt
// together, and by nothing less; the answer stands through a refusal.
func TestAgainAnswersTheTabThatMadeIt(t *testing.T) {
	d := emptyDB(t)
	first, _ := service(t, d)
	res, err := first.Run(context.Background(), withProof(proof))
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	restarted, _ := service(t, d)

	refused := map[string]Proof{
		"nothing":            {},
		"another attempt":    {Token: proof.Token, Attempt: strings.Repeat("a", MinAttempt)},
		"another token":      {Token: strings.Repeat("0", 32), Attempt: proof.Attempt},
		"the attempt alone":  {Attempt: proof.Attempt},
		"the token alone":    {Token: proof.Token},
		"a short attempt":    {Token: proof.Token, Attempt: proof.Attempt[:MinAttempt-1]},
		"the hashes as sent": {Token: digest(proof.Token), Attempt: digest(proof.Attempt)},
	}
	for name, p := range refused {
		t.Run(name, func(t *testing.T) {
			if got, ok, err := restarted.Again(context.Background(), p); err != nil || ok {
				t.Errorf("Again = %+v, %v, %v: want no answer", got, ok, err)
			}
		})
	}

	got, ok, err := restarted.Again(context.Background(), proof)
	if err != nil || !ok {
		t.Fatalf("Again = %v, %v: want the venue made", ok, err)
	}
	want := Again{
		VenueID: res.VenueID, VenuePublicID: res.VenuePublicID, OwnerID: res.OwnerID, OwnerPublicID: res.OwnerPublicID,
		DeviceName: "Counter 1", DeviceKind: auth.KindTerminal,
	}
	if got != want {
		t.Errorf("Again = %+v, want %+v", got, want)
	}
	if rows := kept(t, d); len(rows) != 1 {
		t.Errorf("kept %v after the refusals and an answer, want the one answer still", rows)
	}
}

// TestUnpaired: a venue made that no device of its own has paired with,
// not before it is made, not once one pairs; a guest's phone is not one.
func TestUnpaired(t *testing.T) {
	ctx := context.Background()
	d := emptyDB(t)
	s, devices := service(t, d)
	if un, err := s.Unpaired(ctx); err != nil || un {
		t.Errorf("before the venue = %v, %v: want false", un, err)
	}
	res, err := s.Run(ctx, answers())
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	if un, err := s.Unpaired(ctx); err != nil || !un {
		t.Errorf("made and nothing paired = %v, %v: want true", un, err)
	}
	if _, err := d.Writer().ExecContext(ctx,
		`INSERT INTO devices (public_id, venue_id, name, kind, token_hash, paired_at, created_at) VALUES ('dev_GUEST001', ?, 'A phone', 'guest', 'h-guest', ?, ?)`,
		res.VenueID, at, at); err != nil {
		t.Fatalf("a guest's device: %v", err)
	}
	if un, err := s.Unpaired(ctx); err != nil || !un {
		t.Errorf("with a guest's phone only = %v, %v: want true", un, err)
	}
	if _, err := devices.Redeem(ctx, res.Code.Code); err != nil {
		t.Fatalf("Redeem: %v", err)
	}
	if un, err := s.Unpaired(ctx); err != nil || un {
		t.Errorf("once a till paired = %v, %v: want false", un, err)
	}
}

// TestAgainEndsWhenADevicePairsOrADayIsOver: what the answer is for ends
// with the venue's first pairing, and at the latest a day after Create;
// found past either, it is removed.
func TestAgainEndsWhenADevicePairsOrADayIsOver(t *testing.T) {
	t.Run("a device paired", func(t *testing.T) {
		d := emptyDB(t)
		s, devices := service(t, d)
		res, err := s.Run(context.Background(), withProof(proof))
		if err != nil {
			t.Fatalf("Run: %v", err)
		}
		if _, err := devices.Redeem(context.Background(), res.Code.Code); err != nil {
			t.Fatalf("Redeem: %v", err)
		}
		// Removed by the pairing itself: a Create answered first time is never asked again.
		if rows := kept(t, d); len(rows) != 0 {
			t.Errorf("kept %v once a device paired, before anyone asked", rows)
		}
		if _, ok, err := s.Again(context.Background(), proof); err != nil || ok {
			t.Errorf("Again after a device paired = %v, %v: want no answer", ok, err)
		}
		if rows := kept(t, d); len(rows) != 0 {
			t.Errorf("kept %v after a device paired", rows)
		}
	})

	for name, tt := range map[string]struct {
		later  time.Duration
		answer bool
	}{
		"a minute before the day is over": {KeepFor - time.Minute, true},
		"the day over":                    {KeepFor, false},
	} {
		t.Run(name, func(t *testing.T) {
			d := emptyDB(t)
			s, devices := service(t, d)
			if _, err := s.Run(context.Background(), withProof(proof)); err != nil {
				t.Fatalf("Run: %v", err)
			}
			later, err := New(d, devices, fixed(at.Add(tt.later)))
			if err != nil {
				t.Fatal(err)
			}
			_, ok, err := later.Again(context.Background(), proof)
			if err != nil || ok != tt.answer {
				t.Errorf("Again %v after Create = %v, %v: want %v", tt.later, ok, err, tt.answer)
			}
			if rows := kept(t, d); (len(rows) == 1) != tt.answer {
				t.Errorf("kept %v, want the answer kept: %v", rows, tt.answer)
			}
		})
	}
}
