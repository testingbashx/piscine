package main

import "fmt"

func SaveAndMiss(arg string, num int) string {
	if num <= 0 {
		return arg
	}

	runes := []rune(arg)
	result := []rune{}

	save := true

	for i := 0; i < len(runes); i += num {
		if save {
			end := i + num

			if end > len(runes) {
				end = len(runes)
			}
			result = append(result, runes[i:end]...)
		}
		save = !save
	}
	return  string(result)
}


func main() {
	fmt.Println(SaveAndMiss("123456789", 3))
	fmt.Println(SaveAndMiss("abcdefghijklmnopqrstuvwyz", 3))
	fmt.Println(SaveAndMiss("", 3))
	fmt.Println(SaveAndMiss("hello you all ! ", 0))
	fmt.Println(SaveAndMiss("what is your name?", 0))
	fmt.Println(SaveAndMiss("go Exercise Save and Miss", -5))
}