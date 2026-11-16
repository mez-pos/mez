//go:build !devclock

package main

import (
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/mez-pos/mez/internal/config"
)

// TestDevClockIgnoredByARelease: in the build a venue runs, the clock's
// variable is nothing. A file a day ahead, and a wildcard address that a sim
// build would refuse, give the PC's clock and no error; the version carries
// no mark, and the server has no flag for it (ADR-538).
func TestDevClockIgnoredByARelease(t *testing.T) {
	path := filepath.Join(t.TempDir(), "clock.txt")
	if err := os.WriteFile(path, []byte("86400"), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("MEZ_DEV_CLOCK_FILE", path)

	for _, serving := range []string{"", "0.0.0.0:7801", "127.0.0.1:7801"} {
		c, err := openClock(slog.Default(), serving)
		if err != nil {
			t.Fatalf("openClock(%q): %v, want the PC's clock", serving, err)
		}
		if _, ok := c.(pcClock); !ok {
			t.Fatalf("openClock(%q) = %T, want pcClock", serving, c)
		}
		if d := time.Until(c.Now()); d > time.Minute || d < -time.Minute {
			t.Fatalf("openClock(%q).Now() is %v from the PC's clock", serving, d)
		}
	}
	if v := buildInfo().Version; strings.Contains(v, "devclock") {
		t.Fatalf("buildInfo().Version = %q, want no devclock mark", v)
	}
	if u := config.Usage(); strings.Contains(strings.ToLower(u), "clock") {
		t.Fatalf("the server's flags mention a clock:\n%s", u)
	}
}
