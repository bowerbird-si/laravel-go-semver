# Getting started

Install `laravel-go-semver`, normalize and match versions with the stdlib-only core package, and register the optional Laravel for Go adapter.

## Prerequisites

- Go 1.27 or newer.
- Optional: Laravel for Go (`go.laravel.com` v0.3.0) if you import `laravelsemver`.

## Install

```shellscript
go get github.com/bowerbird-si/laravel-go-semver
```

## Minimal example

Import the root package to normalize versions, evaluate Composer constraints, and sort release lists without pulling in any third-party dependencies:

```go
package main

import (
	"fmt"
	"log"

	semver "github.com/bowerbird-si/laravel-go-semver"
)

func main() {
	ok, err := semver.Satisfies("1.2.3", "^1.0")
	if err != nil {
		log.Fatal(err)
	}

	sorted, err := semver.Sort([]string{"2.0.0", "1.0.0-alpha.1", "1.0.0"})
	if err != nil {
		log.Fatal(err)
	}

	norm, err := semver.Normalize("v1.2-beta.1")
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println(ok)     // true
	fmt.Println(sorted) // [1.0.0-alpha.1 1.0.0 2.0.0]
	fmt.Println(norm)   // 1.2.0.0-beta1
}
```

## Register with Laravel for Go

Register `laravelsemver.New()` in `laravel.Options.Packages` to install the application `*Service` and configure default minimum stability and validation messages:

```go
app, err := laravel.New(laravel.Options{
	Packages: []laravel.Package{
		laravelsemver.New(func(cfg *laravelsemver.Config) {
			cfg.MinimumStability = "RC"
		}),
	},
})
if err != nil {
	return err
}
defer func() { _ = app.Close() }()
```

Then attach `laravelsemver.VersionRule()`, `laravelsemver.ConstraintRule()`, or `laravelsemver.SatisfiesRule("^1.0")` to your form structs, or call `laravelsemver.Normalize(ctx, v)` and `laravelsemver.Satisfies(ctx, v, expr)` inside handlers.

## Next

- Read [Constraints and intervals](constraints-and-intervals.md) for constraint syntax, `Comparator`, `Intervals`, and `MatchCompiled`.
- Read [Laravel integration](laravel.md) for all adapter configuration fields and validation rules.
- Read [Cookbook](cookbook.md) for complete end-to-end recipes.
