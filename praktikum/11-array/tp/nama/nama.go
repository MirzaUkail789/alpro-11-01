package main

import "fmt"

const NMAX = 9999

type arrString [NMAX]string

func cetakData(A arrString, n int) {
	for i := 0; i < n; i++ {
		if i > 0 {
			fmt.Print(", ")
		}
		fmt.Print(A[i])
	}
	fmt.Println(".")
}

func sisipData(A *arrString, n *int, p int, x string) {
	copy(A[p:*n+1], A[p-1:*n])
	A[p-1] = x
	*n++
}

func hapusData(A *arrString, n *int, q int) {
	copy(A[q-1:], A[q:*n])
	*n--
}

func main() {
	var A arrString
	var n, p, q int
	var x string

	fmt.Scan(&n)
	for i := 0; i < n; i++ {
		fmt.Scan(&A[i])
	}
	fmt.Scan(&p, &x, &q)

	fmt.Print("Data awal: ")
	cetakData(A, n)
	sisipData(&A, &n, p, x)
	fmt.Print("Setelah penyisipan: ")
	cetakData(A, n)
	hapusData(&A, &n, q)
	fmt.Print("Setelah penghapusan: ")
	cetakData(A, n)
}