package semver_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"testing"

	semver "github.com/bowerbird-si/laravel-go-semver"
)

type fixtureFile struct {
	Group string        `json:"group"`
	Cases []fixtureCase `json:"cases"`
}

type fixtureCase struct {
	ID   string          `json:"id"`
	Fn   string          `json:"fn"`
	Args json.RawMessage `json:"args"`
	Out  fixtureOut      `json:"out"`
}

type fixtureOut struct {
	OK  json.RawMessage `json:"ok"`
	Err *fixtureErr     `json:"err"`
}

type fixtureErr struct {
	Class   string `json:"class"`
	Message string `json:"message"`
}

type boundJSON struct {
	Version   string `json:"version"`
	Inclusive bool   `json:"inclusive"`
}

type constraintSpec struct {
	Kind        string           `json:"kind"`
	Op          string           `json:"op"`
	Version     string           `json:"version"`
	Expr        string           `json:"expr"`
	Conjunctive bool             `json:"conjunctive"`
	Constraints []constraintSpec `json:"constraints"`
	Pretty      *string          `json:"pretty"`
}

func loadFixtureFile(t *testing.T, name string) fixtureFile {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("testdata", "conformance", name))
	if err != nil {
		t.Fatalf("read fixture %s: %v", name, err)
	}
	var f fixtureFile
	if err := json.Unmarshal(data, &f); err != nil {
		t.Fatalf("parse fixture %s: %v", name, err)
	}
	return f
}

func buildConstraintSpec(t *testing.T, spec constraintSpec) semver.ConstraintInterface {
	t.Helper()
	var c semver.ConstraintInterface
	switch spec.Kind {
	case "single":
		var err error
		c, err = semver.NewConstraint(spec.Op, spec.Version)
		if err != nil {
			t.Fatalf("build single constraint (%q, %q): %v", spec.Op, spec.Version, err)
		}
	case "parsed":
		var err error
		c, err = semver.ParseConstraints(spec.Expr)
		if err != nil {
			t.Fatalf("build parsed constraint %q: %v", spec.Expr, err)
		}
	case "match_all":
		c = semver.NewMatchAllConstraint()
	case "match_none":
		c = semver.NewMatchNoneConstraint()
	case "multi":
		children := make([]semver.ConstraintInterface, len(spec.Constraints))
		for i, ch := range spec.Constraints {
			children[i] = buildConstraintSpec(t, ch)
		}
		var err error
		c, err = semver.NewMultiConstraint(children, spec.Conjunctive)
		if err != nil {
			t.Fatalf("build multi constraint: %v", err)
		}
	default:
		t.Fatalf("unknown constraint spec kind %q", spec.Kind)
	}
	if spec.Pretty != nil {
		c.SetPrettyString(*spec.Pretty)
	}
	return c
}

func constraintKindName(c semver.ConstraintInterface) string {
	switch c.(type) {
	case *semver.Constraint:
		return "constraint"
	case *semver.MultiConstraint:
		return "multi"
	case *semver.MatchAllConstraint:
		return "match_all"
	case *semver.MatchNoneConstraint:
		return "match_none"
	default:
		return "unknown"
	}
}

func checkBoundJSON(t *testing.T, label string, got semver.Bound, want boundJSON) {
	t.Helper()
	if got.Version() != want.Version || got.IsInclusive() != want.Inclusive {
		t.Errorf("%s = {%q, %v}, want {%q, %v}", label, got.Version(), got.IsInclusive(), want.Version, want.Inclusive)
	}
}

func assertFixtureErr(t *testing.T, id string, err error, want *fixtureErr) {
	t.Helper()
	if err == nil {
		t.Fatalf("%s: expected error %q, got nil", id, want.Message)
	}
	if err.Error() != want.Message {
		t.Errorf("%s: error message = %q, want %q", id, err.Error(), want.Message)
	}
}

