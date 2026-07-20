package main

import "fmt"

func myPrint(a any) {
	fmt.Printf("My %T: %v\n", a, a)
}

func main() {
	var (
		x = 1
		f = 2.0
		s = "str"
		b = true
	)

	myPrint(x)
	myPrint(f)
	myPrint(s)
	myPrint(b)
}
