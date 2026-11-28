package tips

import (
	"errors"
	"testing"
	"time"

	"github.com/mez-pos/mez/internal/domain/money"
	"github.com/mez-pos/mez/internal/domain/order"
	"github.com/mez-pos/mez/internal/domain/shift"
)

func inr(minor int64) money.Amount { return money.Amount{Minor: minor, Currency: "INR"} }

func shares(t *testing.T, got []Share) []int64 {
	t.Helper()
	out := make([]int64, len(got))
	sum := int64(0)
	for i, s := range got {
		out[i] = s.Share.Minor
		sum += s.Share.Minor
	}
	return append(out, sum)
}

func TestSplit(t *testing.T) {
	asha := Member{StaffID: 1, Minutes: 480, Weight: 1}
	priya := Member{StaffID: 2, Minutes: 240, Weight: 2}
	ravi := Member{StaffID: 3, Minutes: 240, Weight: 1}
	tests := []struct {
		name string
		pool int64
		rule Rule
		want []int64 // each share, then their sum
	}{
		// 1000.00 three ways: 333.34, 333.33, 333.33, the paisa to the first.
		{"evenly", 100000, Even, []int64{33334, 33333, 33333, 100000}},
		// 8 hours, 4 and 4: a half and two quarters.
		{"by hours", 100000, ByHours, []int64{50000, 25000, 25000, 100000}},
		// Weights 1, 2 and 1.
		{"by role weight", 100000, ByRoleWeight, []int64{25000, 50000, 25000, 100000}},
		// 0.07 by hours 2:1:1 is 0.035, 0.0175, 0.0175: 3, 2, 2.
		{"a few paise by hours", 7, ByHours, []int64{3, 2, 2, 7}},
		{"nothing to split", 0, Even, []int64{0, 0, 0, 0}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Split(inr(tt.pool), tt.rule, []Member{asha, priya, ravi})
			if err != nil {
				t.Fatal(err)
			}
			if s := shares(t, got); !equal(s, tt.want) {
				t.Errorf("shares = %v, want %v", s, tt.want)
			}
			if got[1].StaffID != 2 || got[1].Minutes != 240 {
				t.Errorf("a share lost its member: %+v", got[1])
			}
		})
	}
}

func TestSplitRefusals(t *testing.T) {
	ok := Member{StaffID: 1, Minutes: 60, Weight: 1}
	tests := []struct {
		name    string
		pool    int64
		rule    Rule
		members []Member
	}{
		{"nobody", 100, Even, nil},
		{"a negative pool", -1, Even, []Member{ok}},
		{"no rule", 100, "coin_toss", []Member{ok}},
		{"someone twice", 100, Even, []Member{ok, ok}},
		{"no staff member", 100, Even, []Member{{}}},
		{"no hours by hours", 100, ByHours, []Member{ok, {StaffID: 2}}},
		// A role at 0 takes no share (Phase 20 Task 52), but a pool of
		// nobody who takes one would give the tips to nobody.
		{"nobody whose role takes a share", 100, ByRoleWeight, []Member{{StaffID: 1}, {StaffID: 2}}},
		{"nobody whose role takes a share, of nothing", 0, ByRoleWeight, []Member{{StaffID: 1}}},
		{"a role that weighs below nothing", 100, ByRoleWeight, []Member{ok, {StaffID: 2, Weight: -1}}},
		{"negative minutes", 100, Even, []Member{{StaffID: 1, Minutes: -5}}},
		{"two days in one shift", 100, ByHours, []Member{{StaffID: 1, Minutes: MaxMinutes + 1}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := Split(inr(tt.pool), tt.rule, tt.members); !errors.Is(err, ErrInvalidPool) {
				t.Errorf("err = %v, want ErrInvalidPool", err)
			}
		})
	}
}

// TestARoleWeighedZeroTakesNoShare (Phase 20 Task 52, EC-15): a role at 0 is
// how a venue leaves it out of the pool by rule, the manager say, and its
// people take nothing, not even the paisa left over, wherever they stand in
// the pool and whatever it comes to; the others share it all.
func TestARoleWeighedZeroTakesNoShare(t *testing.T) {
	manager := func(id int64) Member { return Member{StaffID: id, Weight: 0} }
	staff := func(id, w int64) Member { return Member{StaffID: id, Weight: w} }
	tests := []struct {
		name    string
		pool    int64
		members []Member
		want    []int64 // each share, then their sum
	}{
		{"first in the pool", 10000, []Member{manager(1), staff(2, 1), staff(3, 1)}, []int64{0, 5000, 5000, 10000}},
		// 1.01 three ways is 0.3367 each: the paise left over go by the
		// largest remainder, and the manager's remainder is nothing.
		{"a paisa left over", 101, []Member{manager(1), staff(2, 1), staff(3, 1), staff(4, 1)}, []int64{0, 34, 34, 33, 101}},
		{"two of them, among weights", 1000, []Member{staff(1, 3), manager(2), staff(3, 2), manager(4)}, []int64{600, 0, 400, 0, 1000}},
		{"one paisa", 1, []Member{manager(1), manager(2), staff(3, 1)}, []int64{0, 0, 1, 1}},
		{"nothing to share", 0, []Member{manager(1), staff(2, 1)}, []int64{0, 0, 0}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Split(inr(tt.pool), ByRoleWeight, tt.members)
			if err != nil {
				t.Fatal(err)
			}
			if s := shares(t, got); !equal(s, tt.want) {
				t.Errorf("shares = %v, want %v", s, tt.want)
			}
			for _, s := range got {
				if s.Weight == 0 && s.Share.Minor != 0 {
					t.Errorf("staff %d, weighed 0, took %s", s.StaffID, s.Share)
				}
			}
		})
	}
}

