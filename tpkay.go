package main
import "fmt"

func main(){
	
	var i, n, x, y, hasil int
	fmt.Scan (&n)
	for i = 0; i < n; i++ {
		fmt.Scan (&x, &y)
		hasil = (x * y)
		fmt.Println(hasil)
	}
}