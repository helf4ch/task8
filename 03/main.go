package main

import "fmt"

func main() {
	var a int
	fmt.Scanln(&a)
	div := a % 2
	if div == 1 {
		fmt.Println("odd")
	} else {
		fmt.Println("even")
	}
}
