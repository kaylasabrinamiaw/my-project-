package main

import "fmt"

func main() {
	var x, i int
	fmt.Scan(&x)

	if x <= 1 {
		fmt.Println(false)
		return
	}

	for i = 2; i < x; i++ {
		if x%i == 0 {
			fmt.Println(false)
			return
		}
	}
	fmt.Println(true)
}

6 12

6 bukan bilangan prima dan 12 habis di bagi 6

Program nomor3
Kamus 
	bil1, bil2, i : int
	isPrima : itn
Algoritma
	input(bil1, bil2)
	isPrima <- 0
	
	for i<- 1 to bil1 do 
		if bil1 mod i == 0{
			isPrima <- isPrima + 1
		}
	endfor
	if isPrima < 3 and bil2 mod bil1 == 0 then
		output(bil1, "adalah Faktor", bil2)
	else
		output(bil1, "bukan Faktor", bil2)
	endif

		