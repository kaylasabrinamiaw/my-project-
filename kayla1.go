package main
import "fmt"

func main(){
	type mahasiswa struct {
		nama, NIM, kotaasal string
		umur int
	}
	var dataDiri mahasiswa
	
	fmt.Scan(&dataDiri.Nama, &dataDiri.NIM, &dataDiri.kotaasal, &dataDiri.umur)
	fmt.println(&dataDiri.Nama, &dataDiri.NIM, &dataDiri.kotaasal, &dataDiri.umur)
}
	
		