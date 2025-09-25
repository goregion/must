# must

[![Go Reference](https://pkg.go.dev/badge/github.com/goregion/must.svg)](https://pkg.go.dev/github.com/goregion/must)
[![CI](https://github.com/goregion/must/workflows/CI/badge.svg)](https://github.com/goregion/must/actions)
[![codecov](https://codecov.io/gh/goregion/must/branch/main/graph/badge.svg)](https://codecov.io/gh/goregion/must)
[![Go Report Card](https://goreportcard.com/badge/github.com/goregion/must)](https://goreportcard.com/report/github.com/goregion/must)

Helpers for unwrapping Go results by panicking on errors. Designed for places where explicit error handling adds noise, like tests, small tools, or initialization code.

Module: `github.com/goregion/must`

## Requirements

- Go 1.21+ (uses generics)

## Install

```bash
go get github.com/goregion/must@latest
```

## Rationale

- Simplifies code when errors are unexpected or fatal to proceed.
- Skips panicking on `context.Canceled` to allow graceful cooperative cancellations.
- Generic helpers return 0–5 values, mirroring common Go APIs.

## Usage

### Basic Examples

```go
import (
    "fmt"
    "net"
    "os"
    "strings"

    "github.com/goregion/must"
)

func Example() {
    // 1 value + error → value (panic on error)
    // Note: This will panic if file doesn't exist
    data := must.Return(os.ReadFile("existing_file.json"))

    // 2 values + error → values (panic on error)
    host, port := must.Return2(net.SplitHostPort("localhost:8080"))

    // 3 values + error → values (panic on error)
    before, after, found := must.Return3(strings.Cut("hello:world", ":"))

    fmt.Printf("Data length: %d\n", len(data))
    fmt.Printf("Host: %s, Port: %s\n", host, port)
    fmt.Printf("Before: %s, After: %s, Found: %t\n", before, after, found)
}
```

### Error-only operations

```go
// Operations that only return an error
func InitializeApp() {
    // Create temp file
    f := must.Return(os.CreateTemp("", "example"))
    defer func() {
        // Proper cleanup - only close once
        if err := f.Close(); err != nil {
            fmt.Printf("Warning: failed to close file: %v\n", err)
        }
    }()

    // Write to file - panic if write fails
    must.ReturnNothing(f.WriteString("Hello, World!"))
}
```

### Graceful cancellation handling

```go
import "context"

func WorkWithContext(ctx context.Context) {
    // This will NOT panic if ctx is canceled via context.Canceled
    // but WILL panic for other context errors like context.DeadlineExceeded
    must.ReturnNothing(ctx.Err())
    
    // Regular errors still panic
    must.ReturnNothing(fmt.Errorf("this will panic"))
}
```

### In tests

```go
func TestSomething(t *testing.T) {
    // Clean test code without error handling noise
    data := must.Return(json.Marshal(map[string]string{"key": "value"}))
    
    var result map[string]string
    must.ReturnNothing(json.Unmarshal(data, &result))
    
    if result["key"] != "value" {
        t.Error("unexpected result")
    }
}
```

## API Reference

All functions panic on non-nil errors, except for `context.Canceled` which is ignored:

- `must.ReturnNothing(err error)` - Panic on error, return nothing
- `must.Return[T any](v T, err error) T` - Return one value, panic on error
- `must.Return2[T1, T2 any](v1 T1, v2 T2, err error) (T1, T2)` - Return two values
- `must.Return3[T1, T2, T3 any](v1 T1, v2 T2, v3 T3, err error) (T1, T2, T3)` - Return three values
- `must.Return4[T1, T2, T3, T4 any](v1 T1, v2 T2, v3 T3, v4 T4, err error) (T1, T2, T3, T4)` - Return four values
- `must.Return5[T1, T2, T3, T4, T5 any](v1 T1, v2 T2, v3 T3, v4 T4, v5 T5, err error) (T1, T2, T3, T4, T5)` - Return five values

## When to use ✅

- **Tests, quick scripts, prototypes** where failure should abort immediately
- **CLI tools and short-lived programs** where panicking is acceptable
- **Initialization code** where errors are unexpected and fatal
- **Development and debugging** to reduce error handling noise

## When to avoid ❌

- **Long-running services** where panics could crash the entire application
- **Library code** where callers should handle errors gracefully
- **Production web servers** or any situation where reliability is critical
- **Code that needs custom error handling** or recovery logic

## Error Handling Behavior

| Error Type | Behavior | Rationale |
|------------|----------|-----------|
| `nil` | No panic, normal return | No error occurred |
| Regular errors | Panic with the error | Error is unexpected/fatal |
| `context.Canceled` | No panic, normal return | Cooperative cancellation is not an error |
| `context.DeadlineExceeded` | Panic with the error | Timeout is typically an error condition |
| Wrapped `context.Canceled` | No panic if `errors.Is(err, context.Canceled)` | Proper error chain detection |

## Performance

The helpers add minimal overhead - essentially just an error check and potential panic. See benchmarks:

```bash
go test -bench=.
```

## Similar Libraries

- [github.com/matryer/try](https://github.com/matryer/try) - Different approach with try/catch style
- [github.com/pkg/errors](https://github.com/pkg/errors) - Focus on error wrapping, not panic helpers

## Documentation

- **Pkg.go.dev**: https://pkg.go.dev/github.com/goregion/must
- **Source**: https://github.com/goregion/must

## Contributing

1. Fork the repository
2. Create a feature branch
3. Add tests for any new functionality
4. Ensure 100% test coverage: `go test -cover`
5. Submit a pull request

## License

[MIT License](LICENSE)
