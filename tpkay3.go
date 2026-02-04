package main
import "fmt"

func main(){
	var n, k, i int
	fmt.Scan (&n)
	
	k = 1
	for i = n; i > 0; i-- {
		k = k * i
	}
	fmt.Println (k)
}
