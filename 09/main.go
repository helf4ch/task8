package main

import (
	"errors"
	"fmt"
)

var DivisionByZero = errors.New("division by zero")

func div(a, b int) (int, error) {
	if b == 0 {
		return 0, DivisionByZero
	}

	return a / b, nil
}

func main() {
	var a, b int
	fmt.Scanln(&a, &b)

	d, err := div(a, b)
	if err != nil {
		fmt.Println("div error:", err)
	}

	fmt.Println(d)
}
