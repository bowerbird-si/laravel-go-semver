package semver_test

import (
	"testing"

	semver "github.com/bowerbird-si/laravel-go-semver"
)

func TestVersionCompareObservablePHP(t *testing.T) {
	cases := []struct {
		a, b string
		want int
	}{
		{"1.0.0-dev", "1.0.0-alpha", -1},
		{"1.0.0-alpha", "1.0.0-a", 0},
		{"1.0.0-alpha", "1.0.0-beta", -1},
		{"1.0.0-beta", "1.0.0-b", 0},
		{"1.0.0-beta", "1.0.0-RC", -1},
		{"1.0.0-RC", "1.0.0-rc", 0},
		{"1.0.0-rc", "1.0.0", -1},
		{"1.0.0", "1.0.0-pl", -1},
		{"1.0.0-pl", "1.0.0-p", 0},
		{"1.0.0-pl", "1.0.0-patch", 0},
		{"1.0.0-p", "1.0.0-patch", 0},
		{"1.0.0", "1.0.0-patch", -1},
		{"1.0.0-patch", "1.0.0-dev", 1},
		{"1.0.0-alpha", "1.0.0-foo", 1},
		{"1.0.0-dev", "1.0.0-foo", 1},
		{"1.0.0-foo", "1.0.0-zoo", 0},
		{"1.0.0-foo", "1.0.0-bar", -1},
		{"1.0.0-Alpha", "1.0.0-alpha", -1},
		{"1.0.0-BETA", "1.0.0-beta", -1},
		{"1.0.0-0", "1.0.0", 1},
		{"1.0.0.0", "1.0.0", 1},
		{"1.0.0.0-dev", "1.0.0", 1},
		{"1.0.0.0-dev", "1.0.0-dev", 1},
		{"1.01", "1.1", 0},
		{"01.0", "1.0", 0},
		{"1.0-alpha1", "1.0-alpha.1", 0},
		{"1.0-alpha1", "1.0-alpha01", 0},
		{"1.0+foo", "1.0.foo", 0},
		{"1.0_foo", "1.0-foo", 0},
		{"1..0", "1.0", 0},
		{"1.0.", "1.0", 0},
		{".1.0", "1.0", -1},
		{"dev-foo", "1.0.0", -1},
		{"dev-foo", "0.0.0.0-dev", -1},
		{"dev-foo", "dev-bar", -1},
		{"9223372036854775807.0.0.0", "9223372036854775806.0.0.0", 1},
		{"99999999999999999999.0.0.0", "9223372036854775807.0.0.0", 0},
		{"1.0.0-alpha1", "1.0.0-alpha2", -1},
		{"1.0.0-alpha2", "1.0.0-alpha10", -1},
		{"1.0.0-01", "1.0.0-1", 0},
		{"1.0.0-0", "1.0.0-dev", 1},
		{"1.0.0-0", "1.0.0-patch", -1},
		{"1.0.0-1", "1.0.0-pl", -1},
		{"1.0.0-a", "1.0.0-0", -1},
		{"1.0.0-RC", "1.0.0-0", -1},
		{"1.0.0-pl", "1.0.0-0", 1},
		{"1.0.0-foo", "1.0.0-0", -1},
		{"1.0.0-dev", "1.0.0-0", -1},
		{"1.0.0-patch", "1.0.0-0", 1},
		{"1.0.0-pl1", "1.0.0-p1", 0},
		{"1.0.0-patch1", "1.0.0-pl1", 0},
		{"1.0.0-patch1", "1.0.0-dev1", 1},
		{"", "0", -1},
		{"", "dev", -1},
		{"", "1.0", -1},
		{"1.0-alpha", "1.0-alpha.0", -1},
		{"1.0-alpha", "1.0-alpha.dev", 1},
		{"1.0-alpha", "1.0-alpha.pl", -1},
		{"1.0-dev1", "1.0-dev", 1},
		{"1.0-dev0", "1.0-dev", 1},
	}

	for _, tc := range cases {
		got := semver.VersionCompare(tc.a, tc.b)
		if got != tc.want {
			t.Errorf("VersionCompare(%q, %q) = %d, want %d", tc.a, tc.b, got, tc.want)
		}
		rev := semver.VersionCompare(tc.b, tc.a)
		if rev != -tc.want {
			t.Errorf("VersionCompare(%q, %q) = %d, want %d (antisymmetry)", tc.b, tc.a, rev, -tc.want)
		}
	}
}

