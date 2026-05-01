package main

import "fmt"

func WeAreUnique(str1, str2 string) int {
	if str1 == "" && str2 == "" {
		return -1
	}

	m1 := make(map[rune]bool)
	m2 := make(map[rune]bool)

	for _, char := range str1 {
		m1[char] = true
	}

	for _, char := range str2 {
		m2[char] = true
	}

	count := 0

	for _, char := range str1 {
		if !m2[char] {
			count++
		}
	}

		for _, char := range str2 {
			if !m1[char] {
				count++
			}
		}

	if str1 == str2 {
		return 0
	}

	return count
}

func main() {
	fmt.Println(WeAreUnique("foo", "boo"))
	fmt.Println(WeAreUnique("", ""))
	fmt.Println(WeAreUnique("abc", "def"))
}
