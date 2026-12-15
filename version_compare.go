// Implemented from the observable behaviour of PHP's version_compare for
// composer/semver 3.6.1 compatibility (MIT License).

package semver

import (
	"math"
	"strings"
)

// VersionCompare compares two version strings using PHP's version_compare
// ordering rules, returning -1 if a < b, 0 if a == b, and 1 if a > b.
//
// PHP equivalent: \version_compare($a, $b).
func VersionCompare(a, b string) int {
	ta := canonicalizeVersion(a)
	tb := canonicalizeVersion(b)

	if len(ta) == 0 && len(tb) == 0 {
		return 0
	}
	if len(ta) == 0 {
		return -1
	}
	if len(tb) == 0 {
		return 1
	}

	ia, ib := 0, 0
	for ia < len(ta) || ib < len(tb) {
		var sa, sb string
		var hasA, hasB bool
		if ia < len(ta) {
			sa = ta[ia]
			hasA = true
			ia++
		}
		if ib < len(tb) {
			sb = tb[ib]
			hasB = true
			ib++
		}

		cmp := compareVersionToken(sa, hasA, sb, hasB)
		if cmp != 0 {
			return cmp
		}
	}
	return 0
}

// VersionCompareOp compares two version strings using operator, optionally
// comparing dev- branches using PHP's version_compare when compareBranches is
// true.
//
// PHP equivalent: Composer\Semver\Constraint\Constraint::versionCompare($a, $b, $operator, $compareBranches).
func VersionCompareOp(a, b, operator string, compareBranches bool) (bool, error) {
	if _, ok := strToOp[operator]; !ok {
		return false, newOperatorError(operator, "")
	}

	aIsBranch := strings.HasPrefix(a, "dev-")
	bIsBranch := strings.HasPrefix(b, "dev-")

	if operator == StrOpNE && (aIsBranch || bIsBranch) {
		return a != b, nil
	}

	if aIsBranch && bIsBranch {
		return operator == StrOpEQ && a == b, nil
	}

	if !compareBranches && (aIsBranch || bIsBranch) {
		return false, nil
	}

	return applyVersionCompareOp(VersionCompare(a, b), operator), nil
}

func applyVersionCompareOp(cmp int, operator string) bool {
	switch operator {
	case StrOpEQ, StrOpEQAlt:
		return cmp == 0
	case StrOpLT:
		return cmp < 0
	case StrOpLE:
		return cmp <= 0
	case StrOpGT:
		return cmp > 0
	case StrOpGE:
		return cmp >= 0
	case StrOpNE, StrOpNEAlt:
		return cmp != 0
	default:
		return false
	}
}

func isASCIIAlpha(b byte) bool {
	return (b >= 'a' && b <= 'z') || (b >= 'A' && b <= 'Z')
}

func isASCIIDigit(b byte) bool {
	return b >= '0' && b <= '9'
}

func isASCIIAlnum(b byte) bool {
	return isASCIIAlpha(b) || isASCIIDigit(b)
}

func isVersionSep(b byte) bool {
	return b == '_' || b == '-' || b == '+' || b == '.'
}

