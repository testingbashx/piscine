package main

import "fmt"

func DealAPackOfCards(deck []int) {
	cardPerPlayer := len(deck) / 4

	for i := 0; i < 4; i++ {
		start := i * cardPerPlayer
		end := start + cardPerPlayer

		fmt.Printf("Player %d: ", i+1)

		for j := start; j < end; j++ {
			fmt.Printf("%d", deck[j])

			if j != end-1 {
				fmt.Printf(", ")
			}
		}
		fmt.Println()
	}
}

// func main() {
// 	deck := []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12}
// 	DealAPackOfCards(deck)
// }
