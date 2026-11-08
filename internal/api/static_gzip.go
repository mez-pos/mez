package api

import (
	"bytes"
	"compress/gzip"
	"fmt"
	"io/fs"
	"log/slog"
	"mime"
	"net/http"
	"path"
	"strconv"
	"strings"
	"sync"
	"time"
)

// The apps' text files, sent gzipped to a browser that asks (Phase 19 Task
// 23b3a, GST-28, ADR-512). ADR-063 holds the guest app to 60 KB gzipped
// because that is what must arrive on a phone before its first screen; the
// server sent the files as they are, three and a half times that. Each copy
// is made once, the first time it is asked for, and kept for the life of the
// process: a bundle is embedded in the binary and never changes under it.

// gzipped is the files worth compressing, by extension: text. Fonts and
// pictures are compressed already, and gzip would only add to them.
var gzipped = map[string]bool{
	".js": true, ".css": true, ".html": true, ".svg": true, ".json": true, ".webmanifest": true, ".txt": true,
}

// gzipStore is one bundle's gzipped copies, by the file's name in it. The map
// is made whole by newGzipStore and only read after, so it needs no lock;
// each copy is made under its own once.
type gzipStore struct {
	fsys  fs.FS
	log   *slog.Logger
	files map[string]*gzipCopy
}

type gzipCopy struct {
	once sync.Once
	// data is the file gzipped, or nil where it could not be read or gzip
	// made it no smaller: then the file goes as it is.
	data []byte
}

// newGzipStore lists the bundle's text files. Nothing is read or compressed
// here: a file is, the first time a browser asks for it gzipped.
func newGzipStore(fsys fs.FS, log *slog.Logger) *gzipStore {
	z := &gzipStore{fsys: fsys, log: log, files: map[string]*gzipCopy{}}
	err := fs.WalkDir(fsys, ".", func(name string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !d.IsDir() && gzipped[path.Ext(name)] {
			z.files[name] = &gzipCopy{}
		}
		return nil
	})
	if err != nil {
		// What the walk did not reach is sent as it is.
		log.Warn("listing a bundle's files to gzip failed", "error", err)
	}
	return z
}

// negotiates says whether name is sent in two forms, by what the browser
// accepts, and so must say it varies by Accept-Encoding.
func (z *gzipStore) negotiates(name string) bool {
	_, ok := z.files[name]
	return ok
}

// get is name gzipped, made the first time it is asked for, or nil when it
// goes as it is.
func (z *gzipStore) get(name string) []byte {
	c, ok := z.files[name]
	if !ok {
		return nil
	}
	c.once.Do(func() {
		data, err := gzipFile(z.fsys, name)
		if err != nil {
			z.log.Error("gzipping a bundle's file failed; it is sent as it is", "file", name, "error", err)
			return
		}
		c.data = data
	})
	return c.data
}

// gzipFile is a file gzipped as tightly as gzip goes, since it is done once;
// nil where that is no smaller than the file.
func gzipFile(fsys fs.FS, name string) ([]byte, error) {
	plain, err := fs.ReadFile(fsys, name)
	if err != nil {
		return nil, fmt.Errorf("reading %s: %w", name, err)
	}
	var buf bytes.Buffer
	w, err := gzip.NewWriterLevel(&buf, gzip.BestCompression)
	if err != nil {
		return nil, fmt.Errorf("gzipping %s: %w", name, err)
	}
	if _, err := w.Write(plain); err != nil {
		return nil, fmt.Errorf("gzipping %s: %w", name, err)
	}
	if err := w.Close(); err != nil {
		return nil, fmt.Errorf("gzipping %s: %w", name, err)
	}
	if buf.Len() >= len(plain) {
		return nil, nil
	}
	return buf.Bytes(), nil
}

// gzipFor is name gzipped for this request, or nil to send it as it is: the
// browser does not take gzip, or the file has no smaller copy. A file sent
// in two forms says it varies by Accept-Encoding either way, so a cache
// between keeps them apart.
func (z *gzipStore) gzipFor(w http.ResponseWriter, r *http.Request, name string) []byte {
	if !z.negotiates(name) {
		return nil
	}
	w.Header().Add("Vary", "Accept-Encoding")
	// The field may come on more than one line; each is part of the list.
	if !acceptsGzip(strings.Join(r.Header.Values("Accept-Encoding"), ",")) {
		return nil
	}
	return z.get(name)
}

// serveGzipped sends a bundle's file gzipped. Its type is named from its
// own extension, as the plain file's is: left to itself, ServeContent would
// sniff the gzip and call it application/x-gzip. Its length is said here:
// ServeContent leaves it out of an encoded answer, which would go chunked,
// with no length for a phone to know it has the whole file by. Ranges and
// conditional requests are ServeContent's, over the gzipped bytes, and it
// sets or drops the length for those itself.
func serveGzipped(w http.ResponseWriter, r *http.Request, name string, data []byte) {
	h := w.Header()
	if h.Get("Content-Type") == "" {
		kind := mime.TypeByExtension(path.Ext(name))
		if kind == "" {
			kind = "application/octet-stream"
		}
		h.Set("Content-Type", kind)
	}
	h.Set("Content-Encoding", "gzip")
	h.Set("Content-Length", strconv.Itoa(len(data)))
	http.ServeContent(w, r, name, time.Time{}, bytes.NewReader(data))
}

// acceptsGzip reads an Accept-Encoding header: gzip (or its old name
// x-gzip) at any weight but zero, or "*" at one where gzip is not named.
// The weight is only ever compared with zero, so it is read as text.
func acceptsGzip(header string) bool {
	named, gzipOK, anyOK := false, false, false
	for _, part := range strings.Split(header, ",") {
		coding, params, _ := strings.Cut(part, ";")
		switch strings.ToLower(strings.TrimSpace(coding)) {
		case "gzip", "x-gzip":
			named = true
			gzipOK = gzipOK || !zeroWeight(params)
		case "*":
			anyOK = !zeroWeight(params)
		}
	}
	return gzipOK || (!named && anyOK)
}

// zeroWeight says whether a coding's parameters give it q=0, which refuses
// it: "q=0", "q=0.0", "q=0.000".
func zeroWeight(params string) bool {
	for _, p := range strings.Split(params, ";") {
		key, value, ok := strings.Cut(strings.TrimSpace(p), "=")
		if ok && strings.EqualFold(strings.TrimSpace(key), "q") {
			value = strings.TrimSpace(value)
			return value != "" && strings.Trim(value, "0.") == ""
		}
	}
	return false
}
