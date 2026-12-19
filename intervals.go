// Ported from composer/semver 3.6.1 (https://github.com/composer/semver, MIT License).

package semver

import (
	"slices"
	"strings"
	"sync"
)

var opSortOrder = map[string]int{
	StrOpGE: -3,
	StrOpLT: -2,
	StrOpGT: 2,
	StrOpLE: 3,
}

var (
	intervalsMu    sync.RWMutex
	intervalsCache = map[string]IntervalSet{}
	compactedCache = map[string]ConstraintInterface{}
)

// ClearIntervalsCache clears the memoization caches used by [GetIntervals] and
// [CompactConstraint].
//
// PHP equivalent: Composer\Semver\Intervals::clear().
func ClearIntervalsCache() {
	intervalsMu.Lock()
	intervalsCache = map[string]IntervalSet{}
	compactedCache = map[string]ConstraintInterface{}
	intervalsMu.Unlock()
}

// IsSubsetOf reports whether every version matched by candidate is also
// matched by constraint.
//
// PHP equivalent: Composer\Semver\Intervals::isSubsetOf($candidate, $constraint).
func IsSubsetOf(candidate, constraint ConstraintInterface) bool {
	if _, ok := constraint.(*MatchAllConstraint); ok {
		return true
	}
	if _, ok := candidate.(*MatchNoneConstraint); ok {
		return false
	}
	if _, ok := constraint.(*MatchNoneConstraint); ok {
		return false
	}

	intersection := getIntervalsCached(newMultiConstraintUnchecked([]ConstraintInterface{candidate, constraint}, true))
	candIntervals := getIntervalsCached(candidate)

	if len(intersection.Numeric) != len(candIntervals.Numeric) {
		return false
	}
	for i, iv := range intersection.Numeric {
		if candIntervals.Numeric[i].Start().String() != iv.Start().String() {
			return false
		}
		if candIntervals.Numeric[i].End().String() != iv.End().String() {
			return false
		}
	}

	if intersection.Branches.Exclude != candIntervals.Branches.Exclude {
		return false
	}
	if len(intersection.Branches.Names) != len(candIntervals.Branches.Names) {
		return false
	}
	for i, name := range intersection.Branches.Names {
		if name != candIntervals.Branches.Names[i] {
			return false
		}
	}

	return true
}

// HaveIntersections reports whether constraints a and b have any version in
// common, equivalent to a.Matches(b).
//
// PHP equivalent: Composer\Semver\Intervals::haveIntersections($a, $b).
func HaveIntersections(a, b ConstraintInterface) bool {
	if _, ok := a.(*MatchAllConstraint); ok {
		return true
	}
	if _, ok := b.(*MatchAllConstraint); ok {
		return true
	}
	if _, ok := a.(*MatchNoneConstraint); ok {
		return false
	}
	if _, ok := b.(*MatchNoneConstraint); ok {
		return false
	}

	inter := generateIntervals(newMultiConstraintUnchecked([]ConstraintInterface{a, b}, true), true)
	return len(inter.Numeric) > 0 || inter.Branches.Exclude || len(inter.Branches.Names) > 0
}

// CompactConstraint reduces a [MultiConstraint] to a minimal equivalent
// [ConstraintInterface] by merging and simplifying its intervals. Non-multi
// constraints are returned unchanged.
//
// PHP equivalent: Composer\Semver\Intervals::compactConstraint($constraint).
func CompactConstraint(constraint ConstraintInterface) ConstraintInterface {
	mc, ok := constraint.(*MultiConstraint)
	if !ok {
		return constraint
	}

	key := mc.String()
	intervalsMu.RLock()
	cached, found := compactedCache[key]
	intervalsMu.RUnlock()
	if found {
		return cached
	}

	compacted := doCompactConstraint(mc)

	intervalsMu.Lock()
	if len(compactedCache) >= memoLimit {
		clear(compactedCache)
	}
	compactedCache[key] = compacted
	intervalsMu.Unlock()

	return compacted
}

