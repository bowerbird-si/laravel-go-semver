package laravelsemver_test

import (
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

type cookbookReleaseInput struct {
	Version    string `json:"version"`
	Constraint string `json:"constraint"`
}

func (f *cookbookReleaseInput) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Version, rule.Required, laravelsemver.VersionRule(), laravelsemver.SatisfiesRule("^1.0")),
		rule.Field(&f.Constraint, rule.Required, laravelsemver.ConstraintRule()),
	)
}

func TestCookbookReleaseEndpointRecipe(t *testing.T) {
	t.Parallel()

	client := laraveltest.New(t, laravel.Options{
		Packages: []laravel.Package{
			laravelsemver.New(func(cfg *laravelsemver.Config) {
				cfg.MinimumStability = "RC"
			}),
		},
		Routes: laravel.Routes{
			API: func(r *routing.Router, _ *config.Config) {
				r.Post("/releases", func(req *web.Request) *web.Response {
					form, err := req.Validate[cookbookReleaseInput]()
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
			},
		},
	})

	res := client.WithHeader("Accept", "application/json").PostJSON("/api/releases", map[string]any{
		"version":    "1.6.0-RC2",
		"constraint": "^1.0 || ^2.0",
	})
	res.AssertStatus(http.StatusOK)
	res.AssertJSONPath("normalized", "1.6.0.0-RC2")
	res.AssertJSONPath("stability", "RC")
}
