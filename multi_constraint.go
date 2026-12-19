// Ported from composer/semver 3.6.1 (https://github.com/composer/semver, MIT License).

package semver

import (
	"slices"
	"strings"
)

// MultiConstraint defines a conjunctive (AND) or disjunctive (OR) set of two
// or more constraints.
//
// PHP equivalent: Composer\Semver\Constraint\MultiConstraint.
type MultiConstraint struct {
	constraints  []ConstraintInterface
	conjunctive  bool
	prettyString string
	str          string
	lowerBound   Bound
	upperBound   Bound
}

// NewMultiConstraint constructs a [MultiConstraint] from at least two
// constraints. When conjunctive is true, all child constraints must match
// (AND); when false, at least one must match (OR).
//
// PHP equivalent: new Composer\Semver\Constraint\MultiConstraint($constraints, $conjunctive).
func NewMultiConstraint(constraints []ConstraintInterface, conjunctive bool) (*MultiConstraint, error) {
	if len(constraints) < 2 {
		return nil, newTooFewConstraintsError()
	}
	return newMultiConstraintUnchecked(constraints, conjunctive), nil
}

func newMultiConstraintUnchecked(constraints []ConstraintInterface, conjunctive bool) *MultiConstraint {
	copied := slices.Clone(constraints)
	parts := make([]string, len(copied))
	for i, c := range copied {
		parts[i] = c.String()
	}
	sep := " || "
	if conjunctive {
		sep = " "
	}
	lb, ub := computeMultiBounds(copied, conjunctive)
	return &MultiConstraint{
		constraints: copied,
		conjunctive: conjunctive,
		str:         "[" + strings.Join(parts, sep) + "]",
		lowerBound:  lb,
		upperBound:  ub,
	}
}

// CreateMultiConstraint optimizes and reduces constraints into a single
// [ConstraintInterface]: returning a [MatchAllConstraint] when empty, the lone
// element when length is 1, or a [MultiConstraint] with contiguous OR ranges
// collapsed when possible.
//
// PHP equivalent: MultiConstraint::create($constraints, $conjunctive).
func CreateMultiConstraint(constraints []ConstraintInterface, conjunctive bool) ConstraintInterface {
	if len(constraints) == 0 {
		return NewMatchAllConstraint()
	}
	if len(constraints) == 1 {
		return constraints[0]
	}

	if opt, optConj, ok := optimizeConstraints(constraints, conjunctive); ok {
		constraints = opt
		conjunctive = optConj
		if len(constraints) == 1 {
			return constraints[0]
		}
	}

	return newMultiConstraintUnchecked(constraints, conjunctive)
}

func (*MultiConstraint) constraintMarker() {}

// Constraints returns a copy of the child constraints slice.
//
// PHP equivalent: MultiConstraint::getConstraints().
func (m *MultiConstraint) Constraints() []ConstraintInterface {
	return slices.Clone(m.constraints)
}

// IsConjunctive reports whether this multi-constraint uses AND semantics.
//
// PHP equivalent: MultiConstraint::isConjunctive().
func (m *MultiConstraint) IsConjunctive() bool {
	return m.conjunctive
}

// IsDisjunctive reports whether this multi-constraint uses OR semantics.
//
// PHP equivalent: MultiConstraint::isDisjunctive().
func (m *MultiConstraint) IsDisjunctive() bool {
	return !m.conjunctive
}

// Compile returns the PHP expression for this multi-constraint evaluated
// against otherOperator.
//
// PHP equivalent: MultiConstraint::compile($otherOperator).
func (m *MultiConstraint) Compile(otherOperator Operator) string {
	parts := make([]string, 0, len(m.constraints))
	for _, c := range m.constraints {
		code := c.Compile(otherOperator)
		if code == "true" {
			if !m.conjunctive {
				return "true"
			}
		} else if code == "false" {
			if m.conjunctive {
				return "false"
			}
		} else {
			parts = append(parts, "("+code+")")
		}
	}

	if len(parts) == 0 {
		if m.conjunctive {
			return "true"
		}
		return "false"
	}

	if m.conjunctive {
		return strings.Join(parts, "&&")
	}
	return strings.Join(parts, "||")
}

