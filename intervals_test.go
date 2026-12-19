package semver_test

import (
	"slices"
	"testing"

	semver "github.com/bowerbird-si/laravel-go-semver"
)

func TestCompactConstraint(t *testing.T) {
	cases := []struct {
		name        string
		expected    string // "" means MatchNoneConstraint
		parts       []string
		conjunctive bool
	}{
		{"simple disjunctive multi", "1.0 - 1.2 || ^1.5", []string{"1.0 - 1.2 || ^1.5", "1.8 - 1.9 || ^1.12"}, false},
		{"simple conjunctive multi", "1.8 - 1.9 || ^1.12", []string{"1.0 - 1.2 || ^1.5", "1.8 - 1.9 || ^1.12"}, true},
		{"dev constraints propagate disjunctive", "1.8 - 1.9 || ^1.12 || dev-master || dev-foo", []string{"1.8 - 1.9 || ^1.12", "dev-master", "dev-foo"}, false},
		{"dev + numeric conjunctive -> none", "", []string{"1.8 - 1.9 || ^1.12", "dev-master", "dev-foo"}, true},
		{"conflicting numeric -> none", "", []string{"1.0", "2.0"}, true},
		{"simple disjunctive unchanged", "1.0 || 2.0", []string{"1.0", "2.0"}, false},
		{"simple conjunctive !=", "!= 1.2, != 1.6", []string{"!= 1.2", "!= 1.6"}, true},
		{"switches to conjunctive", ">1.5, != 2.0", []string{"!= 2.0", "> 1.5"}, true},
		{"disjunctive with negation", "!= 1.0", []string{"!= 1.0", "!= 1.0"}, false},
		{"disjunctive complex negation", "*", []string{"!= 1.0", "!= 1.0", "!= dev-foo", "1.0.5.*"}, false},
		{"whole line minus one point no dev", "< 2.0.0.0-stable || > 2.0.0", []string{"> 1.0.0 != 2.0.0", "< 1.9.0"}, false},
		{"whole line minus two points no dev", "< 2.0.0.0-stable || > 2.0.0 < 3.0.0.0-stable || > 3.0.0", []string{"> 1.0.0 != 2.0.0 != 3.0.0", "< 1.5"}, false},
		{"whole line minus two points named branch", "< 2.0.0.0-stable || > 2.0.0 < 3.0.0.0-stable || > 3.0.0 || dev-bar", []string{"> 1.0.0 != 2.0.0 != 3.0.0", "< 1.5", "dev-bar"}, false},
		{"conjunctive complex negation", "1.0.5.*", []string{"!= 1.0", "!= 1.0", "!= dev-foo", "1.0.5.*"}, true},
		{"conjunctive complex negation/2", ">= 1.0-dev, != 1.2-stable, <2", []string{"!= 1.2", "!= dev-foo", "!= dev-bar", "1.*"}, true},
		{"conjunctive complex negation/3", "!= 1.2, != dev-foo, != dev-bar", []string{"!= 1.2", "!= dev-foo", "!= dev-bar"}, true},
		{"disjunctive complex negation/3", "*", []string{"!= 1.2", "!= dev-foo", "!= dev-bar"}, false},
		{"conjunctive complex negation/4", "== dev-foo", []string{"!= 1.2", "== dev-foo", "!= dev-bar"}, true},
		{"conjunctive multiple dev neg + numeric", "> 5", []string{"!= dev-master", "!= dev-foo", "> 5"}, true},
		{"conjunctive duplicate dev neg", "!= dev-foo", []string{"!= dev-foo", "!= dev-foo"}, true},
		{"switches to conjunctive excluding versions", "!= 3-stable, <5 || >=6, <9", []string{"!= 3, <5", ">=6, <9"}, false},
		{"conjunctive numeric neg + disjunctive dev", "== dev-foo || == dev-bar", []string{"!= 1.0", "!= 2.0", "==dev-foo || ==dev-bar"}, true},
	}

	semver.ClearIntervalsCache()
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			parts := make([]semver.ConstraintInterface, len(tc.parts))
			for i, p := range tc.parts {
				parts[i] = mustParse(t, p)
			}
			mc, err := semver.NewMultiConstraint(parts, tc.conjunctive)
			if err != nil {
				t.Fatal(err)
			}
			var want semver.ConstraintInterface
			if tc.expected == "" {
				want = semver.NewMatchNoneConstraint()
			} else {
				want = mustParse(t, tc.expected)
			}

			got := semver.CompactConstraint(mc)
			if got.String() != want.String() {
				t.Errorf("CompactConstraint = %q, want %q", got.String(), want.String())
			}

			// Verify compacted constraint matches the exact same set including dev-foo.
			dev := mustConstraint(t, "==", "dev-foo")
			if mc.Matches(dev) != got.Matches(dev) {
				t.Errorf("dev-foo match mismatch: orig=%v compacted=%v (%s)", mc.Matches(dev), got.Matches(dev), got)
			}
		})
	}
}

