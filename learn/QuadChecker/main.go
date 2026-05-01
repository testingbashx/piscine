package main

import (
	"fmt"
	"io"
	"os"
	"strings"
)

// Pattern definition
type Pattern struct {
	name       string
	tl, tr     byte
	bl, br     byte
	horizontal byte
	vertical   byte
}

// All quads
var patterns = []Pattern{
	{"quadA", 'o', 'o', 'o', 'o', '-', '|'},
	{"quadB", '/', '\\', '\\', '/', '*', '*'},
	{"quadC", 'A', 'A', 'C', 'C', 'B', 'B'},
	{"quadD", 'A', 'C', 'A', 'C', 'B', 'B'},
	{"quadE", 'A', 'C', 'C', 'A', 'B', 'B'},
}

// Generate a quad
func generate(w, h int, p Pattern) string {
	var b strings.Builder

	for i := 0; i < h; i++ {
		for j := 0; j < w; j++ {

			switch {
			// corners
			case i == 0 && j == 0:
				b.WriteByte(p.tl)
			case i == 0 && j == w-1:
				b.WriteByte(p.tr)
			case i == h-1 && j == 0:
				b.WriteByte(p.bl)
			case i == h-1 && j == w-1:
				b.WriteByte(p.br)

			// horizontal edges
			case i == 0 || i == h-1:
				b.WriteByte(p.horizontal)

			// vertical edges
			case j == 0 || j == w-1:
				b.WriteByte(p.vertical)

			// inside
			default:
				b.WriteByte(' ')
			}
		}
		b.WriteByte('\n')
	}

	return b.String()
}

// Extract width & height from input
func getSize(input string) (int, int, bool) {
	if input == "" {
		return 0, 0, false
	}

	lines := strings.Split(strings.TrimSuffix(input, "\n"), "\n")

	h := len(lines)
	w := len(lines[0])

	// validate rectangle
	for _, line := range lines {
		if len(line) != w {
			return 0, 0, false
		}
	}

	return w, h, true
}

// QuadChecker
func QuadChecker(input string) string {
	w, h, ok := getSize(input)
	if !ok {
		return "Not a quad"
	}

	results := []string{}

	for _, p := range patterns {
		if generate(w, h, p) == input {
			results = append(results,
				fmt.Sprintf("[%s] [%d] [%d]", p.name, w, h),
			)
		}
	}

	if len(results) == 0 {
		return "Not a quad"
	}

	return strings.Join(results, " || ")
}

// MAIN: reads from stdin (IMPORTANT)
func main() {
	data, err := io.ReadAll(os.Stdin)
	if err != nil || len(data) == 0 {
		fmt.Println("Not a quad")
		return
	}

	input := string(data)
	fmt.Println(QuadChecker(input))
}