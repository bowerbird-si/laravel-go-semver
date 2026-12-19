// Ported from composer/semver 3.6.1 (https://github.com/composer/semver, MIT License).

package semver

// MatchAllConstraint represents the absence of a constraint and matches every
// version and constraint.
//
// PHP equivalent: Composer\Semver\Constraint\MatchAllConstraint.
type MatchAllConstraint struct {
	prettyString string
}

// NewMatchAllConstraint creates a new [MatchAllConstraint].
//
// PHP equivalent: new Composer\Semver\Constraint\MatchAllConstraint().
func NewMatchAllConstraint() *MatchAllConstraint {
	return &MatchAllConstraint{}
}

func (*MatchAllConstraint) constraintMarker() {}

// Matches always returns true.
//
// PHP equivalent: MatchAllConstraint::matches($provider).
func (*MatchAllConstraint) Matches(ConstraintInterface) bool {
	return true
}

// Compile returns "true".
//
// PHP equivalent: MatchAllConstraint::compile($otherOperator).
func (*MatchAllConstraint) Compile(Operator) string {
	return "true"
}

// SetPrettyString sets the human-readable display string.
//
// PHP equivalent: MatchAllConstraint::setPrettyString($prettyString).
func (m *MatchAllConstraint) SetPrettyString(prettyString string) {
	m.prettyString = prettyString
}

// PrettyString returns the display string if set, or "*" when it is empty or "0".
//
// PHP equivalent: MatchAllConstraint::getPrettyString().
func (m *MatchAllConstraint) PrettyString() string {
	if m.prettyString != "" && m.prettyString != "0" {
		return m.prettyString
	}
	return m.String()
}

// String returns "*".
//
// PHP equivalent: MatchAllConstraint::__toString().
func (*MatchAllConstraint) String() string {
	return "*"
}

// UpperBound returns [BoundPositiveInfinity].
//
// PHP equivalent: MatchAllConstraint::getUpperBound().
func (*MatchAllConstraint) UpperBound() Bound {
	return BoundPositiveInfinity()
}

// LowerBound returns [BoundZero].
//
// PHP equivalent: MatchAllConstraint::getLowerBound().
func (*MatchAllConstraint) LowerBound() Bound {
	return BoundZero()
}
