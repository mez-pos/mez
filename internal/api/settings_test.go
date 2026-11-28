package api

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"testing"

	"github.com/mez-pos/mez/internal/service/settings"
)

// TestVenueSettingsOverHTTP: the owner reads and renames the venue, a bad
// value comes back with its field, a cashier cannot touch it, and any paired
// device may read the venue's name.
func TestVenueSettingsOverHTTP(t *testing.T) {
	w := newTill(t)
	svc, err := settings.New(settings.Options{DB: w.db})
	if err != nil {
		t.Fatal(err)
	}
	w.rebuild(t, WithSettings(svc))
	owner := w.asStaff(w.signInAs(t, "stf_PRIYA001", "2468").Token)

	call := func(method, path, body string, header map[string]string) (int, settingsResponse, Error) {
		t.Helper()
		rec := send(w.handler, method, path, body, header)
		if rec.Code >= 400 {
			return rec.Code, settingsResponse{}, errorOf(t, rec)
		}
		var out settingsResponse
		if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
			t.Fatalf("%s %s: %v: %s", method, path, err, rec.Body)
		}
		return rec.Code, out, Error{}
	}

	status, out, _ := call(http.MethodGet, "/api/v1/settings", "", owner)
	if status != http.StatusOK || out.Venue.Name == "" || out.Venue.Currency == "" || len(out.Settings) == 0 {
		t.Fatalf("read: %d %+v", status, out)
	}
	for _, e := range out.Settings {
		if e.Set {
			t.Errorf("%s is set on a new venue", e.Key)
		}
	}

	status, out, _ = call(http.MethodPut, "/api/v1/settings/venue",
		`{"name":" Blue Door ","legal_name":"Blue Door LLP","timezone":"Europe/London","fssai":"112 2334 4556 677",`+
			`"address":"12, 100 Feet Road\r\n\r\nBengaluru 560038","phone":" 080 4123  4567","email":"hello@bluedoor.in"}`, owner)
	if status != http.StatusOK || out.Venue.Name != "Blue Door" || out.Venue.LegalName != "Blue Door LLP" || out.Venue.Timezone != "Europe/London" ||
		out.Venue.FSSAI != "11223344556677" || out.Venue.Address != "12, 100 Feet Road\nBengaluru 560038" ||
		out.Venue.Phone != "080 4123 4567" || out.Venue.Email != "hello@bluedoor.in" {
		t.Fatalf("renamed: %d %+v", status, out.Venue)
	}

	refusals := []struct {
		name, body string
		status     int
		code       ErrorCode
		field      string
	}{
		{"no name", `{"name":"","timezone":"Asia/Kolkata"}`, 422, CodeInvalidSetting, "name"},
		{"not a timezone", `{"name":"A","timezone":"Mars/Olympus"}`, 422, CodeInvalidSetting, "timezone"},
		{"an FSSAI number short of 14 digits", `{"name":"A","timezone":"Asia/Kolkata","fssai":"1122334455"}`, 422, CodeInvalidSetting, "fssai"},
		{"an address of four lines", `{"name":"A","timezone":"Asia/Kolkata","address":"a\nb\nc\nd"}`, 422, CodeInvalidSetting, "address"},
		{"two phone numbers", `{"name":"A","timezone":"Asia/Kolkata","phone":"080 4123 4567 / 98450 12345"}`, 422, CodeInvalidSetting, "phone"},
		{"an email with no domain", `{"name":"A","timezone":"Asia/Kolkata","email":"hello@"}`, 422, CodeInvalidSetting, "email"},
		{"an unknown field", `{"name":"A","timezone":"Asia/Kolkata","currency":"USD"}`, 400, CodeInvalidRequest, ""},
	}
	for _, tt := range refusals {
		t.Run(tt.name, func(t *testing.T) {
			status, _, apiErr := call(http.MethodPut, "/api/v1/settings/venue", tt.body, owner)
			if status != tt.status || apiErr.Code != tt.code || apiErr.Field != tt.field {
				t.Errorf("%d %s %q, want %d %s %q", status, apiErr.Code, apiErr.Field, tt.status, tt.code, tt.field)
			}
		})
	}
	if _, out, _ = call(http.MethodGet, "/api/v1/settings", "", owner); out.Venue.Name != "Blue Door" || out.Venue.Currency == "USD" || out.Venue.FSSAI != "11223344556677" {
		t.Errorf("a refused change was kept: %+v", out.Venue)
	}
	// A screen from before the FSSAI number does not send it, and leaves it
	// alone; an empty one clears it.
	if _, out, _ = call(http.MethodPut, "/api/v1/settings/venue", `{"name":"Blue Door","timezone":"Europe/London"}`, owner); out.Venue.FSSAI != "11223344556677" ||
		out.Venue.Address == "" || out.Venue.Phone == "" || out.Venue.Email == "" {
		t.Errorf("a save without fssai or the address changed them: %+v", out.Venue)
	}
	if _, out, _ = call(http.MethodPut, "/api/v1/settings/venue", `{"name":"Blue Door","timezone":"Europe/London","address":"","phone":"","email":""}`, owner); out.Venue.Address != "" ||
		out.Venue.Phone != "" || out.Venue.Email != "" || out.Venue.FSSAI == "" {
		t.Errorf("empty address, phone and email did not clear just them: %+v", out.Venue)
	}
	if _, out, _ = call(http.MethodPut, "/api/v1/settings/venue", `{"name":"Blue Door","timezone":"Europe/London","fssai":""}`, owner); out.Venue.FSSAI != "" {
		t.Errorf("an empty fssai did not clear it: %+v", out.Venue)
	}

	t.Run("a cashier cannot read or change them", func(t *testing.T) {
		cashier := w.asStaff(w.signIn(t, "2468").Token)
		for _, req := range [][2]string{{http.MethodGet, "/api/v1/settings"}, {http.MethodPut, "/api/v1/settings/venue"}} {
			if rec := send(w.handler, req[0], req[1], `{"name":"X","timezone":"Asia/Kolkata"}`, cashier); rec.Code != http.StatusForbidden {
				t.Errorf("%s %s: %d", req[0], req[1], rec.Code)
			}
		}
	})

	t.Run("a device with nobody signed in reads the name and no more", func(t *testing.T) {
		rec := send(w.handler, http.MethodGet, "/api/v1/venue", "", w.asDevice())
		var name venueNameResponse
		// The zone is the one the owner just set: the status bar's clock reads in it,
		// and a screen's "today" starts at the venue's day start (ADR-385).
		if rec.Code != http.StatusOK || json.Unmarshal(rec.Body.Bytes(), &name) != nil || name.Name != "Blue Door" || name.Timezone != "Europe/London" ||
			name.DayStart != "04:00" {
			t.Fatalf("%d %s", rec.Code, rec.Body)
		}
		if rec := send(w.handler, http.MethodGet, "/api/v1/settings", "", w.asDevice()); rec.Code != http.StatusUnauthorized {
			t.Errorf("settings with nobody signed in: %d", rec.Code)
		}
		if rec := send(w.handler, http.MethodGet, "/api/v1/venue", "", nil); rec.Code != http.StatusUnauthorized {
			t.Errorf("the venue name with no device: %d", rec.Code)
		}
		if rec := send(w.handler, http.MethodPost, "/api/v1/venue", "", w.asDevice()); rec.Code != http.StatusMethodNotAllowed {
			t.Errorf("POST /venue: %d", rec.Code)
		}
	})
}

