package main

import "fmt"

func dementia(a *int) {
	*a += 10
}

func main() {
	var a int
	fmt.Scanln(&a)
	dementia(&a)
	fmt.Println(a)
}
