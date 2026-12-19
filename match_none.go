// Ported from composer/semver 3.6.1 (https://github.com/composer/semver, MIT License).

package semver

// MatchNoneConstraint is a constraint that matches nothing.
//
// PHP equivalent: Composer\Semver\Constraint\MatchNoneConstraint.
type MatchNoneConstraint struct {
	prettyString string
}

// NewMatchNoneConstraint creates a new [MatchNoneConstraint].
//
// PHP equivalent: new Composer\Semver\Constraint\MatchNoneConstraint().
func NewMatchNoneConstraint() *MatchNoneConstraint {
	return &MatchNoneConstraint{}
}

func (*MatchNoneConstraint) constraintMarker() {}

// Matches always returns false.
//
// PHP equivalent: MatchNoneConstraint::matches($provider).
func (*MatchNoneConstraint) Matches(ConstraintInterface) bool {
	return false
}

// Compile returns "false".
//
// PHP equivalent: MatchNoneConstraint::compile($otherOperator).
func (*MatchNoneConstraint) Compile(Operator) string {
	return "false"
}

// SetPrettyString sets the human-readable display string.
//
// PHP equivalent: MatchNoneConstraint::setPrettyString($prettyString).
func (m *MatchNoneConstraint) SetPrettyString(prettyString string) {
	m.prettyString = prettyString
}

// PrettyString returns the display string if set, or "[]" when it is empty or "0".
//
// PHP equivalent: MatchNoneConstraint::getPrettyString().
func (m *MatchNoneConstraint) PrettyString() string {
	if m.prettyString != "" && m.prettyString != "0" {
		return m.prettyString
	}
	return m.String()
}

// String returns "[]".
//
// PHP equivalent: MatchNoneConstraint::__toString().
func (*MatchNoneConstraint) String() string {
	return "[]"
}

// UpperBound returns an exclusive zero bound ("0.0.0.0-dev [exclusive]").
//
// PHP equivalent: MatchNoneConstraint::getUpperBound().
func (*MatchNoneConstraint) UpperBound() Bound {
	return NewBound(zeroBoundVersion, false)
}

// LowerBound returns an exclusive zero bound ("0.0.0.0-dev [exclusive]").
//
// PHP equivalent: MatchNoneConstraint::getLowerBound().
func (*MatchNoneConstraint) LowerBound() Bound {
	return NewBound(zeroBoundVersion, false)
}
