# Cookbook

End-to-end recipes for release validation endpoints, version filtering, upgrade compatibility checks, and error handling with `laravel-go-semver`.

## Recipe 1: Validate package releases in an HTTP endpoint

**Goal:** Accept a release payload over HTTP, require an RC or stable version matching `^1.0`, validate a Composer dependency constraint, and return the normalized version.

**Setup:** Import `laravelsemver` alongside `go.laravel.com`, `go.laravel.com/routing`, `go.laravel.com/validation`, `go.laravel.com/validation/rule`, and `go.laravel.com/web`.

```go
type ReleaseInput struct {
	Version    string `json:"version"`
	Constraint string `json:"constraint"`
}

func (f *ReleaseInput) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Version, rule.Required, laravelsemver.VersionRule(), laravelsemver.SatisfiesRule("^1.0")),
		rule.Field(&f.Constraint, rule.Required, laravelsemver.ConstraintRule()),
	)
}

func registerReleaseRoute(r *routing.Router) {
	r.Post("/releases", func(req *web.Request) *web.Response {
		form, err := req.Validate[ReleaseInput]()
		if err != nil {
			return web.Fail(err)
		}
		norm, err := laravelsemver.Normalize(req.Context(), form.Version)
		if err != nil {
			return web.Fail(err)
		}
		return web.JSON(map[string]string{
			"normalized": norm,
			"stability":  semver.ParseStability(form.Version),
		})
	})
}
```

**How it works and pitfalls:** Register `laravelsemver.New(func(cfg *laravelsemver.Config) { cfg.MinimumStability = "RC" })` in `laravel.Options.Packages` so `VersionRule()` rejects `alpha`, `beta`, and `dev` tags automatically. Invalid user versions return HTTP 422 with standard validation JSON, whereas an invalid literal passed to `SatisfiesRule(...)` returns a non-failure error.

## Recipe 2: Pick the newest compatible release

**Goal:** Filter a list of candidate tags against a user-supplied Composer constraint and select the highest matching release.

**Setup:** Import the stdlib-only root package `semver`.

```go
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
```

**How it works and pitfalls:** `SatisfiedBy` preserves the original tag spelling (for example `"v1.4.2"` rather than `"1.4.2.0"`), and `Rsort` orders tags using PHP's `version_compare` rules while mapping `dev-master`, `dev-default`, and `dev-trunk` to `9999999-dev`. If any candidate in `candidates` is malformed, `SatisfiedBy` returns an error wrapping `semver.ErrInvalidVersion`.

## Recipe 3: Check dependency upgrade compatibility

**Goal:** Verify whether a package's new constraint is a safe subset of a policy range, check whether two ranges overlap, and compact combined constraints for display or storage.

**Setup:** Import `semver`.

```go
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
```

**How it works and pitfalls:** `IsSubsetOf` compares both numeric intervals and `dev-*` branch sets, so `^1.0` is a subset of `*`, while `*` is not a subset of `>=1.0 || <1.0` (which excludes `dev-*` branches). Call `semver.ClearIntervalsCache()` in long-lived batch jobs that process unbounded distinct constraints.

## Recipe 4: Inspect alias diagnostics and sentinel errors

**Goal:** Distinguish malformed versions from malformed constraints and report Composer's exact alias error message when validating inline branch aliases.

**Setup:** Import `errors` and `semver`.

```go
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
```

**How it works and pitfalls:** `NormalizeWithContext("^2.0", "1.0.0+foo as ^2.0")` returns an error matching `errors.Is(err, semver.ErrInvalidVersion)` whose text reads `Invalid version string "^2.0" in "1.0.0+foo as ^2.0", the alias must be an exact version`.
