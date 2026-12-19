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
// PHP filters with Semver::satisfies, which normalizes a version before it parses the
// constraints: an invalid first version is reported before an invalid constraint.
//
// PHP equivalent: Composer\Semver\Semver::satisfiedBy($versions, $constraints).
func SatisfiedBy(versions []string, constraints string) ([]string, error) {
	if len(versions) == 0 {
		return []string{}, nil
	}
	norm, err := defaultParser.Normalize(versions[0])
	if err != nil {
		return nil, err
	}
	parsed, err := defaultParser.ParseConstraints(constraints)
	if err != nil {
		return nil, err
	}

	out := make([]string, 0, len(versions))
	for i, v := range versions {
		if i > 0 {
			if norm, err = defaultParser.Normalize(v); err != nil {
				return nil, err
			}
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

	// Versions that compare equal but are spelled differently (`1.0` and `01.0`) keep their input
	// order. PHP's `usort` orders them by its own sort algorithm, which the package standards do
	// not allow a port to copy.
	slices.SortStableFunc(items, func(left, right entry) int {
		if LessThan(left.normalized, right.normalized) {
			return -direction
		}
		if LessThan(right.normalized, left.normalized) {
			return direction
		}
		return 0
	})

	sorted := make([]string, len(items))
	for i, item := range items {
		sorted[i] = item.original
	}
	return sorted, nil
}
