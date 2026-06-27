// Tests live next to the code, in a file ending in _test.go, same package.
// Test functions are `func TestXxx(t *testing.T)`. No annotations, no framework.
// JAVA: like JUnit, but built into the language — `go test` IS the runner.
package mathutil

import (
	"errors"
	"testing"
)

// A basic test.
func TestAdd(t *testing.T) {
	got := Add(2, 3)
	want := 5
	if got != want {
		// t.Errorf reports failure but keeps going. t.Fatalf stops this test.
		t.Errorf("Add(2,3) = %d; want %d", got, want)
	}
}

// TABLE-DRIVEN TESTS: the idiomatic Go pattern. One test, many cases in a slice.
// You'll write tests this way constantly — learn this shape well.
func TestFib(t *testing.T) {
	cases := []struct {
		name string
		in   int
		want int
	}{
		{"zero", 0, 0},
		{"one", 1, 1},
		{"two", 2, 1},
		{"six", 6, 8},
		{"ten", 10, 55},
	}

	for _, tc := range cases {
		// t.Run creates a named sub-test — shows up individually in -v output.
		t.Run(tc.name, func(t *testing.T) {
			if got := Fib(tc.in); got != tc.want {
				t.Errorf("Fib(%d) = %d; want %d", tc.in, got, tc.want)
			}
		})
	}
}

// Testing the success AND error paths of a function.
func TestMax(t *testing.T) {
	t.Run("normal", func(t *testing.T) {
		got, err := Max([]int{3, 1, 4, 1, 5})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != 5 {
			t.Errorf("got %d; want 5", got)
		}
	})

	t.Run("empty returns ErrEmpty", func(t *testing.T) {
		_, err := Max(nil)
		if !errors.Is(err, ErrEmpty) {
			t.Errorf("got %v; want ErrEmpty", err)
		}
	})
}

// A BENCHMARK: `func BenchmarkXxx(b *testing.B)`. Run with `go test -bench .`.
// The loop runs b.N times; Go tunes N automatically to get a stable measurement.
func BenchmarkFib(b *testing.B) {
	for i := 0; i < b.N; i++ {
		Fib(30)
	}
}

// EXERCISE 1: Add a table-driven test for Add with negative numbers and zero.
// EXERCISE 2: Write a Min function in mathutil.go and a test for it.
// EXERCISE 3: Run `go test -cover ./11-testing` and try to reach 100% coverage.
