package semver_test

import (
	"fmt"

	semver "github.com/bowerbird-si/laravel-go-semver"
)

// The quick start: the README shows this example, and CI runs it.
func Example() {
	ok, _ := semver.Satisfies("1.2.3", "^1.0")
	sorted, _ := semver.Sort([]string{"2.0.0", "1.0.0-alpha.1", "1.0.0"})
	norm, _ := semver.Normalize("v1.2-beta.1")

	fmt.Println(ok)
	fmt.Println(sorted)
	fmt.Println(norm)
	// Output:
	// true
	// [1.0.0-alpha.1 1.0.0 2.0.0]
	// 1.2.0.0-beta1
}

func ExampleParseConstraints() {
	c, err := semver.ParseConstraints("^1.2 || ^2.0")
	if err != nil {
		panic(err)
	}
	fmt.Println(c.String())
	fmt.Println(c.LowerBound())
	fmt.Println(c.UpperBound())
	// Output:
	// [>= 1.2.0.0-dev < 3.0.0.0-dev]
	// 1.2.0.0-dev [inclusive]
	// 3.0.0.0-dev [exclusive]
}

func ExampleIsSubsetOf() {
	narrow, _ := semver.ParseConstraints("^1.4")
	wide, _ := semver.ParseConstraints("^1.0 || ^2.0")
	fmt.Println(semver.IsSubsetOf(narrow, wide))
	// Output:
	// true
}
