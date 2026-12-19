// Ported from composer/semver 3.6.1 (https://github.com/composer/semver, MIT License).

package semver

import (
	"fmt"
	"strings"
	"sync"
)

// memoLimit caps each memoization map. A map that reaches the limit is reset, so a long-running
// process that evaluates untrusted constraints does not grow without bound.
const memoLimit = 1024

type matcherCacheKey struct {
	operator   Operator
	constraint string
}

type matcherResultKey struct {
	operator   Operator
	constraint string
	version    string
}

type compiledChecker func(version string, isBranch bool) bool

var (
	matcherMu       sync.RWMutex
	matcherCheckers = map[matcherCacheKey]compiledChecker{}
	matcherResults  = map[matcherResultKey]bool{}
)

// ClearMatcherCache clears the memoization caches used by [MatchCompiled].
//
// PHP equivalent: Composer\Semver\CompilingMatcher::clear().
func ClearMatcherCache() {
	matcherMu.Lock()
	matcherCheckers = map[matcherCacheKey]compiledChecker{}
	matcherResults = map[matcherResultKey]bool{}
	matcherMu.Unlock()
}

// MatchCompiled evaluates whether constraint matches (operator, version),
// memoizing both the compiled checker and per-version results for repeated
// lookups.
//
// PHP equivalent: Composer\Semver\CompilingMatcher::match($constraint, $operator, $version).
func MatchCompiled(constraint ConstraintInterface, operator Operator, version string) (bool, error) {
	if !operator.IsValid() {
		return false, newOperatorError(fmt.Sprintf("%d", operator), "")
	}

	cStr := constraint.String()
	resKey := matcherResultKey{
		operator:   operator,
		constraint: cStr,
		version:    version,
	}

	matcherMu.RLock()
	if res, ok := matcherResults[resKey]; ok {
		matcherMu.RUnlock()
		return res, nil
	}
	chkKey := matcherCacheKey{operator: operator, constraint: cStr}
	checker := matcherCheckers[chkKey]
	matcherMu.RUnlock()

	if checker == nil {
		checker = buildCompiledChecker(constraint, operator)
	}

	res := checker(version, strings.HasPrefix(version, "dev-"))

	matcherMu.Lock()
	if len(matcherCheckers) >= memoLimit {
		clear(matcherCheckers)
	}
	if len(matcherResults) >= memoLimit {
		clear(matcherResults)
	}
	matcherCheckers[chkKey] = checker
	matcherResults[resKey] = res
	matcherMu.Unlock()

	return res, nil
}

func buildCompiledChecker(constraint ConstraintInterface, otherOp Operator) compiledChecker {
	switch c := constraint.(type) {
	case *MatchAllConstraint:
		return func(string, bool) bool { return true }
	case *MatchNoneConstraint:
		return func(string, bool) bool { return false }
	case *Constraint:
		return buildSingleCompiledChecker(c, otherOp)
	case *MultiConstraint:
		children := make([]compiledChecker, len(c.constraints))
		for i, child := range c.constraints {
			children[i] = buildCompiledChecker(child, otherOp)
		}
		if c.conjunctive {
			return func(v string, isBranch bool) bool {
				for _, fn := range children {
					if !fn(v, isBranch) {
						return false
					}
				}
				return true
			}
		}
		return func(v string, isBranch bool) bool {
			for _, fn := range children {
				if fn(v, isBranch) {
					return true
				}
			}
			return false
		}
	default:
		return func(string, bool) bool { return false }
	}
}

func buildSingleCompiledChecker(c *Constraint, otherOp Operator) compiledChecker {
	ver := c.version
	op := c.operator

	if strings.HasPrefix(ver, "dev-") {
		if op == OpEQ {
			if otherOp == OpEQ {
				return func(v string, isBranch bool) bool { return isBranch && v == ver }
			}
			if otherOp == OpNE {
				return func(v string, isBranch bool) bool { return !isBranch || v != ver }
			}
			return func(string, bool) bool { return false }
		}
		if op == OpNE {
			if otherOp == OpEQ {
				return func(v string, isBranch bool) bool { return !isBranch || v != ver }
			}
			if otherOp == OpNE {
				return func(string, bool) bool { return true }
			}
			return func(_ string, isBranch bool) bool { return !isBranch }
		}
		return func(string, bool) bool { return false }
	}

	if op == OpEQ {
		if otherOp == OpEQ {
			return func(v string, _ bool) bool { return VersionCompare(v, ver) == 0 }
		}
		if otherOp == OpNE {
			return func(v string, isBranch bool) bool { return isBranch || VersionCompare(v, ver) != 0 }
		}
		otherStr := opToStr[otherOp]
		return func(v string, isBranch bool) bool {
			return !isBranch && applyVersionCompareOp(VersionCompare(ver, v), otherStr)
		}
	}

	if op == OpNE {
		if otherOp == OpEQ {
			return func(v string, isBranch bool) bool { return isBranch || VersionCompare(v, ver) != 0 }
		}
		if otherOp == OpNE {
			return func(string, bool) bool { return true }
		}
		return func(_ string, isBranch bool) bool { return !isBranch }
	}

	if (op == OpLT || op == OpLE) && (otherOp == OpLT || otherOp == OpLE) {
		return func(_ string, isBranch bool) bool { return !isBranch }
	}
	if (op == OpGT || op == OpGE) && (otherOp == OpGT || otherOp == OpGE) {
		return func(_ string, isBranch bool) bool { return !isBranch }
	}
	if otherOp == OpNE {
		return func(string, bool) bool { return true }
	}

	opStr := opToStr[op]
	if (op == OpLE && otherOp == OpGT) || (op == OpGE && otherOp == OpLT) {
		return func(v string, isBranch bool) bool {
			if isBranch {
				return false
			}
			cmp := VersionCompare(v, ver)
			return cmp != 0 && applyVersionCompareOp(cmp, opStr)
		}
	}

	return func(v string, isBranch bool) bool {
		return !isBranch && applyVersionCompareOp(VersionCompare(v, ver), opStr)
	}
}
