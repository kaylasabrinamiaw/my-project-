package main
import "fmt"

func main() {
    var pu, su, sq, jj,i  int
	var set, totalPushup, totalSitup, totalSquat, totaljj, totalKalori float64
    fmt.Scan(&set)
    fmt.Scan(&pu, &su, &sq, &jj)

    for i = 1; i <= pu; i++ {
        totalPushup = float64(pu * (pu + 1) / 2) * 0.5
    }
    for i = 1; i <= su; i++ {
        totalSitup  = float64(su * (su + 1) / 2) * 0.3
    }
    for i = 1; i <= sq; i++ {
        totalSquat  = float64(sq * (sq + 1) / 2) * 0.2
    }
    for i = 1; i <= jj; i++ {
        totaljj     = float64(jj * (jj + 1) / 2) * 0.6
	
	}
    totalKalori = float64(set) * (totalPushup + totalSitup + totalSquat + totaljj)

    fmt.Printf("Total kalori terbakar hari ini sebanyak %.1f kalori\n", totalKalori)
}
