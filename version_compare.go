// Implemented from the observable behaviour of PHP 8.5's version_compare, without porting any
// C source code.

package semver

import (
	"cmp"
	"math"
	"strconv"
	"strings"
)

// The order PHP gives to a word that is not a number: an unknown word sorts below `dev`, then
// come `dev`, `alpha`/`a`, `beta`/`b`, `RC`/`rc`, `#` and `pl`/`p`. Only the first letters of a
// word decide, and they are case-sensitive.
const (
	wordUnknown = -1
	wordHash    = 4
)

func wordOrder(word string) int {
	if word == "" {
		return wordUnknown
	}
	switch {
	case strings.HasPrefix(word, "dev"):
		return 0
	case word[0] == 'a':
		return 1
	case word[0] == 'b':
		return 2
	case strings.HasPrefix(word, "RC"), strings.HasPrefix(word, "rc"):
		return 3
	case word[0] == '#':
		return wordHash
	case word[0] == 'p':
		return 5
	}
	return wordUnknown
}

// leadingNumber reads the leading digits of a word as 64-bit PHP does: a value that does not
// fit in 64 bits saturates at PHP_INT_MAX.
func leadingNumber(word string) int64 {
	var value uint64
	for i := 0; i < len(word); i++ {
		c := word[i]
		if !isASCIIDigit(c) {
			break
		}
		digit := uint64(c - '0')
		if value > (math.MaxInt64-digit)/10 {
			return math.MaxInt64
		}
		value = value*10 + digit
	}
	return int64(value)
}

func isASCIIDigit(c byte) bool {
	return '0' <= c && c <= '9'
}

func isASCIIAlnum(c byte) bool {
	return isASCIIDigit(c) || ('a' <= c && c <= 'z') || ('A' <= c && c <= 'Z')
}

func compareWords(a, b string) int {
	aNumber, bNumber := a != "" && isASCIIDigit(a[0]), b != "" && isASCIIDigit(b[0])
	switch {
	case aNumber && bNumber:
		return cmp.Compare(leadingNumber(a), leadingNumber(b))
	case !aNumber && !bNumber:
		return cmp.Compare(wordOrder(a), wordOrder(b))
	case aNumber:
		// A number ranks as `#` against a word.
		return cmp.Compare(wordHash, wordOrder(b))
	default:
		return cmp.Compare(wordOrder(a), wordHash)
	}
}

type tokenState uint8

const (
	tokenBefore tokenState = iota // nothing was read yet
	tokenWord                     // a word is open from `start`
	tokenGap                      // a dot was written and the next word has not started
	tokenDone
)

// tokens cuts one string into the words VersionCompare compares. PHP turns separators and every
// byte that is neither a letter nor a digit into a dot, puts a dot between a digit and the byte
// after it when the two differ in kind, never writes two dots in a row, and compares
// dot-separated words. A string that starts with `#` is only cut at dots, and every string ends
// at its first NUL byte.
type tokens struct {
	bytes string
	// The next byte to read, the byte before it, the last byte written and where the open word
	// starts.
	pos, start   int
	prev, last   byte
	state        tokenState
	notCanonical bool // the string starts with `#`
	spent        bool // `next` returned false, so nothing of the string is left
}

// newTokens cuts a string that holds at least one byte before any NUL byte.
func newTokens(s string) tokens {
	return tokens{bytes: s, notCanonical: s[0] == '#'}
}

// byteAt returns the byte at pos, and false past the end or at a NUL byte, where PHP's strings
// end.
func (t *tokens) byteAt(pos int) (byte, bool) {
	if pos >= len(t.bytes) || t.bytes[pos] == 0 {
		return 0, false
	}
	return t.bytes[pos], true
}

// next returns the next word, and false once nothing but an empty word after a final dot is
// left.
func (t *tokens) next() (string, bool) {
	word, ok := t.scanToken()
	t.spent = !ok
	return word, ok
}

