package api

import (
	"bytes"
	"encoding/json"
	"image"
	"image/color"
	"image/png"
	"maps"
	"net/http"
	"strings"
	"testing"

	"github.com/mez-pos/mez/internal/service/settings"
)

// TestTheLogoOverHTTP: a PNG put as the logo answers with the receipt and
// its logo as it prints; the preview draws it first; a body that is not a
// PNG or JPEG is 415, one over the limit 413, a blank picture 422 on logo;
// DELETE takes it off (Phase 19 Task 16b1, ADR-468).
func TestTheLogoOverHTTP(t *testing.T) {
	w := newTill(t)
	svc, err := settings.New(settings.Options{DB: w.db})
	if err != nil {
		t.Fatal(err)
	}
	w.rebuild(t, WithSettings(svc))
	owner := w.asStaff(w.signInAs(t, "stf_PRIYA001", "2468").Token)
	const path = "/api/v1/settings/receipt/logo"
	as := func(contentType string) map[string]string {
		h := maps.Clone(owner)
		h["Content-Type"] = contentType
		return h
	}

	rec := send(w.handler, http.MethodPut, path, string(logoPNG(t, 120, 40, false)), as("image/png"))
	var out receiptResponse
	if rec.Code != http.StatusOK || json.Unmarshal(rec.Body.Bytes(), &out) != nil || out.Logo == nil {
		t.Fatalf("put: %d %s", rec.Code, rec.Body)
	}
	// The bar is a third of the picture's height: the white above and
	// below it is trimmed.
	if out.Logo.Width != 120 || out.Logo.Height != 13 || !strings.HasPrefix(out.Logo.Image, "data:image/png;base64,") {
		t.Errorf("logo = %+v", out.Logo)
	}

	rec = send(w.handler, http.MethodPost, "/api/v1/settings/receipt/preview", `{"paper_mm":58}`, owner)
	var preview receiptPreviewResponse
	if rec.Code != http.StatusOK || json.Unmarshal(rec.Body.Bytes(), &preview) != nil || len(preview.Lines) == 0 {
		t.Fatalf("preview: %d %s", rec.Code, rec.Body)
	}
	if first := preview.Lines[0]; first.Image == "" || first.ImageDots != 384 || first.ImageRows != 13 {
		t.Errorf("the preview's first line = %+v", first)
	}

	for _, tt := range []struct {
		name, contentType, body string
		status                  int
	}{
		{"a GIF", "image/gif", "GIF89a", http.StatusUnsupportedMediaType},
		{"over the limit", "image/png", strings.Repeat("x", settings.MaxLogoBytes+1), http.StatusRequestEntityTooLarge},
		{"nothing dark enough", "image/png", string(logoPNG(t, 40, 40, true)), http.StatusUnprocessableEntity},
		{"not a picture", "image/png", "not a picture", http.StatusUnprocessableEntity},
	} {
		rec := send(w.handler, http.MethodPut, path, tt.body, as(tt.contentType))
		var body struct{ Error Error }
		if rec.Code != tt.status || json.Unmarshal(rec.Body.Bytes(), &body) != nil || body.Error.Field != "logo" {
			t.Errorf("%s: %d %s, want %d on logo", tt.name, rec.Code, rec.Body, tt.status)
		}
	}

	rec = send(w.handler, http.MethodDelete, path, "", owner)
	out = receiptResponse{}
	if rec.Code != http.StatusOK || json.Unmarshal(rec.Body.Bytes(), &out) != nil || out.Logo != nil {
		t.Errorf("delete: %d %s", rec.Code, rec.Body)
	}
	if rec := send(w.handler, http.MethodPut, path, string(logoPNG(t, 40, 40, false)), w.asDevice()); rec.Code != http.StatusUnauthorized {
		t.Errorf("nobody signed in: %d", rec.Code)
	}
}

// logoPNG is a w by h PNG, a black bar across its middle, or all white.
func logoPNG(t *testing.T, w, h int, blank bool) []byte {
	t.Helper()
	img := image.NewGray(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			c := color.Gray{255}
			if !blank && y >= h/3 && y < 2*h/3 {
				c = color.Gray{0}
			}
			img.SetGray(x, y, c)
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}
