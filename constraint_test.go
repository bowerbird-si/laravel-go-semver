package semver_test

import (
	"errors"
	"strings"
	"testing"

	semver "github.com/bowerbird-si/laravel-go-semver"
)

func mustConstraint(t *testing.T, op, version string) *semver.Constraint {
	t.Helper()
	c, err := semver.NewConstraint(op, version)
	if err != nil {
		t.Fatalf("NewConstraint(%q, %q): %v", op, version, err)
	}
	return c
}

func mustParse(t *testing.T, s string) semver.ConstraintInterface {
	t.Helper()
	c, err := semver.ParseConstraints(s)
	if err != nil {
		t.Fatalf("ParseConstraints(%q): %v", s, err)
	}
	return c
}

func TestConstraintMatchesMatrix(t *testing.T) {
	versions := []string{"1.0", "2.0", "dev-master", "dev-foo", "3.0-b2", "3.0-beta2"}
	operators := []string{"==", "!=", ">", "<", ">=", "<="}

	for _, reqVer := range versions {
		for _, reqOp := range operators {
			req := mustConstraint(t, reqOp, reqVer)
			for _, provVer := range versions {
				for _, provOp := range operators {
					prov := mustConstraint(t, provOp, provVer)
					opCode, err := semver.ParseOperator(provOp)
					if err != nil {
						t.Fatalf("ParseOperator(%q): %v", provOp, err)
					}

					m := req.Matches(prov)
					cm, err := semver.MatchCompiled(req, opCode, provVer)
					if err != nil {
						t.Fatalf("MatchCompiled: %v", err)
					}
					if cm != m {
						t.Errorf("MatchCompiled(%s, %s, %s) = %v, want %v", req, provOp, provVer, cm, m)
					}

					if got := semver.CompactConstraint(req).Matches(semver.CompactConstraint(prov)); got != m {
						t.Errorf("CompactConstraint(%s).Matches(%s) = %v, want %v", req, prov, got, m)
					}

					// Commutativity check.
					if got := prov.Matches(req); got != m {
						t.Errorf("non-commutative: (%s).Matches(%s) = %v != (%s).Matches(%s) = %v", req, prov, m, prov, req, got)
					}

					// Skip unsupported >/</>=/<= on dev- for Intervals::haveIntersections.
					if strings.HasPrefix(reqVer, "dev-") && reqOp != "==" && reqOp != "!=" {
						continue
					}
					if strings.HasPrefix(provVer, "dev-") && provOp != "==" && provOp != "!=" {
						continue
					}
					if got := semver.HaveIntersections(req, prov); got != m {
						t.Errorf("HaveIntersections(%s, %s) = %v, want %v", req, prov, got, m)
					}
				}
			}
		}
	}
}

func TestConstraintSpecificMatches(t *testing.T) {
	req := mustConstraint(t, ">", "0.12")
	prov := mustConstraint(t, "==", "dev-foo")
	if req.Matches(prov) || req.MatchSpecific(prov, true) {
		t.Errorf("expected >0.12 not to match dev-foo even with compareBranches=true")
	}

	req = mustConstraint(t, "<", "0.12")
	if req.Matches(prov) {
		t.Errorf("expected <0.12 not to match dev-foo with compareBranches=false")
	}
	if !req.MatchSpecific(prov, true) {
		t.Errorf("expected <0.12 to match dev-foo with compareBranches=true")
	}

	// Invalid operators
	for _, op := range []string{"invalid", "!", "equals", "!=="} {
		if _, err := semver.NewConstraint(op, "1.2.3"); !errors.Is(err, semver.ErrInvalidOperator) {
			t.Errorf("NewConstraint(%q) err = %v, want ErrInvalidOperator", op, err)
		}
		if _, err := req.VersionCompare("1.1", "1.2", op, false); !errors.Is(err, semver.ErrInvalidOperator) {
			t.Errorf("VersionCompare(%q) err = %v, want ErrInvalidOperator", op, err)
		}
	}
}