// TestTaxSettingsOverHTTP: the owner reads the tax profile, changes it and
// the tax classes, and each refusal comes back with its code and field.
func TestTaxSettingsOverHTTP(t *testing.T) {
	w := newTill(t)
	svc, err := settings.New(settings.Options{DB: w.db})
	if err != nil {
		t.Fatal(err)
	}
	w.rebuild(t, WithSettings(svc))
	owner := w.asStaff(w.signInAs(t, "stf_PRIYA001", "2468").Token)

	call := func(method, path, body string) (int, taxSettingsResponse, Error) {
		t.Helper()
		rec := send(w.handler, method, path, body, owner)
		if rec.Code >= 400 {
			return rec.Code, taxSettingsResponse{}, errorOf(t, rec)
		}
		var out taxSettingsResponse
		if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
			t.Fatalf("%s %s: %v: %s", method, path, err, rec.Body)
		}
		return rec.Code, out, Error{}
	}

	status, out, _ := call(http.MethodGet, "/api/v1/settings/tax", "")
	if status != http.StatusOK || out.Profile == "" || out.Classes == nil || out.ItemsWithoutHSN == nil || out.Jurisdiction == nil {
		t.Fatalf("read: %d %+v", status, out)
	}

	status, out, _ = call(http.MethodPut, "/api/v1/settings/tax",
		`{"profile":"gst_in","registration_id":"29abcde1234f1zw","pricing":"inclusive"}`)
	if status != http.StatusOK || out.Profile != "gst_in" || out.RegistrationID != "29ABCDE1234F1ZW" || out.StateCode != "29" || !out.NeedsHSN || out.RatesByPlace {
		t.Fatalf("gst: %d %+v", status, out)
	}
	// A GSTIN with a character wrong is refused under its field, unless the
	// owner keeps it (ES-2, ADR-603).
	if status, _, apiErr := call(http.MethodPut, "/api/v1/settings/tax",
		`{"profile":"gst_in","registration_id":"29ABCDE1234F1Z9","pricing":"inclusive"}`); status != http.StatusUnprocessableEntity ||
		apiErr.Field != "registration_id" || !strings.Contains(apiErr.Message, "likely mistyped") {
		t.Fatalf("a GSTIN typo: %d %+v", status, apiErr)
	}
	status, out, _ = call(http.MethodPut, "/api/v1/settings/tax",
		`{"profile":"gst_in","registration_id":"29ABCDE1234F1Z9","pricing":"inclusive","keep_gstin":true}`)
	if status != http.StatusOK || out.RegistrationID != "29ABCDE1234F1Z9" {
		t.Fatalf("a GSTIN kept: %d %+v", status, out)
	}
	status, out, _ = call(http.MethodPut, "/api/v1/settings/tax",
		`{"profile":"sales_tax_us","jurisdiction":[{"name":"CA","rate":7250}]}`)
	if status != http.StatusOK || out.Pricing != "exclusive" || len(out.Jurisdiction) != 1 || out.Jurisdiction[0].Rate != 7250 || out.StateCode != "" {
		t.Fatalf("us: %d %+v", status, out)
	}

	status, out, _ = call(http.MethodPost, "/api/v1/settings/tax-classes", `{"name":"Zero-rated food","rate":0}`)
	if status != http.StatusCreated || len(out.Classes) == 0 {
		t.Fatalf("created: %d %+v", status, out)
	}
	class := out.Classes[len(out.Classes)-1]
	if class.Name != "Zero-rated food" || !class.Active {
		t.Fatalf("created: %+v", class)
	}
	path := fmt.Sprintf("/api/v1/settings/tax-classes/%d", class.ID)
	_, out, _ = call(http.MethodPut, path, `{"name":"Food","rate":5000}`)
	if c := out.Classes[len(out.Classes)-1]; c.Name != "Food" || c.Rate != 5000 {
		t.Fatalf("updated: %+v", c)
	}
	// Its prices include tax (ADR-684), and a save that leaves the word out
	// says they do not: a PUT is the whole class.
	if c := out.Classes[len(out.Classes)-1]; c.IncludesTax {
		t.Fatalf("a class says its prices include tax unasked: %+v", c)
	}
	_, out, _ = call(http.MethodPut, path, `{"name":"Food","rate":18000,"includes_tax":true}`)
	if c := out.Classes[len(out.Classes)-1]; !c.IncludesTax || c.Rate != 18000 {
		t.Fatalf("marked: %+v", c)
	}
	_, out, _ = call(http.MethodPut, path, `{"name":"Food","rate":5000}`)
	if c := out.Classes[len(out.Classes)-1]; c.IncludesTax {
		t.Fatalf("unmarked: %+v", c)
	}
	_, out, _ = call(http.MethodPost, path+"/retire", "")
	if out.Classes[len(out.Classes)-1].Active {
		t.Fatal("retired, and still active")
	}
	_, out, _ = call(http.MethodPost, path+"/restore", "")
	if !out.Classes[len(out.Classes)-1].Active {
		t.Fatal("brought back, and still retired")
	}

	refusals := []struct {
		name, method, path, body string
		status                   int
		code                     ErrorCode
		field                    string
	}{
		{"an unknown profile", http.MethodPut, "/api/v1/settings/tax", `{"profile":"gst"}`, 422, CodeInvalidSetting, "profile"},
		{"gst with no gstin", http.MethodPut, "/api/v1/settings/tax", `{"profile":"gst_in"}`, 422, CodeInvalidSetting, "registration_id"},
		{"a class with no name", http.MethodPost, "/api/v1/settings/tax-classes", `{"name":"","rate":0}`, 422, CodeInvalidSetting, "name"},
		{"a class named twice", http.MethodPost, "/api/v1/settings/tax-classes", `{"name":"food","rate":0}`, 409, CodeTaxClassNameTaken, "name"},
		{"an exempt class whose prices include tax", http.MethodPost, "/api/v1/settings/tax-classes",
			`{"name":"Milk","rate":0,"exempt":true,"includes_tax":true}`, 422, CodeInvalidSetting, "includes_tax"},
		{"no such class", http.MethodPut, "/api/v1/settings/tax-classes/999", `{"name":"X","rate":0}`, 404, CodeTaxClassNotFound, ""},
		{"retiring no such class", http.MethodPost, "/api/v1/settings/tax-classes/999/retire", "", 404, CodeTaxClassNotFound, ""},
	}
	for _, tt := range refusals {
		t.Run(tt.name, func(t *testing.T) {
			status, _, apiErr := call(tt.method, tt.path, tt.body)
			if status != tt.status || apiErr.Code != tt.code || apiErr.Field != tt.field {
				t.Errorf("%d %s %q, want %d %s %q", status, apiErr.Code, apiErr.Field, tt.status, tt.code, tt.field)
			}
		})
	}

	t.Run("a ticket open holds back a change of profile", func(t *testing.T) {
		if _, err := w.db.Writer().ExecContext(context.Background(),
			`INSERT INTO orders (public_id, venue_id, channel, status, last_seq, opened_at, updated_at)
			 VALUES ('ord_OPENTAX1', 1, 'counter', 'open', 1, ?, ?)`, seededAt, seededAt); err != nil {
			t.Fatal(err)
		}
		status, _, apiErr := call(http.MethodPut, "/api/v1/settings/tax", `{"profile":"none"}`)
		if status != 409 || apiErr.Code != CodeTicketsOpen {
			t.Errorf("%d %s", status, apiErr.Code)
		}
	})

	t.Run("a cashier cannot read or change the tax", func(t *testing.T) {
		cashier := w.asStaff(w.signIn(t, "2468").Token)
		for _, req := range [][2]string{
			{http.MethodGet, "/api/v1/settings/tax"}, {http.MethodPut, "/api/v1/settings/tax"},
			{http.MethodPost, "/api/v1/settings/tax-classes"}, {http.MethodPost, "/api/v1/settings/tax-classes/1/retire"},
		} {
			if rec := send(w.handler, req[0], req[1], `{"profile":"none"}`, cashier); rec.Code != http.StatusForbidden {
				t.Errorf("%s %s: %d", req[0], req[1], rec.Code)
			}
		}
	})
}

