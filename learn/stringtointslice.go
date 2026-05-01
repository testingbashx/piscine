package main

import "fmt"

func StringToIntSlice(str string) []int {
	var result []int

	for i := 0; i < len(str); i++ {
		result = append(result, int(str[i]))
	}

	return result
}

// func main() {
// 	fmt.Println(StringToIntSlice("A quick brown fox jumps over the lazy dog"))
// 	fmt.Println(StringToIntSlice("Converted this string into an int"))
// 	fmt.Println(StringToIntSlice("hello THERE"))
// }