func TestVersionCompareReadsPartsLikePHP(t *testing.T) {
	// A leading separator starts a part; a word is ranked by its first letters only; beyond
	// 64 bits both sides saturate, as strtol does in PHP; NUL ends the string.
	cases := []struct {
		a, b string
		want int
	}{
		{"+", "W", 0},
		{"-x", "x", 0},
		{".x", "x.x", 0},
		{"x", ".x", 1},
		{"1.0-x", "1.0-dev", -1},
		{"1.0-pl", "1.0", 1},
		{"9223372036854775807", "9223372036854775808", 0},
		{"1.000000000000000000009", "1.000000000000000000010", -1},
		{"1.0\x00.9", "1.0", 0},
		{"\x001.0", "x", -1},
		{".", "", 1},
		{"..", ".", -1},
	}
	for _, tc := range cases {
		if got := semver.VersionCompare(tc.a, tc.b); got != tc.want {
			t.Errorf("VersionCompare(%q, %q) = %d, want %d", tc.a, tc.b, got, tc.want)
		}
	}
}

func TestVersionCompareFollowsPHPOnEveryByte(t *testing.T) {
	// A separator becomes an empty word; a byte that follows a digit starts a word that ranks
	// below `dev`, unless it is `#`; a letter after any other byte joins its word.
	cases := []struct {
		a, b string
		want int
	}{
		{"1.0#1", "1.0-1", 1},
		{"1.0#1", "1.0-1-2-1", -1},
		{"1.0#", "1.0", 0},
		{"1.0-", "1.0", 0},
		{"1.0\r\n", "1.0", -1},
		{"1.0a", "1.0", -1},
		{"1.0pl", "1.0", 1},
		{"-@a", "x.a", 0},
		{"- x1", "xx", -1},
		{"  patch ", " alpha ", 1},
		{"  trunk", "master", -1},
		{"-1", "1", -1},
		{".5", "x", 1},
		// A string that starts with `#` keeps its bytes, and ranks as `#` against a number.
		{"#$x", "x", 1},
		{"x", "#$x", -1},
		{"#N#", "1", 0},
		// A string that leaves no word is below every other string, including itself.
		{"-", ".", -1},
		{".", "-", -1},
		{".-", ".-", -1},
		{".", "", 1},
	}
	for _, tc := range cases {
		if got := semver.VersionCompare(tc.a, tc.b); got != tc.want {
			t.Errorf("VersionCompare(%q, %q) = %d, want %d", tc.a, tc.b, got, tc.want)
		}
	}
}

func TestVersionCompareOpChecksTheOperatorAsWritten(t *testing.T) {
	// `<>` is not `!=` for a branch, and `=` is not `==` for two branches.
	cases := []struct {
		a, operator, b string
		branches       bool
		want           bool
	}{
		{"2", "<>", "dev-main", false, false},
		{"2", "<>", "dev-main", true, true},
		{"dev-a", "!=", "dev-b", false, true},
		{"dev-a", "=", "dev-a", true, false},
		{"dev-a", "==", "dev-a", true, true},
	}
	for _, tc := range cases {
		if got, err := semver.VersionCompareOp(tc.a, tc.b, tc.operator, tc.branches); err != nil || got != tc.want {
			t.Errorf("VersionCompareOp(%q, %q, %q, %v) = (%v, %v), want %v", tc.a, tc.b, tc.operator, tc.branches, got, err, tc.want)
		}
	}
}

func TestBoundCompareToReadsVersionsLikePHP(t *testing.T) {
	// PHP's loose `==` makes `"1"` and `"1.0"` the same bound, but never an integer that
	// overflowed. With equal versions only the other bound's inclusivity decides.
	cases := []struct {
		a          string
		aInclusive bool
		b          string
		operator   string
		want       bool
	}{
		{"1", true, "1.0", ">", false},
		{" 1", true, "1", "<", false},
		{"9223372036854775807", true, "9223372036854775808", ">", true},
		{"9223372036854775807", true, "9223372036854775807.0", ">", false},
		{"1.0.0", false, "1.0.0", ">", true},
	}
	for _, tc := range cases {
		a, b := semver.NewBound(tc.a, tc.aInclusive), semver.NewBound(tc.b, true)
		if got, err := a.CompareTo(b, tc.operator); err != nil || got != tc.want {
			t.Errorf("Bound(%q, %v).CompareTo(Bound(%q, true), %q) = (%v, %v), want %v", tc.a, tc.aInclusive, tc.b, tc.operator, got, err, tc.want)
		}
	}
}
