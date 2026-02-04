package main

import "fmt"

func main() {
	var n, i int
	fmt.Scan(&n)

	fmt.Print(n)
	for i = n - 1 ; i > 0 ; i--{
		fmt.Print(" x ", i)
	}
}