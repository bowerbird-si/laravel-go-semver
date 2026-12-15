// Ported from composer/semver 3.6.1 (https://github.com/composer/semver, MIT License).

package semver

import "slices"

// Sort direction constants matching Composer\Semver\Semver::SORT_ASC and SORT_DESC.
const (
	SortAsc  = 1
	SortDesc = -1
)

// Satisfies reports whether version satisfies constraints.
//
// PHP equivalent: Composer\Semver\Semver::satisfies($version, $constraints).
func Satisfies(version, constraints string) (bool, error) {
	norm, err := defaultParser.Normalize(version)
	if err != nil {
		return false, err
	}
	parsed, err := defaultParser.ParseConstraints(constraints)
	if err != nil {
		return false, err
	}
	return parsed.Matches(newConstraintOp(OpEQ, norm)), nil
}

// SatisfiedBy returns a new slice containing every version from versions that
// satisfies constraints, preserving input order.
//
// PHP equivalent: Composer\Semver\Semver::satisfiedBy($versions, $constraints).
func SatisfiedBy(versions []string, constraints string) ([]string, error) {
	if len(versions) == 0 {
		return []string{}, nil
	}
	parsed, err := defaultParser.ParseConstraints(constraints)
	if err != nil {
		return nil, err
	}

	out := make([]string, 0, len(versions))
	for _, v := range versions {
		norm, err := defaultParser.Normalize(v)
		if err != nil {
			return nil, err
		}
		if parsed.Matches(newConstraintOp(OpEQ, norm)) {
			out = append(out, v)
		}
	}
	return out, nil
}

// Sort returns a new slice with versions sorted in ascending order using
// Composer's version comparison rules.
//
// PHP equivalent: Composer\Semver\Semver::sort($versions).
func Sort(versions []string) ([]string, error) {
	return sortVersions(versions, SortAsc)
}

// Rsort returns a new slice with versions sorted in descending order using
// Composer's version comparison rules.
//
// PHP equivalent: Composer\Semver\Semver::rsort($versions).
func Rsort(versions []string) ([]string, error) {
	return sortVersions(versions, SortDesc)
}

func sortVersions(versions []string, direction int) ([]string, error) {
	type entry struct {
		normalized string
		original   string
	}

	items := make([]entry, len(versions))
	for i, v := range versions {
		norm, err := defaultParser.Normalize(v)
		if err != nil {
			return nil, err
		}
		norm = defaultParser.NormalizeDefaultBranch(norm)
		items[i] = entry{normalized: norm, original: v}
	}

	slices.SortStableFunc(items, func(left, right entry) int {
		if left.normalized == right.normalized {
			return 0
		}
		if LessThan(left.normalized, right.normalized) {
			return -direction
		}
		return direction
	})

	sorted := make([]string, len(items))
	for i, item := range items {
		sorted[i] = item.original
	}
	return sorted, nil
}
