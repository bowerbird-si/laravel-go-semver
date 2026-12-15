// Ported from composer/semver 3.6.1 (https://github.com/composer/semver, MIT License).

package semver

import "slices"

// BranchSet describes which non-numeric dev-* branches an interval set matches.
// When Exclude is false, only branches listed in Names match. When Exclude is
// true, every dev-* branch matches except those listed in Names.
//
// PHP equivalent: array{'names': string[], 'exclude': bool} in Interval / Intervals.
type BranchSet struct {
	Names   []string
	Exclude bool
}

// Clone returns an independent copy of b.
func (b BranchSet) Clone() BranchSet {
	names := slices.Clone(b.Names)
	if names == nil {
		names = []string{}
	}
	return BranchSet{
		Names:   names,
		Exclude: b.Exclude,
	}
}

// AnyDev returns a [BranchSet] matching all dev-* branches (excluding none).
//
// PHP equivalent: Composer\Semver\Interval::anyDev().
func AnyDev() BranchSet {
	return BranchSet{Names: []string{}, Exclude: true}
}

// NoDev returns a [BranchSet] matching no dev-* branches.
//
// PHP equivalent: Composer\Semver\Interval::noDev().
func NoDev() BranchSet {
	return BranchSet{Names: []string{}, Exclude: false}
}

// Interval represents a single continuous numeric version range [start, end].
//
// PHP equivalent: Composer\Semver\Interval.
type Interval struct {
	start *Constraint
	end   *Constraint
}

// NewInterval constructs an [Interval] from start and end boundary constraints.
//
// PHP equivalent: new Composer\Semver\Interval($start, $end).
func NewInterval(start, end *Constraint) Interval {
	return Interval{start: start, end: end}
}

// Start returns the lower boundary constraint of i.
//
// PHP equivalent: Interval::getStart().
func (i Interval) Start() *Constraint {
	return i.start
}

// End returns the upper boundary constraint of i.
//
// PHP equivalent: Interval::getEnd().
func (i Interval) End() *Constraint {
	return i.end
}

var (
	intervalZero             = newConstraintOp(OpGE, zeroBoundVersion)
	intervalPositiveInfinity = newConstraintOp(OpLT, positiveInfinityBoundVersion)
)

// IntervalFromZero returns the lower-bound constraint ">= 0.0.0.0-dev".
//
// PHP equivalent: Interval::fromZero().
func IntervalFromZero() *Constraint {
	return newConstraintOp(OpGE, zeroBoundVersion)
}

// IntervalUntilPositiveInfinity returns the upper-bound constraint
// "< 9223372036854775807.0.0.0".
//
// PHP equivalent: Interval::untilPositiveInfinity().
func IntervalUntilPositiveInfinity() *Constraint {
	return newConstraintOp(OpLT, positiveInfinityBoundVersion)
}

// IntervalAny returns an [Interval] covering the entire numeric range
// [>= 0.0.0.0-dev, < 9223372036854775807.0.0.0].
//
// PHP equivalent: Interval::any().
func IntervalAny() Interval {
	return NewInterval(IntervalFromZero(), IntervalUntilPositiveInfinity())
}

// IntervalSet holds the numeric intervals and dev-* branch set represented by
// a constraint.
//
// PHP equivalent: return shape of Intervals::get($constraint).
type IntervalSet struct {
	Numeric  []Interval
	Branches BranchSet
}

// Clone returns a copy of s whose slices can be safely modified by the caller.
func (s IntervalSet) Clone() IntervalSet {
	numeric := slices.Clone(s.Numeric)
	if numeric == nil {
		numeric = []Interval{}
	}
	return IntervalSet{
		Numeric:  numeric,
		Branches: s.Branches.Clone(),
	}
}
