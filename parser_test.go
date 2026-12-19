package semver_test

import (
	"errors"
	"strings"
	"testing"

	semver "github.com/bowerbird-si/laravel-go-semver"
)

func TestParseNumericAliasPrefix(t *testing.T) {
	cases := []struct {
		input string
		want  string
		ok    bool
	}{
		{"0.x-dev", "0.", true},
		{"1.0.x-dev", "1.0.", true},
		{"1.x-dev", "1.", true},
		{"1.2.x-dev", "1.2.", true},
		{"1.2-dev", "1.2.", true},
		{"1-dev", "1.", true},
		{"dev-develop", "", false},
		{"dev-master", "", false},
	}

	parser := semver.NewVersionParser()
	for _, tc := range cases {
		got, ok := parser.ParseNumericAliasPrefix(tc.input)
		if got != tc.want || ok != tc.ok {
			t.Errorf("ParseNumericAliasPrefix(%q) = (%q, %v), want (%q, %v)", tc.input, got, ok, tc.want, tc.ok)
		}
		gotTop, okTop := semver.ParseNumericAliasPrefix(tc.input)
		if gotTop != tc.want || okTop != tc.ok {
			t.Errorf("top-level ParseNumericAliasPrefix(%q) = (%q, %v), want (%q, %v)", tc.input, gotTop, okTop, tc.want, tc.ok)
		}
	}
}

func TestIsValid(t *testing.T) {
	cases := []struct {
		input string
		want  bool
	}{
		{"0.x-dev", true},
		{"dev-develop", true},
		{"1.0.2", true},
		{"1.0.2.5", true},
		{"1.0.2.5.5", false},
		{"foo", false},
	}

	parser := semver.NewVersionParser()
	for _, tc := range cases {
		if got := parser.IsValid(tc.input); got != tc.want {
			t.Errorf("IsValid(%q) = %v, want %v", tc.input, got, tc.want)
		}
		if got := semver.IsValid(tc.input); got != tc.want {
			t.Errorf("top-level IsValid(%q) = %v, want %v", tc.input, got, tc.want)
		}
	}
}

