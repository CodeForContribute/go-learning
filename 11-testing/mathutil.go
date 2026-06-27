// Package mathutil is a tiny library we test in mathutil_test.go.
// Note this is NOT package main — testing usually targets library packages.
//
// Run the tests with:
//   go test ./11-testing            # quiet
//   go test -v ./11-testing         # verbose, shows each test
//   go test -run Fib ./11-testing   # run only tests matching "Fib"
//   go test -bench . ./11-testing   # run benchmarks
//   go test -cover ./11-testing     # show coverage %
package mathutil

import "errors"

// Add returns the sum of two ints.
func Add(a, b int) int {
	return a + b
}

// Fib returns the nth Fibonacci number (Fib(0)=0, Fib(1)=1).
func Fib(n int) int {
	if n < 2 {
		return n
	}
	a, b := 0, 1
	for i := 2; i <= n; i++ {
		a, b = b, a+b
	}
	return b
}

// ErrEmpty is returned by Max when the input slice is empty.
var ErrEmpty = errors.New("empty slice")

// Max returns the largest value in nums, or an error if nums is empty.
func Max(nums []int) (int, error) {
	if len(nums) == 0 {
		return 0, ErrEmpty
	}
	m := nums[0]
	for _, n := range nums {
		if n > m {
			m = n
		}
	}
	return m, nil
}
