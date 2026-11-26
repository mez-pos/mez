// Package release says whether one mez is newer than another (Phase 20
// Task 39, ADR-659): the venue is told the newest release by mez Cloud, and
// works out here whether it is newer than the build it is running.
//
// A mez is named as its release is tagged, semantic versioning's way:
// "v0.2.0-beta.4". A build made from the repository between releases is
// named by git describe after the tag it was made from: "v0.2.0-beta.4-151-
// gf584a5fe", with "-dirty" when its tree had changes. A sim build adds
// "+devclock" (ADR-538), which semantic versioning calls build metadata and
// never orders by. Anything else ("dev", a bare commit) is no version, and
// nothing is said of it: a venue is never told it is behind on a guess.
package release

import (
	"regexp"
	"strconv"
	"strings"
)

// MaxLen is the longest name read as a version. Longer is not one of mez's.
const MaxLen = 64

// Version is a mez's version, read.
type Version struct {
	major, minor, patch uint64
	pre                 []string
	// after says the build was made after its tag (git describe's
	// "-N-gHASH"): it holds the tag's release and more.
	after bool
}

// String is the version as a release names it, without its v: "0.2.0-beta.4".
// A build after its tag says its tag.
func (v Version) String() string {
	s := strconv.FormatUint(v.major, 10) + "." + strconv.FormatUint(v.minor, 10) + "." + strconv.FormatUint(v.patch, 10)
	if len(v.pre) > 0 {
		s += "-" + strings.Join(v.pre, ".")
	}
	return s
}

var (
	// described is git describe's suffix: commits since the tag and the
	// commit's abbreviated hash.
	described = regexp.MustCompile(`^(.+)-[0-9]+-g[0-9a-f]{4,40}$`)
	// core is MAJOR.MINOR.PATCH and a pre-release.
	core = regexp.MustCompile(`^(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)(?:-([0-9A-Za-z-]+(?:\.[0-9A-Za-z-]+)*))?$`)
	// metadata is what may follow a "+".
	metadata = regexp.MustCompile(`^[0-9A-Za-z-]+(?:\.[0-9A-Za-z-]+)*$`)
	numeric  = regexp.MustCompile(`^[0-9]+$`)
)

// Parse reads a mez's name as a version: a release's tag, with or without
// its v, or git describe's name for a build after one. ok is false for
// anything else, which is then never called older or newer.
func Parse(s string) (v Version, ok bool) {
	s = strings.TrimSpace(s)
	if s == "" || len(s) > MaxLen {
		return Version{}, false
	}
	if base, meta, has := strings.Cut(s, "+"); has {
		if !metadata.MatchString(meta) {
			return Version{}, false
		}
		s = base
	}
	s = strings.TrimPrefix(s, "v")
	s = strings.TrimSuffix(s, "-dirty")
	if m := described.FindStringSubmatch(s); m != nil {
		s, v.after = m[1], true
	}
	m := core.FindStringSubmatch(s)
	if m == nil {
		return Version{}, false
	}
	var err error
	if v.major, err = strconv.ParseUint(m[1], 10, 64); err != nil {
		return Version{}, false
	}
	if v.minor, err = strconv.ParseUint(m[2], 10, 64); err != nil {
		return Version{}, false
	}
	if v.patch, err = strconv.ParseUint(m[3], 10, 64); err != nil {
		return Version{}, false
	}
	if m[4] != "" {
		v.pre = strings.Split(m[4], ".")
		for _, id := range v.pre {
			// A number in a pre-release is written without leading zeros.
			if numeric.MatchString(id) && len(id) > 1 && id[0] == '0' {
				return Version{}, false
			}
		}
	}
	return v, true
}

// Newer reports whether newest names a release later than the mez named
// running. It is false where either cannot be read, and where newest is a
// build and not a release: only a release is offered to a venue. A build
// after a tag holds that tag's release, so only a release after the tag is
// newer than it.
func Newer(running, newest string) bool {
	r, ok := Parse(running)
	if !ok {
		return false
	}
	n, ok := Parse(newest)
	if !ok || n.after {
		return false
	}
	return compare(n, r) > 0
}

// compare orders two versions by semantic versioning's precedence: the
// three numbers, then a pre-release before the release it leads to, then
// the pre-release's identifiers one by one. It ignores after.
func compare(a, b Version) int {
	for _, p := range [][2]uint64{{a.major, b.major}, {a.minor, b.minor}, {a.patch, b.patch}} {
		if p[0] != p[1] {
			if p[0] < p[1] {
				return -1
			}
			return 1
		}
	}
	switch {
	case len(a.pre) == 0 && len(b.pre) == 0:
		return 0
	case len(a.pre) == 0:
		return 1
	case len(b.pre) == 0:
		return -1
	}
	for i := 0; i < len(a.pre) && i < len(b.pre); i++ {
		if c := compareIdentifier(a.pre[i], b.pre[i]); c != 0 {
			return c
		}
	}
	switch {
	case len(a.pre) < len(b.pre):
		return -1
	case len(a.pre) > len(b.pre):
		return 1
	}
	return 0
}

// compareIdentifier orders two pre-release identifiers: numbers by value,
// below any word, and words by their characters.
func compareIdentifier(a, b string) int {
	an, bn := numeric.MatchString(a), numeric.MatchString(b)
	switch {
	case an && bn:
		// No leading zeros, so the longer number is the larger.
		if len(a) != len(b) {
			if len(a) < len(b) {
				return -1
			}
			return 1
		}
		return strings.Compare(a, b)
	case an:
		return -1
	case bn:
		return 1
	}
	return strings.Compare(a, b)
}
