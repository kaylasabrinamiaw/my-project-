package main 
import"fmt"
func main () {
	var jumlah, kali, n, i int
	fmt.Scan (&n)
	
	for i = 1 ; i <= n ; i++{
		kali = i * i
		jumlah = jumlah + kali
		fmt.Print(kali, " ")
	}
	fmt.Println("\n",jumlah)
}