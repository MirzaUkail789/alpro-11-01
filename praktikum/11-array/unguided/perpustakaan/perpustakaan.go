package main

import "fmt"

const NMAX = 100

type book struct {
	code, title    string
	borrowed, pages int
}
type books [NMAX]book

func bacaData(T *books, n *int) {
	for *n < NMAX {
		fmt.Scan(&T[*n].code)
		if T[*n].code == "SELESAI" {
			break
		}
		fmt.Scan(&T[*n].title, &T[*n].borrowed, &T[*n].pages)
		*n++
	}
}

func cetakData(T books, n int) {
	for _, b := range T[:n] {
		fmt.Println(b.code, b.title, b.borrowed, b.pages)
	}
}

func hapusBuku(T *books, n *int, x int) {
	j := 0
	for i := 0; i < *n; i++ {
		if T[i].borrowed >= x {
			T[j] = T[i]
			j++
		}
	}
	*n = j
}

func totalPinjam(T books, n int) (total int) {
	for _, b := range T[:n] {
		total += b.borrowed
	}
	return
}

func idxFavorit(T books, n int) (idx int) {
	for i := 1; i < n; i++ {
		if T[i].borrowed > T[idx].borrowed ||
			T[i].borrowed == T[idx].borrowed && T[i].pages < T[idx].pages {
			idx = i
		}
	}
	return
}

func main() {
	var T books
	var n, x int
	bacaData(&T, &n)
	fmt.Scan(&x)

	fmt.Println("Data awal:")
	cetakData(T, n)

	hapusBuku(&T, &n, x)
	fmt.Printf("Data setelah penghapusan (peminjaman >= %d):\n", x)
	if n == 0 {
		fmt.Println("Tidak ada buku tersisa")
		return
	}
	cetakData(T, n)

	fmt.Println("Total peminjaman:", totalPinjam(T, n))
	fmt.Println("Buku paling sering dipinjam:")
	b := T[idxFavorit(T, n)]
	fmt.Println(b.code, b.title, b.borrowed, b.pages)
}