func TestConformanceVersionParser(t *testing.T) {
	f := loadFixtureFile(t, "version_parser.json")
	parser := semver.NewVersionParser()

	for _, tc := range f.Cases {
		t.Run(tc.ID, func(t *testing.T) {
			switch tc.Fn {
			case "version_parser.parse_stability":
				var args struct {
					Version string `json:"version"`
				}
				if err := json.Unmarshal(tc.Args, &args); err != nil {
					t.Fatal(err)
				}
				var want string
				if err := json.Unmarshal(tc.Out.OK, &want); err != nil {
					t.Fatal(err)
				}
				if got := semver.ParseStability(args.Version); got != want {
					t.Errorf("ParseStability(%q) = %q, want %q", args.Version, got, want)
				}

			case "version_parser.normalize_stability":
				var args struct {
					Stability string `json:"stability"`
				}
				if err := json.Unmarshal(tc.Args, &args); err != nil {
					t.Fatal(err)
				}
				got, err := semver.NormalizeStability(args.Stability)
				if tc.Out.Err != nil {
					assertFixtureErr(t, tc.ID, err, tc.Out.Err)
					return
				}
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
				var want string
				if err := json.Unmarshal(tc.Out.OK, &want); err != nil {
					t.Fatal(err)
				}
				if got != want {
					t.Errorf("NormalizeStability(%q) = %q, want %q", args.Stability, got, want)
				}

			case "version_parser.is_valid":
				var args struct {
					Version string `json:"version"`
				}
				if err := json.Unmarshal(tc.Args, &args); err != nil {
					t.Fatal(err)
				}
				var want bool
				if err := json.Unmarshal(tc.Out.OK, &want); err != nil {
					t.Fatal(err)
				}
				if got := parser.IsValid(args.Version); got != want {
					t.Errorf("IsValid(%q) = %v, want %v", args.Version, got, want)
				}

			case "version_parser.normalize":
				var args struct {
					Version     string  `json:"version"`
					FullVersion *string `json:"full_version"`
				}
				if err := json.Unmarshal(tc.Args, &args); err != nil {
					t.Fatal(err)
				}
				var (
					got string
					err error
				)
				if args.FullVersion != nil {
					got, err = parser.NormalizeWithContext(args.Version, *args.FullVersion)
				} else {
					got, err = parser.Normalize(args.Version)
				}
				if tc.Out.Err != nil {
					assertFixtureErr(t, tc.ID, err, tc.Out.Err)
					return
				}
				if err != nil {
					t.Fatalf("Normalize(%q) unexpected error: %v", args.Version, err)
				}
				var want string
				if err := json.Unmarshal(tc.Out.OK, &want); err != nil {
					t.Fatal(err)
				}
				if got != want {
					t.Errorf("Normalize(%q) = %q, want %q", args.Version, got, want)
				}

			case "version_parser.normalize_branch":
				var args struct {
					Name string `json:"name"`
				}
				if err := json.Unmarshal(tc.Args, &args); err != nil {
					t.Fatal(err)
				}
				var want string
				if err := json.Unmarshal(tc.Out.OK, &want); err != nil {
					t.Fatal(err)
				}
				if got := parser.NormalizeBranch(args.Name); got != want {
					t.Errorf("NormalizeBranch(%q) = %q, want %q", args.Name, got, want)
				}

			case "version_parser.normalize_default_branch":
				var args struct {
					Name string `json:"name"`
				}
				if err := json.Unmarshal(tc.Args, &args); err != nil {
					t.Fatal(err)
				}
				var want string
				if err := json.Unmarshal(tc.Out.OK, &want); err != nil {
					t.Fatal(err)
				}
				if got := parser.NormalizeDefaultBranch(args.Name); got != want {
					t.Errorf("NormalizeDefaultBranch(%q) = %q, want %q", args.Name, got, want)
				}

			case "version_parser.parse_numeric_alias_prefix":
				var args struct {
					Branch string `json:"branch"`
				}
				if err := json.Unmarshal(tc.Args, &args); err != nil {
					t.Fatal(err)
				}
				var want *string
				if err := json.Unmarshal(tc.Out.OK, &want); err != nil {
					t.Fatal(err)
				}
				got, ok := parser.ParseNumericAliasPrefix(args.Branch)
				if want == nil {
					if ok {
						t.Errorf("ParseNumericAliasPrefix(%q) = (%q, true), want (\"\", false)", args.Branch, got)
					}
				} else if !ok || got != *want {
					t.Errorf("ParseNumericAliasPrefix(%q) = (%q, %v), want (%q, true)", args.Branch, got, ok, *want)
				}

			case "version_parser.parse_constraints":
				var args struct {
					Constraints string `json:"constraints"`
				}
				if err := json.Unmarshal(tc.Args, &args); err != nil {
					t.Fatal(err)
				}
				c, err := parser.ParseConstraints(args.Constraints)
				if tc.Out.Err != nil {
					assertFixtureErr(t, tc.ID, err, tc.Out.Err)
					return
				}
				if err != nil {
					t.Fatalf("ParseConstraints(%q) unexpected error: %v", args.Constraints, err)
				}
				var want struct {
					Kind       string    `json:"kind"`
					String     string    `json:"string"`
					Pretty     string    `json:"pretty"`
					LowerBound boundJSON `json:"lower_bound"`
					UpperBound boundJSON `json:"upper_bound"`
				}
				if err := json.Unmarshal(tc.Out.OK, &want); err != nil {
					t.Fatal(err)
				}
				if got := constraintKindName(c); got != want.Kind {
					t.Errorf("kind = %q, want %q", got, want.Kind)
				}
				if got := c.String(); got != want.String {
					t.Errorf("String() = %q, want %q", got, want.String)
				}
				if got := c.PrettyString(); got != want.Pretty {
					t.Errorf("PrettyString() = %q, want %q", got, want.Pretty)
				}
				checkBoundJSON(t, "LowerBound", c.LowerBound(), want.LowerBound)
				checkBoundJSON(t, "UpperBound", c.UpperBound(), want.UpperBound)

			default:
				t.Fatalf("unhandled fixture fn %q", tc.Fn)
			}
		})
	}
}

