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
