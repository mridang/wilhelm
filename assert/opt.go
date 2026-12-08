package assert

import "github.com/onsi/gomega/types"

// Opt wraps an optional expected value for partial assertion comparison.
// Val holds a concrete expected value; Matcher holds a gomega matcher.
// If Matcher is set it takes precedence over Val.
type Opt[T any] struct {
	Matcher types.GomegaMatcher
	Val     *T
}

// Some creates an Opt[T] that asserts equality with v.
func Some[T any](v T) Opt[T] {
	return Opt[T]{Val: &v}
}

// None creates an Opt[T] with no expected value, so the field it fills is skipped.
func None[T any]() Opt[T] {
	return Opt[T]{}
}

// Assertable is the marker interface implemented by every generated
// assertion struct. The method is exported so CRD subpackages (and tests)
// outside the core assert package can satisfy it.
type Assertable interface {
	IsAssertable()
}
