# Troubleshooting

Diagnose common version normalization errors, constraint syntax rejections, dev-branch matching surprises, and Laravel adapter setup issues.

## `ErrInvalidConstraint` with `Invalid operator "~>"`

**Symptom:** `ParseConstraints("~>1.2")` fails with `Could not parse version constraint ~>1.2: Invalid operator "~>", you probably meant to use the "~" operator`.

**Cause:** Composer does not support RubyGems' pessimistic operator `~>`.

**Fix:** Replace `~>` with Composer's tilde operator `~` (for example `~1.2`) or caret operator `^` (for example `^1.2`).

## `dev-*` branch does not satisfy `>=1.0` or `<2.0`

**Symptom:** `Satisfies("dev-main", ">=1.0")` and `Satisfies("dev-feature", "<99.0")` both return `false`, even though `Comparator.LessThan("dev-feature", "99.0")` returns `true`.

**Cause:** By design in `composer/semver`, non-numeric `dev-*` branches never match numeric range operators (`<`, `<=`, `>`, `>=`) in constraint matching (`compareBranches = false`). They match only `*`, exact `== dev-name`, or `!=` constraints.

**Fix:** Match named branches explicitly (for example `^1.0 || dev-main`), or use a numeric branch such as `1.x-dev` (normalized to `1.9999999.9999999.9999999-dev`).

## `VersionRule()` rejects `-beta` or `-alpha` versions

**Symptom:** An HTTP form using `laravelsemver.VersionRule()` returns HTTP 422 for `"1.2.0-beta.1"` even though `semver.IsValid("1.2.0-beta.1")` is `true`.

**Cause:** Either the application configured `cfg.MinimumStability` to `"RC"` or `"stable"`, or the field rule called `.MinStability(...)` with a stricter threshold.

**Fix:** Lower `cfg.MinimumStability` (for example `"beta"` or `"dev"`), or override the field with `laravelsemver.VersionRule().MinStability("beta")`.

## `laravelsemver.From(ctx)` panics

**Symptom:** Calling `laravelsemver.From(ctx)`, `laravelsemver.Normalize(ctx, ...)`, or `laravelsemver.Satisfies(ctx, ...)` panics with a missing-service message.

**Cause:** The Laravel application in `ctx` did not register `laravelsemver.New()` (or `&laravelsemver.Package{}`) in `laravel.Options.Packages`, or `ctx` is `context.Background()`.

**Fix:** Register `laravelsemver.New()` in `laravel.Options.Packages`, or call the package-level `semver.Normalize` and `semver.Satisfies` functions from the root package when you do not need application configuration.

## `SatisfiesRule` returns an error instead of a validation failure

**Symptom:** A form endpoint returns HTTP 500 wrapping `semver.ErrInvalidConstraint` rather than HTTP 422.

**Cause:** The constraint string passed into `laravelsemver.SatisfiesRule(expr)` itself could not be parsed by `semver.ParseConstraints`.

**Fix:** Validate the target constraint at startup with `semver.ParseConstraints(expr)` and pass the parsed result to `laravelsemver.SatisfiesConstraintRule(parsed)`.

## `Sort` orders equal versions differently from PHP

**Symptom:** `semver.Sort([]string{"1.0", "01.0"})` returns `["1.0", "01.0"]`, where PHP's `Semver::sort` returns `["01.0", "1.0"]`.

**Cause:** PHP ranks either of two versions that compare equal but are spelled differently as the greater one, so their order depends on PHP's `usort`. The package keeps them in input order, which is its one documented difference from PHP.

**Fix:** sort the input by your own key before calling `Sort` when the order of such versions matters; the package keeps it. Versions that compare differently always sort as in PHP.

## 32-bit `GOARCH=386` builds with `laravelsemver`

**Symptom:** Running `GOARCH=386 go test ./...` fails inside `go.laravel.com/pagination` when compiling the `laravelsemver` subpackage.

**Cause:** Upstream `go.laravel.com` (`v0.3.0` and `v0.4.0`) has an untyped integer constant overflow in its `pagination` package on 32-bit targets.

**Fix:** Run 32-bit tests against the framework-free root package (`GOARCH=386 go test .`), which passes cleanly on 32-bit targets and preserves 64-bit `BoundPositiveInfinity()` bounds.
