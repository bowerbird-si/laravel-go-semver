// Ported from composer/semver 3.6.1 (https://github.com/composer/semver, MIT License).

package semver

import (
	"errors"
	"fmt"
)

var (
	// ErrInvalidVersion reports a version string that VersionParser.Normalize
	// cannot parse (PHP: UnexpectedValueException).
	ErrInvalidVersion = errors.New("semver: invalid version string")

	// ErrInvalidConstraint reports a constraint expression that
	// VersionParser.ParseConstraints cannot parse (PHP: UnexpectedValueException).
	ErrInvalidConstraint = errors.New("semver: invalid version constraint")

	// ErrInvalidStability reports an unknown stability name passed to
	// NormalizeStability (PHP: InvalidArgumentException).
	ErrInvalidStability = errors.New("semver: invalid stability string")

	// ErrInvalidOperator reports an unsupported comparison operator
	// (PHP: InvalidArgumentException).
	ErrInvalidOperator = errors.New("semver: invalid operator")

	// ErrTooFewConstraints reports a MultiConstraint constructed with fewer
	// than two constraints (PHP: InvalidArgumentException).
	ErrTooFewConstraints = errors.New("semver: must provide at least two constraints for a MultiConstraint")
)

// ParseError describes a parsing or validation failure while preserving both
// the Composer-compatible message and a sentinel kind for [errors.Is].
type ParseError struct {
	Kind    error
	Message string
	Err     error
}

// Error returns the Composer-compatible error message.
func (e *ParseError) Error() string {
	if e == nil {
		return ""
	}
	if e.Message != "" {
		return e.Message
	}
	if e.Kind != nil {
		return e.Kind.Error()
	}
	if e.Err != nil {
		return e.Err.Error()
	}
	return "semver: parse error"
}

// Unwrap returns the underlying sentinel and wrapped cause so callers can
// inspect failures with [errors.Is] and [errors.As].
func (e *ParseError) Unwrap() []error {
	if e == nil {
		return nil
	}
	switch {
	case e.Kind != nil && e.Err != nil:
		return []error{e.Kind, e.Err}
	case e.Kind != nil:
		return []error{e.Kind}
	case e.Err != nil:
		return []error{e.Err}
	default:
		return nil
	}
}

func newVersionError(msg string) error {
	return &ParseError{Kind: ErrInvalidVersion, Message: msg}
}

func newConstraintError(msg string, cause error) error {
	return &ParseError{Kind: ErrInvalidConstraint, Message: msg, Err: cause}
}

func newStabilityError(stability string) error {
	return &ParseError{
		Kind:    ErrInvalidStability,
		Message: fmt.Sprintf(`Invalid stability string "%s", expected one of stable, RC, beta, alpha or dev`, stability),
	}
}

func newOperatorError(operator string, msg string) error {
	if msg == "" {
		msg = fmt.Sprintf(`Invalid operator "%s" given, expected one of: =, ==, <, <=, >, >=, <>, !=`, operator)
	}
	return &ParseError{Kind: ErrInvalidOperator, Message: msg}
}

func newTooFewConstraintsError() error {
	return &ParseError{
		Kind: ErrTooFewConstraints,
		Message: "Must provide at least two constraints for a MultiConstraint. Use " +
			"the regular Constraint class for one constraint only or MatchAllConstraint for none. You may use " +
			"MultiConstraint::create() which optimizes and handles those cases automatically.",
	}
}
