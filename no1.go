package main
import "fmt"

func main() {
	var bil, jumlah, digit int
	
	fmt.Scan(&bil)
	for bil != 0{
		digit = bil % 10
		jumlah = jumlah + (digit + 1)%2
		bil = bil /10
	}
	fmt.Println(jumlah)
}