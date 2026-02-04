package main
import "fmt"

func main() {
    var jumlah, hasil, i, x,  n, d, c int
    jumlah = 0 
    hasil = 0
    fmt.Scan(&n)
    for i = 1 ; i <= n ; i++{
        fmt.Scan(&x)
        d = x / 3
        c = x % 3
        jumlah = jumlah + d
        hasil = hasil + c
    }
    fmt.Print(jumlah, hasil)
    
}