func TestNormalizeSucceeds(t *testing.T) {
	cases := []struct {
		name  string
		input string
		want  string
	}{
		{"none", "1.0.0", "1.0.0.0"},
		{"none/2", "1.2.3.4", "1.2.3.4"},
		{"parses state", "1.0.0RC1dev", "1.0.0.0-RC1-dev"},
		{"CI parsing", "1.0.0-rC15-dev", "1.0.0.0-RC15-dev"},
		{"delimiters", "1.0.0.RC.15-dev", "1.0.0.0-RC15-dev"},
		{"RC uppercase", "1.0.0-rc1", "1.0.0.0-RC1"},
		{"patch replace", "1.0.0.pl3-dev", "1.0.0.0-patch3-dev"},
		{"forces w.x.y.z", "1.0-dev", "1.0.0.0-dev"},
		{"forces w.x.y.z/2", "0", "0.0.0.0"},
		{"forces w.x.y.z/maximum major", "99999", "99999.0.0.0"},
		{"parses long", "10.4.13-beta", "10.4.13.0-beta"},
		{"parses long/2", "10.4.13beta2", "10.4.13.0-beta2"},
		{"parses long/semver", "10.4.13beta.2", "10.4.13.0-beta2"},
		{"parses long/semver2", "v1.13.11-beta.0", "1.13.11.0-beta0"},
		{"parses long/semver3", "1.13.11.0-beta0", "1.13.11.0-beta0"},
		{"expand shorthand", "10.4.13-b", "10.4.13.0-beta"},
		{"expand shorthand/2", "10.4.13-b5", "10.4.13.0-beta5"},
		{"strips leading v", "v1.0.0", "1.0.0.0"},
		{"parses dates y-m as classical", "2010.01", "2010.01.0.0"},
		{"parses dates w/ . as classical", "2010.01.02", "2010.01.02.0"},
		{"parses dates y.m.Y as classical", "2010.1.555", "2010.1.555.0"},
		{"parses dates y.m.Y/2 as classical", "2010.10.200", "2010.10.200.0"},
		{"parses CalVer YYYYMMDD", "20230131.0.0", "20230131.0.0"},
		{"parses CalVer YYYYMMDDhhmm", "202301310000.0.0", "202301310000.0.0"},
		{"strips v/datetime", "v20100102", "20100102"},
		{"parses dates no delimiter", "20100102", "20100102"},
		{"parses dates no delimiter/2", "20100102.0", "20100102.0"},
		{"parses dates no delimiter/3", "20100102.1.0", "20100102.1.0"},
		{"parses dates no delimiter/4", "20100102.0.3", "20100102.0.3"},
		{"parses dates no delimiter/earliest year", "100000", "100000"},
		{"parses dates w/ - and .", "2010-01-02-10-20-30.0.3", "2010.01.02.10.20.30.0.3"},
		{"parses dates w/ - and ./2", "2010-01-02-10-20-30.5", "2010.01.02.10.20.30.5"},
		{"parses dates w/ -", "2010-01-02", "2010.01.02"},
		{"parses dates w/ .", "2012.06.07", "2012.06.07.0"},
		{"parses numbers", "2010-01-02.5", "2010.01.02.5"},
		{"parses datetime", "20100102-203040", "20100102.203040"},
		{"parses date dev", "20100102.x-dev", "20100102.9999999.9999999.9999999-dev"},
		{"parses datetime dev", "20100102.203040.x-dev", "20100102.203040.9999999.9999999-dev"},
		{"parses dt+number", "20100102203040-10", "20100102203040.10"},
		{"parses dt+patch", "20100102-203040-p1", "20100102.203040-patch1"},
		{"parses dt Ym", "201903.0", "201903.0"},
		{"parses dt Ym dev", "201903.x-dev", "201903.9999999.9999999.9999999-dev"},
		{"parses dt Ym+patch", "201903.0-p2", "201903.0-patch2"},
		{"parses master", "dev-master", "dev-master"},
		{"parses master w/o dev", "master", "dev-master"},
		{"parses trunk", "dev-trunk", "dev-trunk"},
		{"parses default w/o dev", "default", "dev-default"},
		{"parses branches", "1.x-dev", "1.9999999.9999999.9999999-dev"},
		{"parses arbitrary", "dev-feature-foo", "dev-feature-foo"},
		{"parses arbitrary/2", "DEV-FOOBAR", "dev-FOOBAR"},
		{"parses arbitrary/3", "dev-feature/foo", "dev-feature/foo"},
		{"parses arbitrary/4", "dev-feature+issue-1", "dev-feature+issue-1"},
		{"ignores aliases", "dev-master as 1.0.0", "dev-master"},
		{"ignores aliases/2", "dev-load-varnish-only-when-used as ^2.0", "dev-load-varnish-only-when-used"},
		{"ignores aliases/3", "dev-load-varnish-only-when-used@dev as ^2.0@dev", "dev-load-varnish-only-when-used"},
		{"ignores stability", "1.0.0+foo@dev", "1.0.0.0"},
		{"ignores stability/2", "dev-load-varnish-only-when-used@stable", "dev-load-varnish-only-when-used"},
		{"semver metadata/2", "1.0.0-beta.5+foo", "1.0.0.0-beta5"},
		{"semver metadata/3", "1.0.0+foo", "1.0.0.0"},
		{"semver metadata/4", "1.0.0-alpha.3.1+foo", "1.0.0.0-alpha3.1"},
		{"semver metadata/5", "1.0.0-alpha2.1+foo", "1.0.0.0-alpha2.1"},
		{"semver metadata/6", "1.0.0-alpha-2.1-3+foo", "1.0.0.0-alpha2.1-3"},
		{"metadata w/ alias", "1.0.0+foo as 2.0", "1.0.0.0"},
		{"keep zero-padding", "00.01.03.04", "00.01.03.04"},
		{"keep zero-padding/2", "000.001.003.004", "000.001.003.004"},
		{"keep zero-padding/3", "0.000.103.204", "0.000.103.204"},
		{"keep zero-padding/4", "0700", "0700.0.0.0"},
		{"keep zero-padding/5", "041.x-dev", "041.9999999.9999999.9999999-dev"},
		{"keep zero-padding/6", "dev-041.003", "dev-041.003"},
		{"dev with mad name", "dev-1.0.0-dev<1.0.5-dev", "dev-1.0.0-dev<1.0.5-dev"},
		{"dev prefix with spaces", "dev-foo bar", "dev-foo bar"},
		{"space padding", " 1.0.0", "1.0.0.0"},
		{"space padding/2", "1.0.0 ", "1.0.0.0"},
		{"uppercase STABLE quirk", "1.0-STABLE", "1.0.0.0-stable"},
		{"lowercase stable early return", "1.0-stable-dev", "1.0.0.0"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := semver.Normalize(tc.input)
			if err != nil {
				t.Fatalf("Normalize(%q) unexpected error: %v", tc.input, err)
			}
			if got != tc.want {
				t.Errorf("Normalize(%q) = %q, want %q", tc.input, got, tc.want)
			}
		})
	}
}

