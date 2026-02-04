package main
import "fmt"

func main () {
	var  discount, jumlah, total, ta int
	var jenis string
	
	fmt.Scan(&jumlah, &jenis)
	if jumlah < 5 && jenis == "A" {
		discount = 10 
	}else if jumlah < 5 && jenis == "B" {
		discount = 5
	} else if jumlah <= 10 && jenis == "A" {
		discount = 20 
	} else if jumlah <= 10 && jenis == "B" {
		discount = 10
	} else if jumlah <= 10 && jenis == "C" {
		discount = 5 
	} else if jumlah > 10 && jenis == "A" {
		discount = 30 
	} else if jumlah > 10 && jenis == "B" {
		discount = 10 
	} else if jumlah > 10 && jenis == "C" {
		discount = 10 
	} else if jumlah > 10 && jenis == "N" {
		discount = 5
	}
	total = 10000 * jumlah
	ta = total - ((total * discount) / 100 )
	fmt.Print ("Rp ", ta)
}