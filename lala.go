package main
import "fmt"

func main() {
	var a, b int
	var x bool

	fmt.Scan (&a, &b)
	x = a - b == 1 || a - b == 5 || b - a == 1 || b - a == 5 || a==b
	fmt.Print("Menang?", x)
}