func doCompactConstraint(constraint *MultiConstraint) ConstraintInterface {
	intervals := generateIntervals(constraint, false)
	constraints := make([]ConstraintInterface, 0)
	hasNumericMatchAll := false

	zeroStr := intervalZero.String()
	infStr := intervalPositiveInfinity.String()

	if len(intervals.Numeric) == 1 &&
		intervals.Numeric[0].Start().String() == zeroStr &&
		intervals.Numeric[0].End().String() == infStr {
		constraints = append(constraints, intervals.Numeric[0].Start())
		hasNumericMatchAll = true
	} else {
		numeric := intervals.Numeric
		count := len(numeric)
		skipNotEqual := false

		if !intervals.Branches.Exclude && count > 1 &&
			numeric[0].Start().String() == zeroStr &&
			numeric[count-1].End().String() == infStr {
			skipNotEqual = true
			for i := 0; i < count-1; i++ {
				if numeric[i].End().Operator() != StrOpLT ||
					numeric[i+1].Start().Operator() != StrOpGT ||
					numeric[i].End().Version() != numeric[i+1].Start().Version() {
					skipNotEqual = false
					break
				}
			}
		}

		unEqualConstraints := make([]ConstraintInterface, 0)
		for i := 0; i < count; i++ {
			iv := numeric[i]

			if !skipNotEqual && iv.End().Operator() == StrOpLT && i+1 < count {
				nextIv := numeric[i+1]
				if iv.End().Version() == nextIv.Start().Version() && nextIv.Start().Operator() == StrOpGT {
					if len(unEqualConstraints) == 0 && iv.Start().String() != zeroStr {
						unEqualConstraints = append(unEqualConstraints, iv.Start())
					}
					unEqualConstraints = append(unEqualConstraints, newConstraintOp(OpNE, iv.End().Version()))
					continue
				}
			}

			if len(unEqualConstraints) > 0 {
				if iv.End().String() != infStr {
					unEqualConstraints = append(unEqualConstraints, iv.End())
				}

				if len(unEqualConstraints) > 1 {
					constraints = append(constraints, newMultiConstraintUnchecked(unEqualConstraints, true))
				} else {
					constraints = append(constraints, unEqualConstraints[0])
				}

				unEqualConstraints = unEqualConstraints[:0]
				continue
			}

			if iv.Start().Version() == iv.End().Version() &&
				iv.Start().Operator() == StrOpGE &&
				iv.End().Operator() == StrOpLE {
				constraints = append(constraints, newConstraintOp(OpEQ, iv.Start().Version()))
				continue
			}

			if iv.Start().String() == zeroStr {
				constraints = append(constraints, iv.End())
			} else if iv.End().String() == infStr {
				constraints = append(constraints, iv.Start())
			} else {
				constraints = append(constraints, newMultiConstraintUnchecked([]ConstraintInterface{iv.Start(), iv.End()}, true))
			}
		}
	}

	devConstraints := make([]ConstraintInterface, 0, len(intervals.Branches.Names))
	if len(intervals.Branches.Names) == 0 {
		if intervals.Branches.Exclude && hasNumericMatchAll {
			return NewMatchAllConstraint()
		}
	} else {
		for _, branchName := range intervals.Branches.Names {
			if intervals.Branches.Exclude {
				devConstraints = append(devConstraints, newConstraintOp(OpNE, branchName))
			} else {
				devConstraints = append(devConstraints, newConstraintOp(OpEQ, branchName))
			}
		}

		if intervals.Branches.Exclude {
			if len(constraints) > 1 {
				all := make([]ConstraintInterface, 0, 1+len(devConstraints))
				all = append(all, newMultiConstraintUnchecked(constraints, false))
				all = append(all, devConstraints...)
				return newMultiConstraintUnchecked(all, true)
			}

			if len(constraints) == 1 && constraints[0].String() == zeroStr {
				if len(devConstraints) > 1 {
					return newMultiConstraintUnchecked(devConstraints, true)
				}
				return devConstraints[0]
			}

			all := make([]ConstraintInterface, 0, len(constraints)+len(devConstraints))
			all = append(all, constraints...)
			all = append(all, devConstraints...)
			return newMultiConstraintUnchecked(all, true)
		}

		constraints = append(constraints, devConstraints...)
	}

	if len(constraints) > 1 {
		return newMultiConstraintUnchecked(constraints, false)
	}
	if len(constraints) == 1 {
		return constraints[0]
	}

	return NewMatchNoneConstraint()
}