var at = time.Date(2026, 9, 28, 20, 0, 0, 0, time.UTC)

func ev(shiftID, seq, actor int64, p order.Payload) shift.StampedEvent {
	return shift.StampedEvent{Event: order.NewEvent(seq, at, actor, 1, p), ShiftID: shiftID}
}

func TestTaken(t *testing.T) {
	orders := [][]shift.StampedEvent{
		{
			ev(1, 2, 3, order.PaymentTendered{Method: order.PaymentCash, Amount: inr(45000), Tip: inr(5000), TenderedBy: 3}),
			ev(1, 3, 2, order.PaymentTendered{Method: order.PaymentCard, Amount: inr(10000), Tip: inr(1500), TenderedBy: 2}),
			ev(1, 4, 2, order.PaymentVoided{PaymentID: 3, Reason: "charged twice", AuthorisedBy: 2}),
			ev(1, 5, 2, order.PaymentTendered{Method: order.PaymentCard, Amount: inr(10000), Tip: inr(1000), TenderedBy: 2}),
		},
		{
			// Tipped yesterday, voided today: today's pool gives it back.
			ev(0, 2, 3, order.PaymentTendered{Method: order.PaymentCash, Amount: inr(100), Tip: inr(700), TenderedBy: 3}),
			ev(1, 3, 2, order.PaymentVoided{PaymentID: 2, Reason: "wrong bill", AuthorisedBy: 2}),
			// A tender with no tip at all, as old ones have.
			ev(1, 4, 5, order.PaymentTendered{Method: order.PaymentUPI, Amount: inr(100), TenderedBy: 5}),
		},
		{ev(2, 2, 3, order.PaymentTendered{Method: order.PaymentCash, Amount: inr(100), Tip: inr(9900), TenderedBy: 3})},
	}
	got, err := Taken("INR", 1, orders)
	if err != nil {
		t.Fatal(err)
	}
	want := map[int64]money.Amount{3: inr(4300), 2: inr(1000)}
	if len(got) != len(want) || got[3] != want[3] || got[2] != want[2] {
		t.Errorf("taken = %v, want %v", got, want)
	}
	if _, err := Taken("inr", 1, nil); err == nil {
		t.Error("a malformed currency: want an error")
	}
}

func equal(a, b []int64) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// Kept by whoever took them (Phase 19 Task 18c2): each keeps the tips on
// their own payments, nothing shared from anyone else's.
func TestSplitKept(t *testing.T) {
	asha := Member{StaffID: 1, Minutes: 480, Weight: 1, Taken: inr(7000)}
	priya := Member{StaffID: 2, Minutes: 240, Weight: 2, Taken: inr(2050)}
	ravi := Member{StaffID: 3, Taken: inr(-500)}
	tests := []struct {
		name    string
		pool    int64
		members []Member
		want    []int64 // each share, then their sum
	}{
		// Hours and weights count for nothing: what each took is theirs.
		{"each their own", 9050, []Member{asha, priya}, []int64{7000, 2050, 9050}},
		// A tip of Ravi's from an earlier shift voided in this one comes off
		// what he keeps, below nothing: he gives it back, and the others
		// keep theirs whole.
		{"one gives back", 8550, []Member{asha, priya, ravi}, []int64{7000, 2050, -500, 8550}},
		// Nobody took a tip: nothing to give, and nobody to give it to.
		{"no tips, nobody", 0, nil, []int64{0}},
		// One gives back what another keeps: a pool of nothing, still each their own.
		{"one gives back what another keeps", 0, []Member{{StaffID: 1, Taken: inr(500)}, {StaffID: 2, Taken: inr(-500)}}, []int64{500, -500, 0}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Split(inr(tt.pool), Kept, tt.members)
			if err != nil {
				t.Fatal(err)
			}
			if s := shares(t, got); !equal(s, tt.want) {
				t.Errorf("shares = %v, want %v", s, tt.want)
			}
		})
	}
}

func TestSplitKeptRefusals(t *testing.T) {
	asha := Member{StaffID: 1, Taken: inr(7000)}
	tests := []struct {
		name    string
		pool    int64
		members []Member
	}{
		// The pool is every tip taken: one left out would go to nobody.
		{"a taker left out", 9050, []Member{asha}},
		{"more given than taken", 5000, []Member{asha}},
		{"tips, and nobody", 100, nil},
		{"twice", 14000, []Member{asha, asha}},
		{"no staff member", 0, []Member{{StaffID: 0}}},
		{"a pool below nothing", -500, []Member{{StaffID: 1, Taken: inr(-500)}}},
		{"another currency", 7000, []Member{{StaffID: 1, Taken: money.Amount{Minor: 7000, Currency: "GBP"}}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := Split(inr(tt.pool), Kept, tt.members); !errors.Is(err, ErrInvalidPool) {
				t.Errorf("err = %v, want ErrInvalidPool", err)
			}
		})
	}
}
