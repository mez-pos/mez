package api

import (
	"bytes"
	"compress/gzip"
	"io"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"testing/fstest"
)

// A script, a stylesheet and a page the size Vite makes them, which gzip
// makes much smaller, beside files it would not.
var (
	bigScript = strings.Repeat("export function dish(n){return {name:'Masala dosa',price:n*100};}\n", 400)
	bigStyle  = strings.Repeat(".tile{display:grid;padding:12px;border-radius:12px}\n", 400)
	bigPage   = "<!doctype html><title>guest</title>" + strings.Repeat("<link rel=modulepreload href=/assets/x.js>", 60)
)

// readCounting is a bundle that counts how often each file is read whole,
// which is how a gzipped copy is made.
type readCounting struct {
	fstest.MapFS
	mu    sync.Mutex
	reads map[string]int
}

func (c *readCounting) ReadFile(name string) ([]byte, error) {
	c.mu.Lock()
	c.reads[name]++
	c.mu.Unlock()
	return c.MapFS.ReadFile(name)
}

func (c *readCounting) count(name string) int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.reads[name]
}

func gzipBundle() *readCounting {
	return &readCounting{reads: map[string]int{}, MapFS: fstest.MapFS{
		"index.html":                     {Data: []byte(bigPage)},
		"assets/index-ab12cd.js":         {Data: []byte(bigScript)},
		"assets/index-ab12cd.css":        {Data: []byte(bigStyle)},
		"assets/tiny-ab12cd.css":         {Data: []byte("body{}")},
		"assets/geist-ab12cd.woff2":      {Data: bytes.Repeat([]byte{0x77, 0x4f, 0x46, 0x32}, 2000)},
		"icons/mez-180.png":              {Data: []byte{0x89, 'P', 'N', 'G', 0x0d, 0x0a, 0x1a, 0x0a}},
		"guest.webmanifest":              {Data: []byte(`{"name":"` + strings.Repeat("mez ", 200) + `"}`)},
		"assets/mez-app-icon-ab12cd.svg": {Data: []byte("<svg xmlns='http://www.w3.org/2000/svg'>" + strings.Repeat("<path d='M0 0h24v24H0z'/>", 80) + "</svg>")},
	}}
}

func gzipServer(t *testing.T, bundle fs.FS) *Server {
	t.Helper()
	return newTestServer(t, testConfig(), WithStatic(map[string]fs.FS{"/order/": bundle}))
}

func fetch(s *Server, path, acceptEncoding string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodGet, path, nil)
	if acceptEncoding != "" {
		req.Header.Set("Accept-Encoding", acceptEncoding)
	}
	rec := httptest.NewRecorder()
	s.Handler().ServeHTTP(rec, req)
	return rec
}

func gunzip(t *testing.T, body []byte) string {
	t.Helper()
	r, err := gzip.NewReader(bytes.NewReader(body))
	if err != nil {
		t.Fatalf("not gzip: %v", err)
	}
	out, err := io.ReadAll(r)
	if err != nil {
		t.Fatalf("reading the gzip: %v", err)
	}
	return string(out)
}