func TestNormalizeFails(t *testing.T) {
	inputs := []string{
		"",
		"a",
		"1.0.0-meh",
		"1.0.0.0.0",
		"1.0-patck",
		"1.0-patcK",
		"1.0-ſtable",
		"feature-foo",
		"1.0.0+foo bar",
		"1.0.1-SNAPSHOT",
		"1.0.0<1.0.5-dev",
		"1.0.0-dev<1.0.5-dev",
		"foo bar-dev",
		"1.0 .2",
		" as ",
		" as 1.2",
		"^",
		"^8 || ^",
		"~",
		"~1 ~",
		"~1",
		"^1",
		"1.*",
		"20100102.0.3.4",
		"100000.0.0.0",
		"2023013.0.0",
		"202301311.0.0",
		"20230131000.0.0",
		"2023013100000.0.0",
	}

	for _, in := range inputs {
		got, err := semver.Normalize(in)
		if err == nil {
			t.Errorf("Normalize(%q) = %q, want error", in, got)
			continue
		}
		if !errors.Is(err, semver.ErrInvalidVersion) {
			t.Errorf("Normalize(%q) err = %v, want ErrInvalidVersion", in, err)
		}
	}
}

func TestNormalizeAliasDiagnostics(t *testing.T) {
	parser := semver.NewVersionParser()

	badAliases := []struct {
		src, dst, full string
	}{
		{"1.0.0+foo", "^2.0", "1.0.0+foo as ^2.0"},
		{"1.0.0+foo", "~2.0", "1.0.0+foo as  ~2.0"},
		{"1.0.0+foo", ">2.0", "1.0.0+foo  as >2.0"},
		{"1.0.0+foo", "<2.0", "1.0.0+foo as <2.0"},
		{"1.0.0+foo@dev", "<2.0@dev", "1.0.0+foo@dev as <2.0@dev"},
	}
	for _, tc := range badAliases {
		if _, err := parser.NormalizeWithContext(tc.src, tc.full); err != nil {
			t.Fatalf("NormalizeWithContext(%q, %q) unexpected error: %v", tc.src, tc.full, err)
		}
		_, err := parser.NormalizeWithContext(tc.dst, tc.full)
		want := `Invalid version string "` + tc.dst + `" in "` + tc.full + `", the alias must be an exact version`
		if err == nil || err.Error() != want {
			t.Errorf("NormalizeWithContext(%q, %q) err = %v, want %q", tc.dst, tc.full, err, want)
		}
	}

	badAliasees := []struct {
		src, dst, full string
	}{
		{"^2.0", "1.0.0+foo", "^2.0 as 1.0.0+foo"},
		{"~2.0", "1.0.0+foo", "~2.0 as  1.0.0+foo"},
		{">2.0", "1.0.0+foo", ">2.0  as 1.0.0+foo"},
		{"<2.0", "1.0.0+foo", "<2.0 as 1.0.0+foo"},
		{"<2.0@dev", "1.2.3@dev", "<2.0@dev as 1.2.3@dev"},
	}
	for _, tc := range badAliasees {
		_, err := parser.NormalizeWithContext(tc.src, tc.full)
		want := `Invalid version string "` + tc.src + `" in "` + tc.full + `", the alias source must be an exact version, if it is a branch name you should prefix it with dev-`
		if err == nil || err.Error() != want {
			t.Errorf("NormalizeWithContext(%q, %q) err = %v, want %q", tc.src, tc.full, err, want)
		}
		if _, err := parser.NormalizeWithContext(tc.dst, tc.full); err != nil {
			t.Fatalf("NormalizeWithContext(%q, %q) unexpected error: %v", tc.dst, tc.full, err)
		}
	}
}