// TestNumberingSettingsOverHTTP: the owner reads how invoices are numbered,
// changes it, and each refusal comes back with its code and field.
func TestNumberingSettingsOverHTTP(t *testing.T) {
	w := newTill(t)
	svc, err := settings.New(settings.Options{DB: w.db})
	if err != nil {
		t.Fatal(err)
	}
	w.rebuild(t, WithSettings(svc))
	owner := w.asStaff(w.signInAs(t, "stf_PRIYA001", "2468").Token)

	call := func(method, body string) (int, numberingResponse, Error) {
		t.Helper()
		rec := send(w.handler, method, "/api/v1/settings/numbering", body, owner)
		if rec.Code >= 400 {
			return rec.Code, numberingResponse{}, errorOf(t, rec)
		}
		var out numberingResponse
		if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
			t.Fatalf("%s: %v: %s", method, err, rec.Body)
		}
		return rec.Code, out, Error{}
	}

	status, out, _ := call(http.MethodGet, "")
	if status != http.StatusOK || out.InvoiceSeries != "INV" || out.CreditSeries != "CN" || out.Template == "" ||
		out.NextInvoiceNo == "" || out.NextCreditNo == "" || out.Currency == "" || out.MaxRoundingStep < 1 || out.FYLocked {
		t.Fatalf("read: %d %+v", status, out)
	}

	body := `{"invoice_series":"nf","credit_series":"CR","invoice_prefix":"","credit_prefix":"","template":"",` +
		`"financial_year_start_month":1,"cash_rounding_step":1}`
	status, out, _ = call(http.MethodPut, body)
	if status != http.StatusOK || out.InvoiceSeries != "NF" || out.InvoicePrefix != "NF" || out.CreditPrefix != "CR" ||
		out.FinancialYearStartMonth != 1 || out.CashRoundingStep != 1 {
		t.Fatalf("saved: %d %+v", status, out)
	}

	refusals := []struct {
		name, body string
		status     int
		code       ErrorCode
		field      string
	}{
		{"no year in the template", `{"template":"{prefix}-{seq}","financial_year_start_month":1,"cash_rounding_step":1}`, 422, CodeInvalidSetting, "template"},
		{"the same series for both", `{"invoice_series":"A","credit_series":"A","financial_year_start_month":1,"cash_rounding_step":1}`, 422, CodeInvalidSetting, "credit_series"},
		{"a month that is not", `{"financial_year_start_month":13,"cash_rounding_step":1}`, 422, CodeInvalidSetting, "financial_year_start_month"},
		{"an unknown field", `{"financial_year_start_month":1,"cash_rounding_step":1,"currency":"USD"}`, 400, CodeInvalidRequest, ""},
	}
	for _, tt := range refusals {
		t.Run(tt.name, func(t *testing.T) {
			status, _, apiErr := call(http.MethodPut, tt.body)
			if status != tt.status || apiErr.Code != tt.code || apiErr.Field != tt.field {
				t.Errorf("%d %s %q, want %d %s %q", status, apiErr.Code, apiErr.Field, tt.status, tt.code, tt.field)
			}
		})
	}

	t.Run("once a number is issued the year is fixed and a repeated number is refused", func(t *testing.T) {
		ctx := context.Background()
		if _, err := w.db.Writer().ExecContext(ctx,
			`INSERT INTO orders (public_id, venue_id, channel, status, last_seq, opened_at, updated_at)
			 VALUES ('ord_NUMBER01', 1, 'counter', 'closed', 1, ?, ?)`, seededAt, seededAt); err != nil {
			t.Fatal(err)
		}
		if _, err := w.db.Writer().ExecContext(ctx, `INSERT INTO invoice_series (venue_id, series, fy_start, last_seq) VALUES (1, 'NF', 2026, 1)`); err != nil {
			t.Fatal(err)
		}
		if _, err := w.db.Writer().ExecContext(ctx,
			`INSERT INTO invoices (venue_id, order_id, series, fy_start, seq, invoice_no, issued_at)
			 VALUES (1, 1, 'NF', 2026, 1, 'NF/26/000001', ?)`, seededAt); err != nil {
			t.Fatal(err)
		}
		status, out, _ := call(http.MethodGet, "")
		if !out.FYLocked {
			t.Fatalf("not locked: %d %+v", status, out)
		}
		status, _, apiErr := call(http.MethodPut, `{"invoice_series":"NF","financial_year_start_month":4,"cash_rounding_step":1}`)
		if status != 409 || apiErr.Code != CodeNumberingLocked || apiErr.Field != "financial_year_start_month" {
			t.Errorf("moving the year: %d %s %q", status, apiErr.Code, apiErr.Field)
		}
	})

	t.Run("a cashier cannot read or change it", func(t *testing.T) {
		cashier := w.asStaff(w.signIn(t, "2468").Token)
		for _, method := range []string{http.MethodGet, http.MethodPut} {
			if rec := send(w.handler, method, "/api/v1/settings/numbering", body, cashier); rec.Code != http.StatusForbidden {
				t.Errorf("%s: %d", method, rec.Code)
			}
		}
	})
}

