package main
import "fmt"

func main(){
	var a, i, d, n, jumlah, hasil int
	
	fmt.Scan(&a, &d, &n)
	for i = 0 ; i < n ; i++ {
		hasil = a - (i * d)
		jumlah = jumlah + hasil
		fmt.Print(hasil)
	}
	fmt.Print(jumlah)
	
}	