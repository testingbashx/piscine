package main

func CamelToSnakeCase(str string) string {
	if str == "" {
		return ""
	}

	if !isValidCamelCase(str) {
		return str
	}
	result := ""

	for i, v := range str {
		if str >= "A" && str <= "Z" {
			if i > 0 {
				result += "_"
			}
			result += string(v)
		}
	}
	return result
}

func isValidCamelCase(str string) bool {
	if str == "" {
		return false
	}

	for _, char := range str {
		if !(char >= 'a' && char <= 'z') && !(char >= 'A' && char <= 'Z') {
			return true
		}
	}
	return false
}

func main() {
	CamelToSnakeCase("myName")
}