// canonicalizeVersion reproduces PHP's version canonicalization into
// dot-separated tokens:
//   - '-', '_', '+' are treated as '.' separators;
//   - consecutive separators collapse into one;
//   - boundaries between digits and non-digits split into separate tokens;
//   - non-alphanumeric bytes outside separators become tokens only when
//     followed by alphanumeric content or embedded between tokens.
func canonicalizeVersion(v string) []string {
	if v == "" {
		return nil
	}

	var buf strings.Builder
	buf.Grow(len(v) + 8)

	// Normalize separators and insert dots at digit/non-digit transitions.
	for i := 0; i < len(v); i++ {
		c := v[i]
		if isVersionSep(c) {
			if buf.Len() == 0 {
				buf.WriteByte('.')
			} else if lastByte(buf.String()) != '.' {
				buf.WriteByte('.')
			}
			continue
		}

		if i > 0 {
			prev := v[i-1]
			if !isVersionSep(prev) {
				prevDigit := isASCIIDigit(prev)
				curDigit := isASCIIDigit(c)
				if prevDigit != curDigit {
					if buf.Len() > 0 && lastByte(buf.String()) != '.' {
						buf.WriteByte('.')
					}
				} else if !isASCIIAlnum(c) && !isASCIIAlnum(prev) {
					// Collapse adjacent non-alnum non-sep bytes into a single separator/token.
					continue
				} else if !isASCIIAlnum(c) || !isASCIIAlnum(prev) {
					if buf.Len() > 0 && lastByte(buf.String()) != '.' {
						buf.WriteByte('.')
					}
				}
			}
		}

		// Trailing non-alphanumeric non-separator bytes after a separator do not
		// form a distinct token in PHP's version_compare (e.g. "1.0-@" == "1.0").
		if !isASCIIAlnum(c) && buf.Len() > 0 && lastByte(buf.String()) == '.' {
			// Check whether this byte is '#' or followed by nothing/another sep.
			if c != '#' {
				continue
			}
		}

		buf.WriteByte(c)
	}

	canon := buf.String()
	// Strip trailing dots; leading dot is preserved as an empty first token
	// because PHP compares ".1" < "0.1" (empty token before "1").
	canon = strings.TrimRight(canon, ".")
	if canon == "" {
		return nil
	}

	parts := strings.Split(canon, ".")
	return parts
}

func lastByte(s string) byte {
	return s[len(s)-1]
}

func isNumericToken(s string) bool {
	if s == "" {
		return false
	}
	for i := 0; i < len(s); i++ {
		if !isASCIIDigit(s[i]) {
			return false
		}
	}
	return true
}

// parseClampedInt64 parses an ASCII unsigned decimal token as a signed 64-bit
// integer clamped to math.MaxInt64, matching PHP 64-bit strtol semantics.
func parseClampedInt64(s string) int64 {
	var n int64
	for i := 0; i < len(s); i++ {
		d := int64(s[i] - '0')
		if n > (math.MaxInt64-d)/10 {
			return math.MaxInt64
		}
		n = n*10 + d
	}
	return n
}

// specialRank returns PHP's special version form rank for a non-numeric token.
// Ordering: unknown(0) < dev(1) < alpha/a(2) < beta/b(3) < RC/rc(4) < #(5) < pl/p(6).
func specialRank(s string) int {
	switch {
	case strings.HasPrefix(s, "dev"):
		return 1
	case strings.HasPrefix(s, "alpha"), strings.HasPrefix(s, "a"):
		return 2
	case strings.HasPrefix(s, "beta"), strings.HasPrefix(s, "b"):
		return 3
	case strings.HasPrefix(s, "RC"), strings.HasPrefix(s, "rc"):
		return 4
	case s == "#":
		return 5
	case strings.HasPrefix(s, "pl"), strings.HasPrefix(s, "p"):
		return 6
	default:
		return 0
	}
}

func compareVersionToken(a string, hasA bool, b string, hasB bool) int {
	if !hasA && !hasB {
		return 0
	}

	// Missing side is compared against the present side:
	// numeric token > missing; non-numeric token compared to "#" (rank 5).
	if !hasA {
		if isNumericToken(b) {
			return -1
		}
		return cmpInt(5, specialRank(b))
	}
	if !hasB {
		if isNumericToken(a) {
			return 1
		}
		return cmpInt(specialRank(a), 5)
	}

	numA := isNumericToken(a)
	numB := isNumericToken(b)

	switch {
	case numA && numB:
		na := parseClampedInt64(a)
		nb := parseClampedInt64(b)
		if na < nb {
			return -1
		}
		if na > nb {
			return 1
		}
		return 0
	case numA && !numB:
		return cmpInt(5, specialRank(b))
	case !numA && numB:
		return cmpInt(specialRank(a), 5)
	default:
		return cmpInt(specialRank(a), specialRank(b))
	}
}

func cmpInt(a, b int) int {
	if a < b {
		return -1
	}
	if a > b {
		return 1
	}
	return 0
}
