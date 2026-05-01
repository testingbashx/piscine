package main

import "fmt"

func main() {
	firstIteration := true 

	for i := 9; i >= 2; i-- {
		for j := i - 1; j >= 1; j-- {
			for k := j - 1; k >= 0; k-- {
				if !firstIteration {
					fmt.Print(", ")
				}
				fmt.Printf("%d%d%d", i, j, k)
				firstIteration = false
			}
		}
	}
	fmt.Println()
}