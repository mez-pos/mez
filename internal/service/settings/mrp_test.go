package settings

import (
	"context"
	"errors"
	"testing"

	"github.com/mez-pos/mez/internal/domain/menu"
	"github.com/mez-pos/mez/internal/domain/tax"
)

// TestATaxClassSaysItsPricesIncludeTax (ADR-684): a class can say its prices
// include tax, for goods sold at a printed MRP. It reads back so, the menu's
// items on it carry the word to every line they ring, it can be unsaid, and
// an exempt class, with no tax in its prices, cannot say it.
func TestATaxClassSaysItsPricesIncludeTax(t *testing.T) {
	s, d := newService(t)
	ctx := context.Background()
	packaged, err := s.CreateTaxClass(ctx, 1, TaxClassInput{Name: "Packaged goods", Rate: 18000, IncludesTax: true})
	if err != nil {
		t.Fatal(err)
	}
	got, err := s.Tax(ctx, 1)
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Classes) != 1 || !got.Classes[0].IncludesTax || got.Classes[0].Rate != 18000 {
		t.Fatalf("created: %+v", got.Classes)
	}

	items := menuFixture(t, d, packaged, "2201")
	rings := func() bool {
		t.Helper()
		m, err := d.Menu(ctx, 1)
		if err != nil {
			t.Fatal(err)
		}
		line, err := m.Ring(menu.Pick{ItemID: items[0], Qty: 1}, now)
		if err != nil {
			t.Fatal(err)
		}
		if line.TaxRate != tax.Rate(18000) || line.HSN != "2201" || m.Items[0].PriceIncludesTax != line.PriceIncludesTax {
			t.Fatalf("rung as %+v from %+v", line, m.Items[0])
		}
		return line.PriceIncludesTax
	}
	if !rings() {
		t.Fatal("a line from the class does not say its price includes tax")
	}

	before, err := d.MenuVersion(ctx, 1)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.UpdateTaxClass(ctx, 1, packaged, TaxClassInput{Name: "Packaged goods", Rate: 18000}); err != nil {
		t.Fatal(err)
	}
	if after, _ := d.MenuVersion(ctx, 1); after != before+1 {
		t.Errorf("the menu version %d -> %d: the tills must hear of it", before, after)
	}
	if rings() {
		t.Error("unsaid, and a line still says its price includes tax")
	}

	// Retired and brought back, a class keeps its word: only its being on
	// offer changes.
	if err := s.UpdateTaxClass(ctx, 1, packaged, TaxClassInput{Name: "Packaged goods", Rate: 18000, IncludesTax: true}); err != nil {
		t.Fatal(err)
	}
	if _, err := d.Writer().ExecContext(ctx, `UPDATE items SET active = 0 WHERE id = ?`, items[0]); err != nil {
		t.Fatal(err)
	}
	for _, active := range []bool{false, true} {
		if err := s.SetTaxClassActive(ctx, 1, packaged, active); err != nil {
			t.Fatal(err)
		}
		if got, _ := s.Tax(ctx, 1); !got.Classes[0].IncludesTax || got.Classes[0].Active != active {
			t.Fatalf("active %v: %+v", active, got.Classes[0])
		}
	}

	// A class with no tax has none in its prices: exempt, or at 0%; made so
	// or changed so, refused under the box, and nothing moves.
	v, _ := d.MenuVersion(ctx, 1)
	for name, do := range map[string]func() error{
		"an exempt class": func() error {
			_, err := s.CreateTaxClass(ctx, 1, TaxClassInput{Name: "Milk", Exempt: true, IncludesTax: true})
			return err
		},
		"a class at 0%": func() error {
			_, err := s.CreateTaxClass(ctx, 1, TaxClassInput{Name: "Zero-rated", IncludesTax: true})
			return err
		},
		"a class changed to 0%": func() error {
			return s.UpdateTaxClass(ctx, 1, packaged, TaxClassInput{Name: "Packaged goods", IncludesTax: true})
		},
	} {
		var inv *Invalid
		if err := do(); !errors.As(err, &inv) || inv.Field != "includes_tax" {
			t.Errorf("%s whose prices include tax: %v", name, err)
		}
	}
	if after, _ := d.MenuVersion(ctx, 1); after != v {
		t.Error("a refused class bumped the menu version")
	}
}
