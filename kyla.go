package main
import "fmt"

func main() {
	var k, d1, d2, d3,x,jml int
	
	fmt.Scan(&k)
	d1 = k / 100
	d2 = k / 10 % 10
	d3 = k %10
    x = d1 * 100000 + d1 *  10000 + d2 * 1000 + d2 * 100 + d3 * 10 + d3
	jml =  x * x
	fmt.Print(x, jml)

}