// TestRulesSettingsOverHTTP: the owner reads how shifts and tips are run,
// changes it, and each refusal comes back with its code and field.
func TestRulesSettingsOverHTTP(t *testing.T) {
	w := newTill(t)
	svc, err := settings.New(settings.Options{DB: w.db})
	if err != nil {
		t.Fatal(err)
	}
	w.rebuild(t, WithSettings(svc))
	owner := w.asStaff(w.signInAs(t, "stf_PRIYA001", "2468").Token)

	call := func(method, body string) (int, rulesResponse, Error) {
		t.Helper()
		rec := send(w.handler, method, "/api/v1/settings/rules", body, owner)
		if rec.Code >= 400 {
			return rec.Code, rulesResponse{}, errorOf(t, rec)
		}
		var out rulesResponse
		if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
			t.Fatalf("%s: %v: %s", method, err, rec.Body)
		}
		return rec.Code, out, Error{}
	}

	status, out, _ := call(http.MethodGet, "")
	if status != http.StatusOK || out.DayStart != "04:00" || out.VarianceThreshold != 0 || out.TipRule != "even" ||
		out.TicketLateMinutes != 20 || out.TipRoleWeights == nil || out.Currency != "INR" || out.OpenShiftDay != "" ||
		out.TipsMaxPercent == nil || *out.TipsMaxPercent != 50 {
		t.Fatalf("read: %d %+v", status, out)
	}
	if !slices.Contains(out.Roles, "owner") || !slices.Contains(out.Roles, "cashier") {
		t.Fatalf("the roles a weight may name: %v", out.Roles)
	}

	body := `{"day_start":"05:30","variance_threshold":5000,"tip_rule":"role_weight",` +
		`"tip_role_weights":{"owner":3,"cashier":1},"ticket_late_minutes":12,"tips_max_percent":0}`
	status, out, _ = call(http.MethodPut, body)
	if status != http.StatusOK || out.DayStart != "05:30" || out.VarianceThreshold != 5000 || out.TipRule != "role_weight" ||
		out.TipRoleWeights["owner"] != 3 || out.TipRoleWeights["cashier"] != 1 || out.TicketLateMinutes != 12 ||
		out.TipsMaxPercent == nil || *out.TipsMaxPercent != 0 {
		t.Fatalf("saved: %d %+v", status, out)
	}
	// The till reads the ceiling with the venue's name (ADR-261).
	rec := send(w.handler, http.MethodGet, "/api/v1/venue", "", w.asDevice())
	var venue venueNameResponse
	if rec.Code != http.StatusOK || json.Unmarshal(rec.Body.Bytes(), &venue) != nil || venue.TipsMaxPercent != 0 {
		t.Fatalf("the venue after a ceiling of 0: %d %s", rec.Code, rec.Body)
	}

	refusals := []struct {
		name, body string
		status     int
		code       ErrorCode
		field      string
	}{
		{"a day start that is not a time", `{"day_start":"dawn","ticket_late_minutes":20}`, 422, CodeInvalidSetting, "day_start"},
		{"a negative threshold", `{"variance_threshold":-1,"ticket_late_minutes":20}`, 422, CodeInvalidSetting, "variance_threshold"},
		{"a tip rule that does not exist", `{"tip_rule":"coin_toss","ticket_late_minutes":20}`, 422, CodeInvalidSetting, "tip_rule"},
		{"a weight for a role that is not here", `{"tip_role_weights":{"barista":2},"ticket_late_minutes":20}`, 422, CodeInvalidSetting, "tip_role_weights"},
		{"role weights with no weights", `{"tip_rule":"role_weight","ticket_late_minutes":20}`, 422, CodeInvalidSetting, "tip_role_weights"},
		{"no minutes", `{}`, 422, CodeInvalidSetting, "ticket_late_minutes"},
		{"a tip ceiling past 1000", `{"ticket_late_minutes":20,"tips_max_percent":1001}`, 422, CodeInvalidSetting, "tips_max_percent"},
		{"a negative tip ceiling", `{"ticket_late_minutes":20,"tips_max_percent":-5}`, 422, CodeInvalidSetting, "tips_max_percent"},
		{"an unknown field", `{"ticket_late_minutes":20,"currency":"USD"}`, 400, CodeInvalidRequest, ""},
	}
	for _, tt := range refusals {
		t.Run(tt.name, func(t *testing.T) {
			status, _, apiErr := call(http.MethodPut, tt.body)
			if status != tt.status || apiErr.Code != tt.code || apiErr.Field != tt.field {
				t.Errorf("%d %s %q, want %d %s %q", status, apiErr.Code, apiErr.Field, tt.status, tt.code, tt.field)
			}
		})
	}
	if _, out, _ = call(http.MethodGet, ""); out.DayStart != "05:30" || out.TipRule != "role_weight" {
		t.Errorf("a refused update changed the rules: %+v", out)
	}

	// A role at 0 takes no share (Phase 20 Task 52, EC-15): saved and read
	// back as 0. Every role at 0 is refused, in words that say what to do.
	t.Run("a role at 0", func(t *testing.T) {
		status, saved, apiErr := call(http.MethodPut, `{"tip_rule":"role_weight","tip_role_weights":{"owner":0,"cashier":2},"ticket_late_minutes":20}`)
		if w, ok := saved.TipRoleWeights["owner"]; status != http.StatusOK || !ok || w != 0 || saved.TipRoleWeights["cashier"] != 2 {
			t.Fatalf("%d %+v %+v", status, saved, apiErr)
		}
		if status, _, apiErr = call(http.MethodPut, `{"tip_rule":"role_weight","tip_role_weights":{"owner":-1},"ticket_late_minutes":20}`); status != 422 || apiErr.Field != "tip_role_weights" ||
			!strings.Contains(apiErr.Message, "from 0 to 100") {
			t.Errorf("a weight below 0: %d %+v", status, apiErr)
		}
		zero := map[string]int64{}
		for _, r := range saved.Roles {
			zero[r] = 0
		}
		body, _ := json.Marshal(map[string]any{"tip_rule": "role_weight", "tip_role_weights": zero, "ticket_late_minutes": 20})
		if status, _, apiErr = call(http.MethodPut, string(body)); status != 422 || apiErr.Field != "tip_role_weights" || !strings.Contains(apiErr.Message, "above 0") {
			t.Errorf("every role at 0: %d %+v", status, apiErr)
		}
	})

	t.Run("a cashier cannot read or change them", func(t *testing.T) {
		cashier := w.asStaff(w.signIn(t, "2468").Token)
		for _, method := range []string{http.MethodGet, http.MethodPut} {
			if rec := send(w.handler, method, "/api/v1/settings/rules", body, cashier); rec.Code != http.StatusForbidden {
				t.Errorf("%s: %d", method, rec.Code)
			}
		}
	})
	t.Run("another verb is not allowed", func(t *testing.T) {
		if rec := send(w.handler, http.MethodDelete, "/api/v1/settings/rules", "", owner); rec.Code != http.StatusMethodNotAllowed {
			t.Errorf("DELETE: %d", rec.Code)
		}
	})
}

