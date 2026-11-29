package main

import (
	"bytes"
	"errors"
	"go/build/constraint"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/mez-pos/mez/internal/config"
)

const devClockPkg = "github.com/mez-pos/mez/internal/devclock"

// TestDevClockNotLinkedIntoARelease asks the go command itself what a
// release links: with no tags and with a release's tags, internal/devclock
// is not among cmd/mez's dependencies, and with the sim build's tag it is,
// so the question is known to see it (ADR-538).
func TestDevClockNotLinkedIntoARelease(t *testing.T) {
	goBin, err := exec.LookPath("go")
	if err != nil {
		t.Skip("no go command on PATH to list the dependencies with")
	}
	root := moduleRoot(t)
	list := func(tags string) string {
		t.Helper()
		cmd := exec.Command(goBin, "list", "-e", "-deps", "-tags="+tags, "./cmd/mez")
		cmd.Dir = root
		var out, stderr bytes.Buffer
		cmd.Stdout, cmd.Stderr = &out, &stderr
		if err := cmd.Run(); err != nil {
			t.Fatalf("go list -tags=%q: %v\n%s", tags, err, stderr.String())
		}
		return out.String()
	}
	links := func(listing string) bool {
		for line := range strings.SplitSeq(listing, "\n") {
			if strings.TrimSpace(line) == devClockPkg {
				return true
			}
		}
		return false
	}
	for _, tags := range []string{"", "frontend", "frontend,tabletapp"} {
		if links(list(tags)) {
			t.Errorf("a build with -tags=%q links internal/devclock: a release would carry a clock that can be moved", tags)
		}
	}
	if !links(list("devclock")) {
		t.Fatal("the sim build does not list internal/devclock either: the listing is broken, not the code")
	}
}

// TestDevClockStaysOutOfTheRelease is ADR-538's fence in the source: every
// Go file in the module that imports internal/devclock, tests included, is
// one no build without the devclock tag compiles, whatever its other tags.
func TestDevClockStaysOutOfTheRelease(t *testing.T) {
	root := moduleRoot(t)
	own := filepath.Join(root, "internal", "devclock")

	scanned, importers := 0, 0
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			switch d.Name() {
			case "node_modules", ".git", "dist", "bin":
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(path, ".go") || filepath.Dir(path) == own {
			return nil
		}
		file, err := parser.ParseFile(token.NewFileSet(), path, nil, parser.ImportsOnly|parser.ParseComments)
		if err != nil {
			return err
		}
		scanned++
		for _, imp := range file.Imports {
			if p, _ := strconv.Unquote(imp.Path.Value); p != devClockPkg {
				continue
			}
			importers++
			if builtWithoutTheTag(t, path) {
				rel, _ := filepath.Rel(root, path)
				t.Errorf("%s imports internal/devclock and a build without the devclock tag compiles it: a release would carry a clock that can be moved (ADR-538). Give it //go:build devclock", rel)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	// A walk that finds nothing passes everything. The tagged file that
	// opens the clock must be among what it found.
	if scanned < 100 || importers == 0 {
		t.Fatalf("scanned %d Go file(s) and found %d importer(s) of the clock: the walk is broken, not the code", scanned, importers)
	}
}

func TestDevClockBuildLinesRead(t *testing.T) {
	tests := []struct {
		name  string
		lines string
		built bool
	}{
		{name: "no line", lines: "", built: true},
		{name: "the tag", lines: "//go:build devclock", built: false},
		{name: "the tag and a platform", lines: "//go:build devclock && windows", built: false},
		{name: "not the tag", lines: "//go:build !devclock", built: true},
		{name: "the tag or another", lines: "//go:build devclock || frontend", built: true},
		{name: "the tag or the absence of another", lines: "//go:build devclock || !foo", built: true},
		{name: "another tag only", lines: "//go:build frontend", built: true},
		{name: "the old form, the tag", lines: "// +build devclock", built: false},
		{name: "the old form, the tag or another", lines: "// +build devclock frontend", built: true},
		{name: "the new form wins over the old", lines: "//go:build devclock\n// +build frontend", built: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "x.go")
			src := tt.lines + "\n\npackage main\n"
			if err := os.WriteFile(path, []byte(src), 0o600); err != nil {
				t.Fatal(err)
			}
			if got := builtWithoutTheTag(t, path); got != tt.built {
				t.Fatalf("builtWithoutTheTag(%q) = %v, want %v", tt.lines, got, tt.built)
			}
		})
	}
}

// builtWithoutTheTag reports whether some build without devclock compiles
// the file: some choice of its other tags makes its constraint true. A file
// named for a platform (x_windows.go) is still built on that platform, so
// its name narrows nothing here.
func builtWithoutTheTag(t *testing.T, path string) bool {
	t.Helper()
	src, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var goBuild constraint.Expr
	var plusBuild []constraint.Expr
	for line := range strings.SplitSeq(string(src), "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "package ") {
			break
		}
		switch {
		case constraint.IsGoBuild(line):
			if goBuild, err = constraint.Parse(line); err != nil {
				t.Fatalf("%s: %v", path, err)
			}
		case constraint.IsPlusBuild(line):
			expr, err := constraint.Parse(line)
			if err != nil {
				t.Fatalf("%s: %v", path, err)
			}
			plusBuild = append(plusBuild, expr)
		}
	}
	// A //go:build line is the constraint when there is one; the old
	// // +build lines, all of them together, only when there is not.
	expr := goBuild
	if expr == nil {
		for _, e := range plusBuild {
			if expr == nil {
				expr = e
			} else {
				expr = &constraint.AndExpr{X: expr, Y: e}
			}
		}
	}
	if expr == nil {
		return true
	}
	return satisfiableWithout(expr, "devclock")
}

