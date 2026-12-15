// Ported from composer/semver 3.6.1 (https://github.com/composer/semver, MIT License).

package semver

// GreaterThan evaluates version1 > version2.
//
// PHP equivalent: Composer\Semver\Comparator::greaterThan($version1, $version2).
func GreaterThan(version1, version2 string) bool {
	ok, _ := Compare(version1, StrOpGT, version2)
	return ok
}

// GreaterThanOrEqualTo evaluates version1 >= version2.
//
// PHP equivalent: Composer\Semver\Comparator::greaterThanOrEqualTo($version1, $version2).
func GreaterThanOrEqualTo(version1, version2 string) bool {
	ok, _ := Compare(version1, StrOpGE, version2)
	return ok
}

// LessThan evaluates version1 < version2.
//
// PHP equivalent: Composer\Semver\Comparator::lessThan($version1, $version2).
func LessThan(version1, version2 string) bool {
	ok, _ := Compare(version1, StrOpLT, version2)
	return ok
}

// LessThanOrEqualTo evaluates version1 <= version2.
//
// PHP equivalent: Composer\Semver\Comparator::lessThanOrEqualTo($version1, $version2).
func LessThanOrEqualTo(version1, version2 string) bool {
	ok, _ := Compare(version1, StrOpLE, version2)
	return ok
}

// EqualTo evaluates version1 == version2.
//
// PHP equivalent: Composer\Semver\Comparator::equalTo($version1, $version2).
func EqualTo(version1, version2 string) bool {
	ok, _ := Compare(version1, StrOpEQ, version2)
	return ok
}

// NotEqualTo evaluates version1 != version2.
//
// PHP equivalent: Composer\Semver\Comparator::notEqualTo($version1, $version2).
func NotEqualTo(version1, version2 string) bool {
	ok, _ := Compare(version1, StrOpNE, version2)
	return ok
}

// Compare evaluates version1 <operator> version2 using Composer's branch-comparing
// constraint semantics. Returns [ErrInvalidOperator] if operator is unknown.
//
// PHP equivalent: Composer\Semver\Comparator::compare($version1, $operator, $version2).
func Compare(version1, operator, version2 string) (bool, error) {
	c, err := NewConstraint(operator, version2)
	if err != nil {
		return false, err
	}
	return c.MatchSpecific(newConstraintOp(OpEQ, version1), true), nil
}
