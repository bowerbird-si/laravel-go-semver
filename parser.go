// Ported from composer/semver 3.6.1 (https://github.com/composer/semver, MIT License).

package semver

import (
	"fmt"
	"math"
	"math/big"
	"regexp"
	"strconv"
	"strings"
)

// Stability constants returned by [ParseStability] and [NormalizeStability].
const (
	StabilityStable = "stable"
	StabilityRC     = "RC"
	StabilityBeta   = "beta"
	StabilityAlpha  = "alpha"
	StabilityDev    = "dev"
)

const (
	// `stable` keeps ASCII-only case folding: Go would otherwise also fold the long s, which
	// PHP's byte-wise pattern does not.
	modifierRegexPattern    = `[._-]?(?:((?-i:[sS])table|beta|b|RC|alpha|a|patch|pl|p)((?:[.-]?\d+)*)?)?([.-]?dev)?`
	stabilitiesRegexPattern = `(?-i:[sS])table|RC|beta|alpha|dev`
	versionRegexPattern     = `v?(\d+)(?:\.(\d+))?(?:\.(\d+))?(?:\.(\d+))?(?:` + modifierRegexPattern + `|\.([xX*][.-]?dev))(?:\+` + pcreNonSpace + `+)?`

	// PCRE's `\s` without the `u` flag also matches the vertical tab, which Go's `\s` does not,
	// so the PHP patterns spell the class out.
	pcreNonSpace = `[^\t\n\x0B\f\r ]`
	pcreSpace    = `[\t\n\x0B\f\r ]`
	pcreNonList  = `[^,\t\n\x0B\f\r `
)

var (
	// PCRE's `$` also holds in front of a final newline, which these two keep outside the match.
	reHashStrip           = regexp.MustCompile(`#.+(\n?)$`)
	reStabilityModifier   = regexp.MustCompile(`(?i)` + modifierRegexPattern + `(?:\+.*)?\n?$`)
	reAlias               = regexp.MustCompile(`^(` + pcreNonList + `]+) +as +(` + pcreNonList + `]+)$`)
	reStabilityFlag       = regexp.MustCompile(`(?i)@(?:` + stabilitiesRegexPattern + `)$`)
	reBuildMetadata       = regexp.MustCompile(`^(` + pcreNonList + `+]+)\+` + pcreNonSpace + `+$`)
	reClassicalVersion    = regexp.MustCompile(`(?i)^v?(\d{1,5})(\.\d+)?(\.\d+)?(\.\d+)?` + modifierRegexPattern + `$`)
	reDateTimeVersion     = regexp.MustCompile(`(?i)^v?(\d{4}(?:[.:-]?\d{2}){1,6}(?:[.:-]?\d{1,3}){0,2})` + modifierRegexPattern + `$`)
	reNonDigit            = regexp.MustCompile(`\D`)
	reDevBranchSuffix     = regexp.MustCompile(`(?i)(.*?)[.-]?dev$`)
	reNumericAliasPrefix  = regexp.MustCompile(`(?i)^((?:\d+\.)*\d+)(?:\.x)?-dev$`)
	reNumericBranch       = regexp.MustCompile(`(?i)^v?(\d+)(\.(?:\d+|[xX*]))?(\.(?:\d+|[xX*]))?(\.(?:\d+|[xX*]))?$`)
	reOrSplit             = regexp.MustCompile(pcreSpace + `*\|\|?` + pcreSpace + `*`)
	reConstraintStability = regexp.MustCompile(`(?i)^(` + pcreNonList + `]*?)@(` + stabilitiesRegexPattern + `)$`)
	reDevRef              = regexp.MustCompile(`(?i)^(dev-` + pcreNonList + `@]+?|` + pcreNonList + `@]+?\.x-dev)#.+$`)
	reWildcardAll         = regexp.MustCompile(`(?i)^(v)?[xX*](\.[xX*])*$`)
	reTildeRange          = regexp.MustCompile(`(?i)^~>?` + versionRegexPattern + `$`)
	reCaretRange          = regexp.MustCompile(`(?i)^\^` + versionRegexPattern + `($)`)
	reXRange              = regexp.MustCompile(`^v?(\d+)(?:\.(\d+))?(?:\.(\d+))?(?:\.[xX*])+$`)
	reHyphenRange         = regexp.MustCompile(`(?i)^(` + versionRegexPattern + `) +- +(` + versionRegexPattern + `)($)`)
	reBasicComparator     = regexp.MustCompile(`^(<>|!=|>=?|<=?|==?)?` + pcreSpace + `*(.*)`)
	reSimpleDevRecovery   = regexp.MustCompile(`^[0-9a-zA-Z\-./]+$`)
	reDashModifierEnd     = regexp.MustCompile(`(?i)-` + modifierRegexPattern + `$`)
)

