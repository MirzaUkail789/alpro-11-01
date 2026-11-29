package main

import "fmt"


func hitungLuas(alas, tinggi int, luas *float64) {
	*luas = float64(alas*tinggi) / 2.0			
}

func main() {
	var n, alas, tinggi int
	var luas float64

	fmt.Scan(&n)
	for i := 0; i < n; i++ {	
		fmt.Scan(&alas, &tinggi)
		hitungLuas(alas, tinggi, &luas)
		fmt.Println(luas)
	}
}

