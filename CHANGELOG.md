# Changelog

All notable changes to this package. The format follows
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and versions follow the package standards'
versioning rules: while the version is `0.x`, a minor release may break, a patch never does.

## [Unreleased]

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
