package main

import "fmt"

func main() {
	var daun int
	fmt.Scan(&daun)

	var suhu, min float64
	for i := 0; i < daun; i++ {
		fmt.Scan(&suhu)
		if i == 0 || suhu < min {
			min = suhu
		}
	}

	fmt.Println(min)
}