// GetIntervals returns the numeric intervals and dev-* branch set representing
// constraint.
//
// PHP equivalent: Composer\Semver\Intervals::get($constraint).
func GetIntervals(constraint ConstraintInterface) IntervalSet {
	return getIntervalsCached(constraint).Clone()
}

func getIntervalsCached(constraint ConstraintInterface) IntervalSet {
	key := constraint.String()

	intervalsMu.RLock()
	cached, found := intervalsCache[key]
	intervalsMu.RUnlock()
	if found {
		return cached
	}

	res := generateIntervals(constraint, false)

	intervalsMu.Lock()
	if len(intervalsCache) >= memoLimit {
		clear(intervalsCache)
	}
	intervalsCache[key] = res
	intervalsMu.Unlock()

	return res
}

func generateIntervals(constraint ConstraintInterface, stopOnFirstValidInterval bool) IntervalSet {
	switch c := constraint.(type) {
	case *MatchAllConstraint:
		return IntervalSet{
			Numeric:  []Interval{NewInterval(intervalZero, intervalPositiveInfinity)},
			Branches: AnyDev(),
		}
	case *MatchNoneConstraint:
		return IntervalSet{
			Numeric:  []Interval{},
			Branches: NoDev(),
		}
	case *Constraint:
		return generateSingleConstraintIntervals(c)
	case *MultiConstraint:
		return generateMultiConstraintIntervals(c, stopOnFirstValidInterval)
	default:
		return IntervalSet{
			Numeric:  []Interval{},
			Branches: NoDev(),
		}
	}
}

func generateMultiConstraintIntervals(constraint *MultiConstraint, stopOnFirstValidInterval bool) IntervalSet {
	constraints := constraint.constraints
	numericGroups := make([][]Interval, 0, len(constraints))
	constraintBranches := make([]BranchSet, 0, len(constraints))

	for _, c := range constraints {
		res := getIntervalsCached(c)
		numericGroups = append(numericGroups, res.Numeric)
		constraintBranches = append(constraintBranches, res.Branches)
	}

	var branches BranchSet
	if constraint.IsDisjunctive() {
		branches = NoDev()
		for _, b := range constraintBranches {
			if b.Exclude {
				if branches.Exclude {
					branches.Names = sliceIntersect(branches.Names, b.Names)
				} else {
					branches.Exclude = true
					branches.Names = sliceDiff(b.Names, branches.Names)
				}
			} else {
				if branches.Exclude {
					branches.Names = sliceDiff(branches.Names, b.Names)
				} else {
					branches.Names = append(branches.Names, b.Names...)
				}
			}
		}
	} else {
		branches = AnyDev()
		for _, b := range constraintBranches {
			if b.Exclude {
				if branches.Exclude {
					branches.Names = append(branches.Names, b.Names...)
				} else {
					branches.Names = sliceDiff(branches.Names, b.Names)
				}
			} else {
				if branches.Exclude {
					branches.Names = sliceDiff(b.Names, branches.Names)
					branches.Exclude = false
				} else {
					branches.Names = sliceIntersect(branches.Names, b.Names)
				}
			}
		}
	}

	branches.Names = sliceUnique(branches.Names)

	if len(numericGroups) == 1 {
		return IntervalSet{
			Numeric:  slices.Clone(numericGroups[0]),
			Branches: branches,
		}
	}

	type border struct {
		version  string
		operator string
		isStart  bool
	}

	borders := make([]border, 0, len(numericGroups)*2)
	for _, group := range numericGroups {
		for _, iv := range group {
			borders = append(borders,
				border{version: iv.Start().Version(), operator: iv.Start().Operator(), isStart: true},
				border{version: iv.End().Version(), operator: iv.End().Operator(), isStart: false},
			)
		}
	}

	slices.SortStableFunc(borders, func(a, b border) int {
		if cmp := VersionCompare(a.version, b.version); cmp != 0 {
			return cmp
		}
		return opSortOrder[a.operator] - opSortOrder[b.operator]
	})

	activeIntervals := 0
	intervals := make([]Interval, 0)
	activationThreshold := 1
	if constraint.IsConjunctive() {
		activationThreshold = len(numericGroups)
	}

	var start *Constraint
	for _, br := range borders {
		if br.isStart {
			activeIntervals++
		} else {
			activeIntervals--
		}

		if start == nil && activeIntervals >= activationThreshold {
			start, _ = NewConstraint(br.operator, br.version)
		} else if start != nil && activeIntervals < activationThreshold {
			if VersionCompare(start.Version(), br.version) == 0 &&
				((start.Operator() == StrOpGT && br.operator == StrOpLE) ||
					(start.Operator() == StrOpGE && br.operator == StrOpLT)) {
				// Filter out invalid empty intervals like > x - <= x or >= x - < x.
			} else {
				end, _ := NewConstraint(br.operator, br.version)
				intervals = append(intervals, NewInterval(start, end))
				if stopOnFirstValidInterval {
					break
				}
			}
			start = nil
		}
	}

	return IntervalSet{
		Numeric:  intervals,
		Branches: branches,
	}
}

