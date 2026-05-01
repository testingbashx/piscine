package main

import "fmt"

func iteractiveCalc(index int) int {
	result := 0
	for i := 0; i < index + 1; i++ {
		result = result + i
	}

	return result
}

func recursiveCalc(index int) int {
	if index == 1 {
		return 1
	}

	if index > 1 {
		return index + recursiveCalc(index - 1)
	}

	return 0
}

// func main() {
// 	result1 := 0 + 1 + 2 + 3 + 4 + 5 + 6 + 7 + 8 + 9 + 10 + 11 + 12 + 13
// 	fmt.Println(result1)

// 	result2 := iteractiveCalc(13)
// 	fmt.Printf("My iteractive function is: %v \n", result2)

// 	result3 := iteractiveCalc(13)
// 	fmt.Printf("My recursive function is: %v \n", result3)
// }