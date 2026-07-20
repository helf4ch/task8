package main

import "fmt"

type Man struct {
	Name string
	Age int
	City string
}

func main() {
	man := Man{
		Name: "Donald Trump",
		Age: 99,
		City: "Mahachkala",
	}

	fmt.Printf("%+v\n", man)
}
