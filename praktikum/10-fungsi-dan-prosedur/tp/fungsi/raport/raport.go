package main

import "fmt"

type Raport struct {
	nama string
	nilai int
}

type tabraport [100]Raport

func kategori(x int) string {
	if x > 80 {
		return "A"
	} else if 70 <= x && x <= 80 {
		return "AB"
	} else if 65 <= x && x < 70 {
		return "B"
	} else if 60 <= x && x < 65 {
		return "BC"
	} else if 50 <= x && x < 60 {
		return "C"
	} else if 40 <= x && x < 50 {
		return "D"
	}	 else {
		return "E"
	}
}
func rataRata(tab tabraport, n int) float64 {
	var total int
	for i := 0; i < n; i++ {
		total += tab[i].nilai
	}
	return float64(total) / float64(n)
}


func main() {
	var tab tabraport
	var n int
	fmt.Scan(&n)
	for i := 0; i < n; i++ {
		fmt.Scan(&tab[i].nama, &tab[i].nilai)
	}
	for i := 0; i < n; i++ {
		fmt.Printf("%s %d %s\n", tab[i].nama, tab[i].nilai, kategori(tab[i].nilai))
	}
	fmt.Printf("Rata-rata: %.2f\n", rataRata(tab, n))	
}