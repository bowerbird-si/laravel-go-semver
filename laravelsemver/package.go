package laravelsemver

import (
	"context"
	"errors"
	"fmt"
	"slices"

	semver "github.com/bowerbird-si/laravel-go-semver"
	laravel "go.laravel.com"
)

// Package installs the semver [*Service] into a Laravel for Go application.
// Its zero value installs [DefaultConfig]. Register builds fresh immutable
// state per application, so one Package value can be reused across parallel
// tests.
type Package struct {
	configure []func(cfg *Config)
}

// New returns a [*Package] with optional configuration callbacks applied in
// order on top of [DefaultConfig].
func New(configure ...func(cfg *Config)) *Package {
	return &Package{configure: slices.Clone(configure)}
}

// Register validates configuration and installs [*Service] into app. Returning
// an error prevents the Laravel application from starting with an invalid
// minimum stability.
func (p *Package) Register(app *laravel.Registrar) error {
	if app == nil {
		return errors.New("laravelsemver: registrar is nil")
	}

	cfg := DefaultConfig()
	if p != nil {
		for _, change := range p.configure {
			if change != nil {
				change(&cfg)
			}
		}
	}

	normCfg, err := cfg.normalized()
	if err != nil {
		return fmt.Errorf("laravelsemver: %w", err)
	}

	svc := &Service{
		parser: semver.NewVersionParser(),
		config: normCfg,
	}
	app.Services(svc)
	return nil
}

// Service exposes Composer SemVer parsing, normalization, matching, and
// sorting together with the application's validated [Config]. A [*Service] is
// immutable and safe for concurrent use.
type Service struct {
	parser *semver.VersionParser
	config Config
}

// Parser returns the underlying [*semver.VersionParser].
func (s *Service) Parser() *semver.VersionParser {
	return s.parser
}

// Config returns a copy of the validated [Config] installed for this
// application.
func (s *Service) Config() Config {
	return s.config.Clone()
}

// IsValid reports whether version can be normalized by [semver.Normalize].
//
// PHP equivalent: VersionParser::isValid($version).
func (s *Service) IsValid(version string) bool {
	return s.parser.IsValid(version)
}

// Normalize normalizes version into Composer's canonical comparable form.
//
// PHP equivalent: VersionParser::normalize($version).
func (s *Service) Normalize(version string) (string, error) {
	return s.parser.Normalize(version)
}

// ParseConstraints parses a Composer constraint expression.
//
// PHP equivalent: VersionParser::parseConstraints($constraints).
func (s *Service) ParseConstraints(constraints string) (semver.ConstraintInterface, error) {
	return s.parser.ParseConstraints(constraints)
}

// Satisfies reports whether version satisfies constraints.
//
// PHP equivalent: Semver::satisfies($version, $constraints).
func (s *Service) Satisfies(version, constraints string) (bool, error) {
	return semver.Satisfies(version, constraints)
}

// SatisfiedBy returns all versions in versions that satisfy constraints.
//
// PHP equivalent: Semver::satisfiedBy($versions, $constraints).
func (s *Service) SatisfiedBy(versions []string, constraints string) ([]string, error) {
	return semver.SatisfiedBy(versions, constraints)
}

// Sort returns versions sorted in ascending order.
//
// PHP equivalent: Semver::sort($versions).
func (s *Service) Sort(versions []string) ([]string, error) {
	return semver.Sort(versions)
}

// Rsort returns versions sorted in descending order.
//
// PHP equivalent: Semver::rsort($versions).
func (s *Service) Rsort(versions []string) ([]string, error) {
	return semver.Rsort(versions)
}

// From returns the application's registered [*Service]. Like
// [laravel.ServicesOf], it panics when ctx does not carry an application that
// registered [Package].
func From(ctx context.Context) *Service {
	return laravel.ServicesOf[*Service](ctx)
}

// ConfigFrom returns a copy of the application's validated [Config].
func ConfigFrom(ctx context.Context) Config {
	return From(ctx).Config()
}

// Normalize normalizes version using the application's registered [*Service].
func Normalize(ctx context.Context, version string) (string, error) {
	return From(ctx).Normalize(version)
}

// ParseConstraints parses constraints using the application's registered [*Service].
func ParseConstraints(ctx context.Context, constraints string) (semver.ConstraintInterface, error) {
	return From(ctx).ParseConstraints(constraints)
}

// Satisfies checks whether version satisfies constraints using the
// application's registered [*Service].
func Satisfies(ctx context.Context, version, constraints string) (bool, error) {
	return From(ctx).Satisfies(version, constraints)
}

func optionalConfig(ctx context.Context) Config {
	if ctx == nil {
		return DefaultConfig()
	}
	var cfg Config
	ok := false
	func() {
		defer func() {
			_ = recover()
		}()
		cfg = laravel.ServicesOf[*Service](ctx).Config()
		ok = true
	}()
	if !ok {
		return DefaultConfig()
	}
	return cfg
}
