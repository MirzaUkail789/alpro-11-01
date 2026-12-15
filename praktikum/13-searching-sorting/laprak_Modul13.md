# <h1 align="center">Laporan Praktikum Modul 13 - Searching & Sorting</h1>
<p align="center">Mirza Ukail Falah Triyarso - 109092600006</p>

## Dasar Teori

Dalam pengolahan koleksi data pada pemrograman, dua operasi fundamental yang sering diterapkan adalah pengurutan (*sorting*) dan pencarian (*searching*). Pengurutan berfungsi menyusun elemen acak ke dalam pola teratur—baik menaik (*ascending*, dari nilai terkecil ke terbesar) maupun menurun (*descending*, dari terbesar ke terkecil). Setelah struktur data terorganisasi, proses pencarian dapat berjalan jauh lebih efisien.

### A. Metode Pencarian (*Searching*)

#### 1. *Sequential Search* (Pencarian Beruntun)
*Sequential search* bekerja dengan menelusuri elemen array satu per satu dari indeks awal hingga akhir untuk mencocokkannya dengan nilai target. Keunggulan utama metode ini adalah fleksibilitasnya karena dapat langsung diterapkan pada data yang masih acak sekalipun.

```go
func cariEkstrem(T arr, n int) (int, int) {
	posMin, posMax := 0, 0
	for i := 1; i < n; i++ {
		if T[i] < T[posMin] {
			posMin = i
		}
		if T[i] > T[posMax] {
			posMax = i
		}
	}
	return posMin, posMax
}
```
Pada potongan kode di atas, indeks `0` dijadikan acuan awal sebelum dibandingkan secara linear dengan seluruh elemen berikutnya hingga diperoleh indeks nilai minimum dan maksimum.

#### 2. *Binary Search* (Pencarian Bagi Dua)
*Binary search* menerapkan strategi *divide and conquer* dengan terus membagi ruang pencarian menjadi dua bagian di titik tengah (`tengah = (kiri + kanan) / 2`). Syarat mutlak algoritma ini adalah **kumpulan data wajib berada dalam kondisi terurut**. Setiap kali nilai tengah tidak cocok dengan target, separuh bagian array yang mustahil memuat target langsung dieliminasi.

```go
func binarySearch(A arrInt, n, x int, langkah *int) int {
	kiri, kanan := 0, n-1
	*langkah = 0

	for kiri <= kanan {
		*langkah++
		tengah := (kiri + kanan) / 2
		if A[tengah] == x {
			return tengah
		} else if A[tengah] < x {
			kiri = tengah + 1
		} else {
			kanan = tengah - 1
		}
	}
	return -1
}
```

---

### B. Metode Pengurutan (*Sorting*)

#### 1. *Insertion Sort*
Algoritma ini membangun bagian array yang terurut secara bertahap dari kiri ke kanan. Setiap elemen baru yang diambil dari sisi belum terurut (disimpan sementara dalam variabel `temp`) akan dibandingkan dengan elemen-elemen di sebelah kirinya, lalu disisipkan ke posisi yang sesuai setelah menggeser elemen yang lebih besar ke kanan.

```go
func insertionSortAsc(A *arrInt, n int) {
	for pass := 1; pass < n; pass++ {
		temp := A[pass]
		i := pass
		for i > 0 && A[i-1] > temp {
			A[i] = A[i-1]
			i--
		}
		A[i] = temp
	}
}
```

#### 2. *Selection Sort*
Berbeda dengan metode penyisipan, *selection sort* memindai seluruh sisa elemen yang belum terurut untuk menemukan nilai paling minimum, lalu menukarnya (*swap*) secara langsung dengan elemen pada batas awal bagian yang belum terurut.

```go
func selectionSortAsc(A *arrInt, n int) {
	for i := 0; i < n-1; i++ {
		idxMin := i
		for j := i + 1; j < n; j++ {
			if A[j] < A[idxMin] {
				idxMin = j
			}
		}
		A[i], A[idxMin] = A[idxMin], A[i]
	}
}
```

---

## Guided

### 1. urutcari.go

