package must

import (
	"context"
	"errors"
	"testing"
)

// contextError is a helper type to test error wrapping with context.Canceled
type contextError struct {
	cause error
}

func (e *contextError) Error() string {
	return "wrapped: " + e.cause.Error()
}

func (e *contextError) Is(target error) bool {
	return errors.Is(e.cause, target)
}

// Test helper to check if a function panics
func assertPanics(t *testing.T, f func(), expectedError string) {
	t.Helper()
	defer func() {
		if r := recover(); r != nil {
			if err, ok := r.(error); ok {
				if err.Error() != expectedError {
					t.Errorf("Expected panic with error %q, but got %q", expectedError, err.Error())
				}
			} else {
				t.Errorf("Expected panic with error, but got %v", r)
			}
		} else {
			t.Error("Expected function to panic, but it didn't")
		}
	}()
	f()
}

// Test helper to check if a function doesn't panic
func assertNoPanic(t *testing.T, f func()) {
	t.Helper()
	defer func() {
		if r := recover(); r != nil {
			t.Errorf("Expected no panic, but got: %v", r)
		}
	}()
	f()
}

func TestReturnNothing(t *testing.T) {
	t.Run("no error", func(t *testing.T) {
		assertNoPanic(t, func() {
			ReturnNothing(nil)
		})
	})

	t.Run("regular error", func(t *testing.T) {
		testErr := errors.New("test error")
		assertPanics(t, func() {
			ReturnNothing(testErr)
		}, "test error")
	})

	t.Run("context canceled error", func(t *testing.T) {
		assertNoPanic(t, func() {
			ReturnNothing(context.Canceled)
		})
	})

	t.Run("wrapped context canceled error", func(t *testing.T) {
		wrappedErr := errors.New("operation failed: context canceled")
		assertPanics(t, func() {
			ReturnNothing(wrappedErr)
		}, "operation failed: context canceled")
	})
}

func TestReturn(t *testing.T) {
	t.Run("no error", func(t *testing.T) {
		var result string
		assertNoPanic(t, func() {
			result = Return("hello", nil)
		})
		if result != "hello" {
			t.Errorf("Expected 'hello', got %q", result)
		}
	})

	t.Run("regular error", func(t *testing.T) {
		testErr := errors.New("test error")
		assertPanics(t, func() {
			Return("hello", testErr)
		}, "test error")
	})

	t.Run("context canceled error", func(t *testing.T) {
		var result string
		assertNoPanic(t, func() {
			result = Return("hello", context.Canceled)
		})
		if result != "hello" {
			t.Errorf("Expected 'hello', got %q", result)
		}
	})

	t.Run("different types", func(t *testing.T) {
		// Test with int
		var intResult int
		assertNoPanic(t, func() {
			intResult = Return(42, nil)
		})
		if intResult != 42 {
			t.Errorf("Expected 42, got %d", intResult)
		}

		// Test with struct
		type testStruct struct {
			Value string
		}
		var structResult testStruct
		assertNoPanic(t, func() {
			structResult = Return(testStruct{Value: "test"}, nil)
		})
		if structResult.Value != "test" {
			t.Errorf("Expected 'test', got %q", structResult.Value)
		}
	})
}

func TestReturn2(t *testing.T) {
	t.Run("no error", func(t *testing.T) {
		var v1 string
		var v2 int
		assertNoPanic(t, func() {
			v1, v2 = Return2("hello", 42, nil)
		})
		if v1 != "hello" || v2 != 42 {
			t.Errorf("Expected ('hello', 42), got (%q, %d)", v1, v2)
		}
	})

	t.Run("regular error", func(t *testing.T) {
		testErr := errors.New("test error")
		assertPanics(t, func() {
			Return2("hello", 42, testErr)
		}, "test error")
	})

	t.Run("context canceled error", func(t *testing.T) {
		var v1 string
		var v2 int
		assertNoPanic(t, func() {
			v1, v2 = Return2("hello", 42, context.Canceled)
		})
		if v1 != "hello" || v2 != 42 {
			t.Errorf("Expected ('hello', 42), got (%q, %d)", v1, v2)
		}
	})
}

func TestReturn3(t *testing.T) {
	t.Run("no error", func(t *testing.T) {
		var v1 string
		var v2 int
		var v3 bool
		assertNoPanic(t, func() {
			v1, v2, v3 = Return3("hello", 42, true, nil)
		})
		if v1 != "hello" || v2 != 42 || v3 != true {
			t.Errorf("Expected ('hello', 42, true), got (%q, %d, %t)", v1, v2, v3)
		}
	})

	t.Run("regular error", func(t *testing.T) {
		testErr := errors.New("test error")
		assertPanics(t, func() {
			Return3("hello", 42, true, testErr)
		}, "test error")
	})

	t.Run("context canceled error", func(t *testing.T) {
		var v1 string
		var v2 int
		var v3 bool
		assertNoPanic(t, func() {
			v1, v2, v3 = Return3("hello", 42, true, context.Canceled)
		})
		if v1 != "hello" || v2 != 42 || v3 != true {
			t.Errorf("Expected ('hello', 42, true), got (%q, %d, %t)", v1, v2, v3)
		}
	})
}

