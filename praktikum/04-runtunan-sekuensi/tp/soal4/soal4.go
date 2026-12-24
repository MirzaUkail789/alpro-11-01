package main

import "fmt"

func main() {
	var nilai int

	fmt.Print("Masukkan nilai (0-100): ")
	fmt.Scan(&nilai)

	switch {
	case nilai < 0 || nilai > 100:
		fmt.Println("Nilai tidak valid")
	case nilai >= 85:
		fmt.Println("Grade: A")
	case nilai >= 70:
		fmt.Println("Grade: B")
	case nilai >= 55:
		fmt.Println("Grade: C")
	case nilai >= 40:
		fmt.Println("Grade: D")
	default:
		fmt.Println("Grade: E")
	}
}