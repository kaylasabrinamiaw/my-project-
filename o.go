package main 
import "fmt"

func main(){
	var i, k, n,hasil int
	
	fmt.Scan(&n, &k)
	
	for i = 1 ; i <= n ; i++ {
		hasil = i * k 
		fmt.Print(hasil, " ")
	}
}