// VersionParser normalizes Composer version strings and parses Composer
// version constraints. Its zero value is ready for concurrent use.
//
// PHP equivalent: Composer\Semver\VersionParser.
type VersionParser struct{}

// NewVersionParser returns a ready-to-use [*VersionParser].
func NewVersionParser() *VersionParser {
	return &VersionParser{}
}

var defaultParser VersionParser

// ParseStability returns the stability of a version string ("stable", "RC",
// "beta", "alpha", or "dev").
//
// PHP equivalent: VersionParser::parseStability($version).
func ParseStability(version string) string {
	version = reHashStrip.ReplaceAllString(version, "${1}")

	if strings.HasPrefix(version, "dev-") || strings.HasSuffix(version, "-dev") {
		return StabilityDev
	}

	match := reStabilityModifier.FindStringSubmatch(asciiLower(version))
	if len(match) > 3 && match[3] != "" {
		return StabilityDev
	}

	if len(match) > 1 && match[1] != "" {
		switch match[1] {
		case "beta", "b":
			return StabilityBeta
		case "alpha", "a":
			return StabilityAlpha
		case "rc":
			return StabilityRC
		}
	}

	return StabilityStable
}

// NormalizeStability normalizes a stability string to its canonical form
// ("stable", "RC", "beta", "alpha", or "dev"), returning [ErrInvalidStability]
// for unrecognized values.
//
// PHP equivalent: VersionParser::normalizeStability($stability).
func NormalizeStability(stability string) (string, error) {
	lower := asciiLower(stability)
	switch lower {
	case "stable", "beta", "alpha", "dev":
		return lower, nil
	case "rc":
		return StabilityRC, nil
	default:
		return "", newStabilityError(lower)
	}
}

// IsValid reports whether version can be normalized by [Normalize].
//
// PHP equivalent: VersionParser::isValid($version).
func IsValid(version string) bool {
	return defaultParser.IsValid(version)
}

// Normalize normalizes a version string into Composer's comparable four-part or
// date/branch form.
//
// PHP equivalent: VersionParser::normalize($version).
func Normalize(version string) (string, error) {
	return defaultParser.Normalize(version)
}

// NormalizeBranch normalizes a branch name to a comparable dev version string.
//
// PHP equivalent: VersionParser::normalizeBranch($name).
func NormalizeBranch(name string) string {
	return defaultParser.NormalizeBranch(name)
}

// NormalizeDefaultBranch maps "dev-master", "dev-default", and "dev-trunk" to
// "9999999-dev" and returns all other names unchanged.
//
// PHP equivalent: VersionParser::normalizeDefaultBranch($name).
func NormalizeDefaultBranch(name string) string {
	return defaultParser.NormalizeDefaultBranch(name)
}

// ParseNumericAliasPrefix extracts the numeric prefix (e.g. "2.1.") from a
// numeric dev branch alias (e.g. "2.1.x-dev").
//
// PHP equivalent: VersionParser::parseNumericAliasPrefix($branch).
func ParseNumericAliasPrefix(branch string) (string, bool) {
	return defaultParser.ParseNumericAliasPrefix(branch)
}