// rest returns what is left of the string from the word `next` returned last on, rewritten the
// way PHP rewrites what it compares, and false once `next` returned false.
func (t *tokens) rest() (string, bool) {
	if t.spent {
		return "", false
	}
	end := t.start
	for {
		if _, ok := t.byteAt(end); !ok {
			break
		}
		end++
	}
	suffix := t.bytes[t.start:end]
	// PHP only leaves a string that starts with `#` as it is.
	if t.notCanonical && suffix[0] == '#' {
		return suffix, true
	}
	return rewritten(suffix), true
}

// rewritten returns s the way PHP rewrites a string it compares: the first byte as it is, then
// separators and every byte that is neither a letter nor a digit as a dot, a dot between a digit
// and the byte after it when the two differ in kind, never two dots in a row, and no final dot.
// The string ends at a NUL byte.
func rewritten(s string) string {
	end := strings.IndexByte(s, 0)
	if end < 0 {
		end = len(s)
	}
	out := make([]byte, 0, 2*end)
	if end == 0 {
		return ""
	}
	out, prev := append(out, s[0]), s[0]
	for i := 1; i < end; i++ {
		c := s[i]
		alnum := isASCIIAlnum(c)
		changes := isASCIIDigit(prev) != isASCIIDigit(c) && prev != '.' && c != '.'
		separator := c == '-' || c == '_' || c == '+'
		if (separator || changes || !alnum) && out[len(out)-1] != '.' {
			out = append(out, '.')
		}
		if alnum || changes && !separator {
			out = append(out, c)
		}
		prev = c
	}
	if out[len(out)-1] == '.' {
		out = out[:len(out)-1]
	}
	return string(out)
}

func (t *tokens) scanToken() (string, bool) {
	if t.state == tokenDone {
		return "", false
	}
	if t.notCanonical {
		end := t.pos
		for {
			c, ok := t.byteAt(end)
			if !ok || c == '.' {
				break
			}
			end++
		}
		word := t.bytes[t.pos:end]
		t.start = t.pos
		if c, _ := t.byteAt(end); c == '.' {
			t.state, t.pos = tokenGap, end+1
			return word, true
		}
		t.state = tokenDone
		return word, word != ""
	}

	if t.state == tokenBefore {
		first := t.bytes[0]
		t.state, t.prev, t.last, t.pos, t.start = tokenWord, first, first, 1, 0
		if first == '.' {
			// PHP drops a final dot, so the empty first word exists only when another word
			// follows it.
			probe := *t
			probe.state = tokenGap
			if _, ok := probe.scanWord(); !ok {
				t.state = tokenDone
				return "", false
			}
			t.state = tokenGap
			return t.bytes[:0], true
		}
	}

	return t.scanWord()
}

// scanWord reads input bytes until the open word ends.
func (t *tokens) scanWord() (string, bool) {
	for {
		c, ok := t.byteAt(t.pos)
		if !ok {
			open := t.state == tokenWord
			t.state = tokenDone
			if open {
				return t.bytes[t.start:], true
			}
			return "", false
		}
		alnum := isASCIIAlnum(c)
		changes := isASCIIDigit(t.prev) != isASCIIDigit(c) && t.prev != '.' && c != '.'
		// A dot goes in front of `c`, unless the last byte written is one already.
		if (changes || !alnum) && t.last != '.' {
			t.last, t.state = '.', tokenGap
			return t.bytes[t.start:t.pos], true
		}
		// Letters and digits are kept, and so is a byte that changes between digit and the
		// rest; separators and any other byte are dropped.
		written := alnum || changes && c != '-' && c != '_' && c != '+'
		t.prev, t.pos = c, t.pos+1
		if written {
			t.last = c
			if t.state != tokenWord {
				t.state, t.start = tokenWord, t.pos-1
			}
		}
	}
}

// hasNext reports whether a dot follows the word `next` returned last and another word comes
// after it. PHP drops a final dot, so for a rewritten string that is not the same as the dot.
func (t *tokens) hasNext() bool {
	if t.state != tokenGap {
		return false
	}
	if t.notCanonical {
		return true
	}
	probe := *t
	_, ok := probe.scanWord()
	return ok
}