// satisfiableWithout reports whether expr can be true with tag false, trying
// every choice of its other tags.
func satisfiableWithout(expr constraint.Expr, tag string) bool {
	var others []string
	seen := map[string]bool{tag: true}
	var walk func(constraint.Expr)
	walk = func(e constraint.Expr) {
		switch x := e.(type) {
		case *constraint.TagExpr:
			if !seen[x.Tag] {
				seen[x.Tag] = true
				others = append(others, x.Tag)
			}
		case *constraint.NotExpr:
			walk(x.X)
		case *constraint.AndExpr:
			walk(x.X)
			walk(x.Y)
		case *constraint.OrExpr:
			walk(x.X)
			walk(x.Y)
		}
	}
	walk(expr)
	if len(others) > 16 {
		return true // too many to try: taken as built, and so refused
	}
	for mask := 0; mask < 1<<len(others); mask++ {
		on := map[string]bool{}
		for i, o := range others {
			on[o] = mask&(1<<i) != 0
		}
		if expr.Eval(func(t string) bool { return t != tag && on[t] }) {
			return true
		}
	}
	return false
}

// TestDevClockNotInAReleaseRecipe: nothing that builds what a venue runs
// names the tag. In the Makefile it may appear only in `sim-build`, `vet`,
// `staticcheck` and `test`, which build nothing a venue runs (ADR-704), and
// in comments, so a variable that `build` or `dist` reads cannot carry it
// either (ADR-538).
func TestDevClockNotInAReleaseRecipe(t *testing.T) {
	root := moduleRoot(t)
	read := func(rel string) string {
		t.Helper()
		b, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(rel)))
		if err != nil {
			t.Fatal(err)
		}
		return strings.ReplaceAll(string(b), "\r\n", "\n")
	}
	for _, rel := range []string{".github/workflows/release.yml", "build/Dockerfile", "build/release.sh", "build/installer/mez.iss"} {
		if strings.Contains(read(rel), "devclock") {
			t.Errorf("%s names the devclock tag: a release would carry a clock that can be moved (ADR-538)", rel)
		}
	}

	makefile := read("Makefile")
	allowed := map[string]bool{}
	for _, target := range []string{"sim-build", "vet", "staticcheck", "test"} {
		recipe := makeRecipe(makefile, target)
		if recipe == "" {
			t.Fatalf("the Makefile has no %s: target to read", target)
		}
		for line := range strings.SplitSeq(recipe, "\n") {
			// The staticcheck recipe reads the sim build's files and may
			// name the tag only where it runs staticcheck: a build line
			// there would pass the fence too, as one in vet or test would.
			if target == "staticcheck" && !strings.Contains(line, "./bin/staticcheck ") {
				continue
			}
			allowed[line] = true
		}
	}
	if !strings.Contains(makeRecipe(makefile, "sim-build"), "devclock") {
		t.Fatal("make sim-build does not name the tag: the recipe read is not the one that builds the sim")
	}
	for n, line := range strings.Split(makefile, "\n") {
		if !strings.Contains(line, "devclock") || strings.HasPrefix(strings.TrimSpace(line), "#") || allowed[line] {
			continue
		}
		t.Errorf("Makefile line %d names the devclock tag outside sim-build, vet, staticcheck and test: %q", n+1, line)
	}
}

// makeRecipe is a Makefile target's line and the recipe under it: the lines
// after it that start with a tab, are blank, or are a conditional's.
func makeRecipe(makefile, target string) string {
	lines := strings.Split(makefile, "\n")
	for i, line := range lines {
		if !strings.HasPrefix(line, target+":") {
			continue
		}
		var b strings.Builder
		b.WriteString(line)
		b.WriteByte('\n')
		for _, next := range lines[i+1:] {
			conditional := strings.HasPrefix(next, "ifeq") || strings.HasPrefix(next, "else") || strings.HasPrefix(next, "endif")
			if next != "" && !strings.HasPrefix(next, "\t") && !conditional {
				break
			}
			b.WriteString(next)
			b.WriteByte('\n')
		}
		return b.String()
	}
	return ""
}

// TestDevClockServesNobodyOutside: a moved clock is refused with a relay
// (written in the settings, or from a pairing) and with a payment gateway,
// and runs with neither (ADR-538).
func TestDevClockServesNobodyOutside(t *testing.T) {
	tests := []struct {
		name string
		cfg  config.Config
		says string // "" is no refusal
	}{
		{name: "alone", cfg: config.Config{}},
		{name: "a relay", cfg: config.Config{RelayURL: "wss://relay.example", RelayKey: "k"}, says: "relay"},
		{name: "a gateway", cfg: config.Config{Gateway: "razorpay"}, says: "gateway"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := movedClockAlone(tt.cfg)
			if tt.says == "" {
				if err != nil {
					t.Fatalf("movedClockAlone: %v, want nil", err)
				}
				return
			}
			if !errors.Is(err, errMovedClockOutside) || !strings.Contains(err.Error(), tt.says) {
				t.Fatalf("movedClockAlone: %v, want a refusal naming the %s", err, tt.says)
			}
		})
	}
	if clockMoved(pcClock{}) {
		t.Fatal("the PC's clock is taken for a moved one")
	}
}

// moduleRoot is the directory holding go.mod, above this package.
func moduleRoot(t *testing.T) string {
	t.Helper()
	dir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir
		}
		up := filepath.Dir(dir)
		if up == dir {
			t.Fatal("no go.mod above the test's directory")
		}
		dir = up
	}
}
