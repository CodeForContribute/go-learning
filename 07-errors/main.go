// Run with: go run ./07-errors
package main

import (
	"errors"
	"fmt"
	"strconv"
)

func main() {
	fmt.Println("== 07 ERRORS ==")
	errorsAreValues()
	wrapping()
	sentinelErrors()
	customErrors()
}

// THE GO PHILOSOPHY: errors are ordinary values, returned (not thrown).
// There are no checked/unchecked exceptions for normal failures.
// JAVA: instead of `throws IOException`, a Go function returns `(T, error)`.
// You handle errors right where they happen with `if err != nil`.

func errorsAreValues() {
	fmt.Println("\n-- errors are values --")

	// strconv.Atoi returns (int, error). Always check the error.
	n, err := strconv.Atoi("123")
	if err != nil {
		fmt.Println("parse failed:", err)
		return
	}
	fmt.Println("parsed:", n)

	// Now a failing case:
	if _, err := strconv.Atoi("not-a-number"); err != nil {
		fmt.Println("expected failure:", err)
	}

	// Create simple errors with errors.New or fmt.Errorf.
	err1 := errors.New("something broke")
	err2 := fmt.Errorf("failed for user %d", 42)
	fmt.Println(err1)
	fmt.Println(err2)
}

func wrapping() {
	fmt.Println("\n-- wrapping errors (add context) --")

	// As an error travels up your call stack, wrap it with context using %w.
	// This keeps the original error retrievable while adding a breadcrumb trail.
	readConfig := func() error {
		return errors.New("file not found")
	}
	startup := func() error {
		if err := readConfig(); err != nil {
			return fmt.Errorf("startup failed: %w", err) // %w WRAPS err
		}
		return nil
	}

	err := startup()
	fmt.Println(err) // "startup failed: file not found"

	// errors.Unwrap peels one layer.
	fmt.Println("unwrapped:", errors.Unwrap(err))
}

// Sentinel errors: predefined error values you can compare against.
var ErrNotFound = errors.New("not found")

func lookup(id int) (string, error) {
	db := map[int]string{1: "alice", 2: "bob"}
	name, ok := db[id]
	if !ok {
		return "", fmt.Errorf("lookup id %d: %w", id, ErrNotFound)
	}
	return name, nil
}

func sentinelErrors() {
	fmt.Println("\n-- errors.Is (compare to a sentinel) --")

	_, err := lookup(99)
	// errors.Is walks the wrap chain to find a match. Don't use == on wrapped errors!
	if errors.Is(err, ErrNotFound) {
		fmt.Println("handled: that id does not exist")
	}
}

// Custom error type: any type with an Error() string method is an `error`.
type ValidationError struct {
	Field string
	Msg   string
}

func (e *ValidationError) Error() string {
	return fmt.Sprintf("validation failed on %q: %s", e.Field, e.Msg)
}

func validateAge(age int) error {
	if age < 0 {
		return &ValidationError{Field: "age", Msg: "must be non-negative"}
	}
	return nil
}

func customErrors() {
	fmt.Println("\n-- errors.As (extract a custom error type) --")

	err := validateAge(-5)
	fmt.Println(err)

	// errors.As extracts a specific error type from the chain so you can read its fields.
	var ve *ValidationError
	if errors.As(err, &ve) {
		fmt.Println("offending field:", ve.Field)
	}

	// EXERCISE 1: Add an ErrUnauthorized sentinel and a function that returns it wrapped.
	// EXERCISE 2: Make a `RangeError{Min,Max,Got int}` custom error and use errors.As.
	// EXERCISE 3: Chain two %w wraps and use errors.Is to find the innermost sentinel.
	//
	// REMEMBER: handle errors once. Either handle it (log/recover) OR return it
	// (usually wrapped) — don't both log AND return the same error.
}
