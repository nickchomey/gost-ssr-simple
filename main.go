// Package main provides a simple entry point for running template rendering examples.
// For testing and debugging, use the tests in template_test.go instead.
package main

import (
	"fmt"
)

func main() {
	fmt.Println("Template Rendering Examples")
	fmt.Println("===========================")
	fmt.Println()
	fmt.Println("Run the tests to see the template rendering in action:")
	fmt.Println()
	fmt.Println("  go test -v .//...")
	fmt.Println()
	fmt.Println("Or run specific tests:")
	fmt.Println()
	fmt.Println("  go test -v -run TestSimpleTemplate .//")
	fmt.Println("  go test -v -run TestListTemplate .//")
	fmt.Println("  go test -v -run TestConditionalTemplate .//")
	fmt.Println("  go test -v -run TestNestedTemplate .//")
	fmt.Println()
}