func generateSingleConstraintIntervals(constraint *Constraint) IntervalSet {
	op := constraint.Operator()

	if strings.HasPrefix(constraint.Version(), "dev-") {
		intervals := []Interval{}
		branches := NoDev()

		if op == StrOpNE {
			intervals = append(intervals, NewInterval(intervalZero, intervalPositiveInfinity))
			branches = BranchSet{Names: []string{constraint.Version()}, Exclude: true}
		} else if op == StrOpEQ {
			branches.Names = []string{constraint.Version()}
		}

		return IntervalSet{Numeric: intervals, Branches: branches}
	}

	if op[0] == '>' {
		return IntervalSet{
			Numeric:  []Interval{NewInterval(constraint, intervalPositiveInfinity)},
			Branches: NoDev(),
		}
	}
	if op[0] == '<' {
		if op == StrOpLT && constraint.Version() == zeroBoundVersion {
			return IntervalSet{Numeric: []Interval{}, Branches: NoDev()}
		}
		return IntervalSet{
			Numeric:  []Interval{NewInterval(intervalZero, constraint)},
			Branches: NoDev(),
		}
	}
	if op == StrOpNE {
		return IntervalSet{
			Numeric: []Interval{
				NewInterval(intervalZero, newConstraintOp(OpLT, constraint.Version())),
				NewInterval(newConstraintOp(OpGT, constraint.Version()), intervalPositiveInfinity),
			},
			Branches: AnyDev(),
		}
	}

	return IntervalSet{
		Numeric: []Interval{
			NewInterval(
				newConstraintOp(OpGE, constraint.Version()),
				newConstraintOp(OpLE, constraint.Version()),
			),
		},
		Branches: NoDev(),
	}
}

func sliceIntersect(a, b []string) []string {
	if len(a) == 0 || len(b) == 0 {
		return []string{}
	}
	set := make(map[string]struct{}, len(b))
	for _, s := range b {
		set[s] = struct{}{}
	}
	out := make([]string, 0, len(a))
	for _, s := range a {
		if _, ok := set[s]; ok {
			out = append(out, s)
		}
	}
	return out
}

func sliceDiff(a, b []string) []string {
	if len(a) == 0 {
		return []string{}
	}
	if len(b) == 0 {
		return slices.Clone(a)
	}
	set := make(map[string]struct{}, len(b))
	for _, s := range b {
		set[s] = struct{}{}
	}
	out := make([]string, 0, len(a))
	for _, s := range a {
		if _, ok := set[s]; !ok {
			out = append(out, s)
		}
	}
	return out
}

func sliceUnique(a []string) []string {
	if len(a) == 0 {
		return []string{}
	}
	seen := make(map[string]struct{}, len(a))
	out := make([]string, 0, len(a))
	for _, s := range a {
		if _, ok := seen[s]; !ok {
			seen[s] = struct{}{}
			out = append(out, s)
		}
	}
	return out
}
