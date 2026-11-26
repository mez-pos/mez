package shift

import (
	"github.com/mez-pos/mez/internal/domain/money"
	"github.com/mez-pos/mez/internal/domain/zreport"
)

// ZChange is one figure a correction changed against the report it
// corrects (EB-12, Phase 20 Task 48a, ADR-670): what it is, and what it
// was and is now. Kind says where it is on the report: "sales" for a
// sales figure named by its field ("gross", "discounts", "net",
// "taxable", "tax", "total", "net_of_credits"), "category", "channel",
// "service", "staff" and "item" for a group named as the report names it,
// "payment" for a method's net, and "tips". These are the figures
// compared; the screen says so where none of them moved.
type ZChange struct {
	Kind string       `json:"kind"`
	Name string       `json:"name"`
	Was  money.Amount `json:"was"`
	Now  money.Amount `json:"now"`
}

// zChanges is the money figures that differ between a report and its
// correction, in the order the report reads: sales, then by category,
// channel, how it was served, staff and item, then payments and tips. A
// group in one and not the other is a change from or to nothing. Counts
// are left out: what a correction is for is money that moved.
func zChanges(was, now zreport.Report) []ZChange {
	var out []ZChange
	sales := []struct {
		name     string
		was, now money.Amount
	}{
		{"gross", was.Sales.Gross, now.Sales.Gross},
		{"discounts", was.Sales.Discounts, now.Sales.Discounts},
		{"net", was.Sales.Net, now.Sales.Net},
		{"taxable", was.Sales.Taxable, now.Sales.Taxable},
		{"tax", was.Sales.Tax, now.Sales.Tax},
		{"total", was.Sales.Total, now.Sales.Total},
		{"net_of_credits", was.Sales.NetOfCredits, now.Sales.NetOfCredits},
	}
	for _, f := range sales {
		if f.was.Minor != f.now.Minor {
			out = append(out, ZChange{Kind: "sales", Name: f.name, Was: f.was, Now: f.now})
		}
	}
	out = append(out, groupChanges("category", was.ByCategory, now.ByCategory, now.Currency)...)
	out = append(out, groupChanges("channel", was.ByChannel, now.ByChannel, now.Currency)...)
	out = append(out, groupChanges("service", was.ByService, now.ByService, now.Currency)...)
	out = append(out, groupChanges("staff", was.ByStaff, now.ByStaff, now.Currency)...)
	out = append(out, groupChanges("item", was.ByItem, now.ByItem, now.Currency)...)
	out = append(out, paymentChanges(was.Payments, now.Payments, now.Currency)...)
	if was.Tips.Minor != now.Tips.Minor {
		out = append(out, ZChange{Kind: "tips", Was: was.Tips, Now: now.Tips})
	}
	return out
}

// groupChanges is the groups whose totals differ, in the correction's
// order, then those the correction no longer has. A group is matched by
// its key, and one left over by its name: a report from before groups
// had keys still meets its correction's (the second reader's).
func groupChanges(kind string, was, now []zreport.Group, currency string) []ZChange {
	zero := money.Amount{Currency: currency}
	matched := make([]bool, len(was))
	find := func(g zreport.Group) int {
		for i, o := range was {
			if !matched[i] && g.Key != "" && o.Key == g.Key {
				return i
			}
		}
		for i, o := range was {
			if !matched[i] && o.Name == g.Name {
				return i
			}
		}
		return -1
	}
	var out []ZChange
	for _, g := range now {
		old := zreport.Group{Total: zero}
		if i := find(g); i >= 0 {
			matched[i] = true
			old = was[i]
		}
		if old.Total.Minor != g.Total.Minor {
			out = append(out, ZChange{Kind: kind, Name: g.Name, Was: withCurrency(old.Total, currency), Now: g.Total})
		}
	}
	for i, g := range was {
		if !matched[i] && g.Total.Minor != 0 {
			out = append(out, ZChange{Kind: kind, Name: g.Name, Was: g.Total, Now: zero})
		}
	}
	return out
}

// paymentChanges is the methods whose net differs, matched by method.
func paymentChanges(was, now []zreport.Payment, currency string) []ZChange {
	zero := money.Amount{Currency: currency}
	before := make(map[string]money.Amount, len(was))
	for _, p := range was {
		before[string(p.Method)] = p.Net
	}
	var out []ZChange
	seen := make(map[string]bool, len(now))
	for _, p := range now {
		m := string(p.Method)
		seen[m] = true
		old, ok := before[m]
		if !ok {
			old = zero
		}
		if old.Minor != p.Net.Minor {
			out = append(out, ZChange{Kind: "payment", Name: m, Was: withCurrency(old, currency), Now: p.Net})
		}
	}
	for _, p := range was {
		if !seen[string(p.Method)] && p.Net.Minor != 0 {
			out = append(out, ZChange{Kind: "payment", Name: string(p.Method), Was: p.Net, Now: zero})
		}
	}
	return out
}

func withCurrency(a money.Amount, currency string) money.Amount {
	if a.Currency == "" {
		a.Currency = currency
	}
	return a
}
