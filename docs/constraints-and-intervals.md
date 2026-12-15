# Constraints and intervals

Parse Composer version expressions into typed constraints, compare versions with PHP `version_compare` rules, and analyze range intervals, subsets, and compactions.

## Version normalization and stability

`Normalize` converts classical versions, CalVer dates, shorthands (`a`, `b`, `p`, `pl`, `rc`), build metadata, stability flags, inline aliases, and branches into Composer's canonical string form:

```go
v1, _ := semver.Normalize("v1.2-b.3+build.42")    // "1.2.0.0-beta3"
v2, _ := semver.Normalize("20230131.0.0")         // "20230131.0.0"
v3, _ := semver.Normalize("1.x-dev")              // "1.9999999.9999999.9999999-dev"
v4, _ := semver.Normalize("dev-feature as 1.0.0") // "dev-feature"
```

When validating an alias pair such as `1.0.0 as ^2.0`, pass the full expression to `VersionParser.NormalizeWithContext(part, full)` to get Composer's alias-specific diagnostic message.

Use `ParseStability` to classify any version string as `"stable"`, `"RC"`, `"beta"`, `"alpha"`, or `"dev"`. Use `NormalizeStability` to canonicalize a stability label (for example `"rc"` -> `"RC"`); invalid names return `ErrInvalidStability`.

## Supported constraint syntax

`ParseConstraints` returns a sealed `ConstraintInterface` (`*Constraint`, `*MultiConstraint`, `*MatchAllConstraint`, or `*MatchNoneConstraint`):

| Syntax | Example | Normalized form |
| --- | --- | --- |
| Exact / comparator | `>=1.2.3`, `<2.0`, `!=1.5.0`, `<>1.5.0` | `>= 1.2.3.0-dev`, `< 2.0.0.0-dev`, `!= 1.5.0.0` |
| Caret | `^1.2.3`, `^0.2.3`, `^0.0.3` | `[>= 1.2.3.0-dev < 2.0.0.0-dev]` |
| Tilde | `~1.2`, `~1.2.3` | `[>= 1.2.0.0-dev < 2.0.0.0-dev]`, `[>= 1.2.3.0-dev < 1.3.0.0-dev]` |
| Wildcard | `*`, `v*`, `2.0.*`, `0.x` | `*`, `>= 0.0.0.0-dev`, `[>= 2.0.0.0-dev < 2.1.0.0-dev]`, `< 1.0.0.0-dev` |
| Hyphen range | `1.2 - 2.3`, `1.2-beta - 2.3.1` | `[>= 1.2.0.0-dev < 2.4.0.0-dev]`, `[>= 1.2.0.0-beta <= 2.3.1.0]` |
| AND (space or comma) | `>=1.0, <2.0`, `^1.0 !=1.5.0` | `[>= 1.0.0.0-dev < 2.0.0.0-dev]` |
| OR (`|` or `||`) | `^1.0 \|\| ^3.0` | `[[>= 1.0.0.0-dev < 2.0.0.0-dev] \|\| [>= 3.0.0.0-dev < 4.0.0.0-dev]]` |
| Contiguous OR merge | `^1.0 \|\| ^2.0` | `[>= 1.0.0.0-dev < 3.0.0.0-dev]` |
| Stability flag | `>=1.0@beta`, `@dev` | `>= 1.0.0.0-beta`, `*` |
| Branch + `#ref` | `1.0.x-dev#abc123`, `dev-main` | `== 1.0.9999999.9999999-dev`, `== dev-main` |

Every parsed constraint exposes `String()`, `PrettyString()`, `LowerBound()`, `UpperBound()`, and `Matches(provider)`.

## Comparing and sorting

- `Comparator` helpers (`GreaterThan`, `GreaterThanOrEqualTo`, `LessThan`, `LessThanOrEqualTo`, `EqualTo`, `NotEqualTo`, and `Compare`) evaluate direct version comparisons using PHP's `version_compare` ordering (`dev` < `alpha`/`a` < `beta`/`b` < `RC`/`rc` < stable < `patch`/`pl`/`p`).
- `Satisfies(version, constraints)` normalizes `version`, parses `constraints`, and checks `Matches`.
- `SatisfiedBy(versions, constraints)` filters a slice while preserving input order.
- `Sort(versions)` and `Rsort(versions)` normalize each entry, apply `NormalizeDefaultBranch` (mapping `dev-master`, `dev-default`, and `dev-trunk` to `9999999-dev`), and perform a stable sort.

## Interval analysis and compaction

Complex `MultiConstraint` trees can be decomposed and simplified with the interval helpers:

- `GetIntervals(c)` returns an `IntervalSet` containing sorted, merged numeric `[start, end]` intervals and a `BranchSet` (`Names` + `Exclude` flag).
- `CompactConstraint(c)` rebuilds a minimal equivalent `ConstraintInterface` while preserving exact `dev-*` branch matching semantics.
- `IsSubsetOf(candidate, constraint)` reports whether every numeric version and dev branch accepted by `candidate` is also accepted by `constraint`.
- `HaveIntersections(a, b)` reports whether `a` and `b` share at least one matching version or branch.
- `ClearIntervalsCache()` releases memoized interval and compaction entries.

## Repeated matching with MatchCompiled

When checking many candidate versions against the same constraint, call `MatchCompiled(constraint, operator, version)`. It compiles a native Go checker closure once per `(operator, constraint)` pair and memoizes results safely across goroutines. Call `ClearMatcherCache()` when you want to free cached entries.

## Error sentinels

All parsing and operator errors implement `Unwrap()` so callers can match failure categories with `errors.Is`:

| Sentinel | Triggered by |
| --- | --- |
| `ErrInvalidVersion` | `Normalize`, `NormalizeWithContext`, `Satisfies`, `SatisfiedBy`, `Sort`, `Rsort` |
| `ErrInvalidConstraint` | `ParseConstraints`, `Satisfies`, `SatisfiedBy` |
| `ErrInvalidStability` | `NormalizeStability` |
| `ErrInvalidOperator` | `NewConstraint`, `NewConstraintOp`, `ParseOperator`, `Compare`, `VersionCompareOp`, `Bound.CompareTo`, `MatchCompiled` |
| `ErrTooFewConstraints` | `NewMultiConstraint` with fewer than two constraints |
