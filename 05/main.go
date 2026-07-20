package main

import "fmt"

func add(a, b int) int {
	return a + b
}

func main() {
	var (
		a int
		b int
	)

	fmt.Scanln(&a, &b)
	fmt.Println(add(a, b))
}
