package main

import "fmt"

func CamelToSnakeCase(s string) string {
	if len(s) == 0 {
		return ""
	}

	// Validations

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

	return result
}

func IsUpper(b byte) bool {
	return b >= 'A' && b <= 'Z'
}

func main() {
	fmt.Println(CamelToSnakeCase("HelloWorld"))
	fmt.Println(CamelToSnakeCase("helloWorld"))
	fmt.Println(CamelToSnakeCase("camelCase"))
	fmt.Println(CamelToSnakeCase("CAMELtoSnackCASE"))
	fmt.Println(CamelToSnakeCase("camelToSnakeCase"))
	fmt.Println(CamelToSnakeCase("hey2"))
}
