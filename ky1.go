package main
import "fmt"

func main() {
	var x, n, i int
	var k float64 
	fmt.Scan(&x, &n) 

	k = 0
	for i = 1; i <= n; i++ {
		k = k + float64(n - i + 1) / float64(i * x)
	}

	fmt.Printf("%.3f\n", k)
}