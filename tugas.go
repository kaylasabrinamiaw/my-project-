package main
import"fmt"

func main() {
	var char byte
	var hasil bool
	
	fmt.Scanf ("%c", &char)
	
	hasil = (char>= 'a' && char <= 'z') || (char >= 'A' && char <='Z')
	fmt.Println(hasil)
}