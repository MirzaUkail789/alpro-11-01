package main

import "fmt"

func main() {
	var tahun int
	var bulan string

	fmt.Scan(&tahun)
	fmt.Scan(&bulan)

	// Cek tahun kabisat
	kabisat := (tahun%4 == 0 && tahun%100 != 0) || tahun%400 == 0

	hari := 0

	switch bulan {
	case "Jan", "Mar", "Mei", "Jul", "Agu", "Okt", "Des":
		hari = 31
	case "Apr", "Jun", "Sep", "Nov":
		hari = 30
	case "Feb":
		if kabisat {
			hari = 29
		} else {
			hari = 28
		}
	}

	if hari == 0 {
		fmt.Println("-")
	} else {
		fmt.Println(hari)
	}
}