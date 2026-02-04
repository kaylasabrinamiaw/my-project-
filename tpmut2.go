package main
import "fmt"

func main () {
	var k1, k2, k3, totk, totset int
	var rata, totrata float64
	
	fmt.Scan(&k1, &k2, &k3)
	totk = k1 + k2 + k3
	totset = 0 
	totrata = 0 
	for totk < 210 && k1 < 90 && k2 < 90 && k3 < 90 {
		totset = totset + 1 
		rata = float64(totk) / 3 
		totrata = totrata + rata 
		fmt.Scan (&k1, &k2, &k3)
		totk = k1 + k2 + k3
	}
	totset = totset + 1
	totrata = totrata + (float64(totk)/3)
	rata = totrata / float64(totset)
	fmt.Printf("Total set : %d (rata - rata : %.2f WPM)", totset, rata)
}