// TestTextGoesGzippedToABrowserThatAsks (GST-28): what reaches a phone is
// what ADR-063's budget counts, each file with its own type and caching.
func TestTextGoesGzippedToABrowserThatAsks(t *testing.T) {
	s := gzipServer(t, gzipBundle())
	tests := []struct {
		name, path, want, kind, cache string
	}{
		{"script", "/order/assets/index-ab12cd.js", bigScript, "javascript", "immutable"},
		{"stylesheet", "/order/assets/index-ab12cd.css", bigStyle, "text/css", "immutable"},
		{"picture drawn in text", "/order/assets/mez-app-icon-ab12cd.svg", "", "image/svg+xml", "immutable"},
		{"manifest", "/order/guest.webmanifest", "", manifestType, "no-cache"},
		{"the page", "/order/", bigPage, "text/html", "no-cache"},
		{"the page by a route", "/order/t/3tpe5u2w9rmr", bigPage, "text/html", "no-cache"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := fetch(s, tt.path, "gzip, deflate, br")
			if rec.Code != http.StatusOK {
				t.Fatalf("status = %d", rec.Code)
			}
			h := rec.Header()
			if h.Get("Content-Encoding") != "gzip" || h.Get("Vary") != "Accept-Encoding" {
				t.Errorf("encoding %q, vary %q; want gzip, Accept-Encoding", h.Get("Content-Encoding"), h.Get("Vary"))
			}
			if !strings.Contains(h.Get("Content-Type"), tt.kind) || !strings.Contains(h.Get("Cache-Control"), tt.cache) {
				t.Errorf("type %q, cache %q; want %q, %q", h.Get("Content-Type"), h.Get("Cache-Control"), tt.kind, tt.cache)
			}
			// Said, not left to go chunked: a phone on 3G knows by it that it has the whole file.
			body := rec.Body.Bytes()
			if h.Get("Content-Length") != strconv.Itoa(len(body)) {
				t.Errorf("content-length %q for %d bytes", h.Get("Content-Length"), len(body))
			}
			got := gunzip(t, body)
			if tt.want != "" && got != tt.want {
				t.Errorf("gunzipped to %d bytes, not the file's %d", len(got), len(tt.want))
			}
			if tt.want != "" && len(body)*3 > len(tt.want) {
				t.Errorf("%d bytes gzipped of %d: not worth the name", len(body), len(tt.want))
			}
		})
	}
	// The page keeps the headers that keep it from being used by another.
	if got := fetch(s, "/order/", "gzip").Header().Get("Content-Security-Policy"); got != pageCSP {
		t.Errorf("the gzipped page's CSP = %q", got)
	}
}

// TestTextGoesAsItIsToABrowserThatDoesNotAsk: with no gzip asked for, or
// gzip refused, the file as it is, still saying it varies.
func TestTextGoesAsItIsToABrowserThatDoesNotAsk(t *testing.T) {
	s := gzipServer(t, gzipBundle())
	for _, accept := range []string{"", "identity", "gzip;q=0", "br, gzip;q=0.0", "*;q=0"} {
		t.Run("accept "+accept, func(t *testing.T) {
			for path, want := range map[string]string{"/order/assets/index-ab12cd.js": bigScript, "/order/": bigPage} {
				rec := fetch(s, path, accept)
				if rec.Header().Get("Content-Encoding") != "" || rec.Body.String() != want {
					t.Errorf("%s: encoding %q, %d bytes; want the file as it is", path, rec.Header().Get("Content-Encoding"), rec.Body.Len())
				}
				if rec.Header().Get("Vary") != "Accept-Encoding" {
					t.Errorf("%s: vary %q", path, rec.Header().Get("Vary"))
				}
			}
		})
	}
}

// TestWhatGzipCannotShrinkGoesAsItIs: fonts and pictures are compressed
// already, and a file too small to gain goes as it is.
func TestWhatGzipCannotShrinkGoesAsItIs(t *testing.T) {
	s := gzipServer(t, gzipBundle())
	for _, path := range []string{"/order/assets/geist-ab12cd.woff2", "/order/icons/mez-180.png", "/order/assets/tiny-ab12cd.css"} {
		rec := fetch(s, path, "gzip")
		if rec.Code != http.StatusOK || rec.Header().Get("Content-Encoding") != "" {
			t.Errorf("%s: status %d, encoding %q; want it as it is", path, rec.Code, rec.Header().Get("Content-Encoding"))
		}
	}
	if got := fetch(s, "/order/assets/geist-ab12cd.woff2", "gzip").Header().Get("Vary"); got != "" {
		t.Errorf("a font is sent in one form, and says it varies: %q", got)
	}
	if got := fetch(s, "/order/assets/tiny-ab12cd.css", "gzip").Body.String(); got != "body{}" {
		t.Errorf("a tiny stylesheet = %q", got)
	}
}

