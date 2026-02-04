package main
import "fmt"

func main () {
	var tgl, bln, thn, no, harik, batas int
	var hari, harii string
	fmt.Print("Passport 1: ")
	fmt.Scan(&harii)
	no = 1
	harik = 0
	for harii != "Exit" {
		fmt.Scan(&tgl, &bln, &thn)
		hari = harii
		harik = 0
		for harik < 2 {
			if hari == "Senin" {
				hari = "Selasa"
			} else if hari == "Selasa" {
				hari = "Rabu" 
			} else if hari == "Rabu" {
				hari = "Kamis" 
			} else if hari == "Kamis" {
				hari = "Jumat"
			} else if hari == "Jumat" {
				hari = "Sabtu"
			} else if hari == "Sabtu" {
				hari = "Minggu"
			} else {
				hari = "Senin"
			}
			tgl = tgl + 1
			batas = 31
			if bln == 4 || bln == 6 || bln == 9 || bln == 11 {
			batas = 30
			} else if bln == 2 {
				if thn % 400 == 0 || (thn % 4 == 0 && thn % 100 != 0 ) {
				batas = 29
				} else {
				batas = 28 
				}
			}
			
			if tgl > batas {
			tgl = 1
			bln = bln + 1
				if bln > 12 {
				bln = 1
				thn = thn + 1 
				}
			}
			if hari != "Sabtu" && hari != "Minggu" {
			harik = harik + 1
			}
		}
		fmt.Printf(" >> passport bisa diambil pada tanggal %d bulan %d tahun %d\n",tgl, bln, thn)
		
		no = no + 1
		fmt.Printf("Passport %d: ", no)
		fmt.Scan(&harii)
	}
}