// compareHashTo is PHP's `version_compare("#N#", rest)` for what is left (`ok` is false for
// nothing) of one string once the other ran out of words. PHP rewrites `rest` again, so a rest
// that leaves no word ranks as `#N#`, and no rest at all is below it. Only `#` ranks as `#N#`;
// what follows it is judged the same way.
func compareHashTo(rest string, ok bool) int {
	for ok {
		if rest == "" {
			return 0
		}
		if isASCIIDigit(rest[0]) {
			return -1
		}
		left, has, ord, done := afterWord(rest, true)
		if done {
			return ord
		}
		rest, ok = left, has
	}
	return 1
}

// compareToHash is PHP's `version_compare(rest, "#N#")` for what is left (`ok` is false for
// nothing) of one string once the other ran out of words. A rest that leaves no word, and no
// rest at all, rank below `#N#`.
func compareToHash(rest string, ok bool) int {
	for ok {
		if rest == "" {
			return -1
		}
		if isASCIIDigit(rest[0]) {
			return 1
		}
		left, has, ord, done := afterWord(rest, false)
		if done {
			return ord
		}
		rest, ok = left, has
	}
	return -1
}

// afterWord compares the first word of an already rewritten `rest` with `#N#`, with `#N#` first
// when hashFirst is set. It returns the order and done when the word differs or nothing follows
// it, or else what is left after that word.
func afterWord(rest string, hashFirst bool) (left string, ok bool, ord int, done bool) {
	t := newTokens(rest)
	word, _ := t.next()
	if hashFirst {
		ord = compareWords("#N#", word)
	} else {
		ord = compareWords(word, "#N#")
	}
	if ord != 0 || !t.hasNext() {
		return "", false, ord, true
	}
	t.next()
	left, ok = t.rest()
	return left, ok, 0, false
}

// compareTokens compares two strings that hold at least one byte before any NUL byte, word by
// word, the way PHP's loop does: while both sides still hold a word and had a dot after the last
// one.
func compareTokens(a, b *tokens) int {
	firstA, okA := a.next()
	if !okA {
		// A string that leaves no word at all (`.`, `.-`) makes PHP skip its loop.
		return -1
	}
	firstB, okB := b.next()
	if !okB {
		if firstA != "" && isASCIIDigit(firstA[0]) {
			return 1
		}
		return compareToHash(a.rest())
	}

	wordA, wordB := firstA, firstB
	// A word that is missing is a remainder that ran empty.
	hasA, hasB := true, true
	moreA, moreB := true, true
	for hasA && hasB && moreA && moreB {
		if ord := compareWords(wordA, wordB); ord != 0 {
			return ord
		}
		moreA, moreB = a.hasNext(), b.hasNext()
		if moreA {
			wordA, hasA = a.next()
		}
		if moreB {
			wordB, hasB = b.next()
		}
	}

	if moreA {
		return compareToHash(a.rest())
	}
	if moreB {
		return compareHashTo(b.rest())
	}
	return 0
}