// ParseConstraints parses a Composer constraint expression into a
// [ConstraintInterface].
//
// PHP equivalent: VersionParser::parseConstraints($constraints).
func ParseConstraints(constraints string) (ConstraintInterface, error) {
	return defaultParser.ParseConstraints(constraints)
}

// IsValid reports whether version can be normalized without error.
//
// PHP equivalent: VersionParser::isValid($version).
func (p *VersionParser) IsValid(version string) bool {
	_, err := p.Normalize(version)
	return err == nil
}

// Normalize normalizes a version string to be able to perform comparisons on it.
//
// PHP equivalent: VersionParser::normalize($version).
func (p *VersionParser) Normalize(version string) (string, error) {
	return p.normalize(version, nil)
}

// NormalizeWithContext normalizes version using fullVersion as context for
// alias diagnostic error messages.
//
// PHP equivalent: VersionParser::normalize($version, $fullVersion).
func (p *VersionParser) NormalizeWithContext(version, fullVersion string) (string, error) {
	return p.normalize(version, &fullVersion)
}

func (p *VersionParser) normalize(version string, fullVersionPtr *string) (string, error) {
	version = phpTrim(version)
	origVersion := version
	fullVersion := version
	if fullVersionPtr != nil {
		fullVersion = *fullVersionPtr
	}

	// Strip off aliasing.
	if match := reAlias.FindStringSubmatch(version); match != nil {
		version = match[1]
	}

	// Strip off stability flag.
	if match := reStabilityFlag.FindString(version); match != "" {
		version = version[:len(version)-len(match)]
	}

	// Normalize master/trunk/default branches to dev-name for BC with 1.x.
	if version == "master" || version == "trunk" || version == "default" {
		version = "dev-" + version
	}

	// Branch-like requirement keeps its full name with lowercase dev- prefix.
	if len(version) >= 4 && strings.EqualFold(version[:4], "dev-") {
		return "dev-" + version[4:], nil
	}

	// PCRE's `$` also holds in front of the one final newline that only the stability strip can
	// leave behind after the trim. PHP keeps it in $version for its error messages, so it is only
	// left out of the patterns below.
	head := strings.TrimSuffix(version, "\n")

	// Strip off build metadata.
	if match := reBuildMetadata.FindStringSubmatch(head); match != nil {
		version = match[1]
		head = version
	}

	var matches []string
	var index int
	matched := false

	// Classical versioning.
	if m := reClassicalVersion.FindStringSubmatch(head); m != nil {
		p2, p3, p4 := ".0", ".0", ".0"
		if m[2] != "" {
			p2 = m[2]
		}
		if m[3] != "" {
			p3 = m[3]
		}
		if m[4] != "" {
			p4 = m[4]
		}
		version = m[1] + p2 + p3 + p4
		matches = m
		index = 5
		matched = true
	} else if m := reDateTimeVersion.FindStringSubmatch(head); m != nil {
		// Date(time) based versioning.
		version = reNonDigit.ReplaceAllString(m[1], ".")
		matches = m
		index = 2
		matched = true
	}

	if matched {
		if matches[index] != "" {
			if matches[index] == "stable" {
				return version, nil
			}
			numPart := ""
			if index+1 < len(matches) && matches[index+1] != "" {
				numPart = strings.TrimLeft(matches[index+1], ".-")
			}
			version += "-" + expandStability(matches[index]) + numPart
		}

		if index+2 < len(matches) && matches[index+2] != "" {
			version += "-dev"
		}

		return version, nil
	}

	// Match dev branches.
	if match := reDevBranchSuffix.FindStringSubmatch(head); match != nil {
		normalized := p.NormalizeBranch(match[1])
		if !strings.Contains(normalized, "dev-") {
			return normalized, nil
		}
	}

	extraMessage := ""
	if matchesBadAlias(fullVersion, version) {
		extraMessage = ` in "` + fullVersion + `", the alias must be an exact version`
	} else if matchesBadAliasee(fullVersion, version) {
		extraMessage = ` in "` + fullVersion + `", the alias source must be an exact version, if it is a branch name you should prefix it with dev-`
	}

	return "", newVersionError(`Invalid version string "` + origVersion + `"` + extraMessage)
}

