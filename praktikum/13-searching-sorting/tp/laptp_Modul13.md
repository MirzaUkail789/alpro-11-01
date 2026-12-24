# <h1 align="center">Tugas Pendahuluan Modul [Nomor Modul] - [Judul Modul/Topik]</h1>
<p align="center">Mirza Ukail Falah Triyarso - 10909260006</p>

### 1. digitPuluhan.go

```go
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
```

##### Output
<!-- Path relatif dari readme.md ke folder unguided/[nama_soal]/output.png, contoh: -->
![Screenshot Output Unguided](/praktikum/13-searching-sorting/tp/digitpuluhan/Output.png)


#### Deskripsi
Program digitPuluhan.go adalah program yang membaca sejumlah bilangan, mengurutkannya berdasarkan digit puluhan, lalu mencari bilangan yang memiliki digit puluhan tertentu. Pertama, program mendefinisikan tipe arrInt berupa array berisi 100 bilangan bulat, serta fungsi puluhan yang mengambil digit puluhan sebuah bilangan dengan membaginya 10 lalu mengambil sisa baginya terhadap 10. Selanjutnya, fungsi insertionSortPuluhan mengurutkan array dengan metode insertion sort secara menaik berdasarkan digit puluhan, dan jika digit puluhannya sama, bilangan diurutkan berdasarkan nilainya secara keseluruhan. Setelah itu, fungsi cariPuluhan menelusuri seluruh array dan mencetak semua bilangan yang digit puluhannya sama dengan d, atau mencetak "tidak ada" jika tidak ditemukan satu pun. Pada fungsi main, program membaca jumlah data n, membaca n buah bilangan, lalu membaca digit puluhan yang dicari d, kemudian mengurutkan data, menampilkan hasil pengurutannya, dan terakhir menjalankan pencarian.

Sebagai contoh, dengan input 5, lalu 123 45 17 211 19, lalu 1, program akan menampilkan data setelah sorting 211 17 19 123 45, dan bilangan dengan digit puluhan 1 adalah 211 17 19.

### 2. [lomba.go]

```go
package main

import "fmt"

const NMAX = 100

type Peserta struct {
	id, nama string
	nilai    int
	durasi   int
}

type TabPeserta [NMAX]Peserta

func selectionSortPeserta(T *TabPeserta, n int) {
	for i := 0; i < n-1; i++ {
		idx := i
		for j := i + 1; j < n; j++ {
			if T[j].nilai > T[idx].nilai ||
				(T[j].nilai == T[idx].nilai && T[j].durasi < T[idx].durasi) {
				idx = j
			}
		}
		T[i], T[idx] = T[idx], T[i]
	}
}

func cariID(T TabPeserta, n int, id string) int {
	for i := 0; i < n; i++ {
		if T[i].id == id {
			return i
		}
	}
	return -1
}

func main() {
	var T TabPeserta
	var n int
	var cari string

	fmt.Scan(&n)
	for i := 0; i < n; i++ {
		fmt.Scan(&T[i].id, &T[i].nama, &T[i].nilai, &T[i].durasi)
	}
	fmt.Scan(&cari)

	selectionSortPeserta(&T, n)

	fmt.Println("Data setelah diurutkan:")
	for i := 0; i < n; i++ {
		fmt.Println(T[i].id, T[i].nama, T[i].nilai, T[i].durasi)
	}

	idx := cariID(T, n, cari)
	if idx == -1 {
		fmt.Printf("Peserta dengan ID %s tidak ditemukan\n", cari)
	} else {
		fmt.Printf("Peserta %s (%s) berada di peringkat ke-%d\n",
			T[idx].id, T[idx].nama, idx+1)
	}
}
```

##### Output
<!-- Path relatif dari readme.md ke folder unguided/[nama_soal]/output.png, contoh: -->
![Screenshot Output Unguided](/praktikum/13-searching-sorting/tp/lomba/Output.png)


#### Deskripsi
Program ini adalah program yang membaca data sejumlah peserta, mengurutkannya berdasarkan nilai tertinggi (dan durasi tercepat jika nilainya sama), lalu mencari peringkat seorang peserta berdasarkan ID-nya. Pertama, program mendefinisikan konstanta NMAX sebesar 100, struct Peserta yang berisi id, nama, nilai, dan durasi, serta tipe TabPeserta berupa array berisi maksimal 100 peserta. Selanjutnya, fungsi selectionSortPeserta mengurutkan data dengan metode selection sort: pada setiap putaran, program mencari peserta terbaik dari sisa data, yaitu yang nilainya paling besar, dan jika nilainya sama maka yang durasinya paling kecil, lalu menukarnya ke posisi paling depan yang belum terurut. Setelah itu, fungsi cariID menelusuri array secara berurutan (sequential search) dan mengembalikan indeks peserta yang ID-nya cocok, atau -1 jika tidak ditemukan. Pada fungsi main, program membaca jumlah peserta n, membaca data tiap peserta (ID, nama, nilai, durasi), lalu membaca ID yang dicari. Data kemudian diurutkan dan ditampilkan, dan terakhir program mencetak peringkat peserta yang dicari (indeks ditambah 1), atau pesan bahwa peserta dengan ID tersebut tidak ditemukan.

Sebagai contoh, dengan input 3, lalu A1 Budi 80 30, A2 Sari 90 40, A3 Dedi 90 25, lalu A1, program akan menampilkan data terurut A3 Dedi 90 25, A2 Sari 90 40, A1 Budi 80 30, dan mencetak bahwa peserta A1 (Budi) berada di peringkat ke-3.

## Kesimpulan
Sorting adalah proses menata data berdasarkan aturan tertentu agar lebih teratur dan mudah diolah.

Insertion sort (digitpuluhan.go): mengambil elemen satu per satu dari bagian yang belum terurut, lalu menyisipkannya ke posisi yang tepat di bagian yang sudah terurut dengan menggeser elemen lain. Urutannya ascending berdasarkan digit puluhan, dan jika digit puluhannya sama, berdasarkan nilai bilangan. Contoh: 123 45 17 211 19 menjadi 211 17 19 123 45.

Selection sort (lomba.go): mencari elemen terbaik dari bagian yang belum terurut, lalu menukarnya ke posisi paling depan bagian tersebut, dan diulang sampai semua data terurut. Urutannya descending berdasarkan nilai tertinggi, dan jika nilainya sama, peserta dengan durasi lebih singkat didahulukan.

Perbedaannya: insertion sort berfokus pada menentukan tempat yang pas untuk sebuah elemen, sedangkan selection sort berfokus pada memilih elemen yang tepat untuk sebuah posisi. Keduanya memiliki kompleksitas O(n²), sehingga cocok untuk data berukuran kecil.