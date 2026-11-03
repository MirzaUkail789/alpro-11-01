package main

import "fmt"

func main() {
	var n int
	fmt.Scan(&n)

	if n == 0 {
		fmt.Println("Nol")
		return
	}

	var paritas, tanda string

	// n%2 bernilai -1 untuk ganjil negatif di Go, jadi cukup dicek dengan == 0
	if n%2 == 0 {
		paritas = "Genap"
	} else {
		paritas = "Ganjil"
	}

	if n > 0 {
		tanda = "Positif"
	} else {
		tanda = "Negatif"
	}

	fmt.Printf("%s, %s\n", paritas, tanda)
}