// matchesBadAlias reports a match of `{ +as +<version>(?:@<stability>)?$}`: case-sensitive,
// and `$` also holds in front of a final newline.
func matchesBadAlias(fullVersion, version string) bool {
	return endsWithAlias(fullVersion, version) ||
		endsWithAlias(strings.TrimSuffix(fullVersion, "\n"), version)
}

func endsWithAlias(subject, version string) bool {
	trimmed := trimExactStabilitySuffix(subject)
	if !strings.HasSuffix(trimmed, version) {
		return false
	}
	prefix := trimmed[:len(trimmed)-len(version)]
	// Expect " +as +" at the end of prefix.
	i := len(prefix)
	for i > 0 && prefix[i-1] == ' ' {
		i--
	}
	if i == len(prefix) || i < 2 || prefix[i-2:i] != "as" {
		return false
	}
	i -= 2
	return i > 0 && prefix[i-1] == ' '
}

func matchesBadAliasee(fullVersion, version string) bool {
	if !strings.HasPrefix(fullVersion, version) {
		return false
	}
	rest := fullVersion[len(version):]
	// Optional case-sensitive @(stable|RC|beta|alpha|dev)
	for _, suf := range [...]string{"@stable", "@RC", "@beta", "@alpha", "@dev"} {
		if strings.HasPrefix(rest, suf) {
			rest = rest[len(suf):]
			break
		}
	}
	// Expect " +as +"
	i := 0
	for i < len(rest) && rest[i] == ' ' {
		i++
	}
	if i == 0 || !strings.HasPrefix(rest[i:], "as ") {
		return false
	}
	return true
}

func trimExactStabilitySuffix(s string) string {
	for _, suf := range [...]string{"@stable", "@RC", "@beta", "@alpha", "@dev"} {
		if strings.HasSuffix(s, suf) {
			return s[:len(s)-len(suf)]
		}
	}
	return s
}

// ParseNumericAliasPrefix extracts the numeric prefix from a numeric dev branch
// name (e.g. "2.1.x-dev" -> "2.1.", true; "dev-main" -> "", false).
//
// PHP equivalent: VersionParser::parseNumericAliasPrefix($branch).
func (p *VersionParser) ParseNumericAliasPrefix(branch string) (string, bool) {
	// PCRE's `$` also holds in front of a final newline.
	branch = strings.TrimSuffix(branch, "\n")
	if m := reNumericAliasPrefix.FindStringSubmatch(branch); m != nil {
		return m[1] + ".", true
	}
	return "", false
}

// NormalizeBranch normalizes a branch name into a comparable version string.
//
// PHP equivalent: VersionParser::normalizeBranch($name).
func (p *VersionParser) NormalizeBranch(name string) string {
	name = phpTrim(name)

	if m := reNumericBranch.FindStringSubmatch(name); m != nil {
		var b strings.Builder
		for i := 1; i < 5; i++ {
			if i < len(m) && m[i] != "" {
				part := strings.ReplaceAll(m[i], "*", "x")
				part = strings.ReplaceAll(part, "X", "x")
				b.WriteString(part)
			} else {
				b.WriteString(".x")
			}
		}
		return strings.ReplaceAll(b.String(), "x", "9999999") + "-dev"
	}

	return "dev-" + name
}

