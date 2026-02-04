package main
import "fmt"

func main() {
    var i, n int
	var jumlah float64
    fmt.Scan (&n)
	i = 1 
    for i != 0 {
		jumlah = jumlah * 1 / ((float64) i)
    }
    fmt.Printf("%.5f", jumlah)
}