package main
import "fmt"

func main(){
	var x, i, n int
	
	fmt.Scan(&n)
	for i = 1 ; i <= n ; i++{
		
		fmt.Scan (&x)
		x = x * 10
		fmt.Print(x)
	}
}