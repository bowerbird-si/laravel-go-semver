# Laravel integration

Register the `laravelsemver` package in a Laravel for Go (`go.laravel.com` v0.3.0) application and validate version strings and Composer constraints on HTTP forms.

## Register the package

Add `laravelsemver.New(...)` (or `&laravelsemver.Package{}` for defaults) to `laravel.Options.Packages`:

```go
app, err := laravel.New(laravel.Options{
	Packages: []laravel.Package{
		laravelsemver.New(func(cfg *laravelsemver.Config) {
			cfg.MinimumStability = "RC"
			cfg.VersionMessage = ":attribute must be a valid release version."
		}),
	},
})
if err != nil {
	return err
}
defer func() { _ = app.Close() }()
```

`Register` validates `Config` during boot. Passing an unrecognized stability name (anything other than `stable`, `RC`, `beta`, `alpha`, or `dev`, case-insensitive) fails startup with an error wrapping `semver.ErrInvalidStability`.

## Configuration options

| Field | Default | Purpose |
| --- | --- | --- |
| `MinimumStability` | `"dev"` | Default minimum stability enforced by `VersionRule()` when no per-field `.MinStability(...)` is set |
| `VersionMessage` | `":attribute must be a valid version."` | Default failure message template for `VersionRule()` |
| `ConstraintMessage` | `":attribute must be a valid version constraint."` | Default failure message template for `ConstraintRule()` |
| `SatisfiesMessage` | `":attribute does not satisfy the required version constraint."` | Default failure message template for `SatisfiesRule()` and `SatisfiesConstraintRule()` |

Stability thresholds follow Composer's strict hierarchy: `stable` > `RC` > `beta` > `alpha` > `dev`. Setting `MinimumStability = "beta"` accepts `stable`, `RC`, and `beta` versions while rejecting `alpha` and `dev`.

## Context helpers and service

After registering `Package`, resolve `*laravelsemver.Service` from any request or application context:

```go
svc := laravelsemver.From(ctx)
norm, err := laravelsemver.Normalize(ctx, "v1.4.0-rc.1")
ok, err := laravelsemver.Satisfies(ctx, "1.4.0", "^1.0")
parsed, err := laravelsemver.ParseConstraints(ctx, "^1.0 || ^2.0")
cfg := laravelsemver.ConfigFrom(ctx)
```

`Service` also exposes `IsValid`, `SatisfiedBy`, `Sort`, `Rsort`, and `Parser`. Like `laravel.ServicesOf`, `From(ctx)` panics if `ctx` does not carry an application that registered `laravelsemver.Package`.

## Validation rules

All three rules implement `go.laravel.com/validation.Rule` and work both inside a Laravel application (inheriting `Config` defaults) and standalone with `validation.Validate(context.Background(), ...)`:

- **`VersionRule()`**: validates that a string field normalizes cleanly via `semver.IsValid` and satisfies the stability threshold. Chain `.MinStability("stable")` or `.Message("...")` per field.
- **`ConstraintRule()`**: validates that a string field parses cleanly via `semver.ParseConstraints`. Chain `.Message("...")` per field.
- **`SatisfiesRule(expr)` / `SatisfiesConstraintRule(c)`**: validates that a string field is a valid version satisfying `expr` or a pre-parsed `semver.ConstraintInterface`. If `expr` itself is invalid, `Validate` returns a non-failure error wrapping `semver.ErrInvalidConstraint` so configuration bugs surface instead of rejecting user input silently.

```go
type PublishForm struct {
	Version    string `json:"version"`
	Constraint string `json:"constraint"`
}

func (f *PublishForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Version, rule.Required, laravelsemver.VersionRule().MinStability("beta"), laravelsemver.SatisfiesRule("^2.0")),
		rule.Field(&f.Constraint, rule.Required, laravelsemver.ConstraintRule()),
	)
}
```