func TestIsSubsetOf(t *testing.T) {
	subsets := [][2]string{
		{"*", "*"},
		{"*", "!= 1 || == 1"},
		{"1.0.0", "*"},
		{"1.0.*", "*"},
		{"^1.0 || ^2.0", "*"},
		{"^3.0", "^3.2 || *"},
		{"^1.0 || ^2.0", "^1.0 || ^2.0 || ^4.0"},
		{"^1.2", "^1.0 || ^2.0"},
		{"2.0.0-dev", "^1.0 || ^2.0"},
		{">= 2.1.0", ">= 2.0.0"},
		{"^2.0", "<3.0.0"},
		{"!= 3.0.0", "!= 3.0"},
		{"!= 3.0, != 2.0", "!= 2.0, != 3.0"},
		{">3", "^2 || ^3 || >=4"},
		{"= dev-foo", "= dev-foo"},
		{"!= dev-foo, != dev-foo, != dev-bar", "!= dev-foo"},
		{"< dev-foo", "= dev-foo"},
		{"< 0.0.0", "^1.0"},
		{"1.5.*", "1.3 - 1.6 || 1.8 - 1.9"},
		{"^1.0 || ^3.2", "^1.0 || ^3.0"},
		{"^1.1, !=1.5.0", "> 1.0.0"},
		{"^2.0 || dev-foo", "> 1.0 || dev-foo || dev-bar"},
		{"^1.0, ^1.2 || ^1.3", "^1.2"},
	}
	for _, tc := range subsets {
		a, b := mustParse(t, tc[0]), mustParse(t, tc[1])
		if !semver.IsSubsetOf(a, b) {
			t.Errorf("IsSubsetOf(%q, %q) = false, want true", tc[0], tc[1])
		}
	}

	notSubsets := [][2]string{
		{"*", ">= 1 || < 1"},
		{"*", "1.0.0"},
		{"^1.0 || ^2.0", "^1.0, ^2.0"},
		{"^1.0 || ^2.0", "^1.2"},
		{"3.0.0", "< 3.0.0"},
		{"!= 3.0.0", "> 3.0.0 || < 3.0.0-stable"},
		{"!= 3.0.0-dev", "^2.0 || <2 || >3.0-dev"},
		{"!= 3.0.0", "!= 3.0.1"},
		{">3", "^2 || ^3 || >4"},
		{">=3", ">3"},
		{"<=3", "<3"},
		{"^2.1", "^2.0, !=2.1.3"},
		{"!= dev-foo", "!= dev-bar"},
		{"1.3.1 || 1.3.2", "1.3.1"},
		{">1.6", ">1.5, >1.4, !=1.7"},
		{"^2.0 || dev-foo", "> 1.0 || dev-bar"},
	}
	for _, tc := range notSubsets {
		a, b := mustParse(t, tc[0]), mustParse(t, tc[1])
		if semver.IsSubsetOf(a, b) {
			t.Errorf("IsSubsetOf(%q, %q) = true, want false", tc[0], tc[1])
		}
	}

	// MatchNone is only a subset of MatchAll.
	none := semver.NewMatchNoneConstraint()
	all := semver.NewMatchAllConstraint()
	if semver.IsSubsetOf(all, none) {
		t.Error("MatchAll should not be a subset of MatchNone")
	}
	if !semver.IsSubsetOf(none, all) {
		t.Error("MatchNone should be a subset of MatchAll")
	}
	for _, s := range []string{"1.0.0", "^1.0", "dev-foo", "!= 1"} {
		c := mustParse(t, s)
		if semver.IsSubsetOf(c, none) || semver.IsSubsetOf(none, c) {
			t.Errorf("MatchNone and %q should not be subsets of each other", s)
		}
	}
}

func TestGetIntervalsSortingAndMerging(t *testing.T) {
	iv := semver.GetIntervals(mustParse(t, "^4.0 || ^1.0 || ^3.0"))
	if len(iv.Numeric) != 2 {
		t.Fatalf("expected 2 merged intervals, got %d", len(iv.Numeric))
	}
	if iv.Numeric[0].Start().String() != ">= 1.0.0.0-dev" || iv.Numeric[0].End().String() != "< 2.0.0.0-dev" {
		t.Errorf("interval[0] = [%s, %s]", iv.Numeric[0].Start(), iv.Numeric[0].End())
	}
	if iv.Numeric[1].Start().String() != ">= 3.0.0.0-dev" || iv.Numeric[1].End().String() != "< 5.0.0.0-dev" {
		t.Errorf("interval[1] = [%s, %s]", iv.Numeric[1].Start(), iv.Numeric[1].End())
	}
	if iv.Branches.Exclude || len(iv.Branches.Names) != 0 {
		t.Errorf("unexpected branches: %+v", iv.Branches)
	}

	// Mutating returned IntervalSet must not corrupt cache.
	iv.Numeric[0] = semver.IntervalAny()
	iv2 := semver.GetIntervals(mustParse(t, "^4.0 || ^1.0 || ^3.0"))
	if iv2.Numeric[0].Start().String() != ">= 1.0.0.0-dev" {
		t.Fatal("mutating GetIntervals result corrupted internal cache")
	}

	// Branch order preservation.
	ivBranches := semver.GetIntervals(mustParse(t, "dev-alpha || dev-beta || dev-alpha"))
	if ivBranches.Branches.Exclude || !slices.Equal(ivBranches.Branches.Names, []string{"dev-alpha", "dev-beta"}) {
		t.Errorf("unexpected branch names: %+v", ivBranches.Branches)
	}
}

func TestIntervalsCountAnEndThatSortsBeforeItsStart(t *testing.T) {
	// `0.0.0.0-dev` sorts after `0.0.0.0-dev-dev`, so the end of that interval comes first and
	// takes the count of open intervals below zero, as in PHP.
	below := mustParse(t, "<\nV0-dev@beta")
	above := mustParse(t, ">\n\r\nV2026-dev@beta ")

	if semver.HaveIntersections(above, below) {
		t.Error("HaveIntersections(> 2026.0.0.0-dev, < 0.0.0.0-dev-dev) = true, want false")
	}
	if semver.IsSubsetOf(above, below) {
		t.Error("IsSubsetOf(> 2026.0.0.0-dev, < 0.0.0.0-dev-dev) = true, want false")
	}
}
