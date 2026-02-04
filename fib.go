package main
import "fmt"
func main(){
	var n, f1, f2, hasil, hasil2, y, i int
	fmt.Scan(&n, &f1, &f2)
	y = f1
	fmt.Print (f1)
	for i = 1 ; i < n ; i++{
		hasil = f1 + f2
		fmt.Print(" ", f2)
		hasil2 = hasil2+f2
		f1 = f2
		f2 = hasil
	}
	fmt.Print("\n", hasil2+y)
}