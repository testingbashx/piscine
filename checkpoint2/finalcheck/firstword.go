package main

import "fmt"

func FirstWord(s string) string {
	res := ""
	i := 0

	for i < len(s) && s[i] == ' ' {
		i++
	}

	for i < len(s) && s[i] != ' ' {
		res += string(s[i])
		i++
	}
	return res + "\n"
}

func main() {
	fmt.Print(FirstWord("hello there"))
	fmt.Print(FirstWord(""))
	fmt.Print(FirstWord("hello   .........  bye"))
}
