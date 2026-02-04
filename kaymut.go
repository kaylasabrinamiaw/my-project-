package main
import "fmt"

func main() {
	var a, max int
	
	fmt.Scan(&a)
	max = a
	for {
		if a  >= max && a != 0{
			max = a
		}
		if a == 0{
			break
		}
		fmt.Scan(&a)
	}
	fmt.Print(max)
}
			