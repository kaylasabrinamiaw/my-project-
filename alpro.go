package main
import "fmt"

func main(){
	
	var radius, tinggi, volume float64
	const PI float64 = 3.14
	
	fmt.Scan(&radius, &tinggi)
	volume = PI * radius * radius * tinggi
	fmt.Printf("%.1f\n", volume)
}