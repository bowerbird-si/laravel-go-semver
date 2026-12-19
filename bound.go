// Ported from composer/semver 3.6.1 (https://github.com/composer/semver, MIT License).

package semver

import "fmt"

const (
	zeroBoundVersion             = "0.0.0.0-dev"
	positiveInfinityBoundVersion = "9223372036854775807.0.0.0"
)

// Bound represents a lower or upper version boundary on a constraint.
//
// PHP equivalent: Composer\Semver\Constraint\Bound.
type Bound struct {
	version     string
	isInclusive bool
}

// NewBound creates a Bound for version with the given inclusivity.
//
// PHP equivalent: new Composer\Semver\Constraint\Bound($version, $isInclusive).
func NewBound(version string, isInclusive bool) Bound {
	return Bound{
		version:     version,
		isInclusive: isInclusive,
	}
}

// BoundZero returns the inclusive zero lower bound ("0.0.0.0-dev [inclusive]").
//
// PHP equivalent: Composer\Semver\Constraint\Bound::zero().
func BoundZero() Bound {
	return Bound{version: zeroBoundVersion, isInclusive: true}
}

// BoundPositiveInfinity returns the exclusive positive-infinity upper bound
// ("9223372036854775807.0.0.0 [exclusive]").
//
// PHP equivalent: Composer\Semver\Constraint\Bound::positiveInfinity().
func BoundPositiveInfinity() Bound {
	return Bound{version: positiveInfinityBoundVersion, isInclusive: false}
}

// Version returns the bound's version string.
//
// PHP equivalent: Bound::getVersion().
func (b Bound) Version() string {
	return b.version
}

// IsInclusive reports whether the bound includes its version.
//
// PHP equivalent: Bound::isInclusive().
func (b Bound) IsInclusive() bool {
	return b.isInclusive
}

// IsZero reports whether b equals [BoundZero].
//
// PHP equivalent: Bound::isZero().
func (b Bound) IsZero() bool {
	return b.version == zeroBoundVersion && b.isInclusive
}

// IsPositiveInfinity reports whether b equals [BoundPositiveInfinity].
//
// PHP equivalent: Bound::isPositiveInfinity().
func (b Bound) IsPositiveInfinity() bool {
	return b.version == positiveInfinityBoundVersion && !b.isInclusive
}

// CompareTo compares b against other using "<" or ">". Returns [ErrInvalidOperator]
// for any other operator.
//
// PHP equivalent: Bound::compareTo($other, $operator).
func (b Bound) CompareTo(other Bound, operator string) (bool, error) {
	if operator != StrOpLT && operator != StrOpGT {
		return false, newOperatorError(operator, "Does not support any other operator other than > or <.")
	}

	// PHP's `$this == $other`: the same inclusivity and loosely equal versions, so `"1"` and
	// `"1.0"` are the same bound.
	if b.isInclusive == other.isInclusive && phpLooseStringEq(b.version, other.version) {
		return false, nil
	}

	cmp := VersionCompare(b.version, other.version)
	if cmp != 0 {
		if operator == StrOpGT {
			return cmp == 1, nil
		}
		return cmp == -1, nil
	}

	if operator == StrOpGT {
		return other.isInclusive, nil
	}
	return !other.isInclusive, nil
}

// String formats b as "<version> [inclusive]" or "<version> [exclusive]".
//
// PHP equivalent: Bound::__toString().
func (b Bound) String() string {
	kind := "exclusive"
	if b.isInclusive {
		kind = "inclusive"
	}
	return fmt.Sprintf("%s [%s]", b.version, kind)
}
