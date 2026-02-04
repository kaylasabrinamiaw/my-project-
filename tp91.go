package main
import "fmt"

func main() {
    var n, m, i int
    
    fmt.Scan(&n, &m)
    i = n
    for i <= m {
        fmt.Print (" ", i)
        i++
	}
}