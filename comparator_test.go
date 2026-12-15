package semver_test

import (
	"errors"
	"testing"

	semver "github.com/bowerbird-si/laravel-go-semver"
)

func TestComparatorMethods(t *testing.T) {
	if !semver.GreaterThan("1.25.0", "1.24.0") || semver.GreaterThan("1.25.0", "1.25.0") || semver.GreaterThan("1.25.0", "1.26.0") {
		t.Fatal("GreaterThan failed basic cases")
	}
	if !semver.GreaterThan("1.26.0", "dev-foo") || semver.GreaterThan("dev-foo", "dev-master") || semver.GreaterThan("dev-foo", "dev-bar") {
		t.Fatal("GreaterThan failed branch cases")
	}

	if !semver.GreaterThanOrEqualTo("1.25.0", "1.24.0") || !semver.GreaterThanOrEqualTo("1.25.0", "1.25.0") || semver.GreaterThanOrEqualTo("1.25.0", "1.26.0") {
		t.Fatal("GreaterThanOrEqualTo failed")
	}

	if semver.LessThan("1.25.0", "1.24.0") || semver.LessThan("1.25.0", "1.25.0") || !semver.LessThan("1.25.0", "1.26.0") {
		t.Fatal("LessThan failed basic cases")
	}
	if !semver.LessThan("1.0.0", "1.2-dev") || !semver.LessThan("dev-foo", "1.26.0") || semver.LessThan("dev-foo", "dev-master") || semver.LessThan("dev-foo", "dev-bar") {
		t.Fatal("LessThan failed branch cases")
	}

	if semver.LessThanOrEqualTo("1.25.0", "1.24.0") || !semver.LessThanOrEqualTo("1.25.0", "1.25.0") || !semver.LessThanOrEqualTo("1.25.0", "1.26.0") {
		t.Fatal("LessThanOrEqualTo failed")
	}

	if semver.EqualTo("1.25.0", "1.24.0") || !semver.EqualTo("1.25.0", "1.25.0") || semver.EqualTo("dev-foo", "1.26.0") || semver.EqualTo("dev-foo", "dev-master") {
		t.Fatal("EqualTo failed")
	}

	if !semver.NotEqualTo("1.25.0", "1.24.0") || semver.NotEqualTo("1.25.0", "1.25.0") || !semver.NotEqualTo("1.25.0", "1.26.0") {
		t.Fatal("NotEqualTo failed")
	}

	compareCases := []struct {
		v1, op, v2 string
		want       bool
	}{
		{"1.25.0-beta2.1", "<", "1.25.0-b.3", true},
		{"1.25.0-b2.1", "<", "1.25.0beta.3", true},
		{"1.25.0-b-2.1", "<", "1.25.0-rc", true},
		{"1.25.0-beta2.1", "==", "1.25.0-b.2.1", true},
		{"1.25.0beta2.1", "==", "1.25.0-b2.1", true},
		{"1.25.0", "=", "1.25.0", true},
		{"1.25.0", "<>", "1.24.0", true},
		{"1.25.0", "<>", "1.25.0", false},
	}
	for _, tc := range compareCases {
		got, err := semver.Compare(tc.v1, tc.op, tc.v2)
		if err != nil || got != tc.want {
			t.Errorf("Compare(%q, %q, %q) = (%v, %v), want (%v, nil)", tc.v1, tc.op, tc.v2, got, err, tc.want)
		}
	}

	if _, err := semver.Compare("1.0", "~=", "1.0"); !errors.Is(err, semver.ErrInvalidOperator) {
		t.Errorf("Compare invalid op err = %v, want ErrInvalidOperator", err)
	}
}
