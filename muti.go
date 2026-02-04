package main
import "fmt"

func main (){
	type pemain struct{
		health int
		score int
		level int 
	}
	var p pemain
	var nilai bool
	fmt.Scan (&p.health,&p.score, &p.level)
	nilai = (p.health > 0) && ((p.level == 1  && p.score >= 1000) || (p.level == 2 && p.score >= 3000)|| (p.level >= 3 && p.score >= 7000))
	fmt.Print (nilai)
	
}