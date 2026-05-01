package quad
package main

import "github.com/01-edu/z01"

func QuadA(x, y int) {
 for row := 1; row <= y; row++ {
	if (row == 1 && y == 1 ) ||
		(row == 1 && y == 5) ||
		(row == 3 && y == 1) ||
		(row == 3 && y == 5) {
			z01.PrintRune('0')
		} else if ( row == 1 && y == 2) ||
				(row == 1 && y == 3) ||
				(row == 1 && y == 4) ||
				(row == 3 && y == 2) ||
				(row == 3 && y == 3) ||
				(row == 3 && y == 4) ||
				(row == 2 && y == 1) ||
				(row == 2 && y == 5) {
					z01.PrintRune('-')
				} else {
					z01.PrintRune(' ')
				}
 }
 z01.PrintRune('\n')
}

func main() {
	x := 5
	y := 3

	QuadA(x, y)
}