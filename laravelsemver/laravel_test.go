package laravelsemver_test

import (
	"context"
	"errors"
	"net/http"
	"testing"

	semver "github.com/bowerbird-si/laravel-go-semver"
	"github.com/bowerbird-si/laravel-go-semver/laravelsemver"
	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/laraveltest"
	"go.laravel.com/routing"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"
)

func TestPackageRegistersServiceAndHelpers(t *testing.T) {
	t.Parallel()

	pkg := laravelsemver.New(func(cfg *laravelsemver.Config) {
		cfg.MinimumStability = "beta"
		cfg.VersionMessage = ":attribute is not a valid package version."
	})

	app1 := laraveltest.New(t, laravel.Options{Packages: []laravel.Package{pkg}})
	app2 := laraveltest.New(t, laravel.Options{Packages: []laravel.Package{&laravelsemver.Package{}}})

	ctx1 := app1.Context()
	cfg := laravelsemver.ConfigFrom(ctx1)
	if cfg.MinimumStability != semver.StabilityBeta || cfg.VersionMessage != ":attribute is not a valid package version." {
		t.Fatalf("unexpected ConfigFrom: %+v", cfg)
	}

	norm, err := laravelsemver.Normalize(ctx1, "v2.1-rc.1")
	if err != nil || norm != "2.1.0.0-RC1" {
		t.Fatalf("Normalize = (%q, %v), want (2.1.0.0-RC1, nil)", norm, err)
	}

	ok, err := laravelsemver.Satisfies(ctx1, "1.5.0", "^1.2")
	if err != nil || !ok {
		t.Fatalf("Satisfies = (%v, %v), want (true, nil)", ok, err)
	}

	parsed, err := laravelsemver.ParseConstraints(ctx1, "^1.0 || ^2.0")
	if err != nil || parsed.String() != "[>= 1.0.0.0-dev < 3.0.0.0-dev]" {
		t.Fatalf("ParseConstraints = (%v, %v)", parsed, err)
	}

	svc := laravelsemver.From(ctx1)
	if !svc.IsValid("1.0.0") || svc.IsValid("not-a-version") || svc.Parser() == nil {
		t.Fatal("unexpected Service methods result")
	}
	sorted, err := svc.Sort([]string{"2.0.0", "1.0.0"})
	if err != nil || len(sorted) != 2 || sorted[0] != "1.0.0" {
		t.Fatalf("Sort = (%v, %v)", sorted, err)
	}
	rsorted, err := svc.Rsort([]string{"1.0.0", "2.0.0"})
	if err != nil || len(rsorted) != 2 || rsorted[0] != "2.0.0" {
		t.Fatalf("Rsort = (%v, %v)", rsorted, err)
	}
	matched, err := svc.SatisfiedBy([]string{"0.9.0", "1.2.0", "2.0.0"}, "^1.0")
	if err != nil || len(matched) != 1 || matched[0] != "1.2.0" {
		t.Fatalf("SatisfiedBy = (%v, %v)", matched, err)
	}

	// Zero-value Package uses default "dev" minimum stability.
	if got := laravelsemver.ConfigFrom(app2.Context()).MinimumStability; got != semver.StabilityDev {
		t.Fatalf("zero-value MinimumStability = %q, want dev", got)
	}
}

func TestPackageRejectsInvalidConfig(t *testing.T) {
	t.Parallel()

	if err := (&laravelsemver.Package{}).Register(nil); err == nil {
		t.Fatal("Register(nil) returned nil, want error")
	}

	bad := laravelsemver.Config{MinimumStability: "nightly"}
	if err := bad.Validate(); !errors.Is(err, semver.ErrInvalidStability) {
		t.Fatalf("Config.Validate() = %v, want ErrInvalidStability", err)
	}

	app, err := laravel.New(laravel.Options{
		Config: laraveltest.Config(),
		Packages: []laravel.Package{
			laravelsemver.New(func(cfg *laravelsemver.Config) {
				cfg.MinimumStability = "nightly"
			}),
		},
	})
	if err == nil {
		_ = app.Close()
		t.Fatal("laravel.New with invalid stability succeeded, want error")
	}
}

func TestFromPanicsWithoutRegisteredPackage(t *testing.T) {
	t.Parallel()

	defer func() {
		if recover() == nil {
			t.Fatal("expected From(context.Background()) to panic")
		}
	}()
	_ = laravelsemver.From(context.Background())
}

type releasePayload struct {
	Version    string `json:"version"`
	Constraint string `json:"constraint"`
}

