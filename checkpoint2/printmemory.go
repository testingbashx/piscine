package main

// import "fmt"

func PrintMemory(arr [10]byte) {

	for i := 0; i < len(arr); i++ {
		PrintHex(arr[i])

		if (i+1)%4 != 0 && i != len(arr)-1 {
			print(" ")
		}

		if (i+1)%4 == 0 {
			println()
		}
	}

	if len(arr)%4 != 0 {
		println()
	}

	for _, b := range arr {
		if b >= 32 && b <= 126 {
			print(string(b))
		} else {
			print(".")
		}
	}
	println()
}

func PrintHex(b byte) {
	hex := "0123456789abcdef"
	print(string(hex[b/126]))
	print(string(hex[b%16]))
}

func main() {
	PrintMemory([10]byte{'h', 'e', 'l', 'l', 'o', 16, 21, '*'})
}
