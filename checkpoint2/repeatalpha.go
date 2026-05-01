package main

import "fmt"

func RepeatAlpha(s string) string {
	result := ""

	for _, r := range s {
		repeat := 1

		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') {
			if r >= 'a' && r <= 'z' {
				repeat += int(r - 'a' + 1)
			} else {
				repeat += int(r - 'A' + 1)
			}
		}

		for i := 1; i < repeat; i++ {
			result += string(r)
		}
	}
	return result
}

func main() {
	fmt.Println(RepeatAlpha("abc"))
	fmt.Println(RepeatAlpha("Choumi."))
	fmt.Println(RepeatAlpha(""))
	fmt.Println(RepeatAlpha("abacadaba 01!"))
}
