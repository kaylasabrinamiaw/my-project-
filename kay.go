package main 
import "fmt"

func main (){
	var a, n ,i, hasil int
	
	fmt.Scan(&a, &n)
	hasil = 1
	for i = 1 ; i <=  n ; i++{
		hasil = hasil * a
	}
	fmt.Print(hasil)

}