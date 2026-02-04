package main
 import "fmt"

func main() {
    var a, b, c, d, e int
    var cashback, discount float64
    var member string
	var cb, dc bool

    fmt.Scan(&member, &a, &b, &c, &d, &e)

    cashback = 3.1 * float64(a+b+c)
    discount = 1.7 * float64(c+d+e)

	dc = a%2 == 1 && b%2 == 1 && c%2 == 1 && d%2 == 1 && e%2 == 1
    cb = a%2 == 0 && b%2 == 0 && c%2 == 0 && d%2 == 0 && e%2 == 0
	if dc {
        cashback = 0
    } else if cb {
        discount = 0
    }
	if member == "yes" {
        cashback = cashback * 1.15
        discount = discount * 1.15
    }
	if cashback > 35.0 {
        cashback = 35.0
    }
    if discount > 50.0 {
        discount = 50.0
    }
	fmt.Printf("cashback %.2f, dan discount %.2f\n", cashback, discount)
}