// NormalizeDefaultBranch maps "dev-master", "dev-default", and "dev-trunk" to
// "9999999-dev" and returns any other name unchanged.
//
// PHP equivalent: VersionParser::normalizeDefaultBranch($name).
func (p *VersionParser) NormalizeDefaultBranch(name string) string {
	if name == "dev-master" || name == "dev-default" || name == "dev-trunk" {
		return "9999999-dev"
	}
	return name
}

// ParseConstraints parses a Composer constraint expression (supporting ^, ~,
// wildcards, ranges, hyphen ranges, AND/OR combinations, stability flags, and
// dev branches) into a [ConstraintInterface].
//
// PHP equivalent: VersionParser::parseConstraints($constraints).
func (p *VersionParser) ParseConstraints(constraints string) (ConstraintInterface, error) {
	prettyConstraint := constraints

	orConstraints := reOrSplit.Split(phpTrim(constraints), -1)
	orGroups := make([]ConstraintInterface, 0, len(orConstraints))

	for _, orConstraint := range orConstraints {
		andConstraints := splitAndConstraints(orConstraint)
		var constraintObjects []ConstraintInterface

		if len(andConstraints) > 1 {
			constraintObjects = make([]ConstraintInterface, 0, len(andConstraints))
			for _, andConstraint := range andConstraints {
				parsed, err := p.parseConstraint(andConstraint)
				if err != nil {
					return nil, err
				}
				constraintObjects = append(constraintObjects, parsed...)
			}
		} else {
			parsed, err := p.parseConstraint(andConstraints[0])
			if err != nil {
				return nil, err
			}
			constraintObjects = parsed
		}

		var c ConstraintInterface
		if len(constraintObjects) == 1 {
			c = constraintObjects[0]
		} else {
			c = newMultiConstraintUnchecked(constraintObjects, true)
		}
		orGroups = append(orGroups, c)
	}

	parsedConstraint := CreateMultiConstraint(orGroups, false)
	parsedConstraint.SetPrettyString(prettyConstraint)
	return parsedConstraint, nil
}

