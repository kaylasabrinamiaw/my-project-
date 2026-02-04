package main

import "fmt"

func main() {
	var n, m, x, y, c int
	fmt.Scan(&n, &m, &x, &y)

	for n >= x && m >= y {
		n = n - x
		m = m - y
		c = c + 1
	}

	fmt.Println(c)
}

