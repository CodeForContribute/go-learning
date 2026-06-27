// Run with: go run ./09-stdlib
//
// Go's standard library is large and high-quality — you can build real services
// with almost no third-party dependencies. This tours the pieces you'll use daily.
package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

func main() {
	fmt.Println("== 09 STANDARD LIBRARY ==")
	jsonDemo()
	filesDemo()
	timeDemo()
	// (HTTP client lives in chapter 10 alongside the server.)
}

// Struct tags (the `json:"..."` part) control how fields map to JSON keys.
// JAVA: like Jackson's @JsonProperty, but built into the language toolchain.
type Article struct {
	Title    string   `json:"title"`
	Views    int      `json:"views"`
	Tags     []string `json:"tags"`
	Internal string   `json:"-"`                // "-" means: never serialize this
	Author   string   `json:"author,omitempty"` // omit if empty
}

func jsonDemo() {
	fmt.Println("\n-- JSON (encoding/json) --")

	// Marshal: struct -> JSON bytes.
	a := Article{Title: "Learn Go", Views: 100, Tags: []string{"go", "tutorial"}}
	data, _ := json.Marshal(a)
	fmt.Println("  marshaled:", string(data))

	// MarshalIndent for pretty output.
	pretty, _ := json.MarshalIndent(a, "  ", "  ")
	fmt.Println("  pretty:\n  " + string(pretty))

	// Unmarshal: JSON bytes -> struct. Pass a POINTER so it can fill the struct.
	input := []byte(`{"title":"From JSON","views":42,"tags":["x"],"author":"me"}`)
	var parsed Article
	if err := json.Unmarshal(input, &parsed); err != nil {
		fmt.Println("  parse error:", err)
		return
	}
	fmt.Printf("  parsed: %+v\n", parsed)

	// For ad-hoc/unknown JSON, unmarshal into map[string]any.
	var generic map[string]any
	json.Unmarshal(input, &generic)
	fmt.Println("  title via map:", generic["title"])
}

func filesDemo() {
	fmt.Println("\n-- files (os) --")

	// Use the scratch temp dir so we don't litter the repo.
	dir := os.TempDir()
	path := filepath.Join(dir, "go-learning-demo.txt")

	// Write a whole file in one call.
	content := []byte("hello from Go\nsecond line\n")
	if err := os.WriteFile(path, content, 0644); err != nil {
		fmt.Println("  write error:", err)
		return
	}
	fmt.Println("  wrote", path)

	// Read a whole file in one call.
	read, err := os.ReadFile(path)
	if err != nil {
		fmt.Println("  read error:", err)
		return
	}
	fmt.Printf("  read back %d bytes:\n%s", len(read), read)

	// Clean up.
	os.Remove(path)
	fmt.Println("  cleaned up")

	// For large files / streaming, use os.Open + bufio.Scanner instead of ReadFile.
}

func timeDemo() {
	fmt.Println("\n-- time --")

	now := time.Now()
	fmt.Println("  now:", now.Format("2006-01-02 15:04:05"))
	// ^ Go's reference layout is the date Mon Jan 2 15:04:05 MST 2006. Weird but true.

	// Durations are a real type — arithmetic is type-safe.
	d := 2*time.Hour + 30*time.Minute
	fmt.Println("  duration:", d)

	// Measure elapsed time.
	start := time.Now()
	// ... pretend work ...
	fmt.Println("  elapsed:", time.Since(start))

	// Parse and add.
	t, _ := time.Parse("2006-01-02", "2026-06-27")
	fmt.Println("  +1 week:", t.AddDate(0, 0, 7).Format("2006-01-02"))

	// EXERCISE 1: Add a `PublishedAt time.Time` field to Article and marshal it.
	// EXERCISE 2: Read a file line-by-line with bufio.NewScanner(os.Stdin or a file).
	// EXERCISE 3: Unmarshal a JSON array `[{...},{...}]` into a []Article.
}
