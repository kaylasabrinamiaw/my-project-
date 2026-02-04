package main 
import "fmt"

func main(){
	var usia int
	fmt.Scan(&usia)
	
	if usia >= 0 && usia <= 12 {
		fmt.Print(" Anak - anak ")
	} else if usia >= 13 && usia <= 17 {
		fmt.Print(" Remaja ")
	} else if usia >= 18 && usia <= 55 {
		fmt.Print(" Dewasa ")
	} else if usia > 55 {
		fmt.Print(" Lansia ")
    }
}