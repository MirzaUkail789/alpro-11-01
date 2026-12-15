package main

import "fmt"

type arrInt [100]int

func puluhan(x int) int {
	return (x / 10) % 10
}


func insertionSortPuluhan(A *arrInt, n int) {
	for i := 1; i < n; i++ {
		temp := A[i]
		j := i - 1
		for j >= 0 && (puluhan(A[j]) > puluhan(temp) ||
			(puluhan(A[j]) == puluhan(temp) && A[j] > temp)) {
			A[j+1] = A[j]
			j--
		}
		A[j+1] = temp
	}
}

func cariPuluhan(A arrInt, n, d int) {
	fmt.Printf("Bilangan dengan digit puluhan %d:", d)
	ketemu := false
	for i := 0; i < n; i++ {
		if puluhan(A[i]) == d {
			fmt.Print(" ", A[i])
			ketemu = true
		}
	}
	if !ketemu {
		fmt.Print(" tidak ada")
	}
	fmt.Println()
}

func main() {
	var A arrInt
	var n, d int

	fmt.Scan(&n)
	for i := 0; i < n; i++ {
		fmt.Scan(&A[i])
	}
	fmt.Scan(&d)

	insertionSortPuluhan(&A, n)

	fmt.Print("Data setelah sorting:")
	for i := 0; i < n; i++ {
		fmt.Print(" ", A[i])
	}
	fmt.Println()

	cariPuluhan(A, n, d)
}