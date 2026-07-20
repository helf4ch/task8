package main

import (
	"fmt"
	"sync"
	"time"
)

func happy(ch <-chan int) {
	for num := range ch {
		fmt.Println("happy", num)
		time.Sleep(500 * time.Millisecond)
	}
}

func sad(ch <-chan int) {
	for num := range ch {
		fmt.Println("sad", num)
		time.Sleep(1000 * time.Millisecond)
	}
}

func main() {
	n := 10
	ch := make(chan int, n)
	var wg sync.WaitGroup

	wg.Go(func() {
		happy(ch)
	})

	wg.Go(func() {
		sad(ch)
	})

	for i := range n {
		ch <- i
	}

	close(ch)

	wg.Wait()
}
