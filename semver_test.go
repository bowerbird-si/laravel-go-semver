package semver_test

import (
	"slices"
	"testing"

	semver "github.com/bowerbird-si/laravel-go-semver"
)

func TestSatisfies(t *testing.T) {
	positives := [][2]string{
		{"1.2.3", "1.0.0 - 2.0.0"},
		{"1.2.3", "^1.2.3+build"},
		{"1.3.0", "^1.2.3+build"},
		{"2.4.3-alpha", "1.2.3+asdf - 2.4.3+asdf"},
		{"1.3.0-beta", ">1.2"},
		{"1.2.3-beta", "<=1.2.3"},
		{"1.2.3-beta", "^1.2.3"},
		{"1.2.3", "1.2.3+asdf - 2.4.3+asdf"},
		{"1.0.0", "1.0.0"},
		{"1.2.3", "*"},
		{"v1.2.3", "*"},
		{"1.0.0", ">=1.0.0"},
		{"1.0.1", ">1.0.0"},
		{"2.0.0", "<=2.0.0"},
		{"1.9999.9999", "<2.0.0"},
		{"0.2.9", "<\t2.0.0"},
		{"v0.1.97", ">=0.1.97"},
		{"1.2.4", "0.1.20 || 1.2.4"},
		{"0.0.0", ">=0.2.3 || <0.0.1"},
		{"2.1.3", "2.x.x"},
		{"1.2.3", "1.2.x || 2.x"},
		{"1.2.3", "x"},
		{"2.9.0", "~2.4"},
		{"1.2.3", "~1.2.1 >=1.2.3 1.2.3"},
		{"1.8.1", "^1.2.3"},
		{"0.1.2", "^0.1"},
		{"0.0.1-beta", "^0.0.1-alpha"},
	}
	for _, tc := range positives {
		got, err := semver.Satisfies(tc[0], tc[1])
		if err != nil || !got {
			t.Errorf("Satisfies(%q, %q) = (%v, %v), want (true, nil)", tc[0], tc[1], got, err)
		}
	}

	negatives := [][2]string{
		{"2.2.3", "1.0.0 - 2.0.0"},
		{"2.0.0", "^1.2.3+build"},
		{"1.2.0", "^1.2.3+build"},
		{"1.0.0beta", "1"},
		{"1.0.0beta", "<1"},
		{"1.0.1", "1.0.0"},
		{"0.0.0", ">=1.0.0"},
		{"3.0.0", "<=2.0.0"},
		{"v0.1.93", ">=0.1.97"},
		{"1.2.3", "0.1.20 || 1.2.4"},
		{"0.2.2", ">=0.2.3 || <0.0.1"},
		{"1.1.3", "2.x.x"},
		{"3.0.0", "~2.4"},
		{"1.0.0", "<1"},
		{"0.5.4-alpha", "~v0.5.4-beta"},
		{"1.2.3-beta", "<1.2.3"},
		{"2.0.0-alpha", "^1.2.3"},
		{"1.2.2", "^1.2.3"},
		{"1.1.9", "^1.2"},
	}
	for _, tc := range negatives {
		got, err := semver.Satisfies(tc[0], tc[1])
		if err != nil || got {
			t.Errorf("Satisfies(%q, %q) = (%v, %v), want (false, nil)", tc[0], tc[1], got, err)
		}
	}
}

func TestSatisfiedBy(t *testing.T) {
	cases := []struct {
		constraint string
		versions   []string
		want       []string
	}{
		{
			"~1.0",
			[]string{"1.0", "1.2", "1.9999.9999", "2.0", "2.1", "0.9999.9999"},
			[]string{"1.0", "1.2", "1.9999.9999"},
		},
		{
			">1.0 <3.0 || >=4.0",
			[]string{"1.0", "1.1", "2.9999.9999", "3.0", "3.1", "3.9999.9999", "4.0", "4.1"},
			[]string{"1.1", "2.9999.9999", "4.0", "4.1"},
		},
		{
			"^0.2.0",
			[]string{"0.1.1", "0.1.9999", "0.2.0", "0.2.1", "0.3.0"},
			[]string{"0.2.0", "0.2.1"},
		},
	}
	for _, tc := range cases {
		got, err := semver.SatisfiedBy(tc.versions, tc.constraint)
		if err != nil {
			t.Fatalf("SatisfiedBy(%q): %v", tc.constraint, err)
		}
		if !slices.Equal(got, tc.want) {
			t.Errorf("SatisfiedBy(%q) = %v, want %v", tc.constraint, got, tc.want)
		}
	}
}

func TestSortAndRsort(t *testing.T) {
	cases := []struct {
		in      []string
		sorted  []string
		rsorted []string
	}{
		{
			[]string{"1.0", "0.1", "0.1", "3.2.1", "2.4.0-alpha", "2.4.0"},
			[]string{"0.1", "0.1", "1.0", "2.4.0-alpha", "2.4.0", "3.2.1"},
			[]string{"3.2.1", "2.4.0", "2.4.0-alpha", "1.0", "0.1", "0.1"},
		},
		{
			[]string{"dev-foo", "dev-master", "1.0", "50.2"},
			[]string{"dev-foo", "1.0", "50.2", "dev-master"},
			[]string{"dev-master", "50.2", "1.0", "dev-foo"},
		},
	}

	for _, tc := range cases {
		gotAsc, err := semver.Sort(tc.in)
		if err != nil || !slices.Equal(gotAsc, tc.sorted) {
			t.Errorf("Sort(%v) = (%v, %v), want %v", tc.in, gotAsc, err, tc.sorted)
		}
		gotDesc, err := semver.Rsort(tc.in)
		if err != nil || !slices.Equal(gotDesc, tc.rsorted) {
			t.Errorf("Rsort(%v) = (%v, %v), want %v", tc.in, gotDesc, err, tc.rsorted)
		}
	}
}

func TestSortKeepsEqualSpelledVersionsInInputOrder(t *testing.T) {
	// PHP's `usort` may order versions that compare equal but are spelled differently the
	// other way round; `parity.toml` records the difference.
	in := []string{"2.0", "01.0", "1.0", "1.0.0"}
	if got, err := semver.Sort(in); err != nil || !slices.Equal(got, []string{"01.0", "1.0", "1.0.0", "2.0"}) {
		t.Errorf("Sort(%v) = (%v, %v)", in, got, err)
	}
	if got, err := semver.Rsort(in); err != nil || !slices.Equal(got, []string{"2.0", "01.0", "1.0", "1.0.0"}) {
		t.Errorf("Rsort(%v) = (%v, %v)", in, got, err)
	}
}