func TestConstraintBounds(t *testing.T) {
	cases := []struct {
		op, ver string
		lb, ub  semver.Bound
	}{
		{"==", "1.0.0.0", semver.NewBound("1.0.0.0", true), semver.NewBound("1.0.0.0", true)},
		{"==", "1.0.0.0-rc3", semver.NewBound("1.0.0.0-rc3", true), semver.NewBound("1.0.0.0-rc3", true)},
		{">=", "dev-feature-branch", semver.BoundZero(), semver.BoundPositiveInfinity()},
		{"<", "1.0.0.0", semver.BoundZero(), semver.NewBound("1.0.0.0", false)},
		{">", "1.0.0.0", semver.NewBound("1.0.0.0", false), semver.BoundPositiveInfinity()},
		{"<=", "3.0.3.0-rc3", semver.BoundZero(), semver.NewBound("3.0.3.0-rc3", true)},
		{">=", "3.0.3.0-rc3", semver.NewBound("3.0.3.0-rc3", true), semver.BoundPositiveInfinity()},
		{"<>", "1.0.0.0", semver.BoundZero(), semver.BoundPositiveInfinity()},
	}

	for _, tc := range cases {
		c := mustConstraint(t, tc.op, tc.ver)
		if c.LowerBound() != tc.lb {
			t.Errorf("(%s %s).LowerBound() = %s, want %s", tc.op, tc.ver, c.LowerBound(), tc.lb)
		}
		if c.UpperBound() != tc.ub {
			t.Errorf("(%s %s).UpperBound() = %s, want %s", tc.op, tc.ver, c.UpperBound(), tc.ub)
		}
	}
}

func TestMatchAllAndMatchNoneConstraints(t *testing.T) {
	all := semver.NewMatchAllConstraint()
	if !all.Matches(mustConstraint(t, "==", "1.1")) {
		t.Fatal("MatchAllConstraint should match 1.1")
	}
	if all.String() != "*" || all.PrettyString() != "*" {
		t.Fatalf("unexpected MatchAllConstraint strings: %q / %q", all.String(), all.PrettyString())
	}
	all.SetPrettyString("any")
	if all.PrettyString() != "any" {
		t.Fatalf("PrettyString = %q, want any", all.PrettyString())
	}
	all.SetPrettyString("")
	if all.PrettyString() != "*" {
		t.Fatalf("cleared PrettyString = %q, want *", all.PrettyString())
	}
	// PHP treats a pretty string of "0" as not set, for every constraint type.
	all.SetPrettyString("0")
	if all.PrettyString() != "*" {
		t.Fatalf("PrettyString after SetPrettyString(\"0\") = %q, want *", all.PrettyString())
	}
	noneZero := semver.NewMatchNoneConstraint()
	noneZero.SetPrettyString("0")
	if noneZero.PrettyString() != "[]" {
		t.Fatalf("MatchNone PrettyString after SetPrettyString(\"0\") = %q, want []", noneZero.PrettyString())
	}
	single := mustConstraint(t, "==", "1.1")
	single.SetPrettyString("0")
	if single.PrettyString() != "== 1.1" {
		t.Fatalf("Constraint PrettyString after SetPrettyString(\"0\") = %q, want == 1.1", single.PrettyString())
	}
	multi, err := semver.NewMultiConstraint([]semver.ConstraintInterface{mustConstraint(t, ">", "1.0"), mustConstraint(t, "<", "2.0")}, true)
	if err != nil {
		t.Fatal(err)
	}
	multi.SetPrettyString("0")
	if multi.PrettyString() != "[> 1.0 < 2.0]" {
		t.Fatalf("MultiConstraint PrettyString after SetPrettyString(\"0\") = %q, want [> 1.0 < 2.0]", multi.PrettyString())
	}
	if !all.LowerBound().IsZero() || !all.UpperBound().IsPositiveInfinity() {
		t.Fatalf("unexpected MatchAll bounds: %s .. %s", all.LowerBound(), all.UpperBound())
	}

	none := semver.NewMatchNoneConstraint()
	for _, prov := range []*semver.Constraint{
		mustConstraint(t, "==", "1.1"),
		mustConstraint(t, "!=", "1.1"),
		mustConstraint(t, "==", "dev-foo"),
		mustConstraint(t, "!=", "dev-foo"),
	} {
		if none.Matches(prov) {
			t.Errorf("MatchNoneConstraint matched %s", prov)
		}
	}
	if none.String() != "[]" || none.Compile(semver.OpEQ) != "false" {
		t.Fatalf("unexpected MatchNoneConstraint string/compile: %q / %q", none.String(), none.Compile(semver.OpEQ))
	}
}

