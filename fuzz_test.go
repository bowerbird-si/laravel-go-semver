package semver_test

import (
	"testing"

	semver "github.com/bowerbird-si/laravel-go-semver"
)

func FuzzNormalize(f *testing.F) {
	seeds := []string{
		"1.0.0",
		"v1.2.3-beta.4+build.5",
		"dev-main",
		"1.x-dev",
		"20230131.0.0",
		"1.0.0+foo as 2.0",
		"1.0-STABLE",
		"1.0-beta\n",
		"1.0#x\ny-dev",
		"1.0\n1.x-dev",
		"1.0\x00-dev",
		"",
		"invalid",
	}
	for _, s := range seeds {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, input string) {
		if len(input) > 1024 {
			return
		}
		norm, err := semver.Normalize(input)
		if err == nil && norm == "" {
			t.Fatalf("Normalize(%q) returned empty string with nil error", input)
		}
		_ = semver.ParseStability(input)
		_ = semver.NormalizeBranch(input)
	})
}

func FuzzParseConstraints(f *testing.F) {
	seeds := []string{
		"^1.2.3",
		"~1.2",
		"1.0 - 2.0",
		">=1.0, <2.0 || ^3.0 !=3.1.0",
		"*",
		"dev-main as 1.0.0",
		"1.0.x-dev#abc123",
		"~>1.2",
		"*\n 2.0",
		"1.0\nfoo",
		"1.0  as 2.0",
		"~1.2\n 2.0",
		"~99999999999999999999",
		"",
	}
	for _, s := range seeds {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, input string) {
		if len(input) > 1024 {
			return
		}
		c, err := semver.ParseConstraints(input)
		if err != nil {
			return
		}
		_ = c.String()
		_ = c.PrettyString()
		_ = c.LowerBound()
		_ = c.UpperBound()
		_ = c.Compile(semver.OpEQ)
		_ = semver.GetIntervals(c)
		compacted := semver.CompactConstraint(c)
		_ = semver.IsSubsetOf(compacted, c)
	})
}
