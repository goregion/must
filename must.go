// Package must provides helper functions to handle errors by panicking if an error occurs.
// This is useful in scenarios where error handling is not desired, such as in initialization code or tests.

package must

import (
	"context"
	"errors"
)

// ReturnNothing nothing to return, just panic if err is not nil
func ReturnNothing(err error) {
	panicOnNonCancelledError(err)
}

// Return returns one value, panic if err is not nil
func Return[T any](v T, err error) T {
	panicOnNonCancelledError(err)
	return v
}

// Return2 return two values, panic if err is not nil
func Return2[T1 any, T2 any](v1 T1, v2 T2, err error) (T1, T2) {
	panicOnNonCancelledError(err)
	return v1, v2
}

// Return3 return three values, panic if err is not nil
func Return3[T1 any, T2 any, T3 any](v1 T1, v2 T2, v3 T3, err error) (T1, T2, T3) {
	panicOnNonCancelledError(err)
	return v1, v2, v3
}

// Return4 return four values, panic if err is not nil
func Return4[T1 any, T2 any, T3 any, T4 any](v1 T1, v2 T2, v3 T3, v4 T4, err error) (T1, T2, T3, T4) {
	panicOnNonCancelledError(err)
	return v1, v2, v3, v4
}

// Return5 return five values, panic if err is not nil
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
