	package main

	import "fmt"

	const NMAX int = 1001

	type tabMurid [NMAX]string

	func cariMurid(T tabMurid, n int, nama string, posisi *int, ketemu *bool) {
		*ketemu = false
		*posisi = 0
		for i := 0; i < n && !*ketemu; i++ {
			if T[i] == nama {
				*ketemu = true
				*posisi = i + 1
			}
		}
	}

	func hitungHuruf(T tabMurid, n int, h byte, jumlah *int) {
		*jumlah = 0
		for i := 0; i < n; i++ {
			if len(T[i]) > 0 && T[i][0] == h {
				*jumlah++
			}
		}
	}

	func main() {
		var T tabMurid
		var n int
		var nama string

		fmt.Scan(&n)
		for i := 0; i < n; i++ {
			fmt.Scan(&T[i])
		}
		fmt.Scan(&nama)

		var posisi, jumlah int
		var ketemu bool

		cariMurid(T, n, nama, &posisi, &ketemu)
		if ketemu {
			fmt.Printf("Murid terdaftar dan berada di urutan absen ke-%d\n", posisi)
		} else {
			fmt.Println("Murid tidak terdaftar")
		}

		h := nama[0]
		hitungHuruf(T, n, h, &jumlah)
		fmt.Printf("Jumlah murid dengan huruf awal %c: %d\n", h, jumlah)
	}