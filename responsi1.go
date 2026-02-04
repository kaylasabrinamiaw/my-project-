package main
import "fmt"

func main(){
	var harga,n,i int
	fmt.Scan(&n)
	harga = 5000
	for i = 1; i <=  n ; i++ {
		harga = harga + 5000
		fmt.Print(harga)
	}
	
}