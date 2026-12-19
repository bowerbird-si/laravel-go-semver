// Ported from composer/semver 3.6.1 (https://github.com/composer/semver, MIT License).

package semver

import (
	"fmt"
	"strings"
)

// Operator is the integer code for a constraint comparison operator.
//
// PHP equivalent: Composer\Semver\Constraint\Constraint::OP_* constants.
type Operator int

const (
	// OpEQ is the equality operator ("==" / "=").
	OpEQ Operator = 0
	// OpLT is the strictly-less-than operator ("<").
	OpLT Operator = 1
	// OpLE is the less-than-or-equal operator ("<=").
	OpLE Operator = 2
	// OpGT is the strictly-greater-than operator (">").
	OpGT Operator = 3
	// OpGE is the greater-than-or-equal operator (">=").
	OpGE Operator = 4
	// OpNE is the inequality operator ("!=" / "<>").
	OpNE Operator = 5
)

// Canonical and alternate operator strings accepted by [NewConstraint] and [Compare].
//
// PHP equivalent: Composer\Semver\Constraint\Constraint::STR_OP_* constants.
const (
	StrOpEQ    = "=="
	StrOpEQAlt = "="
	StrOpLT    = "<"
	StrOpLE    = "<="
	StrOpGT    = ">"
	StrOpGE    = ">="
	StrOpNE    = "!="
	StrOpNEAlt = "<>"
)

var strToOp = map[string]Operator{
	StrOpEQAlt: OpEQ,
	StrOpEQ:    OpEQ,
	StrOpLT:    OpLT,
	StrOpLE:    OpLE,
	StrOpGT:    OpGT,
	StrOpGE:    OpGE,
	StrOpNEAlt: OpNE,
	StrOpNE:    OpNE,
}

var opToStr = [...]string{
	OpEQ: StrOpEQ,
	OpLT: StrOpLT,
	OpLE: StrOpLE,
	OpGT: StrOpGT,
	OpGE: StrOpGE,
	OpNE: StrOpNE,
}

// String returns the canonical string form of op ("==", "<", "<=", ">", ">=", or "!="),
// or "" for an invalid operator code.
func (op Operator) String() string {
	if op < 0 || int(op) >= len(opToStr) {
		return ""
	}
	return opToStr[op]
}

// IsValid reports whether op is one of the six defined [Operator] values.
func (op Operator) IsValid() bool {
	return op >= OpEQ && op <= OpNE
}

// SupportedOperators returns all eight accepted operator strings in PHP order.
//
// PHP equivalent: Constraint::getSupportedOperators().
func SupportedOperators() []string {
	return []string{
		StrOpEQAlt,
		StrOpEQ,
		StrOpLT,
		StrOpLE,
		StrOpGT,
		StrOpGE,
		StrOpNEAlt,
		StrOpNE,
	}
}

// ParseOperator converts an operator string ("=", "==", "<", "<=", ">", ">=",
// "<>", "!=") into its [Operator] code.
//
// PHP equivalent: Constraint::getOperatorConstant($operator).
func ParseOperator(operator string) (Operator, error) {
	op, ok := strToOp[operator]
	if !ok {
		return 0, newOperatorError(operator, "")
	}
	return op, nil
}

// ConstraintInterface is the sealed interface implemented by [Constraint],
// [MultiConstraint], [MatchAllConstraint], and [MatchNoneConstraint].
//
// Like PHP's Composer\Semver\Constraint\ConstraintInterface, custom
// implementations outside this package are intentionally disallowed.
type ConstraintInterface interface {
	// Matches reports whether this constraint intersects in any way with provider.
	Matches(provider ConstraintInterface) bool

	// Compile returns the PHP expression string for this constraint evaluated
	// against otherOperator.
	Compile(otherOperator Operator) string

	// LowerBound returns the constraint's lower version bound.
	LowerBound() Bound

	// UpperBound returns the constraint's upper version bound.
	UpperBound() Bound

	// PrettyString returns the human-readable constraint string if set, or
	// falls back to String().
	PrettyString() string

	// SetPrettyString sets the human-readable constraint string. Passing an
	// empty string clears it so PrettyString falls back to String().
	SetPrettyString(prettyString string)

	// String returns the canonical string representation of this constraint.
	String() string

	constraintMarker()
}

// Constraint defines a single version comparison constraint (operator + version).
//
// PHP equivalent: Composer\Semver\Constraint\Constraint.
type Constraint struct {
	operator     Operator
	version      string
	prettyString string
	lowerBound   Bound
	upperBound   Bound
}