func TestReturn4(t *testing.T) {
	t.Run("no error", func(t *testing.T) {
		var v1 string
		var v2 int
		var v3 bool
		var v4 float64
		assertNoPanic(t, func() {
			v1, v2, v3, v4 = Return4("hello", 42, true, 3.14, nil)
		})
		if v1 != "hello" || v2 != 42 || v3 != true || v4 != 3.14 {
			t.Errorf("Expected ('hello', 42, true, 3.14), got (%q, %d, %t, %f)", v1, v2, v3, v4)
		}
	})

	t.Run("regular error", func(t *testing.T) {
		testErr := errors.New("test error")
		assertPanics(t, func() {
			Return4("hello", 42, true, 3.14, testErr)
		}, "test error")
	})
}

func TestReturn5(t *testing.T) {
	t.Run("no error", func(t *testing.T) {
		var v1 string
		var v2 int
		var v3 bool
		var v4 float64
		var v5 byte
		assertNoPanic(t, func() {
			v1, v2, v3, v4, v5 = Return5("hello", 42, true, 3.14, byte(255), nil)
		})
		if v1 != "hello" || v2 != 42 || v3 != true || v4 != 3.14 || v5 != 255 {
			t.Errorf("Expected ('hello', 42, true, 3.14, 255), got (%q, %d, %t, %f, %d)", v1, v2, v3, v4, v5)
		}
	})

	t.Run("regular error", func(t *testing.T) {
		testErr := errors.New("test error")
		assertPanics(t, func() {
			Return5("hello", 42, true, 3.14, byte(255), testErr)
		}, "test error")
	})
}

func TestPanicOnNonCancelledError(t *testing.T) {
	t.Run("nil error", func(t *testing.T) {
		assertNoPanic(t, func() {
			panicOnNonCancelledError(nil)
		})
	})

	t.Run("regular error", func(t *testing.T) {
		testErr := errors.New("test error")
		assertPanics(t, func() {
			panicOnNonCancelledError(testErr)
		}, "test error")
	})

	t.Run("context canceled error", func(t *testing.T) {
		assertNoPanic(t, func() {
			panicOnNonCancelledError(context.Canceled)
		})
	})

	t.Run("wrapped context canceled error", func(t *testing.T) {
		wrappedErr := errors.New("wrapped: context canceled")
		assertPanics(t, func() {
			panicOnNonCancelledError(wrappedErr)
		}, "wrapped: context canceled")
	})

	t.Run("error that contains context.Canceled", func(t *testing.T) {
		// Create an error that wraps context.Canceled properly using errors.Is
		wrappedCanceled := &contextError{cause: context.Canceled}
		assertNoPanic(t, func() {
			panicOnNonCancelledError(wrappedCanceled)
		})
	})
}

// Benchmark tests
func BenchmarkReturn(b *testing.B) {
	for i := 0; i < b.N; i++ {
		_ = Return("test", nil)
	}
}

func BenchmarkReturn2(b *testing.B) {
	for i := 0; i < b.N; i++ {
		_, _ = Return2("test", 42, nil)
	}
}

func BenchmarkReturnNothing(b *testing.B) {
	for i := 0; i < b.N; i++ {
		ReturnNothing(nil)
	}
}

func BenchmarkPanicOnNonCancelledError(b *testing.B) {
	for i := 0; i < b.N; i++ {
		panicOnNonCancelledError(nil)
	}
}

func BenchmarkPanicOnNonCancelledErrorWithContextCanceled(b *testing.B) {
	for i := 0; i < b.N; i++ {
		panicOnNonCancelledError(context.Canceled)
	}
}

// Additional edge case tests
func TestEdgeCases(t *testing.T) {
	t.Run("Return with nil value", func(t *testing.T) {
		var result *string
		assertNoPanic(t, func() {
			result = Return[*string](nil, nil)
		})
		if result != nil {
			t.Error("Expected nil result")
		}
	})

	t.Run("Return with zero values", func(t *testing.T) {
		var intResult int
		var stringResult string
		var boolResult bool
		assertNoPanic(t, func() {
			intResult = Return(0, nil)
			stringResult = Return("", nil)
			boolResult = Return(false, nil)
		})
		if intResult != 0 || stringResult != "" || boolResult != false {
			t.Error("Zero values not handled correctly")
		}
	})

	t.Run("Multiple consecutive calls", func(t *testing.T) {
		assertNoPanic(t, func() {
			_ = Return("first", nil)
			_ = Return("second", nil)
			_ = Return("third", nil)
		})
	})
}

// Example tests for documentation
func ExampleReturn() {
	// Using Return with a function that might fail
	result := Return("success", nil)
	_ = result // Use the result to avoid unused variable
	// Function doesn't panic, execution continues
}

func ExampleReturn2() {
	// Using Return2 with a function that returns two values
	name, age := Return2("John", 30, nil)
	_, _ = name, age // Use the variables to avoid unused variable warning
	// Function doesn't panic, execution continues
}

func ExampleReturnNothing() {
	// Using ReturnNothing when you only care about the error
	ReturnNothing(nil) // No panic, continues execution
}
