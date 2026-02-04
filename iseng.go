package main

import "fmt"

func main() {
    var awal, n, total, i int
    fmt.Scan(&awal)
    fmt.Scan(&n)

    total = 0
    for i = 0; i < n; i++ {
        total = total + awal + (2500 * i)
    }

    fmt.Println(total)
}