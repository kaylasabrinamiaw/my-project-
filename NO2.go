package main
import "fmt"

func main() {
	var target, bil, total int
	fmt.Scan(&target)
	total = 0
	for total <= target{
		fmt.Scan (&bil)
		total = total + bil
		fmt.Print(bil, " ")
	}
	fmt.Print("\n", total)
}