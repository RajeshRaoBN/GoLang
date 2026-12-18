package main

import (
	"fmt"
)

var x int = 5

func main() {
	fmt.Println(x)
	fmt.Println(&x)
	y := *&x + 1
	fmt.Println(&y)
}