// parseConstraint parses one AND group the way VersionParser::parseConstraint does in PHP.
func (p *VersionParser) parseConstraint(raw string) ([]ConstraintInterface, error) {
	// PCRE's `$` also matches in front of a final newline, and none of the anchored patterns
	// can consume one, so they are applied to the group without that newline. PHP keeps the
	// newline in `$constraint` for normalize, for the lower bound of `~` and `^`, and for its
	// messages, until one of the strips below replaces it.
	showsNewline := strings.HasSuffix(raw, "\n")
	constraint := strings.TrimSuffix(raw, "\n")
	shown := func(text string) string {
		if showsNewline {
			return text + "\n"
		}
		return text
	}

	// Strip off aliasing.
	if match := reAlias.FindStringSubmatch(constraint); match != nil {
		constraint = match[1]
		showsNewline = false
	}

	// Strip @stability flags and keep non-stable modifier for basic comparators.
	stabilityModifier := ""
	if match := reConstraintStability.FindStringSubmatch(constraint); match != nil {
		if match[1] != "" {
			constraint = match[1]
		} else {
			constraint = "*"
		}
		if match[2] != "stable" {
			stabilityModifier = match[2]
		}
		showsNewline = false
	}

	// Strip #refs on dev versions.
	if match := reDevRef.FindStringSubmatch(constraint); match != nil {
		constraint = match[1]
		showsNewline = false
	}

	// Wildcard-only constraints (*, v*, *.*, x.X.x.*).
	if match := reWildcardAll.FindStringSubmatch(constraint); match != nil {
		if match[1] != "" || match[2] != "" {
			return []ConstraintInterface{newConstraintOp(OpGE, zeroBoundVersion)}, nil
		}
		return []ConstraintInterface{NewMatchAllConstraint()}, nil
	}

	// Tilde range (~1.2, ~1.2.3, etc.).
	if matches := reTildeRange.FindStringSubmatch(constraint); matches != nil {
		if strings.HasPrefix(constraint, "~>") {
			return nil, newConstraintError(
				"Could not parse version constraint "+shown(constraint)+`: Invalid operator "~>", you probably meant to use the "~" operator`,
				nil,
			)
		}

		position := 1
		switch {
		case matches[4] != "":
			position = 4
		case matches[3] != "":
			position = 3
		case matches[2] != "":
			position = 2
		}

		if matches[8] != "" {
			position++
		}

		stabilitySuffix := ""
		if matches[5] == "" && matches[7] == "" && matches[8] == "" {
			stabilitySuffix = "-dev"
		}

		lowVersion, err := p.Normalize(shown(constraint[1:]) + stabilitySuffix)
		if err != nil {
			return nil, err
		}
		lowerBound := newConstraintOp(OpGE, lowVersion)

		highPosition := position - 1
		if highPosition < 1 {
			highPosition = 1
		}
		highBase, _ := manipulateVersionString(matches, highPosition, 1, "0")
		upperBound := newConstraintOp(OpLT, highBase+"-dev")

		return []ConstraintInterface{lowerBound, upperBound}, nil
	}

	// Caret range (^1.2.3, ^0.2.3, ^0.0.3, etc.).
	if matches := reCaretRange.FindStringSubmatch(constraint); matches != nil {
		position := 3
		if matches[1] != "0" || matches[2] == "" {
			position = 1
		} else if matches[2] != "0" || matches[3] == "" {
			position = 2
		}

		stabilitySuffix := ""
		if matches[5] == "" && matches[7] == "" && matches[8] == "" {
			stabilitySuffix = "-dev"
		}

		lowVersion, err := p.Normalize(shown(constraint[1:]) + stabilitySuffix)
		if err != nil {
			return nil, err
		}
		lowerBound := newConstraintOp(OpGE, lowVersion)

		highBase, _ := manipulateVersionString(matches, position, 1, "0")
		upperBound := newConstraintOp(OpLT, highBase+"-dev")

		return []ConstraintInterface{lowerBound, upperBound}, nil
	}

	// X range (1.*, 2.0.*, 0.x, etc.).
	if matches := reXRange.FindStringSubmatch(constraint); matches != nil {
		position := 1
		if matches[3] != "" {
			position = 3
		} else if matches[2] != "" {
			position = 2
		}

		lowBase, _ := manipulateVersionString(matches, position, 0, "0")
		highBase, _ := manipulateVersionString(matches, position, 1, "0")
		lowVersion := lowBase + "-dev"
		highVersion := highBase + "-dev"

		if lowVersion == zeroBoundVersion {
			return []ConstraintInterface{newConstraintOp(OpLT, highVersion)}, nil
		}

		return []ConstraintInterface{
			newConstraintOp(OpGE, lowVersion),
			newConstraintOp(OpLT, highVersion),
		}, nil
	}

	// Hyphen range (1.0 - 2.0, 1.2-beta - 2.3.1, etc.).
	if matches := reHyphenRange.FindStringSubmatch(constraint); matches != nil {
		fromStr := matches[1]
		toStr := matches[10]

		lowStabilitySuffix := ""
		if matches[6] == "" && matches[8] == "" && matches[9] == "" {
			lowStabilitySuffix = "-dev"
		}

		lowVersion, err := p.Normalize(fromStr)
		if err != nil {
			return nil, err
		}
		lowerBound := newConstraintOp(OpGE, lowVersion+lowStabilitySuffix)

		var upperBound *Constraint
		if (matches[12] != "" && matches[13] != "") || matches[15] != "" || matches[17] != "" || matches[18] != "" {
			highVersion, err := p.Normalize(toStr)
			if err != nil {
				return nil, err
			}
			upperBound = newConstraintOp(OpLE, highVersion)
		} else {
			if _, err := p.Normalize(toStr); err != nil {
				return nil, err
			}
			highMatch := []string{"", matches[11], matches[12], matches[13], matches[14]}
			highPos := 2
			if matches[12] == "" {
				highPos = 1
			}
			highBase, _ := manipulateVersionString(highMatch, highPos, 1, "0")
			upperBound = newConstraintOp(OpLT, highBase+"-dev")
		}

		return []ConstraintInterface{lowerBound, upperBound}, nil
	}

	// Basic comparators (<, <=, >, >=, ==, =, !=, <>, or bare version). The pattern has no `$`
	// and `.*` stops at the first newline, so it always matches and the rest of a multi-line
	// group is ignored.
	working := constraint
	if showsNewline {
		working = constraint + "\n"
	}
	matches := reBasicComparator.FindStringSubmatch(working) // never nil: every part is optional
	var lastErr error
	version, err := p.Normalize(matches[2])
	if err != nil {
		if strings.HasSuffix(matches[2], "-dev") && reSimpleDevRecovery.MatchString(matches[2]) {
			version, err = p.Normalize("dev-" + matches[2][:len(matches[2])-4])
		}
	}
	if err == nil {
		op := matches[1]
		if op == "" {
			op = StrOpEQAlt
		}

		if op != StrOpEQ && op != StrOpEQAlt && stabilityModifier != "" && ParseStability(version) == StabilityStable {
			version += "-" + stabilityModifier
		} else if op == StrOpLT || op == StrOpGE {
			if !reDashModifierEnd.MatchString(matches[2]) && !strings.HasPrefix(matches[2], "dev-") {
				version += "-dev"
			}
		}

		c, cErr := NewConstraint(op, version)
		if cErr == nil {
			return []ConstraintInterface{c}, nil
		}
		lastErr = cErr
	} else {
		lastErr = err
	}

	msg := "Could not parse version constraint " + shown(constraint)
	if lastErr != nil {
		msg += ": " + lastErr.Error()
	}
	return nil, newConstraintError(msg, lastErr)
}