```go
package main

import "fmt"

// Deklarasi konstanta dan tipe bentukan array statis sesuai spesifikasi soal
const MAX int = 9999

type arrInt [MAX]int

func main() {
	var data arrInt
	var n, q, cari, indeks, langkah int

	// 1. Membaca banyaknya data (N) dan mengisi elemen array
	fmt.Scan(&n)
	inputData(&data, n)

	// 2. Mengurutkan array secara ascending menggunakan Insertion Sort
	insertionSortAsc(&data, n)

	// 3. Menampilkan hasil array yang sudah terurut
	printData(data, n)

	// 4. Membaca banyaknya pencarian (Q) dan melakukan Binary Search untuk tiap angka
	fmt.Scan(&q)
	for i := 0; i < q; i++ {
		fmt.Scan(&cari)
		indeks = binarySearch(data, n, cari, &langkah)

		if indeks != -1 {
			fmt.Printf("%d ditemukan pada indeks ke-%d (%d langkah)\n", cari, indeks, langkah)
		} else {
			fmt.Printf("%d tidak ditemukan (%d langkah)\n", cari, langkah)
		}
	}
}

// Procedure untuk membaca n buah bilangan bulat ke dalam array A
// Parameter A menggunakan pointer (*arrInt) karena bersifat in/out
func inputData(A *arrInt, n int) {
	for i := 0; i < n; i++ {
		fmt.Scan(&A[i])
	}
}

// Procedure untuk menampilkan isi array A[0..n-1]
// Parameter A tanpa pointer karena hanya dibaca (in)
func printData(A arrInt, n int) {
	fmt.Print("Data terurut:")
	for i := 0; i < n; i++ {
		fmt.Printf(" %d", A[i])
	}
	fmt.Println()
}

// Procedure untuk mengurutkan array A[0..n-1] secara menaik (ascending)
func insertionSortAsc(A *arrInt, n int) {
	var pass, i, temp int

	// Mulai dari indeks ke-1 karena elemen indeks ke-0 dianggap sudah terurut
	for pass = 1; pass < n; pass++ {
		temp = A[pass] // Simpan nilai yang akan disisipkan
		i = pass

		// Geser elemen-elemen sebelumnya yang lebih besar dari temp ke kanan
		for i > 0 && A[i-1] > temp {
			A[i] = A[i-1]
			i--
		}

		// Tempatkan temp pada posisi yang tepat
		A[i] = temp
	}
}

// Function untuk mencari nilai x pada array A yang sudah terurut menaik
// Mengembalikan indeks ditemukan atau -1 jika tidak ada, serta menghitung jumlah langkah
func binarySearch(A arrInt, n, x int, langkah *int) int {
	var kiri, kanan, tengah, ketemu int

	kiri = 0
	kanan = n - 1
	ketemu = -1
	*langkah = 0 // Inisialisasi jumlah langkah pencarian

	// Pencarian berlanjut selama batas kiri <= kanan dan data belum ditemukan
	for kiri <= kanan && ketemu == -1 {
		*langkah++ // Tambah 1 langkah setiap menghitung dan membandingkan nilai tengah
		tengah = (kiri + kanan) / 2

		if A[tengah] == x {
			ketemu = tengah // Data ditemukan pada indeks tengah
		} else if A[tengah] < x {
			kiri = tengah + 1 // Cari di bagian kanan
		} else {
			kanan = tengah - 1 // Cari di bagian kiri
		}
	}

	return ketemu
}
```

#### Deskripsi
Program `urutcari.go` mengombinasikan pengurutan dan pencarian cepat pada kumpulan bilangan bulat statis (`arrInt` dengan kapasitas maksimal `9999`). Alur eksekusi dibagi menjadi empat tahap utama:
1. **Inisialisasi & Input**: Program membaca jumlah elemen `n`, lalu mengisi array `data` melalui prosedur `inputData(&data, n)` menggunakan parameter pointer agar perubahan tersimpan langsung di memori.
2. **Pengurutan Menaik**: Array diurutkan secara *ascending* melalui `insertionSortAsc(&data, n)` dengan menyisipkan tiap elemen mulai indeks ke-`1` ke posisi yang tepat di sisi kiri, kemudian hasilnya dicetak lewat `printData`.
3. **Kueri Pencarian**: Setelah membaca jumlah pertanyaan `q`, program melakukan iterasi untuk menerima setiap angka target `cari` dan memanggil `binarySearch`.
4. **Pelacakan Langkah**: Selain mengembalikan posisi indeks (atau `-1` bila nihil), `binarySearch` mencatat jumlah pembagian rentang tengah melalui pointer `&langkah`, sehingga program dapat menampilkan lokasi indeks beserta efisiensi jumlah langkah pencariannya.

---

## Unguided

### 1. penonton.go