// TestEachCopyIsMadeOnce: never per request, and once for many at once.
func TestEachCopyIsMadeOnce(t *testing.T) {
	bundle := gzipBundle()
	s := gzipServer(t, bundle)
	var wg sync.WaitGroup
	var asGzip atomic.Int32
	for range 20 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if fetch(s, "/order/assets/index-ab12cd.js", "gzip").Header().Get("Content-Encoding") == "gzip" {
				asGzip.Add(1)
			}
		}()
	}
	wg.Wait()
	for range 3 {
		fetch(s, "/order/assets/index-ab12cd.js", "gzip")
	}
	if asGzip.Load() != 20 || bundle.count("assets/index-ab12cd.js") != 1 {
		t.Errorf("%d of 20 gzipped, the file read %d times; want 20 and once", asGzip.Load(), bundle.count("assets/index-ab12cd.js"))
	}
	if n := bundle.count("assets/index-ab12cd.css"); n != 0 {
		t.Errorf("a file nobody asked for was read %d times", n)
	}
}

// TestAGzippedFileByHeadAndByRange: HEAD says the gzipped length and sends
// nothing; a range is of the gzipped bytes, as RFC 9110 has it; and the
// field on two lines is one list.
func TestAGzippedFileByHeadAndByRange(t *testing.T) {
	s := gzipServer(t, gzipBundle())
	whole := fetch(s, "/order/assets/index-ab12cd.js", "gzip").Body.Bytes()

	head := httptest.NewRequest(http.MethodHead, "/order/assets/index-ab12cd.js", nil)
	head.Header.Set("Accept-Encoding", "gzip")
	rec := httptest.NewRecorder()
	s.Handler().ServeHTTP(rec, head)
	if rec.Code != http.StatusOK || rec.Body.Len() != 0 || rec.Header().Get("Content-Length") != strconv.Itoa(len(whole)) || rec.Header().Get("Content-Encoding") != "gzip" {
		t.Errorf("HEAD: %d, %d bytes, length %q, encoding %q; want 200, none, %d, gzip",
			rec.Code, rec.Body.Len(), rec.Header().Get("Content-Length"), rec.Header().Get("Content-Encoding"), len(whole))
	}

	part := httptest.NewRequest(http.MethodGet, "/order/assets/index-ab12cd.js", nil)
	part.Header.Set("Accept-Encoding", "gzip")
	part.Header.Set("Range", "bytes=0-99")
	rec = httptest.NewRecorder()
	s.Handler().ServeHTTP(rec, part)
	if rec.Code != http.StatusPartialContent || !bytes.Equal(rec.Body.Bytes(), whole[:100]) || rec.Header().Get("Content-Length") != "100" {
		t.Errorf("a range: %d, %d bytes, length %q; want 206 and the gzip's first 100", rec.Code, rec.Body.Len(), rec.Header().Get("Content-Length"))
	}

	lines := httptest.NewRequest(http.MethodGet, "/order/assets/index-ab12cd.js", nil)
	lines.Header.Add("Accept-Encoding", "br")
	lines.Header.Add("Accept-Encoding", "gzip")
	rec = httptest.NewRecorder()
	s.Handler().ServeHTTP(rec, lines)
	if rec.Header().Get("Content-Encoding") != "gzip" {
		t.Errorf("gzip on the field's second line: encoding %q", rec.Header().Get("Content-Encoding"))
	}
}

func TestAcceptsGzip(t *testing.T) {
	tests := []struct {
		header string
		want   bool
	}{
		{"gzip", true},
		{"gzip, deflate, br, zstd", true},
		{"GZIP", true},
		{"x-gzip", true},
		{"br;q=1.0, gzip;q=0.8", true},
		{"gzip;q=0.001", true},
		{"*", true},
		{"br, *;q=0.1", true},
		{"", false},
		{"identity", false},
		{"br, deflate", false},
		{"gzip;q=0", false},
		{"gzip; q=0.000", false},
		{"*;q=0", false},
		{"gzip;q=0, *", false},
		{"*, gzip;q=0", false},
	}
	for _, tt := range tests {
		if got := acceptsGzip(tt.header); got != tt.want {
			t.Errorf("acceptsGzip(%q) = %v, want %v", tt.header, got, tt.want)
		}
	}
}
