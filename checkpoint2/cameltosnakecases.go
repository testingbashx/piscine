package main

import "fmt"

func CamelToSnakeCases(s string) string {
	if len(s) == 0 {
		return ""
	}

	for i := 0; i < len(s); i++ {
		c := s[i]

		if !((c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z')) {
			return s
		}

		if i > 0 && IsUpper(c) && IsUpper(s[i-1]) {
			return s
		}
	}

	if IsUpper(s[len(s)-1]) {
		return s
	}

	result := ""

	for i := 0; i < len(s); i++ {
		c := s[i]

		if i > 0 && IsUpper(c) {
			result += "_"
		}
		result += string(c)
	}
	return  result
}

func IsUpper(b byte) bool {
	return b >= 'A' && b <= 'Z'
}

func main() {
	fmt.Println(CamelToSnakeCases("HelloWorld"))
	fmt.Println(CamelToSnakeCases("helloWorld"))
	fmt.Println(CamelToSnakeCases("camelCase"))
	fmt.Println(CamelToSnakeCases("CAMELtoSnackCASE"))
	fmt.Println(CamelToSnakeCases("camelToSnakeCase"))
	fmt.Println(CamelToSnakeCases("hey2"))
}