package invoice

import (
	"errors"
	"testing"
)

func TestTemplateFormat(t *testing.T) {
	india := FinancialYear{StartYear: 2026, Rule: IndiaFY}
	calendar := FinancialYear{StartYear: 2026, Rule: CalendarFY}

	tests := []struct {
		name     string
		template string
		fy       FinancialYear
		seq      int64
		want     string
	}{
		{"the default", DefaultTemplate, india, 1, "NF/2026-27/000001"},
		{"the default, calendar year", DefaultTemplate, calendar, 42, "NF/2026/000042"},
		{"short year for GST", "{prefix}/{fy:short}/{seq:06d}", india, 123, "NF/26-27/000123"},
		{"unpadded", "{prefix}-{seq}", india, 7, "NF-7"},
		{"a number past its padding is written in full", "{seq:03d}", india, 12345, "12345"},
		{"literal text around tokens", "INV {fy} #{seq:04d}.", india, 9, "INV 2026-27 #0009."},
		{"seq only", "{seq}", india, 1, "1"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tmpl, err := ParseTemplate(tt.template)
			if err != nil {
				t.Fatalf("ParseTemplate(%q): %v", tt.template, err)
			}
			got, err := tmpl.Format("NF", tt.fy, tt.seq)
			if err != nil || got != tt.want {
				t.Errorf("Format = %q, %v; want %q", got, err, tt.want)
			}
			if tmpl.String() != tt.template {
				t.Errorf("String() = %q, want %q", tmpl.String(), tt.template)
			}
		})
	}
}

// TestTemplateStem: what a series' numbers begin with in a year, up to its
// sequence (ADR-688); every number it writes begins with it.
func TestTemplateStem(t *testing.T) {
	india := FinancialYear{StartYear: 2026, Rule: IndiaFY}
	tests := []struct {
		template, prefix, want string
	}{
		{"{prefix}/{fy:short}/{seq:06d}", "SL2", "SL2/26-27/"},
		{"{prefix}-{fy}-{seq:04d}", "INV", "INV-2026-27-"},
		{"{fy:short}/{seq:06d}", "SLC", "26-27/"},
		{"{seq:06d}/{prefix}", "SLC", ""},
	}
	for _, tt := range tests {
		tmpl, err := ParseTemplate(tt.template)
		if err != nil {
			t.Fatal(err)
		}
		if got := tmpl.Stem(tt.prefix, india); got != tt.want {
			t.Errorf("%s with %s: stem %q, want %q", tt.template, tt.prefix, got, tt.want)
		}
		for _, seq := range []int64{1, 42, 999999} {
			no, err := tmpl.Format(tt.prefix, india, seq)
			if err != nil {
				t.Fatal(err)
			}
			if len(no) < len(tt.want) || no[:len(tt.want)] != tt.want {
				t.Errorf("%s does not begin with its stem %q", no, tt.want)
			}
		}
	}
}

func TestParseTemplateRefuses(t *testing.T) {
	tests := []string{
		"",                      // no seq
		"{prefix}/{fy}",         // no seq
		"{seq}/{seq}",           // two seqs: numbers could collide
		"{seq:06d}{seq}",        // two seqs
		"{prefix}/{year}/{seq}", // unknown token
		"{prefix/{seq}",         // a token swallowed by another
		"{seq",                  // unclosed
		"INV}{seq}",             // stray }
		"{seq}}",                // stray }
		"{seq:6d}",              // not zero-padded
		"{seq:00d}",             // width zero
		"{seq:019d}",            // too wide
		"{seq:0xd}",             // not a width
		"{seq:06}",              // no d
		"{seq:0+6d}",            // a sign is not a width
	}

	for _, s := range tests {
		t.Run(s, func(t *testing.T) {
			if _, err := ParseTemplate(s); !errors.Is(err, ErrInvalidTemplate) {
				t.Errorf("ParseTemplate(%q) err = %v, want ErrInvalidTemplate", s, err)
			}
		})
	}
}

func TestFormatRefuses(t *testing.T) {
	fy := FinancialYear{StartYear: 2026, Rule: IndiaFY}
	tmpl, err := ParseTemplate(DefaultTemplate)
	if err != nil {
		t.Fatal(err)
	}

	for _, seq := range []int64{0, -1} {
		if _, err := tmpl.Format("NF", fy, seq); !errors.Is(err, ErrInvalidSeq) {
			t.Errorf("Format(seq %d) err = %v, want ErrInvalidSeq", seq, err)
		}
	}
	if _, err := (Template{}).Format("NF", fy, 1); !errors.Is(err, ErrInvalidTemplate) {
		t.Errorf("zero Template: err = %v, want ErrInvalidTemplate", err)
	}
}

// An unfit template or number says what to change, and still is what it
// was underneath: errors.Is finds ErrInvalidTemplate or ErrTooLong (ADR-678).
func TestUnfitSaysWhatToChange(t *testing.T) {
	_, err := ParseTemplate("{prefix}/{x}/{seq}")
	if words, ok := Words(err); !ok || !errors.Is(err, ErrInvalidTemplate) ||
		words != "The template has {x}, which mez does not know: use {prefix}, {fy}, {fy:short}, {seq} or {seq:06d}." {
		t.Errorf("an unknown part: %q, %v", words, err)
	}
	_, err = NewSeries("INV", "INVOICE", FYRule{StartMonth: 4, StartDay: 1}, "{prefix}/{fy}/{seq:06d}", 16)
	if words, ok := Words(err); !ok || !errors.Is(err, ErrTooLong) || !errors.Is(err, ErrInvalidSeries) ||
		words != "INVOICE/2026-27/000001 is 22 characters: an invoice number may be 16. Shorten the prefix or the template." {
		t.Errorf("too long: %q, %v", words, err)
	}
	if _, ok := Words(ErrGap); ok {
		t.Error("an error with no words for an owner said some")
	}
}
