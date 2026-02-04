package main
import "fmt"

func main() {
    var i , jumlah int
    
    jumlah = 0
    i = 1 
    for i <= 99 {
        jumlah = jumlah + i 
        i = i+2
    }
    fmt.Print(jumlah)
}