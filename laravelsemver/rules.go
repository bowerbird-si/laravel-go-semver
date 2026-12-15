package laravelsemver

import (
	"context"
	"fmt"
	"strings"

	semver "github.com/bowerbird-si/laravel-go-semver"
	"go.laravel.com/validation"
)

var stabilityRank = map[string]int{
	semver.StabilityStable: 0,
	semver.StabilityRC:     1,
	semver.StabilityBeta:   2,
	semver.StabilityAlpha:  3,
	semver.StabilityDev:    4,
}

// VersionValidationRule validates that a string field is a valid Composer
// version and meets an optional minimum stability threshold.
type VersionValidationRule struct {
	minStability string
	message      string
}

// VersionRule returns a [VersionValidationRule] that validates Composer version
// strings using [semver.Normalize] and optional stability filtering.
func VersionRule() VersionValidationRule {
	return VersionValidationRule{}
}

// MinStability requires the field's parsed stability (via [semver.ParseStability])
// to be at least as stable as stability ("stable", "RC", "beta", "alpha", or
// "dev", case-insensitive).
func (r VersionValidationRule) MinStability(stability string) VersionValidationRule {
	r.minStability = stability
	return r
}

// Message overrides the validation failure message template for this field.
// Supports :attribute.
func (r VersionValidationRule) Message(message string) VersionValidationRule {
	r.message = message
	return r
}

// Validate checks that field.Value is a valid Composer version string meeting
// the configured minimum stability.
func (r VersionValidationRule) Validate(ctx context.Context, field validation.Field) error {
	cfg := optionalConfig(ctx)
	message := cfg.VersionMessage
	if strings.TrimSpace(r.message) != "" {
		message = r.message
	}

	minStab := cfg.MinimumStability
	if strings.TrimSpace(r.minStability) != "" {
		norm, err := semver.NormalizeStability(strings.TrimSpace(r.minStability))
		if err != nil {
			return fmt.Errorf("laravelsemver: %w", err)
		}
		minStab = norm
	}

	raw, ok := stringFieldValue(field)
	if !ok {
		return field.Fail(message)
	}

	if !semver.IsValid(raw) {
		return field.Fail(message)
	}

	actual := semver.ParseStability(raw)
	if stabilityRank[actual] > stabilityRank[minStab] {
		return field.Fail(message)
	}
	return nil
}

// ConstraintValidationRule validates that a string field parses as a Composer
// version constraint via [semver.ParseConstraints].
type ConstraintValidationRule struct {
	message string
}

// ConstraintRule returns a [ConstraintValidationRule] that checks whether a
// string field is a valid Composer version constraint.
func ConstraintRule() ConstraintValidationRule {
	return ConstraintValidationRule{}
}

// Message overrides the validation failure message template for this field.
// Supports :attribute.
func (r ConstraintValidationRule) Message(message string) ConstraintValidationRule {
	r.message = message
	return r
}

// Validate checks that field.Value is a valid Composer constraint string.
func (r ConstraintValidationRule) Validate(ctx context.Context, field validation.Field) error {
	cfg := optionalConfig(ctx)
	message := cfg.ConstraintMessage
	if strings.TrimSpace(r.message) != "" {
		message = r.message
	}

	raw, ok := stringFieldValue(field)
	if !ok {
		return field.Fail(message)
	}

	if _, err := semver.ParseConstraints(raw); err != nil {
		return field.Fail(message)
	}
	return nil
}

// SatisfiesValidationRule validates that a string field is a valid Composer
// version that satisfies a target constraint.
type SatisfiesValidationRule struct {
	constraintStr string
	constraint    semver.ConstraintInterface
	message       string
}

// SatisfiesRule returns a [SatisfiesValidationRule] requiring the field to be
// a valid version satisfying constraint. If constraint is not a valid Composer
// constraint expression, [SatisfiesValidationRule.Validate] returns a non-failure
// error wrapping [semver.ErrInvalidConstraint].
func SatisfiesRule(constraint string) SatisfiesValidationRule {
	return SatisfiesValidationRule{constraintStr: constraint}
}

// SatisfiesConstraintRule returns a [SatisfiesValidationRule] backed by a
// pre-parsed [semver.ConstraintInterface].
func SatisfiesConstraintRule(constraint semver.ConstraintInterface) SatisfiesValidationRule {
	return SatisfiesValidationRule{constraint: constraint}
}

// Message overrides the validation failure message template for this field.
// Supports :attribute.
func (r SatisfiesValidationRule) Message(message string) SatisfiesValidationRule {
	r.message = message
	return r
}

// Validate checks that field.Value is a valid version satisfying the target
// constraint.
func (r SatisfiesValidationRule) Validate(ctx context.Context, field validation.Field) error {
	cfg := optionalConfig(ctx)
	message := cfg.SatisfiesMessage
	if strings.TrimSpace(r.message) != "" {
		message = r.message
	}

	target := r.constraint
	if target == nil {
		parsed, err := semver.ParseConstraints(r.constraintStr)
		if err != nil {
			return fmt.Errorf("laravelsemver: invalid rule constraint %q: %w", r.constraintStr, err)
		}
		target = parsed
	}

	raw, ok := stringFieldValue(field)
	if !ok {
		return field.Fail(message)
	}

	norm, err := semver.Normalize(raw)
	if err != nil {
		return field.Fail(message)
	}

	provider, err := semver.NewConstraint(semver.StrOpEQ, norm)
	if err != nil {
		return field.Fail(message)
	}

	if !target.Matches(provider) {
		return field.Fail(message)
	}
	return nil
}

func stringFieldValue(field validation.Field) (string, bool) {
	switch v := field.Value.(type) {
	case string:
		return v, true
	case *string:
		if v == nil {
			return "", false
		}
		return *v, true
	default:
		return "", false
	}
}