// splitAndConstraints matches PHP's:
//
//	preg_split('{(?<!^|as|[=>< ,]) *(?<!-)[, ](?!-) *(?!,|as|$)}', $orConstraint)
func splitAndConstraints(s string) []string {
	n := len(s)
	var parts []string
	start := 0
	pos := 0

	for pos < n {
		// Lookbehind (?<!^|as|[=>< ,]) at pos.
		if !andSplitLookbehindOK(s, pos) {
			pos++
			continue
		}

		// Find contiguous leading spaces for the first " *".
		maxLead := pos
		for maxLead < n && s[maxLead] == ' ' {
			maxLead++
		}

		// Try delimiter position j from maxLead down to pos (greedy first " *").
		matched := false
		matchEnd := 0
		for j := maxLead; j >= pos; j-- {
			if j >= n || (s[j] != ',' && s[j] != ' ') {
				continue
			}
			// (?<!-)[, ](?!-)
			if (j > 0 && s[j-1] == '-') || (j+1 < n && s[j+1] == '-') {
				continue
			}

			// Find contiguous trailing spaces for the second " *".
			maxTrail := j + 1
			for maxTrail < n && s[maxTrail] == ' ' {
				maxTrail++
			}

			// Try end position k from maxTrail down to j+1 (greedy second " *").
			for k := maxTrail; k >= j+1; k-- {
				if andSplitLookaheadOK(s, k) {
					matched = true
					matchEnd = k
					break
				}
			}
			if matched {
				break
			}
		}

		if matched {
			parts = append(parts, s[start:pos])
			start = matchEnd
			pos = matchEnd
		} else {
			pos++
		}
	}

	parts = append(parts, s[start:])
	return parts
}

func andSplitLookbehindOK(s string, pos int) bool {
	if pos == 0 {
		return false
	}
	switch s[pos-1] {
	case '=', '>', '<', ' ', ',':
		return false
	}
	if pos >= 2 && s[pos-2] == 'a' && s[pos-1] == 's' {
		return false
	}
	return true
}