// TestReceiptSettingsOverHTTP: the owner reads the receipt template, changes
// it, and each refusal comes back with its code and field.
func TestReceiptSettingsOverHTTP(t *testing.T) {
	w := newTill(t)
	svc, err := settings.New(settings.Options{DB: w.db})
	if err != nil {
		t.Fatal(err)
	}
	w.rebuild(t, WithSettings(svc))
	owner := w.asStaff(w.signInAs(t, "stf_PRIYA001", "2468").Token)

	call := func(method, body string) (int, receiptResponse, Error) {
		t.Helper()
		rec := send(w.handler, method, "/api/v1/settings/receipt", body, owner)
		if rec.Code >= 400 {
			return rec.Code, receiptResponse{}, errorOf(t, rec)
		}
		var out receiptResponse
		if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
			t.Fatalf("%s: %v: %s", method, err, rec.Body)
		}
		return rec.Code, out, Error{}
	}

	status, out, _ := call(http.MethodGet, "")
	if status != http.StatusOK || out.Header == nil || len(out.Header) != 0 || out.Footer == nil || out.HideBarcode ||
		out.HideOrderRef || out.HideModifiers || out.MaxLines != 4 || out.MaxLineChars != 48 {
		t.Fatalf("read: %d %+v", status, out)
	}

	body := `{"header":["  Unit 4, MG Road ","","Tel 080 1234 5678"],"footer":["Thank you!"],"hide_barcode":true}`
	status, out, _ = call(http.MethodPut, body)
	if status != http.StatusOK || !slices.Equal(out.Header, []string{"Unit 4, MG Road", "Tel 080 1234 5678"}) ||
		!slices.Equal(out.Footer, []string{"Thank you!"}) || !out.HideBarcode || out.HideOrderRef || out.HideModifiers {
		t.Fatalf("saved: %d %+v", status, out)
	}

	refusals := []struct {
		name, body string
		status     int
		code       ErrorCode
		field      string
	}{
		{"too many header lines", `{"header":["1","2","3","4","5"]}`, 422, CodeInvalidSetting, "header"},
		{"a line that is too long", `{"footer":["` + strings.Repeat("a", 49) + `"]}`, 422, CodeInvalidSetting, "footer"},
		{"text the printer cannot print", `{"header":["स्वागत"]}`, 422, CodeInvalidSetting, "header"},
		{"an unknown field", `{"header":[],"logo":"x"}`, 400, CodeInvalidRequest, ""},
		{"lines that are not a list", `{"header":"Unit 4"}`, 400, CodeInvalidRequest, ""},
	}
	for _, tt := range refusals {
		t.Run(tt.name, func(t *testing.T) {
			status, _, apiErr := call(http.MethodPut, tt.body)
			if status != tt.status || apiErr.Code != tt.code || apiErr.Field != tt.field {
				t.Errorf("%d %s %q, want %d %s %q", status, apiErr.Code, apiErr.Field, tt.status, tt.code, tt.field)
			}
		})
	}
	if _, out, _ = call(http.MethodGet, ""); !out.HideBarcode || len(out.Header) != 2 {
		t.Errorf("a refused update changed the template: %+v", out)
	}

	t.Run("a cashier cannot read or change it", func(t *testing.T) {
		cashier := w.asStaff(w.signIn(t, "2468").Token)
		for _, method := range []string{http.MethodGet, http.MethodPut} {
			if rec := send(w.handler, method, "/api/v1/settings/receipt", body, cashier); rec.Code != http.StatusForbidden {
				t.Errorf("%s: %d", method, rec.Code)
			}
		}
	})
	t.Run("another verb is not allowed", func(t *testing.T) {
		if rec := send(w.handler, http.MethodDelete, "/api/v1/settings/receipt", "", owner); rec.Code != http.StatusMethodNotAllowed {
			t.Errorf("DELETE: %d", rec.Code)
		}
	})
}

