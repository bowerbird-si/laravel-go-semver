# Changelog

All notable changes to this package. The format follows
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and versions follow the package standards'
versioning rules: while the version is `0.x`, a minor release may break, a patch never does.

## [Unreleased]

## [0.3.0] - 2026-12-30

### Changed

- **Breaking:** Numeric version parts now compare exactly, following PHP 8.5.14. Wide parts can change the order of versions and constraint bounds.

### Migration from 0.2

Check comparisons that relied on values above the signed 64-bit maximum comparing equal.

Before:

    semver.EqualTo("9223372036854775807", "9223372036854775808") // true

After:

    semver.EqualTo("9223372036854775807", "9223372036854775808") // false

## [0.2.0] - 2026-12-28

Requires `go.laravel.com` v0.7.0 (was v0.4.0).

### Changed

- **Breaking:** requires `go.laravel.com` v0.7.0 (was v0.4.0).

### Migration from 0.1

Before, your application's `go.mod` listed:

```go
require (
    github.com/bowerbird-si/laravel-go-semver v0.1.0
    go.laravel.com v0.4.0
)
```

Update both dependencies:

```sh
go get go.laravel.com@v0.7.0 github.com/bowerbird-si/laravel-go-semver@v0.2.0
go mod tidy
```

After, your `go.mod` should list:

```go
require (
    github.com/bowerbird-si/laravel-go-semver v0.2.0
    go.laravel.com v0.7.0
)
```

No package API changes are needed.

## [0.1.0] - 2026-12-19

### Added

- Framework-free `semver` package porting `composer/semver` 3.6.1: `VersionParser`, the `Semver` helpers
  (`Satisfies`, `SatisfiedBy`, `Sort`, `Rsort`), the `Comparator` functions, `Constraint`,
  `MultiConstraint`, `MatchAllConstraint`, `MatchNoneConstraint`, `Bound`, `Interval`, `Intervals`
  (`GetIntervals`, `CompactConstraint`, `IsSubsetOf`, `HaveIntersections`, `ClearIntervalsCache`), and
  `MatchCompiled`.
- `laravelsemver` package for Laravel for Go v0.4.0 with validation rules, a service provider and
  application defaults.
- 807 shared PHP 8.5 / `composer/semver` 3.6.1 conformance fixtures covering all 40 abilities (39 covered,
  one with a documented difference in the order of equal versions).
- Documentation site pages (`docs/`), `docs/home.toml`, runnable examples and fuzz targets.
