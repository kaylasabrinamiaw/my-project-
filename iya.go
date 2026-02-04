package main 
import "fmt" 
 
func main() { 
	var i, n, hasil, bagi, x int
    fmt.Scan(&n)
	hasil = 0
	for i = 1 ; i <= n ; i++ {
		fmt.Scan(&x)
		hasil = hasil + x
		bagi = hasil / n
	}
	
	fmt.Print (bagi)
		 
}