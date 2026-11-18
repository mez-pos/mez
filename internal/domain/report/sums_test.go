package report

import (
	"encoding/json"
	"reflect"
	"testing"

	"github.com/mez-pos/mez/internal/domain/shift"
	"github.com/mez-pos/mez/internal/domain/zreport"
)

// holdSums builds each of a range's reports (its totals, each period, each
// hour) again from its orders' sums in two parts, every split that keeps
// them in order and once every other order, added either way round and
// finished: the same in every field (Phase 20 Task 14b, ADR-563). How a
// range puts those reports together is Build's.
func holdSums(t *testing.T, in Input) {
	t.Helper()
	periods, err := in.Range.Periods()
	if err != nil {
		return // a range refused is refused before anything is summed
	}
	want := []string{totalKey}
	for _, p := range periods {
		want = append(want, periodKey(p.Start))
	}
	whole := zreport.Input{Currency: in.Currency, Taxes: in.Taxes, Orders: in.Orders, Categories: in.Categories}
	reports, err := zreport.BuildEach(whole, want, in.Range.keys)
	if err != nil {
		t.Fatal(err)
	}
	n := len(in.Orders)
	var splits [][2][]int
	for k := 0; k <= n; k++ {
		splits = append(splits, [2][]int{places(0, k, 1), places(k, n, 1)})
	}
	splits = append(splits, [2][]int{places(0, n, 2), places(1, n, 2)})
	for _, sp := range splits {
		a, err := zreport.SumEach(ordersAt(whole, sp[0]), in.Range.keys)
		if err != nil {
			t.Fatal(err)
		}
		b, err := zreport.SumEach(ordersAt(whole, sp[1]), in.Range.keys)
		if err != nil {
			t.Fatal(err)
		}
		for key, w := range reports {
			x, y := sumsOf(t, a, key, in.Currency), sumsOf(t, b, key, in.Currency)
			for _, pair := range [][2]zreport.Sums{{x, y}, {y, x}} {
				sum, err := pair[0].Add(pair[1])
				if err != nil {
					t.Fatal(err)
				}
				got, err := zreport.Finish(sum, in.Categories)
				if err != nil {
					t.Fatal(err)
				}
				if !reflect.DeepEqual(got, w) {
					g, _ := json.Marshal(got)
					x, _ := json.Marshal(w)
					t.Fatalf("report %q from orders %v and %v:\n got %s\nwant %s", key, sp[0], sp[1], g, x)
				}
			}
		}
	}
}

// places is from, from+step, and so on, up to before to.
func places(from, to, step int) []int {
	out := []int{}
	for i := from; i < to; i += step {
		out = append(out, i)
	}
	return out
}

// ordersAt is in with the orders at places, each with its place as its ID.
func ordersAt(in zreport.Input, at []int) zreport.Input {
	p := in
	p.Orders, p.IDs = [][]shift.StampedEvent{}, []int64{}
	for _, i := range at {
		p.Orders = append(p.Orders, in.Orders[i])
		p.IDs = append(p.IDs, int64(i+1))
	}
	return p
}

func sumsOf(t *testing.T, sums map[string]zreport.Sums, key, currency string) zreport.Sums {
	t.Helper()
	if s, ok := sums[key]; ok {
		return s
	}
	s, err := zreport.NewSums(currency)
	if err != nil {
		t.Fatal(err)
	}
	return s
}
