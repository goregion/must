// Package must provides helper functions to handle errors by panicking if an error occurs.
// This is useful in scenarios where error handling is not desired, such as in initialization code or tests.
//
// All functions in this package panic on non-nil errors, except for context.Canceled
// which is treated as a graceful cancellation and does not cause a panic.
//
// Example usage:
//
//	// Instead of:
//	data, err := os.ReadFile("config.json")
//	if err != nil {
//		panic(err)
//	}
//
//	// You can write:
//	data := must.Return(os.ReadFile("config.json"))
//
// Warning: Only use this package in scenarios where panicking is acceptable,
// such as tests, CLI tools, or initialization code. Avoid in production services
// where graceful error handling is required.
package must

import (
	"context"
	"errors"
)

// ReturnNothing panics if err is not nil, ignoring context.Canceled errors.
// Use this for functions that only return an error.
//
// Example:
//
//	must.ReturnNothing(file.Close())
func ReturnNothing(err error) {
	panicOnNonCancelledError(err)
}

// Return returns the first value and panics if err is not nil, ignoring context.Canceled errors.
// Use this for functions that return one value and an error.
//
// Example:
//
//	data := must.Return(os.ReadFile("config.json"))
func Return[T any](v T, err error) T {
	panicOnNonCancelledError(err)
	return v
}

// Return2 returns the first two values and panics if err is not nil, ignoring context.Canceled errors.
// Use this for functions that return two values and an error.
//
// Example:
//
//	host, port := must.Return2(net.SplitHostPort("localhost:8080"))
func Return2[T1 any, T2 any](v1 T1, v2 T2, err error) (T1, T2) {
	panicOnNonCancelledError(err)
	return v1, v2
}

// Return3 returns the first three values and panics if err is not nil, ignoring context.Canceled errors.
// Use this for functions that return three values and an error.
//
// Example:
//
//	before, after, found := must.Return3(strings.Cut("hello:world", ":"))
func Return3[T1 any, T2 any, T3 any](v1 T1, v2 T2, v3 T3, err error) (T1, T2, T3) {
	panicOnNonCancelledError(err)
	return v1, v2, v3
}

// Return4 returns the first four values and panics if err is not nil, ignoring context.Canceled errors.
// Use this for functions that return four values and an error.
func Return4[T1 any, T2 any, T3 any, T4 any](v1 T1, v2 T2, v3 T3, v4 T4, err error) (T1, T2, T3, T4) {
	panicOnNonCancelledError(err)
	return v1, v2, v3, v4
}

// Return5 returns the first five values and panics if err is not nil, ignoring context.Canceled errors.
// Use this for functions that return five values and an error.
func Return5[T1 any, T2 any, T3 any, T4 any, T5 any](v1 T1, v2 T2, v3 T3, v4 T4, v5 T5, err error) (T1, T2, T3, T4, T5) {
	panicOnNonCancelledError(err)
	return v1, v2, v3, v4, v5
}

// panicOnNonCancelledError panic if err is not nil, except for context.Canceled errors
// which are ignored as they represent graceful cancellation
func panicOnNonCancelledError(err error) {
	if err != nil && !errors.Is(err, context.Canceled) {
		panic(err)
	}
}
