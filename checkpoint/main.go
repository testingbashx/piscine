package main

import "fmt"

func myFunction(x int, str string) (res int, text string) {
	res = x + x
	text = str + "World!"
	return 
}

func main() {
fmt.Println(myFunction(5, "Hello "))
}