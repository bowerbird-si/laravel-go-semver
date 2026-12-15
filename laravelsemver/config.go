package laravelsemver

import (
	"fmt"
	"strings"

	semver "github.com/bowerbird-si/laravel-go-semver"
)

const (
	defaultVersionMessage    = ":attribute must be a valid version."
	defaultConstraintMessage = ":attribute must be a valid version constraint."
	defaultSatisfiesMessage  = ":attribute does not satisfy the required version constraint."
)

// Config configures the [Package] service and default validation messages
// registered into a Laravel for Go application.
type Config struct {
	// MinimumStability sets the default minimum stability accepted by
	// [VersionRule] when a field rule does not call [VersionValidationRule.MinStability].
	// Accepted values: "stable", "RC", "beta", "alpha", or "dev" (case-insensitive).
	// Defaults to [semver.StabilityDev] (all valid Composer versions allowed).
	MinimumStability string

	// VersionMessage overrides the default validation failure message template
	// used by [VersionRule]. Supports :attribute.
	VersionMessage string

	// ConstraintMessage overrides the default validation failure message
	// template used by [ConstraintRule]. Supports :attribute.
	ConstraintMessage string

	// SatisfiesMessage overrides the default validation failure message template
	// used by [SatisfiesRule] and [SatisfiesConstraintRule]. Supports :attribute.
	SatisfiesMessage string
}

// DefaultConfig returns a [Config] populated with safe defaults (minimum
// stability "dev" and standard :attribute validation messages).
func DefaultConfig() Config {
	return Config{
		MinimumStability:  semver.StabilityDev,
		VersionMessage:    defaultVersionMessage,
		ConstraintMessage: defaultConstraintMessage,
		SatisfiesMessage:  defaultSatisfiesMessage,
	}
}

// Clone returns a copy of c.
func (c Config) Clone() Config {
	return c
}

// Validate checks every field of c and returns an error if MinimumStability is
// not a recognized Composer stability name.
func (c Config) Validate() error {
	_, err := c.normalized()
	return err
}

func (c Config) normalized() (Config, error) {
	out := c
	if strings.TrimSpace(out.MinimumStability) == "" {
		out.MinimumStability = semver.StabilityDev
	} else {
		norm, err := semver.NormalizeStability(strings.TrimSpace(out.MinimumStability))
		if err != nil {
			return Config{}, fmt.Errorf("invalid config: %w", err)
		}
		out.MinimumStability = norm
	}

	if strings.TrimSpace(out.VersionMessage) == "" {
		out.VersionMessage = defaultVersionMessage
	}
	if strings.TrimSpace(out.ConstraintMessage) == "" {
		out.ConstraintMessage = defaultConstraintMessage
	}
	if strings.TrimSpace(out.SatisfiesMessage) == "" {
		out.SatisfiesMessage = defaultSatisfiesMessage
	}
	return out, nil
}
