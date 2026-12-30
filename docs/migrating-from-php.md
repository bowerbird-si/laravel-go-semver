# Migrating from PHP

Map `composer/semver` 3.6.1 classes, methods, and exceptions to `laravel-go-semver` and review Composer edge-case semantics preserved in Go.

## Side-by-side example

PHP (`composer/semver`):

```php
use Composer\Semver\Comparator;
use Composer\Semver\Intervals;
use Composer\Semver\Semver;
use Composer\Semver\VersionParser;

$parser = new VersionParser();
$norm = $parser->normalize('v1.2-beta.1');
$ok = Semver::satisfies('1.2.3', '^1.0');
$sorted = Semver::sort(['2.0.0', '1.0.0-alpha.1', '1.0.0']);
$narrow = $parser->parseConstraints('^1.4');
$wide = $parser->parseConstraints('^1.0 || ^2.0');
$isSubset = Intervals::isSubsetOf($narrow, $wide);
$newer = Comparator::greaterThan('1.2.0', '1.1.9');
```

Go (`laravel-go-semver`):

```go
norm, err := semver.Normalize("v1.2-beta.1")
ok, err := semver.Satisfies("1.2.3", "^1.0")
sorted, err := semver.Sort([]string{"2.0.0", "1.0.0-alpha.1", "1.0.0"})
narrow, err := semver.ParseConstraints("^1.4")
wide, err := semver.ParseConstraints("^1.0 || ^2.0")
isSubset := semver.IsSubsetOf(narrow, wide)
newer := semver.GreaterThan("1.2.0", "1.1.9")
```

## API mapping

| PHP (`Composer\Semver`) | Go (`semver`) |
| --- | --- |
| `VersionParser::parseStability($v)` | `semver.ParseStability(v)` |
| `VersionParser::normalizeStability($s)` | `semver.NormalizeStability(s)` |
| `$parser->isValid($v)` | `semver.IsValid(v)` or `parser.IsValid(v)` |
| `$parser->normalize($v)` | `semver.Normalize(v)` or `parser.Normalize(v)` |
| `$parser->normalize($v, $full)` | `parser.NormalizeWithContext(v, full)` |
| `$parser->normalizeBranch($name)` | `semver.NormalizeBranch(name)` |
| `$parser->normalizeDefaultBranch($name)` | `semver.NormalizeDefaultBranch(name)` |
| `$parser->parseNumericAliasPrefix($branch)` | `semver.ParseNumericAliasPrefix(branch)` |
| `$parser->parseConstraints($expr)` | `semver.ParseConstraints(expr)` |
| `Semver::satisfies($v, $c)` | `semver.Satisfies(v, c)` |
| `Semver::satisfiedBy($vs, $c)` | `semver.SatisfiedBy(vs, c)` |
| `Semver::sort($vs)` / `Semver::rsort($vs)` | `semver.Sort(vs)` / `semver.Rsort(vs)` |
| `Comparator::greaterThan($a, $b)` (and `>=`, `<`, `<=`, `==`, `!=`) | `semver.GreaterThan(a, b)` (and `GreaterThanOrEqualTo`, `LessThan`, `LessThanOrEqualTo`, `EqualTo`, `NotEqualTo`) |
| `Comparator::compare($a, $op, $b)` | `semver.Compare(a, op, b)` |
| `new Constraint($op, $v)` | `semver.NewConstraint(op, v)` |
| `new MultiConstraint($cs, $conj)` | `semver.NewMultiConstraint(cs, conj)` |
| `MultiConstraint::create($cs, $conj)` | `semver.CreateMultiConstraint(cs, conj)` |
| `new MatchAllConstraint()` / `new MatchNoneConstraint()` | `semver.NewMatchAllConstraint()` / `semver.NewMatchNoneConstraint()` |
| `new Bound($v, $inc)`, `Bound::zero()`, `Bound::positiveInfinity()` | `semver.NewBound(v, inc)`, `semver.BoundZero()`, `semver.BoundPositiveInfinity()` |
| `Interval::fromZero()`, `untilPositiveInfinity()`, `any()`, `anyDev()`, `noDev()` | `semver.IntervalFromZero()`, `IntervalUntilPositiveInfinity()`, `IntervalAny()`, `AnyDev()`, `NoDev()` |
| `Intervals::get($c)` | `semver.GetIntervals(c)` |
| `Intervals::compactConstraint($c)` | `semver.CompactConstraint(c)` |
| `Intervals::isSubsetOf($cand, $c)` | `semver.IsSubsetOf(cand, c)` |
| `Intervals::haveIntersections($a, $b)` | `semver.HaveIntersections(a, b)` |
| `Intervals::clear()` | `semver.ClearIntervalsCache()` |
| `CompilingMatcher::match($c, $op, $v)` / `clear()` | `semver.MatchCompiled(c, op, v)` / `semver.ClearMatcherCache()` |

## Exceptions to Go errors

| PHP exception | Go sentinel (`errors.Is`) |
| --- | --- |
| `UnexpectedValueException` from `normalize` | `semver.ErrInvalidVersion` |
| `UnexpectedValueException` from `parseConstraints` | `semver.ErrInvalidConstraint` |
| `InvalidArgumentException` from `normalizeStability` | `semver.ErrInvalidStability` |
| `InvalidArgumentException` from invalid operator | `semver.ErrInvalidOperator` |
| `InvalidArgumentException` from `MultiConstraint` with `< 2` items | `semver.ErrTooFewConstraints` |

Error messages match PHP's text verbatim.

## Preserved Composer quirks

- **64-bit positive infinity bound:** `BoundPositiveInfinity()` always uses `"9223372036854775807.0.0.0"` (`math.MaxInt64`) on both 32-bit and 64-bit Go builds so bounds match 64-bit PHP everywhere.
- **Case-sensitive `stable` check:** Just like PHP, `Normalize("1.0-stable")` returns `"1.0.0.0"`, whereas `Normalize("1.0-STABLE")` returns `"1.0.0.0-stable"`.
- **Comparator stability suffix on `<` and `>=`:** `ParseConstraints(">=1.2.3b1")` appends `-dev` because the input has no hyphen before `b1` (`>= 1.2.3.0-beta1-dev`), matching `composer/semver`.
- **Default branch sorting:** `Sort` and `Rsort` call `NormalizeDefaultBranch`, so `dev-master`, `dev-default`, and `dev-trunk` sort at `9999999-dev` above normal numeric versions while other `dev-*` branches sort below numeric versions.
- **No `eval()` in `MatchCompiled`:** `MatchCompiled` compiles native Go closures while keeping the same match semantics and memoization cache. `ConstraintInterface.Compile` still generates the exact PHP expression string if you need it.

## Differences from PHP

One. `Sort` and `Rsort` keep versions that compare equal but are spelled differently, such as `1.0` and `01.0`, in input order. PHP ranks either of two such versions as the greater one, whichever side it is on, so its `usort` can order them the other way round. Versions that compare differently, and identical versions, sort as in PHP.

Numeric version parts compare exactly, as in PHP 8.5.14. For example, `9223372036854775807` sorts before `9223372036854775808`. Older PHP versions can treat these parts as equal.
