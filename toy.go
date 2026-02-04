package main
import "fmt"

func main () {
	var bil1, bil2, hasil int
	
	fmt.Scan(&bil1, &bil2)
	
	hasil = bil1 / bil2
	fmt.Println(hasil)
}