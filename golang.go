package main

import "fmt"

func main() {
	var prev, curr int

	// Variabel pengolah data
	first := true
	max := 0
	min := 0
	sum := 0
	count := 0

	// Baca bilangan pertama
	fmt.Scan(&prev)

	for {
		fmt.Scan(&curr)

		// kondisi berhenti: 0 dua kali berturut-turut
		if prev == 0 && curr == 0 {
			break // ← hanya ini yang nanti kita ganti
		}

		// proses hanya jika curr bukan 0
		if curr != 0 {
			if first {
				max = curr
				min = curr
				first = false
			}

			if curr > max {
				max = curr
			}
			if curr < min {
				min = curr
			}

			sum += curr
			count++
		}

		prev = curr
	}

	average := float64(sum) / float64(count)
	fmt.Println(max, min, average)
}
