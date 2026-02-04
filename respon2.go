package main
import "fmt"

func main(){
	var x, n, i int
	var hasil float64
	hasil = 0 
	fmt.Scan (&n)
	for i ;1 <=  n ; i++ {
		fmt.Scan(&x)
		hasil = hasil + x
	}
	fmt.Print(hasil/n)
}