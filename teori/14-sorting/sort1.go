package main

import "fmt"

// F.S. array A terurut DESCENDING (Selection Sort)
func mengurutkan(A []int, N int) {
	pass := 1
	for pass <= N-1 {
		idx := pass - 1
		i := pass
		for i < N {
			if A[idx] < A[i] {
				idx = i
			}
			i++
		}
		// swap
		temp := A[pass-1]
		A[pass-1] = A[idx]
		A[idx] = temp
		pass++
	}
}

func tampilkan(A []int, N int) {
	for i := 0; i < N; i++ {
		fmt.Print(A[i], " ")
	}
	fmt.Println()
}

func main() {
	A := []int{3, 9, 5, 1, 7}
	N := len(A)

	fmt.Print("Sebelum: ")
	tampilkan(A, N)

	mengurutkan(A, N)

	fmt.Print("Sesudah: ")
	tampilkan(A, N)
}