// TestNumberingPreviewOverHTTP: the screen's live preview answers with the next
// numbers a body would give and saves nothing; a body a save would refuse comes
// back with its field.
func TestNumberingPreviewOverHTTP(t *testing.T) {
	w := newTill(t)
	svc, err := settings.New(settings.Options{DB: w.db})
	if err != nil {
		t.Fatal(err)
	}
	w.rebuild(t, WithSettings(svc))
	owner := w.asStaff(w.signInAs(t, "stf_PRIYA001", "2468").Token)
	const path = "/api/v1/settings/numbering/preview"

	body := `{"invoice_series":"nf","credit_series":"CR","template":"{prefix}/{fy:short}/{seq:04d}","financial_year_start_month":1,"cash_rounding_step":1}`
	rec := send(w.handler, http.MethodPost, path, body, owner)
	var out numberingResponse
	if rec.Code != http.StatusOK || json.Unmarshal(rec.Body.Bytes(), &out) != nil || out.NextInvoiceNo == "" ||
		out.InvoicePrefix != "NF" || out.NextCreditNo == "" || out.FinancialYearStartMonth != 1 {
		t.Fatalf("preview: %d %s", rec.Code, rec.Body)
	}

	rec = send(w.handler, http.MethodGet, "/api/v1/settings/numbering", "", owner)
	var saved numberingResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &saved); err != nil || saved.InvoiceSeries != "INV" || saved.FinancialYearStartMonth != 4 {
		t.Fatalf("a preview saved something: %d %s", rec.Code, rec.Body)
	}

	rec = send(w.handler, http.MethodPost, path, `{"template":"{prefix}-{seq}","financial_year_start_month":1,"cash_rounding_step":1}`, owner)
	if apiErr := errorOf(t, rec); rec.Code != 422 || apiErr.Code != CodeInvalidSetting || apiErr.Field != "template" {
		t.Errorf("a template with no year: %d %s %q", rec.Code, apiErr.Code, apiErr.Field)
	}
	if rec = send(w.handler, http.MethodGet, path, "", owner); rec.Code != http.StatusMethodNotAllowed {
		t.Errorf("GET on the preview: %d", rec.Code)
	}
	cashier := w.asStaff(w.signIn(t, "2468").Token)
	if rec = send(w.handler, http.MethodPost, path, body, cashier); rec.Code != http.StatusForbidden {
		t.Errorf("a cashier: %d", rec.Code)
	}
}

