package settings

import (
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/mez-pos/mez/internal/device/escpos"
	"github.com/mez-pos/mez/internal/domain/hours"
	"github.com/mez-pos/mez/internal/domain/invoice"
	"github.com/mez-pos/mez/internal/domain/menu"
	"github.com/mez-pos/mez/internal/domain/money"
	"github.com/mez-pos/mez/internal/domain/order"
	"github.com/mez-pos/mez/internal/domain/shift"
	"github.com/mez-pos/mez/internal/domain/tips"
	svcorder "github.com/mez-pos/mez/internal/service/order"
	"github.com/mez-pos/mez/internal/service/printing"
	svcshift "github.com/mez-pos/mez/internal/service/shift"
)

// key is one setting the venue can hold: its name in the settings table, what
// it is for, the value it takes when unset, and the check that refuses a value
// the code reading it would later call a venue config error.
//
// The check is about the value alone. Rules that span keys (a GST profile
// needing a state code, a series that must differ from the credit series)
// belong to the task that edits those keys together.
type key struct {
	Name    string
	Default string
	Check   func(value string) string // "" when fine, else what to tell the owner
	// Clean, when set, is the value as it is kept, applied to a trimmed
	// value before the check: the FSSAI number without the licence's spaces.
	Clean func(value string) string
	// KeepStored, with Clean, keeps a value that is the one stored, sent
	// back as it stands, as it is: a prefix saved in small letters before
	// it was kept in capitals is not changed by a save that did not change
	// it (prefixAsKept, SET-15).
	KeepStored bool
}

// keys is every key anything reads from the settings table. Order is the
// order the API lists them in.
var keys = []key{
	{Name: svcorder.SettingTaxPricing, Check: oneOf("inclusive", "exclusive")},
	{Name: svcorder.SettingTaxStateCode, Check: stateCode},
	{Name: svcorder.SettingTaxJurisdiction, Check: jurisdiction},
	{Name: svcorder.SettingInvoiceSeries, Default: svcorder.DefaultSeries, Check: seriesCode},
	{Name: svcorder.SettingInvoicePrefix, Check: prefix, Clean: strings.ToUpper, KeepStored: true},
	{Name: svcorder.SettingInvoiceTemplate, Default: svcorder.DefaultTemplate, Check: template},
	{Name: svcorder.SettingCreditSeries, Default: svcorder.DefaultCreditSeries, Check: seriesCode},
	{Name: svcorder.SettingCreditPrefix, Check: prefix, Clean: strings.ToUpper, KeepStored: true},
	{Name: svcorder.SettingCashRounding, Default: string(svcorder.DefaultCashRounding), Check: oneOf(string(money.HalfUp), string(money.HalfEven))},
	{Name: svcorder.SettingTicketLateMinutes, Default: strconv.Itoa(svcorder.DefaultLateMinutes), Check: wholeNumber(1, 600, "minutes")},
	{Name: svcshift.SettingDayStart, Default: shift.FormatDayStart(shift.DefaultDayStart), Check: timeOfDay},
	{Name: svcshift.SettingOpeningHours, Check: openingHours},
	{Name: svcshift.SettingVarianceThreshold, Default: strconv.FormatInt(svcshift.DefaultVarianceThreshold, 10), Check: wholeNumber(0, 1_000_000_00, "minor units")},
	{Name: svcshift.SettingTipRule, Default: string(tips.Even), Check: tipRule},
	{Name: svcshift.SettingTipRoleWeights, Check: roleWeights},
	{Name: svcorder.SettingTipMaxPercent, Default: strconv.Itoa(svcorder.DefaultTipMaxPercent), Check: tipCeiling},
	{Name: printing.SettingReceiptHeader, Check: receiptLines},
	{Name: printing.SettingReceiptFooter, Check: receiptLines},
	{Name: printing.SettingReceiptHideBarcode, Default: "false", Check: oneOf("true", "false")},
	{Name: printing.SettingReceiptHideOrderRef, Default: "false", Check: oneOf("true", "false")},
	{Name: printing.SettingReceiptHideModifiers, Default: "false", Check: oneOf("true", "false")},
	{Name: svcorder.SettingFSSAI, Check: fssai, Clean: order.CleanFSSAI},
	{Name: svcorder.SettingAddress, Check: address, Clean: order.CleanAddress},
	{Name: svcorder.SettingPhone, Check: phone, Clean: order.CleanPhone},
	{Name: svcorder.SettingEmail, Check: email, Clean: order.CleanEmail},
	{Name: svcorder.SettingUPIAddress, Check: upiAddress},
	{Name: svcorder.SettingUPIPayee, Check: upiPayee},
	{Name: svcorder.SettingPayMode, Default: string(svcorder.PayAtTable), Check: oneOf(string(svcorder.PayAtTable), string(svcorder.PayFirst))},
	{Name: menu.SettingTillPhotos, Default: "false", Check: oneOf("true", "false")},
	{Name: menu.SettingTillQuickNotes, Default: defaultQuickNotes(), Check: quickNotes},
	{Name: menu.SettingTillFastCash, Default: "false", Check: oneOf("true", "false")},
	{Name: menu.SettingTillReceipt, Default: string(menu.TillReceiptPrint), Check: oneOf(asStrings(menu.TillReceipts())...)},
	{Name: menu.SettingTillNextOrderSeconds, Default: strconv.Itoa(menu.DefaultNextOrderSeconds), Check: nextOrderSeconds},
}

