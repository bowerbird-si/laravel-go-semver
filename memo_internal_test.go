package semver

import "testing"

func TestMemoCachesAreBounded(t *testing.T) {
	ClearIntervalsCache()
	ClearMatcherCache()
	defer ClearIntervalsCache()
	defer ClearMatcherCache()

	if memoLimit < 16 {
		t.Fatalf("memoLimit = %d, want a useful cache size", memoLimit)
	}
	for i := range memoLimit * 2 {
		constraint, err := NewConstraint(StrOpGT, itoa(i))
		if err != nil {
			t.Fatal(err)
		}
		GetIntervals(constraint)
		CompactConstraint(constraint)
		if _, err := MatchCompiled(constraint, OpEQ, "1.0"); err != nil {
			t.Fatal(err)
		}
	}
	for name, size := range map[string]int{
		"intervalsCache":  len(intervalsCache),
		"compactedCache":  len(compactedCache),
		"matcherCheckers": len(matcherCheckers),
		"matcherResults":  len(matcherResults),
	} {
		if size > memoLimit {
			t.Errorf("%s holds %d entries, want at most %d", name, size, memoLimit)
		}
	}
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var digits []byte
	for n > 0 {
		digits = append([]byte{byte('0' + n%10)}, digits...)
		n /= 10
	}
	return string(digits)
}
