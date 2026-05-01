package main

import "fmt"

func HashCode(dec string) string {
	length := len(dec)
	result := ""

	for _, char := range dec {
		value := (int(char) + length) % 127

		if value < 33 {
			value += 33
		}
		result += string(rune(value))
	}

	return result
}

func main() {
	fmt.Println(HashCode("A"))
	fmt.Println(HashCode("AB"))
	fmt.Println(HashCode("BAC"))
	fmt.Println(HashCode("Hello World"))
}