// NewConstraint constructs a [Constraint] for operator and version.
//
// PHP equivalent: new Composer\Semver\Constraint\Constraint($operator, $version).
func NewConstraint(operator, version string) (*Constraint, error) {
	op, ok := strToOp[operator]
	if !ok {
		return nil, newOperatorError(operator, "")
	}
	return newConstraintOp(op, version), nil
}

// NewConstraintOp constructs a [Constraint] from an [Operator] code and version.
func NewConstraintOp(operator Operator, version string) (*Constraint, error) {
	if !operator.IsValid() {
		return nil, newOperatorError(fmt.Sprintf("%d", operator), "")
	}
	return newConstraintOp(operator, version), nil
}

func newConstraintOp(op Operator, version string) *Constraint {
	c := &Constraint{
		operator: op,
		version:  version,
	}
	c.lowerBound, c.upperBound = computeConstraintBounds(op, version)
	return c
}

func (*Constraint) constraintMarker() {}

// Version returns the constraint's version string.
//
// PHP equivalent: Constraint::getVersion().
func (c *Constraint) Version() string {
	return c.version
}

// Operator returns the canonical operator string ("==", "<", "<=", ">", ">=", "!=").
//
// PHP equivalent: Constraint::getOperator().
func (c *Constraint) Operator() string {
	return opToStr[c.operator]
}

// OperatorCode returns the [Operator] integer code.
func (c *Constraint) OperatorCode() Operator {
	return c.operator
}

// Matches reports whether this constraint intersects with provider.
//
// PHP equivalent: Constraint::matches($provider).
func (c *Constraint) Matches(provider ConstraintInterface) bool {
	if p, ok := provider.(*Constraint); ok {
		return c.MatchSpecific(p, false)
	}
	return provider.Matches(c)
}

// SetPrettyString stores the display string for this constraint.
//
// PHP equivalent: Constraint::setPrettyString($prettyString).
func (c *Constraint) SetPrettyString(prettyString string) {
	c.prettyString = prettyString
}

// PrettyString returns the stored display string, or String() when it is empty or "0".
//
// PHP equivalent: Constraint::getPrettyString().
func (c *Constraint) PrettyString() string {
	if c.prettyString != "" && c.prettyString != "0" {
		return c.prettyString
	}
	return c.String()
}

// VersionCompare compares versions a and b with operator using Composer's
// branch-aware comparison rules.
//
// PHP equivalent: Constraint::versionCompare($a, $b, $operator, $compareBranches).
func (c *Constraint) VersionCompare(a, b, operator string, compareBranches bool) (bool, error) {
	return VersionCompareOp(a, b, operator, compareBranches)
}

// Compile returns the PHP expression representing this constraint when matched
// against another constraint with otherOperator.
//
// PHP equivalent: Constraint::compile($otherOperator).
func (c *Constraint) Compile(otherOperator Operator) string {
	exported := phpVarExportString(c.version)

	if strings.HasPrefix(c.version, "dev-") {
		if c.operator == OpEQ {
			if otherOperator == OpEQ {
				return fmt.Sprintf("$b && $v === %s", exported)
			}
			if otherOperator == OpNE {
				return fmt.Sprintf("!$b || $v !== %s", exported)
			}
			return "false"
		}
		if c.operator == OpNE {
			if otherOperator == OpEQ {
				return fmt.Sprintf("!$b || $v !== %s", exported)
			}
			if otherOperator == OpNE {
				return "true"
			}
			return "!$b"
		}
		return "false"
	}

	if c.operator == OpEQ {
		if otherOperator == OpEQ {
			return fmt.Sprintf(`\version_compare($v, %s, '==')`, exported)
		}
		if otherOperator == OpNE {
			return fmt.Sprintf(`$b || \version_compare($v, %s, '!=')`, exported)
		}
		return fmt.Sprintf(`!$b && \version_compare(%s, $v, '%s')`, exported, otherOperator.String())
	}

	if c.operator == OpNE {
		if otherOperator == OpEQ {
			return fmt.Sprintf(`$b || (!$b && \version_compare($v, %s, '!='))`, exported)
		}
		if otherOperator == OpNE {
			return "true"
		}
		return "!$b"
	}

	if c.operator == OpLT || c.operator == OpLE {
		if otherOperator == OpLT || otherOperator == OpLE {
			return "!$b"
		}
	} else {
		if otherOperator == OpGT || otherOperator == OpGE {
			return "!$b"
		}
	}

	if otherOperator == OpNE {
		return "true"
	}

	codeComparison := fmt.Sprintf(`\version_compare($v, %s, '%s')`, exported, c.operator.String())
	if c.operator == OpLE && otherOperator == OpGT {
		return fmt.Sprintf(`!$b && \version_compare($v, %s, '!=') && `, exported) + codeComparison
	}
	if c.operator == OpGE && otherOperator == OpLT {
		return fmt.Sprintf(`!$b && \version_compare($v, %s, '!=') && `, exported) + codeComparison
	}

	return fmt.Sprintf("!$b && %s", codeComparison)
}

