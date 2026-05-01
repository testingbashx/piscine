package main

import "github.com/01-edu/z01"

func QuadA(x, y int) {
	if x <= 0 || y <= 0 {
		return
	}

	for h := 1; h <= y; h++ {
		for w := 1; w <= x; w++ {
			if (h == 1 && w == 1) || (h == 1 && w == x) || (h == y && w == 1) || (h == y && w == x) {
				z01.PrintRune('o')
			} else if h == 1 || h == y {
				z01.PrintRune('-')
			} else if w == 1 || w == x {
				z01.PrintRune('|')
			} else {
				z01.PrintRune(' ')
			}
		}
		z01.PrintRune('\n')
	}
}
