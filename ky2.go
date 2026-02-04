package main
import "fmt"

func main(){
	var n, i, x int 
	var hasil int
	fmt.Scan (&n)
	for  i = 0; i < n; i++ {
		fmt.Scan (&x)
		hasil = x * (i + 1)
		fmt.Println (hasil)
	}
}
		