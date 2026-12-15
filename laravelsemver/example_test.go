package laravelsemver_test

import (
	"context"
	"fmt"

	"github.com/bowerbird-si/laravel-go-semver/laravelsemver"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
)

func ExampleVersionRule() {
	type ReleaseForm struct {
		Version    string `json:"version"`
		Constraint string `json:"constraint"`
	}

	form := ReleaseForm{
		Version:    "1.4.2",
		Constraint: "^1.0 || ^2.0",
	}

	_, err := validation.Validate(context.Background(), &form,
		rule.Field(&form.Version, rule.Required, laravelsemver.VersionRule().MinStability("stable"), laravelsemver.SatisfiesRule("^1.0")),
		rule.Field(&form.Constraint, rule.Required, laravelsemver.ConstraintRule()),
	)
	fmt.Println(err == nil)
	// Output: true
}