func TestNormalizeBranch(t *testing.T) {
	cases := []struct {
		in, want string
	}{
		{"v1.x", "1.9999999.9999999.9999999-dev"},
		{"v1.*", "1.9999999.9999999.9999999-dev"},
		{"v1.0", "1.0.9999999.9999999-dev"},
		{"2.0", "2.0.9999999.9999999-dev"},
		{"v1.0.x", "1.0.9999999.9999999-dev"},
		{"v1.0.3.*", "1.0.3.9999999-dev"},
		{"v2.4.0", "2.4.0.9999999-dev"},
		{"2.4.4", "2.4.4.9999999-dev"},
		{"master", "dev-master"},
		{"trunk", "dev-trunk"},
		{"feature-a", "dev-feature-a"},
		{"FOOBAR", "dev-FOOBAR"},
		{"feature+issue-1", "dev-feature+issue-1"},
	}
	for _, tc := range cases {
		if got := semver.NormalizeBranch(tc.in); got != tc.want {
			t.Errorf("NormalizeBranch(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestNormalizeDefaultBranch(t *testing.T) {
	cases := []struct {
		in, want string
	}{
		{"dev-master", "9999999-dev"},
		{"dev-default", "9999999-dev"},
		{"dev-trunk", "9999999-dev"},
		{"dev-main", "dev-main"},
		{"1.0.0.0", "1.0.0.0"},
	}
	for _, tc := range cases {
		if got := semver.NormalizeDefaultBranch(tc.in); got != tc.want {
			t.Errorf("NormalizeDefaultBranch(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestParseStabilityAndNormalizeStability(t *testing.T) {
	cases := []struct {
		want, in string
	}{
		{"stable", "1"},
		{"stable", "1.0"},
		{"stable", "3.2.1"},
		{"stable", "v3.2.1"},
		{"dev", "v2.0.x-dev"},
		{"dev", "v2.0.x-dev#abc123"},
		{"dev", "v2.0.x-dev#trunk/@123"},
		{"RC", "3.0-RC2"},
		{"dev", "dev-master"},
		{"dev", "3.1.2-dev"},
		{"dev", "dev-feature+issue-1"},
		{"stable", "3.1.2-p1"},
		{"stable", "3.1.2-pl2"},
		{"stable", "3.1.2-patch"},
		{"alpha", "3.1.2-alpha5"},
		{"beta", "3.1.2-beta"},
		{"beta", "2.0B1"},
		{"alpha", "1.2.0a1"},
		{"alpha", "1.2_a1"},
		{"RC", "2.0.0rc1"},
		{"alpha", "1.0.0-alpha11+cs-1.1.0"},
		{"dev", "1-2_dev"},
	}
	for _, tc := range cases {
		if got := semver.ParseStability(tc.in); got != tc.want {
			t.Errorf("ParseStability(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}

	normCases := []struct {
		in, want string
		wantErr  bool
	}{
		{"rc", "RC", false},
		{"BeTa", "beta", false},
		{"ALPHA", "alpha", false},
		{"DEV", "dev", false},
		{"STABLE", "stable", false},
		{"bogus", "", true},
	}
	for _, tc := range normCases {
		got, err := semver.NormalizeStability(tc.in)
		if tc.wantErr {
			if !errors.Is(err, semver.ErrInvalidStability) {
				t.Errorf("NormalizeStability(%q) err = %v, want ErrInvalidStability", tc.in, err)
			}
			continue
		}
		if err != nil || got != tc.want {
			t.Errorf("NormalizeStability(%q) = (%q, %v), want (%q, nil)", tc.in, got, err, tc.want)
		}
	}
}

func TestParseConstraintsAllForms(t *testing.T) {
	cases := []struct {
		in, want string
	}{
		// Simple & stability flags & refs
		{"*", "*"},
		{"v*", ">= 0.0.0.0-dev"},
		{"*.*", ">= 0.0.0.0-dev"},
		{"v*.*", ">= 0.0.0.0-dev"},
		{"*.x.*", ">= 0.0.0.0-dev"},
		{"x.X.x.*", ">= 0.0.0.0-dev"},
		{"<>1.0.0", "!= 1.0.0.0"},
		{"!=1.0.0", "!= 1.0.0.0"},
		{">1.0.0", "> 1.0.0.0"},
		{"<1.2.3.4", "< 1.2.3.4-dev"},
		{"<=1.2.3", "<= 1.2.3.0"},
		{">=1.2.3", ">= 1.2.3.0-dev"},
		{"=1.2.3", "== 1.2.3.0"},
		{"==1.2.3", "== 1.2.3.0"},
		{"1.2.3", "== 1.2.3.0"},
		{"=1.0", "== 1.0.0.0"},
		{"1.2.3b5", "== 1.2.3.0-beta5"},
		{"1.2.3a1", "== 1.2.3.0-alpha1"},
		{"1.2.3p1234", "== 1.2.3.0-patch1234"},
		{"1.2.3pl1234", "== 1.2.3.0-patch1234"},
		{">= 1.2.3", ">= 1.2.3.0-dev"},
		{"< 1.2.3", "< 1.2.3.0-dev"},
		{"> 1.2.3", "> 1.2.3.0"},
		{">=dev-master", ">= dev-master"},
		{"dev-master", "== dev-master"},
		{"dev-feature-a", "== dev-feature-a"},
		{"dev-some-fix", "== dev-some-fix"},
		{"dev-CAPS", "== dev-CAPS"},
		{"dev-master as 1.0.0", "== dev-master"},
		{"<1.2.3.4-stable", "< 1.2.3.4"},
		{">=1.2.3.4-stable", ">= 1.2.3.4"},
		{"<1.2.3-beta1", "< 1.2.3.0-beta1"},
		{">=1.2.3-alpha1", ">= 1.2.3.0-alpha1"},
		{"<1.2.3-RC1", "< 1.2.3.0-RC1"},
		{">=1.2.3-RC1", ">= 1.2.3.0-RC1"},
		{">=1.2.3-rc1", ">= 1.2.3.0-RC1"},
		{"1.0@dev", "== 1.0.0.0"},
		{">=1.0@beta", ">= 1.0.0.0-beta"},
		{"dev-load-varnish-only-when-used as ^2.0@dev", "== dev-load-varnish-only-when-used"},
		{"dev-load-varnish-only-when-used@dev as ^2.0@dev", "== dev-load-varnish-only-when-used"},
		{"1.0.x-dev#abcd123", "== 1.0.9999999.9999999-dev"},
		{"1.0.x-dev#trunk/@123", "== 1.0.9999999.9999999-dev"},

		// Wildcards
		{"v2.*", "[>= 2.0.0.0-dev < 3.0.0.0-dev]"},
		{"2.*.*", "[>= 2.0.0.0-dev < 3.0.0.0-dev]"},
		{"20.*", "[>= 20.0.0.0-dev < 21.0.0.0-dev]"},
		{"2.0.*", "[>= 2.0.0.0-dev < 2.1.0.0-dev]"},
		{"2.x", "[>= 2.0.0.0-dev < 3.0.0.0-dev]"},
		{"2.10.X", "[>= 2.10.0.0-dev < 2.11.0.0-dev]"},
		{"2.1.3.*", "[>= 2.1.3.0-dev < 2.1.4.0-dev]"},
		{"0.*", "< 1.0.0.0-dev"},
		{"0.*.*", "< 1.0.0.0-dev"},
		{"0.x", "< 1.0.0.0-dev"},
		{"0.x.x", "< 1.0.0.0-dev"},

		// Tilde
		{"~v1", "[>= 1.0.0.0-dev < 2.0.0.0-dev]"},
		{"~1.0", "[>= 1.0.0.0-dev < 2.0.0.0-dev]"},
		{"~1.0.0", "[>= 1.0.0.0-dev < 1.1.0.0-dev]"},
		{"~1.2", "[>= 1.2.0.0-dev < 2.0.0.0-dev]"},
		{"~1.2.3", "[>= 1.2.3.0-dev < 1.3.0.0-dev]"},
		{"~1.2.3.4", "[>= 1.2.3.4-dev < 1.2.4.0-dev]"},
		{"~1.2-beta", "[>= 1.2.0.0-beta < 2.0.0.0-dev]"},
		{"~1.2-b2", "[>= 1.2.0.0-beta2 < 2.0.0.0-dev]"},
		{"~1.2-BETA2", "[>= 1.2.0.0-beta2 < 2.0.0.0-dev]"},
		{"~1.2.2-dev", "[>= 1.2.2.0-dev < 1.3.0.0-dev]"},
		{"~1.2.2-stable", "[>= 1.2.2.0 < 1.3.0.0-dev]"},
		{"~201903.0", "[>= 201903.0-dev < 201904.0.0.0-dev]"},
		{"~201903.0-beta", "[>= 201903.0-beta < 201904.0.0.0-dev]"},
		{"~201903.0-stable", "[>= 201903.0 < 201904.0.0.0-dev]"},
		{"~201903.205830.1-stable", "[>= 201903.205830.1 < 201903.205831.0.0-dev]"},
		{"~2.x-dev", "[>= 2.9999999.9999999.9999999-dev < 3.0.0.0-dev]"},
		{"~2.0.x-dev", "[>= 2.0.9999999.9999999-dev < 2.1.0.0-dev]"},
		{"~2.0.3.x-dev", "[>= 2.0.3.9999999-dev < 2.0.4.0-dev]"},
		{"~0.x-dev", "[>= 0.9999999.9999999.9999999-dev < 1.0.0.0-dev]"},

		// Caret
		{"^v1", "[>= 1.0.0.0-dev < 2.0.0.0-dev]"},
		{"^0", "[>= 0.0.0.0-dev < 1.0.0.0-dev]"},
		{"^0.0", "[>= 0.0.0.0-dev < 0.1.0.0-dev]"},
		{"^1.2", "[>= 1.2.0.0-dev < 2.0.0.0-dev]"},
		{"^1.2.3-beta.2", "[>= 1.2.3.0-beta2 < 2.0.0.0-dev]"},
		{"^1.2.3.4", "[>= 1.2.3.4-dev < 2.0.0.0-dev]"},
		{"^1.2.3", "[>= 1.2.3.0-dev < 2.0.0.0-dev]"},
		{"^0.2.3", "[>= 0.2.3.0-dev < 0.3.0.0-dev]"},
		{"^0.2", "[>= 0.2.0.0-dev < 0.3.0.0-dev]"},
		{"^0.2.0", "[>= 0.2.0.0-dev < 0.3.0.0-dev]"},
		{"^0.0.3", "[>= 0.0.3.0-dev < 0.0.4.0-dev]"},
		{"^0.0.3-alpha", "[>= 0.0.3.0-alpha < 0.0.4.0-dev]"},
		{"^0.0.3-dev", "[>= 0.0.3.0-dev < 0.0.4.0-dev]"},
		{"^0.0.3-stable", "[>= 0.0.3.0 < 0.0.4.0-dev]"},
		{"^201903.0", "[>= 201903.0-dev < 201904.0.0.0-dev]"},
		{"^201903.0-beta", "[>= 201903.0-beta < 201904.0.0.0-dev]"},
		{"^201903.205830.1-stable", "[>= 201903.205830.1 < 201904.0.0.0-dev]"},
		{"^2.x-dev", "[>= 2.9999999.9999999.9999999-dev < 3.0.0.0-dev]"},
		{"^2.0.*-dev", "[>= 2.0.9999999.9999999-dev < 3.0.0.0-dev]"},
		{"^2.0.x-dev", "[>= 2.0.9999999.9999999-dev < 3.0.0.0-dev]"},
		{"^2.0.3.x-dev", "[>= 2.0.3.9999999-dev < 3.0.0.0-dev]"},
		{"^0.x-dev", "[>= 0.9999999.9999999.9999999-dev < 1.0.0.0-dev]"},

		// Hyphen
		{"v1 - v2", "[>= 1.0.0.0-dev < 3.0.0.0-dev]"},
		{"1.2.3 - 2.3.4.5", "[>= 1.2.3.0-dev <= 2.3.4.5]"},
		{"1.2-beta - 2.3", "[>= 1.2.0.0-beta < 2.4.0.0-dev]"},
		{"1.2-beta - 2.3-dev", "[>= 1.2.0.0-beta <= 2.3.0.0-dev]"},
		{"1.2-RC - 2.3.1", "[>= 1.2.0.0-RC <= 2.3.1.0]"},
		{"1.2.3-alpha - 2.3-RC", "[>= 1.2.3.0-alpha <= 2.3.0.0-RC]"},
		{"1 - 2.0", "[>= 1.0.0.0-dev < 2.1.0.0-dev]"},
		{"1 - 2.1", "[>= 1.0.0.0-dev < 2.2.0.0-dev]"},
		{"1.2 - 2.1.0", "[>= 1.2.0.0-dev <= 2.1.0.0]"},
		{"1.3 - 2.1.3", "[>= 1.3.0.0-dev <= 2.1.3.0]"},
		{"2.0.3.x-dev - 3.0.3.x-dev", "[>= 2.0.3.9999999-dev <= 3.0.3.9999999-dev]"},
		{"2.0.x-dev - 3.0.x-dev", "[>= 2.0.9999999.9999999-dev <= 3.0.9999999.9999999-dev]"},
		{"2.x-dev - 3.x-dev", "[>= 2.9999999.9999999.9999999-dev <= 3.9999999.9999999.9999999-dev]"},
		{"0.x-dev - 1.x-dev", "[>= 0.9999999.9999999.9999999-dev <= 1.9999999.9999999.9999999-dev]"},

		// Branches, aliases, typos, complex AND/OR
		{"3.x-dev", "== 3.9999999.9999999.9999999-dev"},
		{"3-dev", "== 3.0.0.0-dev"},
		{"dev-3.x", "== dev-3.x"},
		{"xsd2php-dev", "== dev-xsd2php"},
		{"3.next-dev", "== dev-3.next"},
		{"foobar-dev", "== dev-foobar"},
		{"dev-1.0.0-dev<1.0.5-dev", "== dev-1.0.0-dev<1.0.5-dev"},
		{"dev-1.0.0-dev<1.0.5", "== dev-1.0.0-dev<1.0.5"},
		{"foobar-dev as 2.1.0", "== dev-foobar"},
		{"foobar-dev as 2.1.0 || 3.5", "[== dev-foobar || == 3.5.0.0]"},
		{"foobar-dev as 2.1.0 || 3.5 as 1.5", "[== dev-foobar || == 3.5.0.0]"},
		{"2.1.0 - 2.3-dev", "[>= 2.1.0.0-dev <= 2.3.0.0-dev]"},
		{"1.0 - 2.0.x-dev", "[>= 1.0.0.0-dev <= 2.0.9999999.9999999-dev]"},
		{"^1.", "[>= 1.0.0.0-dev < 2.0.0.0-dev]"},
		{"~1.", "[>= 1.0.0.0-dev < 2.0.0.0-dev]"},
		{"1.2.", "== 1.2.0.0"},
		{"1.2..dev", "== 1.2.0.0-dev"},
		{"1.2-.dev", "== 1.2.0.0-dev"},
		{"1.2_-dev", "== 1.2.0.0-dev"},
		{"~2.5.9|~2.6,>=2.6.2", "[[>= 2.5.9.0-dev < 2.6.0.0-dev] || [>= 2.6.0.0-dev < 3.0.0.0-dev >= 2.6.2.0-dev]]"},
		{">2.0,<=3.0", "[> 2.0.0.0 <= 3.0.0.0]"},
		{">2.0 <=3.0", "[> 2.0.0.0 <= 3.0.0.0]"},
		{">2.0  <=3.0", "[> 2.0.0.0 <= 3.0.0.0]"},
		{">2.0, <=3.0", "[> 2.0.0.0 <= 3.0.0.0]"},
		{">2.0 ,<=3.0", "[> 2.0.0.0 <= 3.0.0.0]"},
		{">2.0 , <=3.0", "[> 2.0.0.0 <= 3.0.0.0]"},
		{">2.0   , <=3.0", "[> 2.0.0.0 <= 3.0.0.0]"},
		{"> 2.0   <=  3.0", "[> 2.0.0.0 <= 3.0.0.0]"},
		{"> 2.0  ,  <=  3.0", "[> 2.0.0.0 <= 3.0.0.0]"},
		{"  > 2.0  ,  <=  3.0 ", "[> 2.0.0.0 <= 3.0.0.0]"},
		{">=1.1.0-alpha4,<1.2.x-dev", "[>= 1.1.0.0-alpha4 < 1.2.9999999.9999999-dev]"},
		{">=1.1.0-alpha4,<1.2-beta2", "[>= 1.1.0.0-alpha4 < 1.2.0.0-beta2]"},
		{">2.0,<2.0.5 | >2.0.6", "[[> 2.0.0.0 < 2.0.5.0-dev] || > 2.0.6.0]"},
		{">2.0,<2.0.5 || >2.0.6", "[[> 2.0.0.0 < 2.0.5.0-dev] || > 2.0.6.0]"},
		{"> 2.0 , <2.0.5 | >  2.0.6", "[[> 2.0.0.0 < 2.0.5.0-dev] || > 2.0.6.0]"},
		{">2.0@stable,<=3.0@dev", "[> 2.0.0.0 <= 3.0.0.0-dev]"},
		{">2.0@stable,@dev", "[> 2.0.0.0 *]"},
		{">2.0@stable || 0@dev", "[> 2.0.0.0 || == 0.0.0.0]"},
		// Edge quirks verified against PHP
		{">=1.2.3b1", ">= 1.2.3.0-beta1-dev"},
		{"<1.2.3dev", "< 1.2.3.0-dev-dev"},
		{">=1.0@STABLE", ">= 1.0.0.0-STABLE"},
		{"^1.0.0+build", "[>= 1.0.0.0 < 2.0.0.0-dev]"},
		{"1.0.0+build - 2.0.0+build", "[>= 1.0.0.0-dev <= 2.0.0.0]"},
	}

	for _, tc := range cases {
		c, err := semver.ParseConstraints(tc.in)
		if err != nil {
			t.Errorf("ParseConstraints(%q) unexpected error: %v", tc.in, err)
			continue
		}
		if got := c.String(); got != tc.want {
			t.Errorf("ParseConstraints(%q).String() = %q, want %q", tc.in, got, tc.want)
		}
		if got := c.PrettyString(); got != tc.in {
			t.Errorf("ParseConstraints(%q).PrettyString() = %q, want %q", tc.in, got, tc.in)
		}
	}
}

func TestParseConstraintsFails(t *testing.T) {
	if _, err := semver.ParseConstraints("~>1.2"); err == nil || !strings.Contains(err.Error(), `Invalid operator "~>", you probably meant to use the "~" operator`) {
		t.Fatalf("ParseConstraints(~>1.2) err = %v, want Ruby ~> nudge", err)
	}

	inputs := []string{
		"",
		"1.0#abcd123",
		"1.0#trunk/@123",
		"1.0.0-meh",
		">2.0,,<=3.0",
		">2.0 ,, <=3.0",
		">2.0 ||| <=3.0",
		",^1@dev || ^4@dev",
		",^1@dev",
		"|| ^1@dev",
		"^1@dev ||",
		"^1@dev ,",
		"^2.0.*",
		"^2.0.x",
		"^2.0.x-beta",
		"^2.*",
		"^2.x",
		"^2.x-beta",
		"^2.1.2.*",
		"^2.1.2.x",
		"^2.1.2.x-beta",
		"~2.0.*",
		"~2.0.x",
		"~2.0.x-beta",
		"~2.*",
		"~2.x",
		"~2.x-beta",
		"~2.1.2.*",
		"~2.1.2.x",
		"~2.1.2.x-beta",
		"1.x - 2.*",
		"2.x.x.x-dev - 3.x.x.x-dev",
		"^1.*-beta-dev",
		"^1. *-dev",
		"~1.*-beta-dev",
		"1.0.0-dev<1.0.5-dev",
		"*-dev",
		"^",
		"^8 || ^",
		"~",
		"~1 ~",
	}

	for _, in := range inputs {
		c, err := semver.ParseConstraints(in)
		if err == nil {
			t.Errorf("ParseConstraints(%q) = %q, want error", in, c.String())
			continue
		}
		if !errors.Is(err, semver.ErrInvalidConstraint) {
			t.Errorf("ParseConstraints(%q) err = %v, want ErrInvalidConstraint", in, err)
		}
	}
}
