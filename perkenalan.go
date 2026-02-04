package main
import "fmt"

func main(){
	var nama, kota_asal string
	var umur, nim int

	fmt.Print("Nama : ")
    fmt.Scanln(&nama)
	fmt.Print("NIM : ")
	fmt.Scanln(&nim)
	fmt.Print("Kota Asal: ")
	fmt.Scanln(&kota_asal)
	fmt.Print("Umur: ")
	fmt.Scanln(&umur)
	
	
	fmt.Println("Perkenalkan nama saya", nama, "dengan nim", nim, "Saya berasal dari Kota", 
				kota_asal, "Saya berusia", umur, "Salam kenal semua!")
	
}	