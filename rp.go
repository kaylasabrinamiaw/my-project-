package main
import "fmt"
func main (){
	var n, i, hasil int
	fmt.Scan(&n)
	
	for i = 1 ; i <= n ; i++{
		hasil = i * 2 - 1
		fmt.Print(hasil, " ")
		
	}
	
}