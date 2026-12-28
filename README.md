# laravel-go-semver

<!-- kit:badges -->
[![CI](https://img.shields.io/github/actions/workflow/status/bowerbird-si/laravel-go-semver/ci.yml?branch=main&style=flat&logo=githubactions&logoColor=white&label=CI)](https://github.com/bowerbird-si/laravel-go-semver/actions/workflows/ci.yml) [![status: alpha](https://img.shields.io/badge/status-alpha-orange?style=flat)](#status-and-licence) [![Go reference](https://img.shields.io/badge/pkg.go.dev-reference-blue?style=flat&logo=go)](https://pkg.go.dev/github.com/bowerbird-si/laravel-go-semver) [![docs](https://img.shields.io/badge/docs-guide-blue?style=flat&logo=readthedocs)](https://oss.bowerbird.si/go-semver/) [![PHP parity: full](https://img.shields.io/badge/parity-full%20%C2%B7%20807%20fixtures-brightgreen?style=flat&logo=php)](#php-parity) [![Go 1.27](https://img.shields.io/badge/Go-1.27-blue?style=flat&logo=go)](#compatibility) [![Licence: MIT](https://img.shields.io/badge/licence-MIT-blue?style=flat)](LICENSE) [![Discord](https://img.shields.io/badge/community-Discord-5865F2?style=flat&logo=discord)](https://bowerbird.si/community)
<!-- /kit:badges -->

Go port of [`composer/semver`](https://github.com/composer/semver): version normalization, constraint parsing, comparison, sorting, and interval analysis. Community package, not affiliated with Laravel.

The root `semver` package depends only on the Go standard library. The `laravelsemver` subpackage integrates with Laravel for Go (`go.laravel.com` v0.7.0) through a service provider, application defaults, and validation rules.

**Status:** in development, not released yet.

## Quick start

```sh
go get github.com/bowerbird-si/laravel-go-semver
```

```go
package semver_test

import (
	"fmt"

	semver "github.com/bowerbird-si/laravel-go-semver"
)

// The quick start: the README shows this example, and CI runs it.
func Example() {
	ok, _ := semver.Satisfies("1.2.3", "^1.0")
	sorted, _ := semver.Sort([]string{"2.0.0", "1.0.0-alpha.1", "1.0.0"})
	norm, _ := semver.Normalize("v1.2-beta.1")

	fmt.Println(ok)
	fmt.Println(sorted)
	fmt.Println(norm)
	// Output:
	// true
	// [1.0.0-alpha.1 1.0.0 2.0.0]
	// 1.2.0.0-beta1
}
```

The same code is in [`example_test.go`](example_test.go); CI compiles and runs it.

## PHP parity

<!-- kit:parity -->
Follows [composer/semver](https://github.com/composer/semver) 3.6.1 (commit `043e838aba44`).

| Parity level | Abilities | Covered | Diverged | Planned | PHP fixtures | Last verified |
| --- | --- | --- | --- | --- | --- | --- |
| full | 40 | 39 | 1 | 0 | 807 | 2026-12-19 |

Every ability is listed in [`parity.toml`](https://github.com/bowerbird-si/laravel-go-semver/blob/main/parity.toml), with the tests that cover it or the reason it differs.
<!-- /kit:parity -->

## Differences from PHP

One. `Sort` and `Rsort` keep versions that compare equal but are spelled differently (`1.0` and `01.0`) in input order; PHP can order them the other way round. The other 39 abilities are covered against 807 shared PHP fixtures, and `version_compare` follows PHP on every byte.

Numbers wider than 64 bits saturate at `PHP_INT_MAX`, as in the pinned PHP 8.5.12 and in PHP 8.5.13: `semver.EqualTo("9223372036854775807", "9223372036854775808")` is `true`. PHP 8.5.14 compares them exactly.

Beyond that, behaviour differs only through Go language conventions:

- **Typed errors instead of exceptions.** Where PHP throws `UnexpectedValueException` or `InvalidArgumentException`, Go returns an `error` matching a sentinel (`ErrInvalidVersion`, `ErrInvalidConstraint`, `ErrInvalidStability`, `ErrInvalidOperator`, `ErrTooFewConstraints`) while preserving the Composer error text.
- **Native compiled matching.** `MatchCompiled` builds and caches Go closures rather than calling PHP `eval()`. `ConstraintInterface.Compile` still emits the exact PHP expression string for callers that inspect it.
- **Thread-safe caches.** `GetIntervals`, `CompactConstraint`, and `MatchCompiled` guard their memoization maps with a mutex so constraints can be evaluated concurrently across goroutines.

See [Migrating from PHP](docs/migrating-from-php.md) for the full method mapping and Composer edge-case notes.

## Installation and configuration

Install the module with:

```sh
go get github.com/bowerbird-si/laravel-go-semver
```

Import `github.com/bowerbird-si/laravel-go-semver` for the stdlib-only core, or `github.com/bowerbird-si/laravel-go-semver/laravelsemver` to register `laravelsemver.New()` in a Laravel for Go application and attach `VersionRule()`, `ConstraintRule()`, and `SatisfiesRule()` to request forms.

See the [guide](docs/index.md) for installation, Laravel setup, cookbook recipes, and troubleshooting.

## Compatibility

<!-- kit:compatibility -->
| Module | Framework | Lowest supported | Latest tested | Go |
| --- | --- | --- | --- | --- |
| `github.com/bowerbird-si/laravel-go-semver` | `go.laravel.com` v0.7.0 | v0.7.0 | v0.7.0 | 1.27 |
<!-- /kit:compatibility -->

<!-- kit:counts -->
49 tests · 807 PHP fixtures · 2 fuzz targets (counted by `kit readme`)
<!-- /kit:counts -->

<!-- kit:related -->
## Related packages

- [`laravel-rust-semver`](https://github.com/bowerbird-si/laravel-rust-semver): the Rust version of this package.
<!-- /kit:related -->

## Contributing

Issues and pull requests are welcome, of any size: bug reports, failing test cases, docs fixes, new
features. Contributions written with AI coding agents are welcome too; please say what you checked. Run
`scripts/kit ci` before opening a pull request, and see [CONTRIBUTING.md](CONTRIBUTING.md). If you aren't
sure, open an issue first.

## Credits

Based on [composer/semver](https://github.com/composer/semver). Its licence notice is in [NOTICE](NOTICE).

## Status and licence

Maintenance status: active.

<!-- kit:licence -->
Licence: [MIT](LICENSE).
<!-- /kit:licence -->

Community package, not affiliated with Laravel.