// fssaiWords is what the owner is told of a licence number that will not do.
const fssaiWords = "An FSSAI licence number is 14 digits, as the licence prints it."

// fssai accepts the venue's FSSAI licence number (Phase 19 Task 15a), with
// the certificate's spaces or without: the key's Clean takes them out
// before it is kept.
func fssai(v string) string {
	if !order.ValidFSSAI(order.CleanFSSAI(v)) {
		return fssaiWords
	}
	return ""
}

// What the owner is told of a phone number or an email address that will
// not do (Phase 20 Task 28a). The venue card says the same.
const (
	phoneWords = "Enter one phone number as a guest would dial it: 6 to 15 digits, with spaces, hyphens or a + if you like."
	emailWords = "That is not an email address. It looks like hello@yourcafe.in."
)

// address accepts where the venue is (Phase 20 Task 28a), as its key's
// Clean keeps it: up to three lines, each one line of 80mm paper, each
// printable, since every bill prints them.
func address(v string) string {
	lines := strings.Split(v, "\n")
	if len(lines) > order.MaxAddressLines {
		return fmt.Sprintf("Keep the address to %d lines.", order.MaxAddressLines)
	}
	for i, l := range lines {
		if utf8.RuneCountInString(l) > order.MaxAddressLineChars {
			return fmt.Sprintf("Keep line %d of the address to %d characters.", i+1, order.MaxAddressLineChars)
		}
		if r, bad := escpos.Unprintable(l); bad {
			return fmt.Sprintf("Line %d of the address has %s, which the printer cannot print. Use letters, digits and common punctuation.", i+1, shown(r))
		}
	}
	return ""
}

// shown is a character as words can name it: in quotes where it shows, "a
// character" where it does not (a space of no width), as the screens name it
// (web/shared/printable.ts), so the venue card and the server say the same.
func shown(r rune) string {
	if unicode.In(r, unicode.L, unicode.M, unicode.N, unicode.P, unicode.S) {
		return "“" + string(r) + "”"
	}
	return "a character"
}

// phone accepts the venue's phone number, as its key's Clean keeps it.
func phone(v string) string {
	if !order.ValidPhone(v) {
		return phoneWords
	}
	return ""
}

// email accepts the venue's email address, as its key's Clean keeps it.
func email(v string) string {
	switch {
	case utf8.RuneCountInString(v) > order.MaxEmailChars:
		return fmt.Sprintf("Keep the email address to %d characters.", order.MaxEmailChars)
	case !order.ValidEmail(v):
		return emailWords
	}
	return ""
}

// nextOrderSeconds accepts the paid panel's countdown as the till runs it
// (Phase 19 Task 9b): 0 for off, or a whole number of seconds in range.
func nextOrderSeconds(v string) string {
	n, err := strconv.Atoi(v)
	if err != nil || strconv.Itoa(n) != v || !menu.ValidNextOrderSeconds(n) {
		return nextOrderWords
	}
	return ""
}

// asStrings is named string constants as plain strings, for oneOf.
func asStrings[T ~string](values []T) []string {
	out := make([]string, len(values))
	for i, v := range values {
		out[i] = string(v)
	}
	return out
}

// defaultQuickNotes is the item dialog's chips as the settings list shows a
// default: the JSON list a venue would store for them.
func defaultQuickNotes() string {
	b, _ := json.Marshal(menu.DefaultQuickNotes()) // a list of strings always encodes
	return string(b)
}

// quickNotes accepts a JSON list of up to four short notes, as the till's
// item dialog offers them (Phase 19 Task 7). "[]" is no chips.
func quickNotes(v string) string {
	if _, err := menu.ParseQuickNotes(v); err != nil {
		var qe *menu.QuickNotesError
		if errors.As(err, &qe) {
			return qe.Message
		}
		return "Those quick notes cannot be saved."
	}
	return ""
}

// find is the key named name.
func find(name string) (key, bool) {
	i := slices.IndexFunc(keys, func(k key) bool { return k.Name == name })
	if i < 0 {
		return key{}, false
	}
	return keys[i], true
}

// openingHours accepts a week of opening hours as hours.Parse reads it
// (ADR-360), and says what is wrong in the words the owner is shown.
func openingHours(v string) string {
	_, err := hours.Parse(v)
	var e *hours.Error
	switch {
	case err == nil:
		return ""
	case errors.As(err, &e):
		return e.Message
	default:
		return "The hours are not written as a week of opening and closing times."
	}
}