// VersionCompare compares two version strings using PHP's version_compare
// ordering rules, returning -1 if a < b, 0 if a == b, and 1 if a > b.
//
// PHP equivalent: \version_compare($a, $b) on 64-bit PHP 8.5. PHP 8.5.14 started comparing
// numbers wider than 64 bits exactly; this follows the pinned PHP 8.5.12, where they saturate at
// PHP_INT_MAX.
func VersionCompare(a, b string) int {
	aEmpty, bEmpty := a == "" || a[0] == 0, b == "" || b[0] == 0
	switch {
	case aEmpty && bEmpty:
		return 0
	case aEmpty:
		return -1
	case bEmpty:
		return 1
	}
	ta, tb := newTokens(a), newTokens(b)
	return compareTokens(&ta, &tb)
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

// phpNumber is a string in PHP's numeric syntax: optional whitespace, an optional sign, digits
// with an optional fraction or exponent, optional whitespace. Digits without a fraction or
// exponent form an integer; one that does not fit in 64 bits is a float that overflowed.
type phpNumber struct {
	isFloat  bool
	overflow int8
	int      int64
	float    float64
}

var phpSpace = [256]bool{' ': true, '\t': true, '\n': true, '\x0b': true, '\x0c': true, '\r': true}

func parsePHPNumber(s string) (phpNumber, bool) {
	i := 0
	for i < len(s) && phpSpace[s[i]] {
		i++
	}
	first := i
	negative := false
	if i < len(s) && (s[i] == '+' || s[i] == '-') {
		negative = s[i] == '-'
		i++
	}
	digitsStart := i
	for i < len(s) && s[i] >= '0' && s[i] <= '9' {
		i++
	}
	integerDigits := s[digitsStart:i]
	isFloat := false
	if i < len(s) && s[i] == '.' {
		if len(integerDigits) == 0 && (i+1 == len(s) || s[i+1] < '0' || s[i+1] > '9') {
			return phpNumber{}, false
		}
		isFloat = true
		i++
		for i < len(s) && s[i] >= '0' && s[i] <= '9' {
			i++
		}
	} else if len(integerDigits) == 0 {
		return phpNumber{}, false
	}
	if i < len(s) && (s[i] == 'e' || s[i] == 'E') {
		isFloat = true
		i++
		if i < len(s) && (s[i] == '+' || s[i] == '-') {
			i++
		}
		exponentStart := i
		for i < len(s) && s[i] >= '0' && s[i] <= '9' {
			i++
		}
		if i == exponentStart {
			return phpNumber{}, false
		}
	}
	last := i
	for i < len(s) && phpSpace[s[i]] {
		i++
	}
	if i != len(s) {
		return phpNumber{}, false
	}

	text := s[first:last]
	if !isFloat {
		// Leading zeros do not count towards the magnitude.
		significant := strings.TrimLeft(integerDigits, "0")
		magnitude, _ := strconv.ParseUint(significant, 10, 64)
		limit := uint64(math.MaxInt64)
		if negative {
			limit = 1 << 63
		}
		if len(significant) <= 19 && magnitude <= limit {
			if negative && magnitude == 1<<63 {
				return phpNumber{int: math.MinInt64}, true
			}
			value := int64(magnitude)
			if negative {
				value = -value
			}
			return phpNumber{int: value}, true
		}
		overflow := int8(1)
		if negative {
			overflow = -1
		}
		value, _ := strconv.ParseFloat(text, 64)
		return phpNumber{isFloat: true, overflow: overflow, float: value}, true
	}
	value, _ := strconv.ParseFloat(text, 64)
	return phpNumber{isFloat: true, float: value}, true
}

// phpLooseStringEq reports whether PHP's loose `==` holds between two strings: two numeric
// strings compare as numbers, and any other pair as text.
func phpLooseStringEq(a, b string) bool {
	x, okA := parsePHPNumber(a)
	y, okB := parsePHPNumber(b)
	if !okA || !okB {
		return a == b
	}
	// Two integers that overflowed the same way compare as text.
	if x.overflow != 0 && x.overflow == y.overflow && x.float == y.float {
		return a == b
	}
	if x.isFloat || y.isFloat {
		// An integer that overflowed is never equal to one that fits.
		if (!x.isFloat && y.overflow != 0) || (x.overflow != 0 && !y.isFloat) {
			return false
		}
		var dx, dy float64
		switch {
		case !x.isFloat:
			dx, dy = float64(x.int), y.float
		case !y.isFloat:
			dx, dy = x.float, float64(y.int)
		case x.float == y.float && math.IsInf(x.float, 0):
			return a == b // equal infinities compare as text
		default:
			dx, dy = x.float, y.float
		}
		return dx == dy
	}
	return x.int == y.int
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
