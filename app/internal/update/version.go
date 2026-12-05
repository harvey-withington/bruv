// Package update keeps BRUV up to date from its GitHub releases: it finds
// the newest, downloads its installer checked against the release's
// SHA256SUMS.txt, and installs it (decision 0007).
package update

import (
	"strconv"
	"strings"
)

// Valid says v is a version BRUV releases use: 1.2.3, or 1.2.3 with a
// pre-release part (1.2.3-alpha, 1.2.3-rc.1), and perhaps build metadata
// (a test build's +dev.66). A leading "v" is allowed. Dev builds stamped
// "dev-<sha>" or the unstamped default "v1.0a-dev" are not valid.
func Valid(v string) bool {
	core, _, _ := strings.Cut(bare(v), "-")
	parts := strings.Split(core, ".")
	if len(parts) != 3 {
		return false
	}
	for _, p := range parts {
		if _, err := strconv.Atoi(p); err != nil || p == "" {
			return false
		}
	}
	return true
}

// Compare orders versions as semantic versioning does: by the numbers, then
// a release before any of its pre-releases (1.0.0 > 1.0.0-rc.1), whose
// parts compare as numbers when both are, else as text. Build metadata
// counts for nothing, so a test build (0.3.0-alpha+dev.66) is the release
// it was built after. A leading "v" is ignored. -1, 0 or 1.
func Compare(a, b string) int {
	ac, ap, _ := strings.Cut(bare(a), "-")
	bc, bp, _ := strings.Cut(bare(b), "-")
	an, bn := strings.Split(ac, "."), strings.Split(bc, ".")
	for i := 0; i < 3; i++ {
		if c := cmpInt(at(an, i), at(bn, i)); c != 0 {
			return c
		}
	}
	switch {
	case ap == bp:
		return 0
	case ap == "":
		return 1
	case bp == "":
		return -1
	}
	ai, bi := strings.Split(ap, "."), strings.Split(bp, ".")
	for i := 0; i < len(ai) && i < len(bi); i++ {
		x, xerr := strconv.Atoi(ai[i])
		y, yerr := strconv.Atoi(bi[i])
		var c int
		switch {
		case xerr == nil && yerr == nil:
			c = cmp(x, y)
		case xerr == nil:
			c = -1 // numbers come before words
		case yerr == nil:
			c = 1
		default:
			c = strings.Compare(ai[i], bi[i])
		}
		if c != 0 {
			return c
		}
	}
	return cmp(len(ai), len(bi))
}

// bare is a version without surrounding space, its leading "v" or its build
// metadata (+...).
func bare(v string) string {
	v = strings.TrimPrefix(strings.TrimSpace(v), "v")
	v, _, _ = strings.Cut(v, "+")
	return v
}

func at(s []string, i int) string {
	if i < len(s) {
		return s[i]
	}
	return "0"
}

func cmpInt(a, b string) int {
	x, _ := strconv.Atoi(a)
	y, _ := strconv.Atoi(b)
	return cmp(x, y)
}

func cmp(a, b int) int {
	switch {
	case a < b:
		return -1
	case a > b:
		return 1
	}
	return 0
}