func andSplitLookaheadOK(s string, k int) bool {
	n := len(s)
	// `(?!,|as|$)`, where `$` also holds in front of a final newline.
	if k >= n || (k+1 == n && s[k] == '\n') {
		return false
	}
	if s[k] == ',' {
		return false
	}
	if k+2 <= n && s[k] == 'a' && s[k+1] == 's' {
		return false
	}
	return true
}

// manipulateVersionString pads or increments one segment of a 4-part version.
// Returns ("", false) on negative carry underflow at position 1.
func manipulateVersionString(matches []string, position int, increment int, pad string) (string, bool) {
	parts := [5]string{}
	for i := 1; i <= 4; i++ {
		if i < len(matches) {
			parts[i] = matches[i]
		}
	}

	for i := 4; i > 0; i-- {
		if i > position {
			parts[i] = pad
		} else if i == position && increment != 0 {
			sum, exact := phpIncrement(parts[i], increment)
			if exact && strings.HasPrefix(sum, "-") {
				// Carry a decrement that went below zero, as PHP does for integers.
				parts[i] = pad
				position--

				if i == 1 {
					return "", false
				}
			} else {
				parts[i] = sum
			}
		}
	}

	return fmt.Sprintf("%s.%s.%s.%s", parts[1], parts[2], parts[3], parts[4]), true
}

// phpIncrement adds increment to a group of digits the way PHP's `+=` does on a numeric
// string: the sum is exact while it fits in a 64-bit integer, and beyond that it is a float,
// which PHP prints with 14 significant digits. The second result reports the integer case.
func phpIncrement(digits string, increment int) (string, bool) {
	significant := strings.TrimLeft(digits, "0")
	if significant == "" {
		significant = "0"
	}
	if value, ok := new(big.Int).SetString(significant, 10); ok {
		value.Add(value, big.NewInt(int64(increment)))
		if value.BitLen() <= 63 {
			return value.String(), true
		}
	}

	sum, _ := strconv.ParseFloat(digits, 64)
	if math.IsInf(sum, 0) {
		return "INF", false
	}
	sum += float64(increment)
	if math.IsInf(sum, 1) {
		return "INF", false
	}
	// Like `%.14G`: 14 significant digits with trailing zeros dropped and an exponent of at
	// least two digits. PHP then adds `.0` when the result has no decimal point.
	mantissa, exponent, found := strings.Cut(strconv.FormatFloat(sum, 'e', 13, 64), "e")
	if !found {
		return mantissa, false
	}
	mantissa = strings.TrimRight(mantissa, "0")
	mantissa = strings.TrimSuffix(mantissa, ".")
	exp, err := strconv.Atoi(exponent)
	if err != nil {
		return mantissa, false
	}
	if !strings.Contains(mantissa, ".") {
		mantissa += ".0"
	}
	return fmt.Sprintf("%sE%+03d", mantissa, exp), false
}

func expandStability(stability string) string {
	lower := strings.ToLower(stability)
	switch lower {
	case "a":
		return StabilityAlpha
	case "b":
		return StabilityBeta
	case "p", "pl":
		return "patch"
	case "rc":
		return StabilityRC
	default:
		return lower
	}
}

// phpTrim matches PHP's trim() default character mask: " \t\n\r\0\x0B".
func phpTrim(s string) string {
	return strings.Trim(s, " \t\n\r\x00\x0b")
}

// asciiLower lowercases ASCII letters only, like PHP's byte-wise strtolower.
func asciiLower(s string) string {
	hasUpper := false
	for i := range len(s) {
		if s[i] >= 'A' && s[i] <= 'Z' {
			hasUpper = true
			break
		}
	}
	if !hasUpper {
		return s
	}
	b := []byte(s)
	for i, c := range b {
		if c >= 'A' && c <= 'Z' {
			b[i] = c + ('a' - 'A')
		}
	}
	return string(b)
}