func TestNamesLine(t *testing.T) {
	tests := []struct {
		name  string
		names []string
		want  string
	}{
		{"none", nil, ""},
		{"one", []string{"Dosa"}, "Dosa"},
		{"at the limit", []string{"a", "b", "c"}, "a, b, c"},
		{"over it", []string{"a", "b", "c", "d", "e"}, "a, b, c and 2 more"},
	}
	for _, tt := range tests {
		if got := namesLine(tt.names, 3); got != tt.want {
			t.Errorf("%s: namesLine = %q, want %q", tt.name, got, tt.want)
		}
	}
}

// TestTheVenueSaysWhetherItHasEBills (Phase 19 Task 15d2b): a paired
// device learns with the venue's name whether an invoice's e-bill reaches a
// guest's phone, so the till offers Send the e-bill only then.
func TestTheVenueSaysWhetherItHasEBills(t *testing.T) {
	w := newTill(t)
	svc, err := settings.New(settings.Options{DB: w.db})
	if err != nil {
		t.Fatal(err)
	}
	ebills := func() bool {
		t.Helper()
		rec := send(w.handler, http.MethodGet, "/api/v1/venue", "", w.asDevice())
		var v venueNameResponse
		if rec.Code != http.StatusOK || json.Unmarshal(rec.Body.Bytes(), &v) != nil {
			t.Fatalf("venue: %d %s", rec.Code, rec.Body)
		}
		return v.EBills
	}
	w.rebuild(t, WithSettings(svc))
	if ebills() {
		t.Error("a venue with no public address has e-bills")
	}
	w.rebuild(t, WithSettings(svc), WithPublicURL(func() string { return "https://cafe.example" }), WithGuests(nil, "/order/"))
	if !ebills() {
		t.Error("a venue with a public address has no e-bills")
	}
}

