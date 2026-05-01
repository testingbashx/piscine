package main

import (
	"os"
	"github.com/01-edu/z01"
)

func main() {
	//catches user arguments
		args := os.Args[1:]
	// Invalidate it if it is less than 2
		if len(args) != 2 {
			return
		}

		str1 := args[0] // The string we want to find
		str2 := args[1] // String we will search through

		i := 0 // Index pointer -> str1
		j := 0 // Index pointer -> str2

		//Loop through cos we have not got to end of str1 & str2
		for i < len(str1) && j < len(str2) {
			if str1[i] == str2[j] {
				i++
			}
			j++
		}

		// i -> length of str1, found all char in order
		if i == len(str1) {
			// Print found string char by char
			for _, char := range str1 {
				z01.PrintRune(char)
			}
			z01.PrintRune('\n')
		}
}