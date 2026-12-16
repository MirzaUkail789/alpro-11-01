package main

import "fmt"

const NMAX int = 50

type tabGol [NMAX]int

func bacaData(A *tabGol, n int) {
	var i int
	for i = 0; i < n; i++ {
		fmt.Scan(&A[i])
	}
}

func cariMax(A tabGol, n int, nilaiMax, idxMax *int) {
	var i int
	*nilaiMax = A[0]
	*idxMax = 0
	for i = 1; i < n; i++ {
		if A[i] > *nilaiMax {
			*nilaiMax = A[i]
			*idxMax = i
		}
	}
}

func cariMin(A tabGol, n int, nilaiMin, idxMin *int) {
	var i int
	*nilaiMin = A[0]
	*idxMin = 0
	for i = 1; i < n; i++ {
		if A[i] < *nilaiMin {
			*nilaiMin = A[i]
			*idxMin = i
		}
	}
}

func main() {
	var A tabGol
	var n, nilaiMax, idxMax, nilaiMin, idxMin int

	fmt.Scan(&n)
	bacaData(&A, n)

	cariMax(A, n, &nilaiMax, &idxMax)
	cariMin(A, n, &nilaiMin, &idxMin)

	fmt.Printf("Pemain ke-%d mencetak gol terbanyak: %d\n", idxMax+1, nilaiMax)
	fmt.Printf("Pemain ke-%d mencetak gol tersedikit: %d\n", idxMin+1, nilaiMin)
}
