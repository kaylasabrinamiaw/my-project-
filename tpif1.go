package main 
import "fmt"

func main(){
	var pw, usn string
	
	fmt.Scan(&usn, &pw)
	if usn == "admin" && pw == "12345" {
        fmt.Print("Login Berhasil")
    } else if usn == "admin" && pw != "12345" {
        fmt.Print("Password salah")
	} else if usn != "admin" && pw != "12345" {
        fmt.Println("Username Tidak Ditemukan")
        fmt.Println("Password salah")
    } else if usn != "admin" && pw == "12345" {
        fmt.Print("Username Tidak Ditemukan")
   
    }
}