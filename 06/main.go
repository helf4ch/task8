package main

import "fmt"

func main() {
	var n int
	fmt.Scanln(&n)

	arr := make([]int, n)
	for i := range n {
		arr[i] = i + 1
	}

	var sum int
	for _, v := range arr {
		sum += v
	}

	fmt.Println(sum)
}
