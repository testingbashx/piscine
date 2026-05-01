package main

import ( 
	 "strings"
	 "fmt"
)

func ShoppingSummaryCounter(str string) map[string]int {
	words := strings.Fields(str)

	result := make(map[string]int)

	for _, word := range words {
		result[word]++
	}
	return result
}

// func main() {
// 	summary := "Burger Water Carrot Coffee Water Water Chips Carrot Carrot Burger Carrot Water"
// 	for index, element := range ShoppingSummaryCounter(summary) {
// 		fmt.Println(index, "=>", element)
// 	}
// }