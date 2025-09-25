package must_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net"
	"os"
	"time"

	"github.com/goregion/must"
)

// ExampleReturnNothing demonstrates using must.ReturnNothing for error-only operations.
func ExampleReturnNothing() {
	// Create a temporary file for demonstration
	file := must.Return(os.CreateTemp("", "example"))
	defer os.Remove(file.Name())

	// Write to file - will panic if write fails
	_, err := file.WriteString("Hello, World!")
	must.ReturnNothing(err)

	// Close file - will panic if close fails
	must.ReturnNothing(file.Close())

	fmt.Println("File operations completed successfully")
	// Output: File operations completed successfully
}

// ExampleReturn demonstrates using must.Return for single value returns.
func ExampleReturn() {
	// Create a temporary file with some JSON data
	file := must.Return(os.CreateTemp("", "example"))
	defer os.Remove(file.Name())

	data := `{"name": "John", "age": 30}`
	must.ReturnNothing(os.WriteFile(file.Name(), []byte(data), 0644))

	// Read file - will panic on error
	content := must.Return(os.ReadFile(file.Name()))

	fmt.Printf("Read %d bytes\n", len(content))
	// Output: Read 27 bytes
}

// ExampleReturn2 demonstrates using must.Return2 for dual value returns.
func ExampleReturn2() {
	// Split host and port - will panic on malformed input
	host, port := must.Return2(net.SplitHostPort("localhost:8080"))

	fmt.Printf("Host: %s, Port: %s\n", host, port)
	// Output: Host: localhost, Port: 8080
}

// ExampleReturn3 demonstrates using must.Return3 for triple value returns.
func ExampleReturn3() {
	// For demonstration, let's create a function that returns 3 values + error
	getValue := func() (string, string, bool, error) {
		return "hello", "world", true, nil
	}

	// Use must.Return3 to unwrap the values
	before, after, found := must.Return3(getValue())

	fmt.Printf("Before: %s, After: %s, Found: %t\n", before, after, found)
	// Output: Before: hello, After: world, Found: true
}

// ExampleReturnNothing_contextCanceled demonstrates that context.Canceled errors don't panic.
func ExampleReturnNothing_contextCanceled() {
	ctx, cancel := context.WithCancel(context.Background())
	cancel() // Cancel the context immediately

	// This will NOT panic even though ctx.Err() returns context.Canceled
	must.ReturnNothing(ctx.Err())

	fmt.Println("Context cancellation handled gracefully")
	// Output: Context cancellation handled gracefully
}

// ExampleReturn_jsonProcessing demonstrates using must in JSON processing.
func ExampleReturn_jsonProcessing() {
	// Create sample data
	data := map[string]interface{}{
		"name":    "Alice",
		"age":     25,
		"active":  true,
		"hobbies": []string{"reading", "coding"},
	}

	// Marshal to JSON - will panic on error
	jsonBytes := must.Return(json.Marshal(data))

	// Unmarshal back - will panic on error
	var result map[string]interface{}
	must.ReturnNothing(json.Unmarshal(jsonBytes, &result))

	fmt.Printf("Name: %s, Age: %.0f\n", result["name"], result["age"])
	// Output: Name: Alice, Age: 25
}

// ExampleReturnNothing_timeout demonstrates handling timeout vs cancellation.
func ExampleReturnNothing_timeout() {
	// This example shows the difference between cancellation and timeout

	// 1. Cancellation doesn't panic
	ctx1, cancel1 := context.WithCancel(context.Background())
	cancel1()
	must.ReturnNothing(ctx1.Err()) // Won't panic

	// 2. Timeout would panic (but we can't easily demonstrate without waiting)
	ctx2, cancel2 := context.WithTimeout(context.Background(), time.Nanosecond)
	defer cancel2()
	time.Sleep(time.Millisecond) // Ensure timeout

	// This would panic with context.DeadlineExceeded, so we handle it differently
	if err := ctx2.Err(); err != context.Canceled {
		fmt.Printf("Timeout error would panic: %v\n", err)
	}

	fmt.Println("Cancellation handled, timeout would panic")
	// Output: Timeout error would panic: context deadline exceeded
	// Cancellation handled, timeout would panic
}