func TestMultiConstraintBoundsAndOptimization(t *testing.T) {
	if _, err := semver.NewMultiConstraint([]semver.ConstraintInterface{mustConstraint(t, "==", "1.0")}, true); !errors.Is(err, semver.ErrTooFewConstraints) {
		t.Fatalf("NewMultiConstraint(<2) err = %v, want ErrTooFewConstraints", err)
	}

	if _, ok := semver.CreateMultiConstraint(nil, true).(*semver.MatchAllConstraint); !ok {
		t.Fatal("CreateMultiConstraint(empty) should return MatchAllConstraint")
	}

	// Optimization cases from MultiConstraintTest.php
	optCases := []struct {
		in, want string
	}{
		{"^2.5 || ^3.0", "[>= 2.5.0.0-dev < 4.0.0.0-dev]"},
		{"^2.5 || ^3.0 || ^4.0", "[>= 2.5.0.0-dev < 5.0.0.0-dev]"},
		{"~2.5.9 || ~2.6, >=2.6.2", "[[>= 2.5.9.0-dev < 2.6.0.0-dev] || [>= 2.6.0.0-dev < 3.0.0.0-dev >= 2.6.2.0-dev]]"},
		{"^1.0 || ^2.0 !=2.0.1 || ^3.0 || ^4.0", "[[>= 1.0.0.0-dev < 2.0.0.0-dev] || [>= 2.0.0.0-dev < 3.0.0.0-dev != 2.0.1.0] || [>= 3.0.0.0-dev < 5.0.0.0-dev]]"},
		{"^0.2 || ^1.0", "[[>= 0.2.0.0-dev < 0.3.0.0-dev] || [>= 1.0.0.0-dev < 2.0.0.0-dev]]"},
		{"^0.1 || ^1.0 || ^2.0", "[[>= 0.1.0.0-dev < 0.2.0.0-dev] || [>= 1.0.0.0-dev < 3.0.0.0-dev]]"},
		{"^1.0 || 2.1 || ^3.0", "[[>= 1.0.0.0-dev < 2.0.0.0-dev] || == 2.1.0.0 || [>= 3.0.0.0-dev < 4.0.0.0-dev]]"},
	}
	for _, tc := range optCases {
		got := mustParse(t, tc.in).String()
		if got != tc.want {
			t.Errorf("ParseConstraints(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}

	// Bound integration cases
	boundCases := []struct {
		in     string
		lb, ub semver.Bound
	}{
		{"^7.0", semver.NewBound("7.0.0.0-dev", true), semver.NewBound("8.0.0.0-dev", false)},
		{"7.2.* || 7.4.*", semver.NewBound("7.2.0.0-dev", true), semver.NewBound("7.5.0.0-dev", false)},
		{"^1.0 || 2.0.0-dev", semver.NewBound("1.0.0.0-dev", true), semver.NewBound("2.0.0.0-dev", true)},
		{"<=2.0-beta2 || <2.0-beta2", semver.BoundZero(), semver.NewBound("2.0.0.0-beta2", true)},
		{"<2.0-beta2 <=2.0-beta2", semver.BoundZero(), semver.NewBound("2.0.0.0-beta2", false)},
	}
	for _, tc := range boundCases {
		c := mustParse(t, tc.in)
		if c.LowerBound() != tc.lb || c.UpperBound() != tc.ub {
			t.Errorf("%q bounds = (%s, %s), want (%s, %s)", tc.in, c.LowerBound(), c.UpperBound(), tc.lb, tc.ub)
		}
	}

	// Conjunctive vs disjunctive non-intersection
	mcReq, err := semver.NewMultiConstraint([]semver.ConstraintInterface{
		mustConstraint(t, ">", "1.0"),
		mustConstraint(t, "<", "1.2"),
	}, true)
	if err != nil {
		t.Fatal(err)
	}
	mcProv, err := semver.NewMultiConstraint([]semver.ConstraintInterface{
		mustConstraint(t, "<", "1.0"),
		mustConstraint(t, ">", "2.0"),
	}, false)
	if err != nil {
		t.Fatal(err)
	}
	if mcReq.Matches(mcProv) || mcProv.Matches(mcReq) || semver.HaveIntersections(mcReq, mcProv) {
		t.Fatal("[>1.0 <1.2] should not match [<1.0 || >2.0]")
	}
}

func TestCompilingMatcherCache(t *testing.T) {
	semver.ClearMatcherCache()
	defer semver.ClearMatcherCache()

	c1 := mustConstraint(t, ">=", "2.11")
	c2 := mustConstraint(t, ">=", "2.1")
	if got, err := semver.MatchCompiled(c1, semver.OpEQ, "1.0"); err != nil || got {
		t.Fatalf("MatchCompiled(>=2.11, ==, 1.0) = (%v, %v), want (false, nil)", got, err)
	}
	if got, err := semver.MatchCompiled(c2, semver.OpEQ, "11.0"); err != nil || !got {
		t.Fatalf("MatchCompiled(>=2.1, ==, 11.0) = (%v, %v), want (true, nil)", got, err)
	}

	c := mustConstraint(t, ">=", "2")
	if got, _ := semver.MatchCompiled(c, semver.OpEQ, "1"); got {
		t.Fatal("expected false for >=2 == 1")
	}
	if got, _ := semver.MatchCompiled(c, semver.OpGT, "1"); !got {
		t.Fatal("expected true for >=2 > 1")
	}
	if got, _ := semver.MatchCompiled(c, semver.OpEQ, "3"); !got {
		t.Fatal("expected true for >=2 == 3")
	}
}
