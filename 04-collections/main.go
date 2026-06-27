// Run with: go run ./04-collections
package main

import (
	"fmt"
	"sort"
	"strings"
)

func main() {
	fmt.Println("== 04 COLLECTIONS ==")
	arrays()
	slices()
	maps()
	stringsAndRunes()
}

func arrays() {
	fmt.Println("\n-- arrays (fixed size, rarely used directly) --")

	// An array's length is part of its type: [3]int is different from [4]int.
	var a [3]int          // zero value: [0 0 0]
	a[0] = 10
	b := [3]int{1, 2, 3}  // literal
	c := [...]int{1, 2}   // [...] = "count the elements for me" => [2]int
	fmt.Println(a, b, c, len(b))

	// You'll almost always use SLICES instead of arrays.
}

func slices() {
	fmt.Println("\n-- slices (the workhorse — like ArrayList) --")

	// A slice is a dynamically-sized, flexible view into an array.
	// JAVA: think ArrayList<Integer>, but it's a lightweight value (ptr,len,cap).
	s := []int{1, 2, 3} // slice literal — note: NO size in the brackets

	// append returns a (possibly new) slice — ALWAYS reassign the result.
	s = append(s, 4, 5)
	fmt.Println("after append:", s, "len:", len(s), "cap:", cap(s))

	// Slicing: s[low:high] — includes low, excludes high (half-open).
	fmt.Println("s[1:3] =", s[1:3]) // elements at index 1,2
	fmt.Println("s[:2]  =", s[:2])  // from start
	fmt.Println("s[3:]  =", s[3:])  // to end

	// make: pre-allocate a slice with length and capacity (perf-friendly).
	buf := make([]int, 0, 10) // len 0, cap 10
	buf = append(buf, 99)
	fmt.Println("made slice:", buf, "len:", len(buf), "cap:", cap(buf))

	// GOTCHA: slices share underlying memory. Modifying a sub-slice can affect
	// the original. Copy if you need independence:
	src := []int{1, 2, 3}
	dst := make([]int, len(src))
	copy(dst, src)
	dst[0] = 100
	fmt.Println("src:", src, "dst:", dst) // src unchanged

	// 2D slice (slice of slices).
	grid := [][]int{{1, 2}, {3, 4}}
	fmt.Println("grid:", grid)

	// Sorting.
	nums := []int{3, 1, 2}
	sort.Ints(nums)
	fmt.Println("sorted:", nums)
}

func maps() {
	fmt.Println("\n-- maps (key/value — like HashMap) --")

	// JAVA: HashMap<String,Integer>. Maps are reference types; use make or a literal.
	ages := map[string]int{
		"alice": 30,
		"bob":   25,
	}
	ages["carol"] = 28 // insert/update
	fmt.Println(ages["alice"])

	// The "comma ok" idiom: check if a key exists (vs. getting the zero value).
	if age, ok := ages["dave"]; ok {
		fmt.Println("dave is", age)
	} else {
		fmt.Println("no dave in map (zero value would be 0)")
	}

	delete(ages, "bob") // remove a key
	fmt.Println("len:", len(ages))

	// Ranging a map — ORDER IS RANDOM by design. Sort keys if you need order.
	keys := make([]string, 0, len(ages))
	for k := range ages {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		fmt.Printf("%s=%d ", k, ages[k])
	}
	fmt.Println()

	// A "set" in Go is just a map with empty-struct values (uses no memory).
	seen := map[string]struct{}{}
	seen["x"] = struct{}{}
	_, exists := seen["x"]
	fmt.Println("x in set?", exists)
}

func stringsAndRunes() {
	fmt.Println("\n-- strings & runes --")

	s := "héllo" // contains a multi-byte character

	// len() counts BYTES, not characters!
	fmt.Println("byte length:", len(s))

	// Range over a string yields runes (Unicode code points) + byte index.
	for i, r := range s {
		fmt.Printf("[%d]=%c ", i, r)
	}
	fmt.Println()

	// To count characters, convert to []rune.
	fmt.Println("rune count:", len([]rune(s)))

	// The strings package has all the helpers you'd expect.
	fmt.Println(strings.ToUpper("go"))
	fmt.Println(strings.Contains("golang", "lang"))
	fmt.Println(strings.Split("a,b,c", ","))
	fmt.Println(strings.Join([]string{"x", "y"}, "-"))
	fmt.Println(strings.TrimSpace("  padded  "))

	// Building strings efficiently — use strings.Builder, not += in a loop.
	// JAVA: this is Go's StringBuilder.
	var sb strings.Builder
	for i := 0; i < 3; i++ {
		fmt.Fprintf(&sb, "%d,", i)
	}
	fmt.Println("built:", sb.String())

	// EXERCISE 1: Given []int{5,2,8,1}, print it sorted descending (hint: sort.Sort or sort.Slice).
	// EXERCISE 2: Count word frequencies in "the cat sat on the mat" using a map.
	// EXERCISE 3: Reverse the string "hello" correctly using []rune.
}
