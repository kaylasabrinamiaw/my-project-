package main 
import"fmt"

func main (){
	var i, n, nb int
	
	fmt.Scan(&n)
	for i = 1 ; i <= n ; i++ {
		fmt.Scan(&nb)
		nb = nb * i
		fmt.Print(nb)
	}
}