package main 
import "fmt"

func main (){
	var k, kg, l float64
	
	fmt.Scan(&k)
	kg = k * 0.45359237
	l = kg / 0.80
	fmt.Print(kg, " kg " , l, " L ")
}