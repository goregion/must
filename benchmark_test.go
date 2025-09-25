package must

import (
	"context"
	"errors"
	"testing"
)

// Benchmark functions to measure the overhead of must helpers

func BenchmarkReturnNothing(b *testing.B) {
	b.Run("no_error", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			ReturnNothing(nil)
		}
	})

	b.Run("context_canceled", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			ReturnNothing(context.Canceled)
		}
	})
}

func BenchmarkReturn(b *testing.B) {
	b.Run("no_error", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			_ = Return("test", nil)
		}
	})

	b.Run("context_canceled", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			_ = Return("test", context.Canceled)
		}
	})
}

func BenchmarkReturn2(b *testing.B) {
	b.Run("no_error", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			_, _ = Return2("test", 42, nil)
		}
	})
}

func BenchmarkReturn3(b *testing.B) {
	b.Run("no_error", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			_, _, _ = Return3("test", 42, true, nil)
		}
	})
}

func BenchmarkReturn4(b *testing.B) {
	b.Run("no_error", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			_, _, _, _ = Return4("test", 42, true, 3.14, nil)
		}
	})
}

func BenchmarkReturn5(b *testing.B) {
	b.Run("no_error", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			_, _, _, _, _ = Return5("test", 42, true, 3.14, 'x', nil)
		}
	})
}

// Compare with manual error handling
func BenchmarkManualErrorHandling(b *testing.B) {
	b.Run("manual_check", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			err := (error)(nil)
			if err != nil {
				panic(err)
			}
		}
	})

	b.Run("manual_check_with_context", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			err := context.Canceled
			if err != nil && !errors.Is(err, context.Canceled) {
				panic(err)
			}
		}
	})
}

// Benchmark the error checking function directly
func BenchmarkPanicOnNonCancelledError(b *testing.B) {
	b.Run("nil_error", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			panicOnNonCancelledError(nil)
		}
	})

	b.Run("context_canceled", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			panicOnNonCancelledError(context.Canceled)
		}
	})

	b.Run("wrapped_context_canceled", func(b *testing.B) {
		wrappedErr := &contextError{cause: context.Canceled}
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			panicOnNonCancelledError(wrappedErr)
		}
	})
}