func (f *releasePayload) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Version, rule.Required, laravelsemver.VersionRule(), laravelsemver.SatisfiesRule("^1.0")),
		rule.Field(&f.Constraint, rule.Required, laravelsemver.ConstraintRule()),
	)
}

func TestValidationRulesEndToEndHTTP(t *testing.T) {
	t.Parallel()

	client := laraveltest.New(t, laravel.Options{
		Packages: []laravel.Package{
			laravelsemver.New(func(cfg *laravelsemver.Config) {
				cfg.MinimumStability = "RC"
			}),
		},
		Routes: laravel.Routes{
			API: func(r *routing.Router, _ *config.Config) {
				r.Post("/releases", func(r *web.Request) *web.Response {
					form, err := r.Validate[releasePayload]()
					if err != nil {
						return web.Fail(err)
					}
					norm, err := laravelsemver.Normalize(r.Context(), form.Version)
					if err != nil {
						return web.Fail(err)
					}
					return web.JSON(map[string]string{"normalized": norm})
				})
			},
		},
	})

	// Valid RC version satisfying ^1.0 and valid constraint -> 200 OK.
	okRes := client.WithHeader("Accept", "application/json").PostJSON("/api/releases", map[string]any{
		"version":    "1.4.0-RC1",
		"constraint": "^1.0 || ^2.0",
	})
	okRes.AssertStatus(http.StatusOK)
	okRes.AssertJSONPath("normalized", "1.4.0.0-RC1")

	// Beta version fails application MinimumStability("RC") -> 422.
	betaRes := client.WithHeader("Accept", "application/json").PostJSON("/api/releases", map[string]any{
		"version":    "1.4.0-beta.1",
		"constraint": "^1.0",
	})
	betaRes.AssertStatus(http.StatusUnprocessableEntity)

	// Valid stable version outside ^1.0 -> 422.
	outOfRange := client.WithHeader("Accept", "application/json").PostJSON("/api/releases", map[string]any{
		"version":    "2.0.0",
		"constraint": "^1.0",
	})
	outOfRange.AssertStatus(http.StatusUnprocessableEntity)

	// Invalid constraint -> 422.
	badConstraint := client.WithHeader("Accept", "application/json").PostJSON("/api/releases", map[string]any{
		"version":    "1.2.0",
		"constraint": "~>1.0",
	})
	badConstraint.AssertStatus(http.StatusUnprocessableEntity)
}

func TestValidationRuleEdgeCases(t *testing.T) {
	t.Parallel()

	// Invalid rule configuration propagates non-failure error.
	field := validation.Field{Path: "version", Value: "1.0.0", Present: true}
	if err := laravelsemver.VersionRule().MinStability("invalid").Validate(context.Background(), field); !errors.Is(err, semver.ErrInvalidStability) {
		t.Fatalf("VersionRule invalid stability err = %v, want ErrInvalidStability", err)
	}
	if err := laravelsemver.SatisfiesRule("~>1.0").Validate(context.Background(), field); !errors.Is(err, semver.ErrInvalidConstraint) {
		t.Fatalf("SatisfiesRule invalid constraint err = %v, want ErrInvalidConstraint", err)
	}

	// Non-string field values fail cleanly with *validation.Failure.
	nonStr := validation.Field{Path: "version", Value: 123, Present: true}
	var failure *validation.Failure
	if err := laravelsemver.VersionRule().Message("bad :attribute").Validate(context.Background(), nonStr); !errors.As(err, &failure) {
		t.Fatalf("VersionRule non-string err = %T %v, want *validation.Failure", err, err)
	}
	if err := laravelsemver.ConstraintRule().Message("bad :attribute").Validate(context.Background(), nonStr); !errors.As(err, &failure) {
		t.Fatalf("ConstraintRule non-string err = %T %v, want *validation.Failure", err, err)
	}

	// Pre-parsed SatisfiesConstraintRule works standalone.
	parsed, err := semver.ParseConstraints(">=2.0 <3.0")
	if err != nil {
		t.Fatal(err)
	}
	ruleObj := laravelsemver.SatisfiesConstraintRule(parsed).Message(":attribute must be v2")
	if err := ruleObj.Validate(context.Background(), validation.Field{Path: "v", Value: "2.3.1", Present: true}); err != nil {
		t.Fatalf("expected 2.3.1 to pass: %v", err)
	}
	if err := ruleObj.Validate(context.Background(), validation.Field{Path: "v", Value: "3.0.0", Present: true}); !errors.As(err, &failure) {
		t.Fatalf("expected 3.0.0 to fail with Failure, got %v", err)
	}
}
