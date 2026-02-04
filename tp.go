package main 
import"fmt"

func main (){
	var i, jumlah, a, d, n int
	
	fmt.Scan(&a, &d, &n)
	jumlah = 0
	for i = 1 ; i <= n ; i++ {
		fmt.Print(a, " ")
		jumlah = jumlah + a
		a = a + d
	}
	fmt.Println(a)
	fmt.Println(jumlah)
}