// TestTheVenueSaysWhetherATillShowsAUPICode (Phase 20 Task 38a, ADR-656): a
// paired device learns with the venue's name whether a UPI code can be
// shown for a payment, so the till asks for one, and keeps its place, only
// where the venue has said where it is paid.
func TestTheVenueSaysWhetherATillShowsAUPICode(t *testing.T) {
	w := newTill(t)
	svc, err := settings.New(settings.Options{DB: w.db})
	if err != nil {
		t.Fatal(err)
	}
	w.rebuild(t, WithSettings(svc))
	upiCode := func() bool {
		t.Helper()
		rec := send(w.handler, http.MethodGet, "/api/v1/venue", "", w.asDevice())
		var v venueNameResponse
		if rec.Code != http.StatusOK || json.Unmarshal(rec.Body.Bytes(), &v) != nil {
			t.Fatalf("venue: %d %s", rec.Code, rec.Body)
		}
		return v.UPICode
	}
	if upiCode() {
		t.Error("a venue with no UPI address shows a code")
	}
	if err := svc.UpdatePayments(context.Background(), 1, settings.PaymentsInput{UPIAddress: "cafe@okbank"}); err != nil {
		t.Fatal(err)
	}
	if !upiCode() {
		t.Error("a venue with a UPI address shows no code")
	}
}