```go
package main

import "fmt"

const NMAX = 100

type Penonton struct {
	ID         int
	NomorKursi int
	Nama       string
}

type arrPenonton [NMAX]Penonton

func selectionSortKursi(T *arrPenonton, n int) {
	for i := 0; i < n-1; i++ {
		idxMin := i
		for j := i + 1; j < n; j++ {
			if T[j].NomorKursi < T[idxMin].NomorKursi {
				idxMin = j
			}
		}
		T[i], T[idxMin] = T[idxMin], T[i]
	}
}

func cariKursi(T arrPenonton, n, k int) int {
	kiri := 0
	kanan := n - 1
	for kiri <= kanan {
		tengah := (kiri + kanan) / 2
		if T[tengah].NomorKursi == k {
			return tengah
		} else if T[tengah].NomorKursi < k {
			kiri = tengah + 1
		} else {
			kanan = tengah - 1
		}
	}
	return -1
}

func main() {
	var T arrPenonton
	var n, q, k int

	fmt.Scan(&n)
	for i := 0; i < n; i++ {
		fmt.Scan(&T[i].ID, &T[i].Nama, &T[i].NomorKursi)
	}

	selectionSortKursi(&T, n)

	fmt.Println("--- DAFTAR PENONTON (URUT NOMOR KURSI) ---")
	for i := 0; i < n; i++ {
		fmt.Printf("Kursi %d: %s (ID %d)\n", T[i].NomorKursi, T[i].Nama, T[i].ID)
	}

	fmt.Println("--- HASIL PENCARIAN ---")
	fmt.Scan(&q)
	for i := 0; i < q; i++ {
		fmt.Scan(&k)
		idx := cariKursi(T, n, k)
		if idx != -1 {
			fmt.Printf("Kursi %d ditempati %s\n", k, T[idx].Nama)
		} else {
			fmt.Printf("Kursi %d kosong\n", k)
		}
	}
}
```

##### Output
![Screenshot Output Unguided](/praktikum/13-searching-sorting/unguided/output.png)

#### Deskripsi
Program `penonton.go` mengelola data reservasi penonton menggunakan tipe bentukan `struct Penonton` (berisi atribut `ID`, `NomorKursi`, dan `Nama`) yang dihimpun ke dalam array statis `arrPenonton` berkapasitas `NMAX = 100`.

Mekanisme kerja program berjalan secara berurutan sebagai berikut:
- **Perekaman Data**: Membaca banyaknya data `n` serta rincian identitas setiap penonton ke dalam array `T`.
- **Pengurutan Berbasis Field**: Prosedur `selectionSortKursi(&T, n)` menata ulang seluruh elemen `struct` secara *ascending* dengan menjadikan atribut `NomorKursi` sebagai kunci pembanding. Setiap kali ditemukan nomor kursi yang lebih kecil pada sisa array, seluruh struktur data penonton pada indeks tersebut ditukar posisinya (`T[i], T[idxMin] = T[idxMin], T[i]`), lalu daftar penonton yang telah rapi dicetak ke layar.
- **Pengecekan Ketersediaan Kursi**: Setelah daftar terurut, program membaca jumlah pencarian `q` dan langsung memproses setiap nomor kursi `k` di dalam perulangan menggunakan fungsi `cariKursi`. Berkat urutan nomor kursi yang sudah menaik, pencarian biner dapat langsung mengecek indeks `tengah` dan memotong setengah ruang pencarian di setiap iterasi. Apabila indeks ditemukan (`idx != -1`), nama pemilik kursi ditampilkan; jika tidak, kursi dinyatakan kosong.

---

## Kesimpulan

| Algoritma | Kategori | Syarat Data | Mekanisme Kerja Utama |
| :--- | :--- | :--- | :--- |
| **Sequential Search** | *Searching* | Acak / Terurut | Memeriksa elemen satu per satu secara linear dari awal hingga target ditemukan. |
| **Binary Search** | *Searching* | **Wajib Terurut** | Membagi rentang pencarian menjadi dua bagian lewat titik tengah dan mengeliminasi separuh bagian yang tidak relevan. |
| **Insertion Sort** | *Sorting* | Acak | Mengambil elemen satu per satu lalu menyisipkannya ke posisi yang tepat pada bagian array yang sudah terurut di sebelah kiri. |
| **Selection Sort** | *Sorting* | Acak | Mencari elemen terkecil dari sisa array yang belum terurut, lalu menukarnya ke posisi paling depan yang belum terisi. |

Melalui implementasi pada modul ini, penerapan *sorting* terlebih dahulu terbukti menjadi prasyarat penting agar *binary search* dapat bekerja optimal—termasuk saat diterapkan pada tipe data terstruktur (`struct`) dengan menjadikan salah satu *field* sebagai acuan pengurutan dan pencarian.

## Referensi
1. Modul 13 Praktikum Algoritma Pemrograman - *Searching & Sorting*. Telkom University Purwokerto.
2. Sedgewick, R., & Wayne, K. (2011). *Algorithms* (4th ed.). Boston: Addison-Wesley Professional.