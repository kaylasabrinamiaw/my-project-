package main
import "fmt"

func main() {
    var a, b, operator int
    fmt.Scan(&a, &b, &operator)

    switch operator {
    case 1:
        fmt.Println(a + b)
    case 2:
        fmt.Println(a - b)
    case 3:
        fmt.Println(a * b)
    case 4: 
        if b == 0 {
            fmt.Println("tidak terdefinisi")
        } else {
            fmt.Println(a / b)
        }
    case 5: 
        if b == 0 {
            fmt.Println("tidak terdefinisi")
        } else {
            fmt.Println(a % b)
        }
    case 6: 
        if b == 0 {
            fmt.Println("tidak terdefinisi")
        } else {
            fmt.Println(a / b)
        }
    default:
        fmt.Println("tidak terdefinisi")
    }
}