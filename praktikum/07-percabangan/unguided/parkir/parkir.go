package main

import (
	"fmt"
	"strings"
)

func main() {
	var jenis string
	var jam int
	fmt.Scan(&jenis, &jam)

	jenis = strings.ToLower(jenis)

	var pertama, berikutnya, denda int
	if jenis == "mobil" {
		pertama, berikutnya, denda = 5000, 3000, 50000
	} else {
		pertama, berikutnya, denda = 3000, 2000, 30000
	}

	total := pertama + (jam-1)*berikutnya
	if jam > 24 {
		total += denda
	}

	fmt.Println(total)
}