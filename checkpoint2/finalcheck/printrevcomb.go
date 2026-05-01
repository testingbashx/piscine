package main

import "fmt"

func main() {
	firstTime := true
	for i := 9; i > 0; i-- {
		for j := i - 1; j > 0; j-- {
			for k := j - 1; k > 0; k-- {
				if !firstTime {
					fmt.Print(", ")
				}
				fmt.Printf("%d%d%d", i, j, k)
				firstTime = false
			}
		}
	}
	fmt.Println()
}