func oneOf(allowed ...string) func(string) string {
	return func(v string) string {
		if slices.Contains(allowed, v) {
			return ""
		}
		return "Choose one of: " + strings.Join(allowed, ", ") + "."
	}
}

// wholeNumber accepts an integer from lo to hi, written plainly.
func wholeNumber(lo, hi int64, unit string) func(string) string {
	return func(v string) string {
		n, err := strconv.ParseInt(v, 10, 64)
		if err != nil || strconv.FormatInt(n, 10) != v || n < lo || n > hi {
			return fmt.Sprintf("Enter a whole number of %s from %d to %d.", unit, lo, hi)
		}
		return ""
	}
}

func stateCode(v string) string {
	if len(v) == 2 && v[0] >= '0' && v[0] <= '9' && v[1] >= '0' && v[1] <= '9' {
		return ""
	}
	return "Enter the two digit GST state code, like 29."
}

func jurisdiction(v string) string {
	var rates []struct {
		Name string `json:"name"`
		Rate int64  `json:"rate"`
	}
	if err := json.Unmarshal([]byte(v), &rates); err != nil || len(rates) == 0 {
		return `Enter the rates as a JSON list, like [{"name":"CA","rate":7250}].`
	}
	for _, r := range rates {
		if strings.TrimSpace(r.Name) == "" || r.Rate < 0 || r.Rate > 100_000 {
			return "Each rate needs a name and a rate from 0 to 100 percent."
		}
	}
	return ""
}

// seriesCode is a short run of capitals and digits: it names a counter and
// is part of every number issued from it.
func seriesCode(v string) string {
	if len(v) < 1 || len(v) > 8 || strings.Trim(v, "ABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789") != "" {
		return "Use 1 to 8 capital letters or digits, like INV."
	}
	return ""
}

// prefix is what {prefix} writes. It is kept in capitals (its key's Clean
// here, prefixAsKept on the numbering screen: SET-15).
func prefix(v string) string {
	if len(v) > 8 || strings.ContainsAny(v, "{}") {
		return "Keep the prefix to 8 characters, without braces."
	}
	return ""
}

func template(v string) string {
	if _, err := invoice.ParseTemplate(v); err != nil {
		if words, ok := invoice.Words(err); ok {
			return words
		}
		return "That is not a number format: each { } holds one part, like {seq:06d}."
	}
	return ""
}

// timeOfDay is a 24 hour time like 04:00: when the trading day begins.
func timeOfDay(v string) string {
	if _, err := shift.ParseDayStart(v); err != nil {
		return "Enter a time of day like 04:00, on the 24 hour clock."
	}
	return ""
}

// receiptLines is a header or footer as stored: up to a few non-blank lines
// of text the printer can print. Printing is ASCII only (ADR-079), so a
// character it would turn into "?" is refused here, where it can be fixed,
// rather than printed on every receipt.
func receiptLines(v string) string {
	lines := strings.Split(v, "\n")
	if len(lines) > escpos.MaxTemplateLines {
		return fmt.Sprintf("Use at most %d lines.", escpos.MaxTemplateLines)
	}
	for i, l := range lines {
		switch r, bad := escpos.Unprintable(l); {
		case strings.TrimSpace(l) == "":
			return fmt.Sprintf("Line %d is empty.", i+1)
		case utf8.RuneCountInString(l) > escpos.MaxTemplateLineChars:
			return fmt.Sprintf("Keep line %d to %d characters.", i+1, escpos.MaxTemplateLineChars)
		case bad:
			return fmt.Sprintf("Line %d has %q, which the printer cannot print. Use letters, digits and common punctuation.", i+1, r)
		}
	}
	return ""
}

func tipRule(v string) string {
	for _, r := range tips.Rules() {
		if string(r) == v {
			return ""
		}
	}
	return "Choose even, hours or role weight."
}

// tipCeiling is the largest tip without a manager, a whole percent of the
// payment (ADR-261).
func tipCeiling(v string) string {
	if wholeNumber(0, svcorder.MaxTipMaxPercent, "percent")(v) != "" {
		return fmt.Sprintf("Enter a whole percent from 0 to %d. 0 asks for a manager on every tip.", svcorder.MaxTipMaxPercent)
	}
	return ""
}

// roleWeights is each role's weight for sharing tips by role: 0 to
// tips.MaxWeight, where 0 takes no share (Phase 20 Task 52, EC-15). A role
// not named weighs 1, so leaving one out of the list never left it out of
// the pool.
func roleWeights(v string) string {
	var w map[string]int64
	if err := json.Unmarshal([]byte(v), &w); err != nil {
		return `Enter the weights as a JSON object, like {"manager":2,"cashier":1}.`
	}
	for _, role := range slices.Sorted(maps.Keys(w)) {
		if n := w[role]; n < 0 || n > tips.MaxWeight {
			return fmt.Sprintf("Give %q a weight from 0 to %d. A role at 0 takes no share.", role, tips.MaxWeight)
		}
	}
	return ""
}
