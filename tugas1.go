package main
import"fmt"

func main() {
	var A, B int
	var d1, d2, d3, d4 int 
	var hasil int
	fmt.Scan(&A)

	d1 = A / 1000
	d2 = (A / 100) % 10
	d3 = (A / 10) % 10
	d4 = A % 10
	
	B =(d1 * 1000 ) + ( d4 * 100 )+ ( d3 * 10 ) + d2
	hasil = A + B

	fmt.Println(B, hasil)
} 
	