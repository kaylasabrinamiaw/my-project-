package main 
import "fmt"

func main (){
	var a, b, i, jumlah int
	fmt.Scan(&a, &b)
	
	for i = 1 ; i <= b ; i++ {
		jumlah = jumlah  + a * i
	}
	fmt.Print(jumlah)
}		