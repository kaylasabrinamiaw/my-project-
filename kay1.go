package main
import "fmt"

func main(){
	type waktu struct {
		jam, menit, detik int
		
	}
	var wd, wk waktu 
	var tdk, tdd, td, biaya int
	var jam, menit, detik, sisa int
	
	fmt.Scan  (&wd.jam, &wd.menit, &wd.detik)
	fmt.Scan  (&wk.jam, &wk.menit, &wk.detik)
	
	tdk = wk.jam * 3600 + wk.menit* 60 + wk.detik 
	tdd = wd.jam * 3600 + wd.menit* 60 + wd.detik
	td = tdk - tdd
	
	jam = td / 3600
	sisa = td % 3600
	menit = sisa/ 60
	sisa = sisa % 60
	detik = sisa
	biaya = jam * 2500
	
	if menit > 0 || detik > 0 {
		jam = jam + 1 
	}
	biaya = jam * 2500
	fmt.Println(biaya)
}
	
	
	
	