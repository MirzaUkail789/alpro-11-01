package main

import "fmt"

type arrInt [100]int

// mengembalikan digit puluhan dari x, contoh: puluhan(1923) = 2
func puluhan(x int) int {
	return (x / 10) % 10
}

// mengembalikan indeks bilangan dengan digit puluhan terbesar;
// jika digit puluhan sama, pilih bilangan yang nilainya paling besar
func idxPuluhanMax(A arrInt, n int) int {
	idx := 0
	for i := 1; i < n; i++ {
		pi, pm := puluhan(A[i]), puluhan(A[idx])
		if pi > pm || (pi == pm && A[i] > A[idx]) {
			idx = i
		}
	}
	return idx
}

// mengembalikan indeks bilangan dengan digit puluhan terkecil;
// jika digit puluhan sama, pilih bilangan yang nilainya paling kecil
func idxPuluhanMin(A arrInt, n int) int {
	idx := 0
	for i := 1; i < n; i++ {
		pi, pm := puluhan(A[i]), puluhan(A[idx])
		if pi < pm || (pi == pm && A[i] < A[idx]) {
			idx = i
		}
	}
	return idx
}

func main() {
	var A arrInt
	var n int
	fmt.Scan(&n)
	for i := 0; i < n; i++ {
		fmt.Scan(&A[i])
	}

	fmt.Println("Digit puluhan terbesar:", A[idxPuluhanMax(A, n)])
	fmt.Println("Digit puluhan terkecil:", A[idxPuluhanMin(A, n)])
}