func TestConformanceComparator(t *testing.T) {
	f := loadFixtureFile(t, "comparator.json")

	for _, tc := range f.Cases {
		t.Run(tc.ID, func(t *testing.T) {
			var args struct {
				Version1 string `json:"version1"`
				Operator string `json:"operator"`
				Version2 string `json:"version2"`
			}
			if err := json.Unmarshal(tc.Args, &args); err != nil {
				t.Fatal(err)
			}

			var (
				got bool
				err error
			)
			switch tc.Fn {
			case "comparator.greater_than":
				got = semver.GreaterThan(args.Version1, args.Version2)
			case "comparator.greater_than_or_equal_to":
				got = semver.GreaterThanOrEqualTo(args.Version1, args.Version2)
			case "comparator.less_than":
				got = semver.LessThan(args.Version1, args.Version2)
			case "comparator.less_than_or_equal_to":
				got = semver.LessThanOrEqualTo(args.Version1, args.Version2)
			case "comparator.equal_to":
				got = semver.EqualTo(args.Version1, args.Version2)
			case "comparator.not_equal_to":
				got = semver.NotEqualTo(args.Version1, args.Version2)
			case "comparator.compare":
				got, err = semver.Compare(args.Version1, args.Operator, args.Version2)
			default:
				t.Fatalf("unhandled fixture fn %q", tc.Fn)
			}

			if tc.Out.Err != nil {
				assertFixtureErr(t, tc.ID, err, tc.Out.Err)
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			var want bool
			if err := json.Unmarshal(tc.Out.OK, &want); err != nil {
				t.Fatal(err)
			}
			if got != want {
				t.Errorf("%s(%q, %q, %q) = %v, want %v", tc.Fn, args.Version1, args.Operator, args.Version2, got, want)
			}
		})
	}
}

func TestConformanceSemver(t *testing.T) {
	f := loadFixtureFile(t, "semver.json")

	for _, tc := range f.Cases {
		t.Run(tc.ID, func(t *testing.T) {
			switch tc.Fn {
			case "semver.satisfies":
				var args struct {
					Version     string `json:"version"`
					Constraints string `json:"constraints"`
				}
				if err := json.Unmarshal(tc.Args, &args); err != nil {
					t.Fatal(err)
				}
				got, err := semver.Satisfies(args.Version, args.Constraints)
				if tc.Out.Err != nil {
					assertFixtureErr(t, tc.ID, err, tc.Out.Err)
					return
				}
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
				var want bool
				if err := json.Unmarshal(tc.Out.OK, &want); err != nil {
					t.Fatal(err)
				}
				if got != want {
					t.Errorf("Satisfies(%q, %q) = %v, want %v", args.Version, args.Constraints, got, want)
				}

			case "semver.satisfied_by":
				var args struct {
					Versions    []string `json:"versions"`
					Constraints string   `json:"constraints"`
				}
				if err := json.Unmarshal(tc.Args, &args); err != nil {
					t.Fatal(err)
				}
				got, err := semver.SatisfiedBy(args.Versions, args.Constraints)
				if tc.Out.Err != nil {
					assertFixtureErr(t, tc.ID, err, tc.Out.Err)
					return
				}
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
				var want []string
				if err := json.Unmarshal(tc.Out.OK, &want); err != nil {
					t.Fatal(err)
				}
				if !slices.Equal(got, want) {
					t.Errorf("SatisfiedBy = %v, want %v", got, want)
				}

			case "semver.sort", "semver.rsort":
				var args struct {
					Versions []string `json:"versions"`
				}
				if err := json.Unmarshal(tc.Args, &args); err != nil {
					t.Fatal(err)
				}
				var (
					got []string
					err error
				)
				if tc.Fn == "semver.sort" {
					got, err = semver.Sort(args.Versions)
				} else {
					got, err = semver.Rsort(args.Versions)
				}
				if tc.Out.Err != nil {
					assertFixtureErr(t, tc.ID, err, tc.Out.Err)
					return
				}
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
				var want []string
				if err := json.Unmarshal(tc.Out.OK, &want); err != nil {
					t.Fatal(err)
				}
				if !slices.Equal(got, want) {
					t.Errorf("%s = %v, want %v", tc.Fn, got, want)
				}

			default:
				t.Fatalf("unhandled fixture fn %q", tc.Fn)
			}
		})
	}
}

func TestConformanceConstraints(t *testing.T) {
	f := loadFixtureFile(t, "constraints.json")

	for _, tc := range f.Cases {
		t.Run(tc.ID, func(t *testing.T) {
			switch tc.Fn {
			case "constraint.new":
				var args struct {
					Operator string  `json:"operator"`
					Version  string  `json:"version"`
					Pretty   *string `json:"pretty"`
				}
				if err := json.Unmarshal(tc.Args, &args); err != nil {
					t.Fatal(err)
				}
				c, err := semver.NewConstraint(args.Operator, args.Version)
				if tc.Out.Err != nil {
					assertFixtureErr(t, tc.ID, err, tc.Out.Err)
					return
				}
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
				if args.Pretty != nil {
					c.SetPrettyString(*args.Pretty)
				}
				var want struct {
					Operator   string    `json:"operator"`
					Version    string    `json:"version"`
					String     string    `json:"string"`
					Pretty     string    `json:"pretty"`
					LowerBound boundJSON `json:"lower_bound"`
					UpperBound boundJSON `json:"upper_bound"`
				}
				if err := json.Unmarshal(tc.Out.OK, &want); err != nil {
					t.Fatal(err)
				}
				if c.Operator() != want.Operator || c.Version() != want.Version || c.String() != want.String || c.PrettyString() != want.Pretty {
					t.Errorf("got (%q, %q, %q, %q), want (%q, %q, %q, %q)",
						c.Operator(), c.Version(), c.String(), c.PrettyString(),
						want.Operator, want.Version, want.String, want.Pretty)
				}
				checkBoundJSON(t, "LowerBound", c.LowerBound(), want.LowerBound)
				checkBoundJSON(t, "UpperBound", c.UpperBound(), want.UpperBound)

			case "constraint.match_specific":
				var args struct {
					AOp             string `json:"a_op"`
					AVer            string `json:"a_ver"`
					BOp             string `json:"b_op"`
					BVer            string `json:"b_ver"`
					CompareBranches bool   `json:"compare_branches"`
				}
				if err := json.Unmarshal(tc.Args, &args); err != nil {
					t.Fatal(err)
				}
				a, err := semver.NewConstraint(args.AOp, args.AVer)
				if err != nil {
					t.Fatal(err)
				}
				b, err := semver.NewConstraint(args.BOp, args.BVer)
				if err != nil {
					t.Fatal(err)
				}
				var want bool
				if err := json.Unmarshal(tc.Out.OK, &want); err != nil {
					t.Fatal(err)
				}
				if got := a.MatchSpecific(b, args.CompareBranches); got != want {
					t.Errorf("MatchSpecific = %v, want %v", got, want)
				}

			case "constraint.version_compare":
				var args struct {
					A               string `json:"a"`
					B               string `json:"b"`
					Operator        string `json:"operator"`
					CompareBranches bool   `json:"compare_branches"`
				}
				if err := json.Unmarshal(tc.Args, &args); err != nil {
					t.Fatal(err)
				}
				got, err := semver.VersionCompareOp(args.A, args.B, args.Operator, args.CompareBranches)
				if tc.Out.Err != nil {
					assertFixtureErr(t, tc.ID, err, tc.Out.Err)
					return
				}
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
				var want bool
				if err := json.Unmarshal(tc.Out.OK, &want); err != nil {
					t.Fatal(err)
				}
				if got != want {
					t.Errorf("VersionCompareOp(%q, %q, %q, %v) = %v, want %v", args.A, args.B, args.Operator, args.CompareBranches, got, want)
				}

			case "constraint.matches":
				var args struct {
					A constraintSpec `json:"a"`
					B constraintSpec `json:"b"`
				}
				if err := json.Unmarshal(tc.Args, &args); err != nil {
					t.Fatal(err)
				}
				a := buildConstraintSpec(t, args.A)
				b := buildConstraintSpec(t, args.B)
				var want bool
				if err := json.Unmarshal(tc.Out.OK, &want); err != nil {
					t.Fatal(err)
				}
				if got := a.Matches(b); got != want {
					t.Errorf("(%s).Matches(%s) = %v, want %v", a, b, got, want)
				}

			case "multi_constraint.new":
				var args struct {
					Constraints []constraintSpec `json:"constraints"`
					Conjunctive bool             `json:"conjunctive"`
					Pretty      *string          `json:"pretty"`
				}
				if err := json.Unmarshal(tc.Args, &args); err != nil {
					t.Fatal(err)
				}
				children := make([]semver.ConstraintInterface, len(args.Constraints))
				for i, ch := range args.Constraints {
					children[i] = buildConstraintSpec(t, ch)
				}
				mc, err := semver.NewMultiConstraint(children, args.Conjunctive)
				if tc.Out.Err != nil {
					assertFixtureErr(t, tc.ID, err, tc.Out.Err)
					return
				}
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
				if args.Pretty != nil {
					mc.SetPrettyString(*args.Pretty)
				}
				var want struct {
					String      string    `json:"string"`
					Pretty      string    `json:"pretty"`
					Conjunctive bool      `json:"conjunctive"`
					Disjunctive bool      `json:"disjunctive"`
					LowerBound  boundJSON `json:"lower_bound"`
					UpperBound  boundJSON `json:"upper_bound"`
				}
				if err := json.Unmarshal(tc.Out.OK, &want); err != nil {
					t.Fatal(err)
				}
				if mc.String() != want.String || mc.PrettyString() != want.Pretty || mc.IsConjunctive() != want.Conjunctive || mc.IsDisjunctive() != want.Disjunctive {
					t.Errorf("MultiConstraint mismatch: got (%q, %q, conj=%v, disj=%v)", mc.String(), mc.PrettyString(), mc.IsConjunctive(), mc.IsDisjunctive())
				}
				checkBoundJSON(t, "LowerBound", mc.LowerBound(), want.LowerBound)
				checkBoundJSON(t, "UpperBound", mc.UpperBound(), want.UpperBound)

			case "multi_constraint.create":
				var args struct {
					Constraints []constraintSpec `json:"constraints"`
					Conjunctive bool             `json:"conjunctive"`
				}
				if err := json.Unmarshal(tc.Args, &args); err != nil {
					t.Fatal(err)
				}
				children := make([]semver.ConstraintInterface, len(args.Constraints))
				for i, ch := range args.Constraints {
					children[i] = buildConstraintSpec(t, ch)
				}
				c := semver.CreateMultiConstraint(children, args.Conjunctive)
				var want struct {
					Kind       string    `json:"kind"`
					String     string    `json:"string"`
					LowerBound boundJSON `json:"lower_bound"`
					UpperBound boundJSON `json:"upper_bound"`
				}
				if err := json.Unmarshal(tc.Out.OK, &want); err != nil {
					t.Fatal(err)
				}
				if constraintKindName(c) != want.Kind || c.String() != want.String {
					t.Errorf("CreateMultiConstraint = (%q, %q), want (%q, %q)", constraintKindName(c), c.String(), want.Kind, want.String)
				}
				checkBoundJSON(t, "LowerBound", c.LowerBound(), want.LowerBound)
				checkBoundJSON(t, "UpperBound", c.UpperBound(), want.UpperBound)

			case "bound.info":
				var args boundJSON
				if err := json.Unmarshal(tc.Args, &args); err != nil {
					t.Fatal(err)
				}
				b := semver.NewBound(args.Version, args.Inclusive)
				var want struct {
					String             string `json:"string"`
					IsZero             bool   `json:"is_zero"`
					IsPositiveInfinity bool   `json:"is_positive_infinity"`
				}
				if err := json.Unmarshal(tc.Out.OK, &want); err != nil {
					t.Fatal(err)
				}
				if b.String() != want.String || b.IsZero() != want.IsZero || b.IsPositiveInfinity() != want.IsPositiveInfinity {
					t.Errorf("Bound = (%q, zero=%v, inf=%v), want (%q, zero=%v, inf=%v)",
						b.String(), b.IsZero(), b.IsPositiveInfinity(),
						want.String, want.IsZero, want.IsPositiveInfinity)
				}

			case "bound.compare_to":
				var args struct {
					A        boundJSON `json:"a"`
					B        boundJSON `json:"b"`
					Operator string    `json:"operator"`
				}
				if err := json.Unmarshal(tc.Args, &args); err != nil {
					t.Fatal(err)
				}
				ba := semver.NewBound(args.A.Version, args.A.Inclusive)
				bb := semver.NewBound(args.B.Version, args.B.Inclusive)
				got, err := ba.CompareTo(bb, args.Operator)
				if tc.Out.Err != nil {
					assertFixtureErr(t, tc.ID, err, tc.Out.Err)
					return
				}
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
				var want bool
				if err := json.Unmarshal(tc.Out.OK, &want); err != nil {
					t.Fatal(err)
				}
				if got != want {
					t.Errorf("(%s).CompareTo(%s, %q) = %v, want %v", ba, bb, args.Operator, got, want)
				}

			case "compiling_matcher.match":
				var args struct {
					Constraint constraintSpec `json:"constraint"`
					Operator   string         `json:"operator"`
					Version    string         `json:"version"`
				}
				if err := json.Unmarshal(tc.Args, &args); err != nil {
					t.Fatal(err)
				}
				c := buildConstraintSpec(t, args.Constraint)
				op, err := semver.ParseOperator(args.Operator)
				if err != nil {
					t.Fatal(err)
				}
				got, err := semver.MatchCompiled(c, op, args.Version)
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
				var want bool
				if err := json.Unmarshal(tc.Out.OK, &want); err != nil {
					t.Fatal(err)
				}
				if got != want {
					t.Errorf("MatchCompiled(%s, %q, %q) = %v, want %v", c, args.Operator, args.Version, got, want)
				}

			case "constraint.compile":
				var args struct {
					Constraint constraintSpec `json:"constraint"`
					Operator   string         `json:"operator"`
				}
				if err := json.Unmarshal(tc.Args, &args); err != nil {
					t.Fatal(err)
				}
				c := buildConstraintSpec(t, args.Constraint)
				op, err := semver.ParseOperator(args.Operator)
				if err != nil {
					t.Fatal(err)
				}
				var want string
				if err := json.Unmarshal(tc.Out.OK, &want); err != nil {
					t.Fatal(err)
				}
				if got := c.Compile(op); got != want {
					t.Errorf("(%s).Compile(%q) = %q, want %q", c, args.Operator, got, want)
				}

			default:
				t.Fatalf("unhandled fixture fn %q", tc.Fn)
			}
		})
	}
}

func TestConformanceIntervals(t *testing.T) {
	f := loadFixtureFile(t, "intervals.json")
	semver.ClearIntervalsCache()

	for _, tc := range f.Cases {
		t.Run(tc.ID, func(t *testing.T) {
			switch tc.Fn {
			case "intervals.get":
				var args struct {
					Constraint constraintSpec `json:"constraint"`
				}
				if err := json.Unmarshal(tc.Args, &args); err != nil {
					t.Fatal(err)
				}
				c := buildConstraintSpec(t, args.Constraint)
				got := semver.GetIntervals(c)

				var want struct {
					Numeric []struct {
						Start string `json:"start"`
						End   string `json:"end"`
					} `json:"numeric"`
					Branches struct {
						Names   []string `json:"names"`
						Exclude bool     `json:"exclude"`
					} `json:"branches"`
				}
				if err := json.Unmarshal(tc.Out.OK, &want); err != nil {
					t.Fatal(err)
				}

				if len(got.Numeric) != len(want.Numeric) {
					t.Fatalf("numeric count = %d, want %d (got=%v)", len(got.Numeric), len(want.Numeric), got.Numeric)
				}
				for i, iv := range got.Numeric {
					if iv.Start().String() != want.Numeric[i].Start || iv.End().String() != want.Numeric[i].End {
						t.Errorf("numeric[%d] = [%s, %s], want [%s, %s]",
							i, iv.Start(), iv.End(), want.Numeric[i].Start, want.Numeric[i].End)
					}
				}
				if got.Branches.Exclude != want.Branches.Exclude || !slices.Equal(got.Branches.Names, want.Branches.Names) {
					t.Errorf("branches = %+v, want %+v", got.Branches, want.Branches)
				}

			case "intervals.compact_constraint":
				var args struct {
					Constraint constraintSpec `json:"constraint"`
				}
				if err := json.Unmarshal(tc.Args, &args); err != nil {
					t.Fatal(err)
				}
				c := buildConstraintSpec(t, args.Constraint)
				got := semver.CompactConstraint(c)
				var want struct {
					Kind   string `json:"kind"`
					String string `json:"string"`
				}
				if err := json.Unmarshal(tc.Out.OK, &want); err != nil {
					t.Fatal(err)
				}
				if constraintKindName(got) != want.Kind || got.String() != want.String {
					t.Errorf("CompactConstraint = (%q, %q), want (%q, %q)", constraintKindName(got), got.String(), want.Kind, want.String)
				}

			case "intervals.is_subset_of":
				var args struct {
					Candidate  constraintSpec `json:"candidate"`
					Constraint constraintSpec `json:"constraint"`
				}
				if err := json.Unmarshal(tc.Args, &args); err != nil {
					t.Fatal(err)
				}
				cand := buildConstraintSpec(t, args.Candidate)
				cons := buildConstraintSpec(t, args.Constraint)
				var want bool
				if err := json.Unmarshal(tc.Out.OK, &want); err != nil {
					t.Fatal(err)
				}
				if got := semver.IsSubsetOf(cand, cons); got != want {
					t.Errorf("IsSubsetOf(%s, %s) = %v, want %v", cand, cons, got, want)
				}

			case "intervals.have_intersections":
				var args struct {
					A constraintSpec `json:"a"`
					B constraintSpec `json:"b"`
				}
				if err := json.Unmarshal(tc.Args, &args); err != nil {
					t.Fatal(err)
				}
				a := buildConstraintSpec(t, args.A)
				b := buildConstraintSpec(t, args.B)
				var want bool
				if err := json.Unmarshal(tc.Out.OK, &want); err != nil {
					t.Fatal(err)
				}
				if got := semver.HaveIntersections(a, b); got != want {
					t.Errorf("HaveIntersections(%s, %s) = %v, want %v", a, b, got, want)
				}

			default:
				t.Fatalf("unhandled fixture fn %q", tc.Fn)
			}
		})
	}
}

func TestConstraintCompileExpressions(t *testing.T) {
	c := mustConstraint(t, ">=", "1.0.0.0")
	if got := c.Compile(semver.OpEQ); got != `!$b && \version_compare($v, '1.0.0.0', '>=')` {
		t.Errorf("Compile(OpEQ) = %q", got)
	}
	if got := c.Compile(semver.OpLT); got != `!$b && \version_compare($v, '1.0.0.0', '!=') && \version_compare($v, '1.0.0.0', '>=')` {
		t.Errorf("Compile(OpLT) = %q", got)
	}
	if got := semver.NewMatchAllConstraint().Compile(semver.OpEQ); got != "true" {
		t.Errorf("MatchAll.Compile = %q, want true", got)
	}
	if got := semver.NewMatchNoneConstraint().Compile(semver.OpEQ); got != "false" {
		t.Errorf("MatchNone.Compile = %q, want false", got)
	}
	mc := mustParse(t, "^1.0")
	if got := mc.Compile(semver.OpEQ); got != `(!$b && \version_compare($v, '1.0.0.0-dev', '>='))&&(!$b && \version_compare($v, '2.0.0.0-dev', '<'))` {
		t.Errorf("MultiConstraint.Compile = %q", got)
	}
}
