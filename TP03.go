package main
import "fmt"

func main(){
	var k, x, y float64
	
	fmt.Scan(&k)
	x = 0.45359237 * k
	y = x / 0.80
	
	fmt.Printf ("%.6f kg %6f L", x,y)
	
}