package main
import "fmt"

func main(){
	var n ,i int
	fmt.Scan (&n)
	
	for i = n; i > 1; i-- {
		fmt.Print(i)
		fmt.Print (" x ")
	}
	fmt.Println (1)
}

			