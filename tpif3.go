package main 
import "fmt"

func main(){
	var char rune
    fmt.Scanf("%c", &char)

    if char >= '0' && char <= '9' {
        fmt.Println("Bilangan")
    } else if char >= 'A' && char <= 'Z' {
        fmt.Println("Huruf Besar")
    } else if char >= 'a' && char <= 'z' {
        fmt.Println("Huruf kecil")
    } else {
        fmt.Println("Simbol")
    }
}