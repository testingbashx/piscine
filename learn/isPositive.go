package main

import "fmt"

func IsPositive(nb int) {
	if nb >= 0 {
		fmt.Println("Positive")
	} else {
		fmt.Println("Negative")
	}
}

// func main() {
// 	IsPositive(-2)
// }