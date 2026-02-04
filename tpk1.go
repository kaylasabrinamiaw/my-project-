package main
import "fmt"
func main(){
	var bil int
	fmt.Scan(&bil)
	if bil == 1 {
		fmt.Print("januari")
	} else if bil == 2 {
		fmt.Print("februari") 
	} else if bil == 3 {
		fmt.Print("maret") 
	} else if bil == 4 {
		fmt.Print("April")
	} else if bil == 5 {
		fmt.Print("Mei")
	} else if bil == 6 {
		fmt.Print("juni")
	} else if bil == 7 {
		fmt.Print("Juli")
	} else if bil == 8 {
		fmt.Print("Agustus")
	} else if bil == 9 {
		fmt.Print("September")
	} else if bil == 10 {
		fmt.Print("Oktober")
	} else if bil == 11 {
		fmt.Print("November")
	} else if bil == 12 {
		fmt.Print("Desember")
	} else {
		fmt.Print("Input is invalid")
	}
}