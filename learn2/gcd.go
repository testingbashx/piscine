package main

import "fmt"

func Gcd(a, b uint) uint {
	if a == 0 || b == 0 {
		return 0
	}

	for b != 0 {
		a, b = b, a%b
	}
	return a
}

func LastWord(s string) string {
	runes := []rune(s)
	end := len(runes) - 1

	for end >= 0 && runes[end] == ' ' {
		end--
	}

	if end < 0 {
		return "\n"
	}

	start := end
	for start >= 0 && runes[start] != ' ' {
		start--
	}

	word := string(runes[start+1 : end + 1])

	return  word + "\n"
}

func IterativeFactorial(nb int) int {
	if nb < 0 || nb > 12 {
		return 0
	}

	result := 1

	for i := 1; i <= nb; i++ {
		result *= i
	}

	return  result
}

func RecursiveFactorial(nb int) int {
	if nb < 0 || nb > 12 {
		return 0
	}

	if nb == 0 {
		return 1
	}

	result := nb * RecursiveFactorial(nb -1)

	// if result < 0 {
	// 	return 0
	// }

	return result
}

func IterativePower(nb, power int) int {
	if power < 0 {
		return 0
	}

	result := 1

	for i := 0; i < power; i++ {
		result *= nb
	}

	return result
}

func RecursivePower(nb, power int) int {
	if power < 0 {
		return 0
	}

	if power == 0 {
		return 1
	}
	
	result := nb * RecursivePower(nb, power - 1)

	if result < 0 {
		return 0
	}

	return result
}

func Fibonnaci(index int) int {
	if index < 0 {
		return -1
	}

	if index == 0 {
		return 0
	}

	if index == 1 {
		return 1
	}

	return Fibonnaci(index -1) + Fibonnaci(index -2)
}

func Sqrt(nb int) int {
	if nb < 0 {
		return  0
	}
	 for i := 1; i <= nb/i; i++ {
		if i*i == nb {
			return nb
		}
	 }

	 return 0
}

func IsPrime(nb int) bool {
	if nb <= 1 {
		return false
	}

	for i := 2; i*i < nb; i++ {
		if nb%i == 0 {
			return false
		}
	}
	return true
}

func main() {
	fmt.Println(Gcd(18, 9))
	fmt.Println(LastWord("How are you doing okay"))
	fmt.Println(IterativeFactorial(5))
	fmt.Println(RecursiveFactorial(5))
	fmt.Println(IterativePower(5, -2))
	fmt.Println(RecursivePower(5, -2))
	fmt.Println(Fibonnaci(5))
	fmt.Println(Sqrt(10))
	fmt.Println(IsPrime(23))
}