// Matches reports whether this multi-constraint intersects with provider.
//
// PHP equivalent: MultiConstraint::matches($provider).
func (m *MultiConstraint) Matches(provider ConstraintInterface) bool {
	if !m.conjunctive {
		for _, c := range m.constraints {
			if provider.Matches(c) {
				return true
			}
		}
		return false
	}

	if pm, ok := provider.(*MultiConstraint); ok && pm.IsDisjunctive() {
		return pm.Matches(m)
	}

	for _, c := range m.constraints {
		if !provider.Matches(c) {
			return false
		}
	}
	return true
}

// SetPrettyString sets the human-readable display string.
//
// PHP equivalent: MultiConstraint::setPrettyString($prettyString).
func (m *MultiConstraint) SetPrettyString(prettyString string) {
	m.prettyString = prettyString
}

// PrettyString returns the display string if set, or String() when it is empty or "0".
//
// PHP equivalent: MultiConstraint::getPrettyString().
func (m *MultiConstraint) PrettyString() string {
	if m.prettyString != "" && m.prettyString != "0" {
		return m.prettyString
	}
	return m.String()
}

// String returns the canonical bracketed representation of this multi-constraint.
//
// PHP equivalent: MultiConstraint::__toString().
func (m *MultiConstraint) String() string {
	return m.str
}

// LowerBound returns the combined lower bound of this multi-constraint.
//
// PHP equivalent: MultiConstraint::getLowerBound().
func (m *MultiConstraint) LowerBound() Bound {
	return m.lowerBound
}

// UpperBound returns the combined upper bound of this multi-constraint.
//
// PHP equivalent: MultiConstraint::getUpperBound().
func (m *MultiConstraint) UpperBound() Bound {
	return m.upperBound
}

func optimizeConstraints(constraints []ConstraintInterface, conjunctive bool) ([]ConstraintInterface, bool, bool) {
	if !conjunctive {
		left := constraints[0]
		merged := make([]ConstraintInterface, 0, len(constraints))
		optimized := false

		for i := 1; i < len(constraints); i++ {
			right := constraints[i]
			lm, lok := left.(*MultiConstraint)
			rm, rok := right.(*MultiConstraint)
			if lok && lm.conjunctive &&
				rok && rm.conjunctive &&
				len(lm.constraints) == 2 &&
				len(rm.constraints) == 2 {
				left0 := lm.constraints[0].String()
				left1 := lm.constraints[1].String()
				right0 := rm.constraints[0].String()
				right1 := rm.constraints[1].String()
				if len(left0) >= 2 && left0[0] == '>' && left0[1] == '=' &&
					len(left1) >= 2 && left1[0] == '<' &&
					len(right0) >= 3 && right0[0] == '>' && right0[1] == '=' &&
					len(right1) >= 1 && right1[0] == '<' &&
					left1[2:] == right0[3:] {
					optimized = true
					left = newMultiConstraintUnchecked([]ConstraintInterface{
						lm.constraints[0],
						rm.constraints[1],
					}, true)
					continue
				}
			}
			merged = append(merged, left)
			left = right
		}

		if optimized {
			merged = append(merged, left)
			return merged, false, true
		}
	}

	return nil, false, false
}

func computeMultiBounds(constraints []ConstraintInterface, conjunctive bool) (Bound, Bound) {
	var lower, upper Bound
	for i, c := range constraints {
		if i == 0 {
			lower = c.LowerBound()
			upper = c.UpperBound()
			continue
		}

		op := StrOpLT
		if conjunctive {
			op = StrOpGT
		}
		if ok, _ := c.LowerBound().CompareTo(lower, op); ok {
			lower = c.LowerBound()
		}

		ub := c.UpperBound()
		cmp := VersionCompare(ub.Version(), upper.Version())
		if cmp == 0 {
			if ub.IsInclusive() == !conjunctive {
				upper = ub
			}
		} else {
			want := 1
			if conjunctive {
				want = -1
			}
			if cmp == want {
				upper = ub
			}
		}
	}
	return lower, upper
}
