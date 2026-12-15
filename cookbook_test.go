package semver_test

import (
	"errors"
	"slices"
	"testing"

	semver "github.com/bowerbird-si/laravel-go-semver"
)

func TestDocsHomeAndCookbookCoreRecipes(t *testing.T) {
	// Home example 1: Match and sort versions.
	ok, err := semver.Satisfies("1.4.2", "^1.2 || ^2.0")
	if err != nil || !ok {
		t.Fatalf("Satisfies(1.4.2, ^1.2 || ^2.0) = (%v, %v)", ok, err)
	}
	matching, err := semver.SatisfiedBy([]string{"0.9.0", "1.2.0", "1.9.5", "2.0.0"}, "~1.2")
	if err != nil || !slices.Equal(matching, []string{"1.2.0", "1.9.5"}) {
		t.Fatalf("SatisfiedBy = (%v, %v)", matching, err)
	}
	rsorted, err := semver.Rsort([]string{"1.0.0", "2.0.0-alpha.1", "2.0.0", "dev-main"})
	if err != nil || !slices.Equal(rsorted, []string{"2.0.0", "2.0.0-alpha.1", "1.0.0", "dev-main"}) {
		t.Fatalf("Rsort = (%v, %v)", rsorted, err)
	}

	// Home example 2: Compact constraints and check subsets.
	narrow, err := semver.ParseConstraints("^1.4")
	if err != nil {
		t.Fatal(err)
	}
	wide, err := semver.ParseConstraints("^1.0 || ^2.0")
	if err != nil {
		t.Fatal(err)
	}
	if !semver.IsSubsetOf(narrow, wide) {
		t.Fatal("expected ^1.4 to be subset of ^1.0 || ^2.0")
	}
	combined, err := semver.NewMultiConstraint([]semver.ConstraintInterface{narrow, wide}, true)
	if err != nil {
		t.Fatal(err)
	}
	if got := semver.CompactConstraint(combined).String(); got != "[>= 1.4.0.0-dev < 2.0.0.0-dev]" {
		t.Fatalf("CompactConstraint = %q", got)
	}

	// Cookbook Recipe 2: Pick the newest compatible release.
	latest, found, err := latestMatching([]string{"v1.0.0", "v1.4.2", "v2.0.0", "v1.3.0"}, "^1.0")
	if err != nil || !found || latest != "v1.4.2" {
		t.Fatalf("latestMatching = (%q, %v, %v)", latest, found, err)
	}

	// Cookbook Recipe 3: Check dependency upgrade compatibility.
	withinPolicy, overlaps, compacted, err := analyzeUpgrade("^1.2", "^1.5", "^1.0 || ^2.0")
	if err != nil || !withinPolicy || !overlaps || compacted != "[>= 1.2.0.0-dev < 2.0.0.0-dev]" {
		t.Fatalf("analyzeUpgrade = (%v, %v, %q, %v)", withinPolicy, overlaps, compacted, err)
	}

	// Cookbook Recipe 4: Alias diagnostics and sentinel errors.
	if got := validateVersionOrConstraint("1.2.3"); got != "version" {
		t.Fatalf("validateVersionOrConstraint(1.2.3) = %q", got)
	}
	if got := validateVersionOrConstraint("^1.2"); got != "constraint" {
		t.Fatalf("validateVersionOrConstraint(^1.2) = %q", got)
	}
	if got := validateVersionOrConstraint("~>1.2"); got != "invalid" {
		t.Fatalf("validateVersionOrConstraint(~>1.2) = %q", got)
	}
	aliasErr := validateAliasTarget("^2.0", "1.0.0+foo as ^2.0")
	wantAliasMsg := `Invalid version string "^2.0" in "1.0.0+foo as ^2.0", the alias must be an exact version`
	if !errors.Is(aliasErr, semver.ErrInvalidVersion) || aliasErr.Error() != wantAliasMsg {
		t.Fatalf("validateAliasTarget = %v", aliasErr)
	}
}

func latestMatching(candidates []string, constraint string) (string, bool, error) {
	matching, err := semver.SatisfiedBy(candidates, constraint)
	if err != nil {
		return "", false, err
	}
	if len(matching) == 0 {
		return "", false, nil
	}
	sorted, err := semver.Rsort(matching)
	if err != nil {
		return "", false, err
	}
	return sorted[0], true, nil
}

func analyzeUpgrade(currentExpr, nextExpr, policyExpr string) (bool, bool, string, error) {
	current, err := semver.ParseConstraints(currentExpr)
	if err != nil {
		return false, false, "", err
	}
	next, err := semver.ParseConstraints(nextExpr)
	if err != nil {
		return false, false, "", err
	}
	policy, err := semver.ParseConstraints(policyExpr)
	if err != nil {
		return false, false, "", err
	}

	withinPolicy := semver.IsSubsetOf(next, policy)
	overlapsCurrent := semver.HaveIntersections(current, next)

	combined, err := semver.NewMultiConstraint([]semver.ConstraintInterface{current, next}, false)
	if err != nil {
		return false, false, "", err
	}
	compacted := semver.CompactConstraint(combined)

	return withinPolicy, overlapsCurrent, compacted.String(), nil
}

func validateVersionOrConstraint(raw string) string {
	if _, err := semver.Normalize(raw); err == nil {
		return "version"
	} else if !errors.Is(err, semver.ErrInvalidVersion) {
		return "unexpected"
	}

	if _, err := semver.ParseConstraints(raw); err == nil {
		return "constraint"
	} else if errors.Is(err, semver.ErrInvalidConstraint) {
		return "invalid"
	}
	return "unexpected"
}

func validateAliasTarget(target, full string) error {
	parser := semver.NewVersionParser()
	_, err := parser.NormalizeWithContext(target, full)
	return err
}