// MatchSpecific compares this single constraint against provider.
//
// PHP equivalent: Constraint::matchSpecific($provider, $compareBranches).
func (c *Constraint) MatchSpecific(provider *Constraint, compareBranches bool) bool {
	opStr := opToStr[c.operator]
	provOpStr := opToStr[provider.operator]

	noEqualOp := strings.ReplaceAll(opStr, "=", "")
	provNoEqualOp := strings.ReplaceAll(provOpStr, "=", "")

	isEqualOp := c.operator == OpEQ
	isNonEqualOp := c.operator == OpNE
	isProvEqualOp := provider.operator == OpEQ
	isProvNonEqualOp := provider.operator == OpNE

	if isNonEqualOp || isProvNonEqualOp {
		if isNonEqualOp && !isProvNonEqualOp && !isProvEqualOp && strings.HasPrefix(provider.version, "dev-") {
			return false
		}
		if isProvNonEqualOp && !isNonEqualOp && !isEqualOp && strings.HasPrefix(c.version, "dev-") {
			return false
		}
		if !isEqualOp && !isProvEqualOp {
			return true
		}
		ok, _ := VersionCompareOp(provider.version, c.version, StrOpNE, compareBranches)
		return ok
	}

	if c.operator != OpEQ && noEqualOp == provNoEqualOp {
		return !(strings.HasPrefix(c.version, "dev-") || strings.HasPrefix(provider.version, "dev-"))
	}

	version1 := provider.version
	version2 := c.version
	op := c.operator
	if isEqualOp {
		version1 = c.version
		version2 = provider.version
		op = provider.operator
	}

	matched, _ := VersionCompareOp(version1, version2, opToStr[op], compareBranches)
	if matched {
		return !(provOpStr == provNoEqualOp &&
			opStr != noEqualOp &&
			VersionCompare(provider.version, c.version) == 0)
	}

	return false
}

// String formats the constraint as "<operator> <version>".
//
// PHP equivalent: Constraint::__toString().
func (c *Constraint) String() string {
	return opToStr[c.operator] + " " + c.version
}

// LowerBound returns the constraint's lower version bound.
//
// PHP equivalent: Constraint::getLowerBound().
func (c *Constraint) LowerBound() Bound {
	return c.lowerBound
}

// UpperBound returns the constraint's upper version bound.
//
// PHP equivalent: Constraint::getUpperBound().
func (c *Constraint) UpperBound() Bound {
	return c.upperBound
}

func computeConstraintBounds(op Operator, version string) (Bound, Bound) {
	if strings.HasPrefix(version, "dev-") {
		return BoundZero(), BoundPositiveInfinity()
	}

	switch op {
	case OpEQ:
		b := NewBound(version, true)
		return b, b
	case OpLT:
		return BoundZero(), NewBound(version, false)
	case OpLE:
		return BoundZero(), NewBound(version, true)
	case OpGT:
		return NewBound(version, false), BoundPositiveInfinity()
	case OpGE:
		return NewBound(version, true), BoundPositiveInfinity()
	case OpNE:
		return BoundZero(), BoundPositiveInfinity()
	default:
		return BoundZero(), BoundPositiveInfinity()
	}
}

// phpVarExportString formats s like PHP's var_export($s, true) for string values.
func phpVarExportString(s string) string {
	var b strings.Builder
	b.Grow(len(s) + 2)
	b.WriteByte('\'')
	for i := 0; i < len(s); i++ {
		switch s[i] {
		case '\\':
			b.WriteString(`\\`)
		case '\'':
			b.WriteString(`\'`)
		case 0:
			b.WriteString(`' . "\0" . '`)
		default:
			b.WriteByte(s[i])
		}
	}
	b.WriteByte('\'')
	return b.String()
}
