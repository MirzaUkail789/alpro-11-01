# <h1 align="center">Laporan Praktikum Modul 12 - Pencarian Nilai Ekstrim</h1>
<p align="center">Mirza Ukail Falah Triyarso - 109092600006</p>

## Dasar Teori

### A. Konsep Pencarian Nilai Ekstrim pada Array
Pencarian nilai ekstrim (*extremum search*) adalah teknik dasar dalam pemrograman untuk menemukan elemen dengan nilai paling kecil (*minimum*) maupun paling besar (*maximum*) di dalam suatu kumpulan data, seperti array. Karena data pada array belum tentu tersusun secara terurut, metode yang paling umum digunakan adalah **pencarian sekuensial (*sequential scan*)**, yakni menelusuri dan membandingkan setiap elemen satu per satu dari indeks awal hingga indeks akhir.

### B. Mekanisme Algoritma Sekuensial
Proses pencarian nilai minimum dan maksimum secara sekuensial bekerja melalui tahapan berikut:

1. **Penentuan Kandidat Awal**: Mengasumsikan elemen pertama (`indeks 0`) sebagai kandidat nilai minimum dan maksimum sementara.
2. **Iterasi dan Pembandingan**: Melakukan perulangan mulai dari elemen kedua (`indeks 1`) sampai elemen ke-`n - 1`. Pada setiap langkah, elemen yang sedang diperiksa dibandingkan dengan kandidat yang tersimpan.
3. **Pembaruan Indeks**: Jika ditemukan elemen yang nilainya lebih kecil dari kandidat minimum atau lebih besar dari kandidat maksimum, maka indeks kandidat tersebut diperbarui dengan indeks elemen saat ini.

```go
minIdx := 0
maxIdx := 0

for i := 1; i < n; i++ {
	if data[i] < data[minIdx] {
		minIdx = i
	}
	if data[i] > data[maxIdx] {
		maxIdx = i
	}
}

fmt.Println("Nilai terkecil:", data[minIdx])
fmt.Println("Nilai terbesar:", data[maxIdx])
```

---

## Guided

### 1. minmax.go

```go
package main
import "fmt"

const MAX = 9999
type arrInt [MAX]int

func inputData(A *arrInt, n int) {
	for i := 0; i < n; i++ {
		fmt.Scan(&A[i])
	}
}

func printData(A arrInt, n int) {
	fmt.Println("Data:")
	for i := 0; i < n; i++ {
		if i > 0 {
			fmt.Print(" ")
		}
		fmt.Print(A[i])
	}
	fmt.Println()
}

func idxMin(A arrInt, n int) int {
	idx := 0
	for i := 1; i < n; i++ {
		if A[i] < A[idx] {
			idx = i
		}
	}
	return idx
}

func idxMax(A arrInt, n int) int {
	idx := 0
	for i := 1; i < n; i++ {
		if A[i] > A[idx] {
			idx = i
		}
	}
	return idx
}

func keduaTerkecil(A arrInt, n int, min int, ada *bool, nilai *int) {
	*ada = false
	for i := 0; i < n; i++ {
		if A[i] > min {
			if !*ada || A[i] < *nilai {
				*nilai = A[i]
				*ada = true
			}
		}
	}
}

func keduaTerbesar(A arrInt, n int, maks int, ada *bool, nilai *int) {
	*ada = false
	for i := 0; i < n; i++ {
		if A[i] < maks {
			if !*ada || A[i] > *nilai {
				*nilai = A[i]
				*ada = true
			}
		}
	}
}

func main() {
	var n int
	var A arrInt

	fmt.Scan(&n)
	if n < 1 || n > MAX {
		return
	}

	inputData(&A, n)
	printData(A, n)

	minIdx := idxMin(A, n)
	maxIdx := idxMax(A, n)
	minVal := A[minIdx]
	maxVal := A[maxIdx]

	fmt.Printf("Nilai terkecil: %d (indeks ke-%d)\n", minVal, minIdx)
	fmt.Printf("Nilai terbesar: %d (indeks ke-%d)\n", maxVal, maxIdx)

	var adaKeduaMin, adaKeduaMax bool
	var keduaMin, keduaMax int

	keduaTerkecil(A, n, minVal, &adaKeduaMin, &keduaMin)
	if adaKeduaMin {
		fmt.Printf("Terkecil kedua: %d\n", keduaMin)
	} else {
		fmt.Println("Terkecil kedua: tidak ada")
	}

	keduaTerbesar(A, n, maxVal, &adaKeduaMax, &keduaMax)
	if adaKeduaMax {
		fmt.Printf("Terbesar kedua: %d\n", keduaMax)
	} else {
		fmt.Println("Terbesar kedua: tidak ada")
	}
}
```

#### Deskripsi
Program `minmax.go` mengimplementasikan pencarian nilai ekstrim pertama (terkecil dan terbesar) sekaligus nilai ekstrim kedua (terkecil kedua dan terbesar kedua) dari sekumpulan bilangan bulat di dalam array statis `arrInt`.

Alur eksekusi program terbagi atas beberapa tahapan:
1. **Validasi & Pengelolaan Data (`inputData` & `printData`)**: Program terlebih dahulu memeriksa apakah jumlah data `n` berada pada rentang yang diizinkan (`1 <= n <= MAX`). Setelah lolos validasi, `inputData` mengisi array `A` melalui pointer, lalu `printData` menampilkannya ke layar dengan pemisah spasi.
2. **Pencarian Nilai Ekstrim Utama (`idxMin` & `idxMax`)**: Kedua fungsi ini mengembalikan posisi indeks dari nilai paling kecil (`minIdx`) dan paling besar (`maxIdx`) dengan menjadikan indeks `0` sebagai acuan awal. Dari indeks tersebut, program memperoleh nilai `minVal` dan `maxVal`.
3. **Pencarian Nilai Ekstrim Kedua (`keduaTerkecil` & `keduaTerbesar`)**:
   - Pada `keduaTerkecil`, pencarian difokuskan hanya pada elemen yang nilainya lebih besar dari batas bawah `minVal` (`A[i] > min`). Variabel pointer `*ada` bertipe `bool` berperan sebagai penanda apakah kandidat valid sudah ditemukan. Kondisi `!*ada || A[i] < *nilai` memastikan elemen valid pertama langsung disimpan ke `*nilai` sebelum dibandingkan dengan kandidat berikutnya.
   - Sebaliknya, `keduaTerbesar` menyaring elemen yang nilainya lebih kecil dari batas atas `maxVal` (`A[i] < maks`) untuk memperoleh nilai terbesar kedua.
   - Apabila seluruh elemen dalam array bernilai seragam sehingga tidak ditemukan pembanding yang berbeda, pointer `*ada` tetap bernilai `false` dan program menampilkan pesan `"tidak ada"`.

---

## Unguided

### 1. penonton.go

```go
package main

import "fmt"

const NMAX int = 100

type Penonton struct {
	ID, NomorKursi int
	Nama           string
}

type arrPenonton [NMAX]Penonton

func idxGanjilMin(T arrPenonton, n int) int {
	idx := -1
	for i := 0; i < n; i++ {
		if T[i].NomorKursi%2 == 1 && (idx == -1 || T[i].NomorKursi < T[idx].NomorKursi) {
			idx = i
		}
	}
	return idx
}

func idxGenapMax(T arrPenonton, n int) int {
	idx := -1
	for i := 0; i < n; i++ {
		if T[i].NomorKursi%2 == 0 && (idx == -1 || T[i].NomorKursi > T[idx].NomorKursi) {
			idx = i
		}
	}
	return idx
}

func cetakPenonton(p Penonton) {
	fmt.Printf("ID: %d | Nama: %s | Kursi: %d\n", p.ID, p.Nama, p.NomorKursi)
}

func main() {
	var T arrPenonton
	var n int
	fmt.Scan(&n)
	for i := 0; i < n; i++ {
		fmt.Scan(&T[i].ID, &T[i].Nama, &T[i].NomorKursi)
	}

	fmt.Println("=== KURSI GANJIL (NOMOR TERKECIL) ===")
	g := idxGanjilMin(T, n)
	if g == -1 {
		fmt.Println("Tidak ada penonton kursi ganjil")
	} else {
		cetakPenonton(T[g])
	}

	fmt.Println("=== KURSI GENAP (NOMOR TERBESAR) ===")
	h := idxGenapMax(T, n)
	if h == -1 {
		fmt.Println("Tidak ada penonton kursi genap")
	} else {
		cetakPenonton(T[h])
	}
}
```

##### Output
![Screenshot Output Unguided](/praktikum/12-pencarian-nilai-ekstrim/unguided/output.png)

#### Deskripsi
Program `penonton.go` menerapkan algoritma pencarian nilai ekstrim bersyarat pada tipe data bentukan `struct` yang disimpan dalam array `arrPenonton` berkapasitas `NMAX = 100`. Setiap elemen array memuat informasi penonton berupa `ID`, `Nama`, dan `NomorKursi`.

Berbeda dengan pencarian ekstrim biasa yang langsung memakai indeks `0` sebagai acuan awal, program ini menyaring data berdasarkan paritas (ganjil atau genap) nomor kursi sehingga belum tentu elemen pertama memenuhi kriteria:
1. **Pencarian Kursi Ganjil Terkecil (`idxGanjilMin`)**: Variabel `idx` diinisialisasi dengan nilai sentinel `-1` sebagai indikator bahwa data kursi ganjil belum ditemukan. Selama iterasi berlangsung, program memeriksa ekspresi `T[i].NomorKursi%2 == 1`. Jika terpenuhi dan `idx == -1` (kandidat pertama) atau `T[i].NomorKursi < T[idx].NomorKursi`, nilai `idx` diperbarui ke indeks `i`. Hasil kembalian fungsi ini ditampung pada variabel `g`.
2. **Pencarian Kursi Genap Terbesar (`idxGenapMax`)**: Menggunakan pola yang serupa dengan nilai awal `idx := -1`, fungsi ini menyeleksi elemen dengan nomor kursi genap melalui kondisi `T[i].NomorKursi%2 == 0`, kemudian membandingkannya untuk mencari nomor kursi terbesar (`T[i].NomorKursi > T[idx].NomorKursi`). Indeks hasil pencarian disimpan ke variabel `h`.
3. **Menampilkan Hasil (`cetakPenonton`)**: Pada fungsi `main`, program mengevaluasi nilai `g` dan `h`. Jika masih bernilai `-1`, program menginformasikan bahwa kategori penonton tersebut tidak tersedia. Sebaliknya, data lengkap penonton pada indeks terpilih dicetak dengan format terstruktur menggunakan prosedur `cetakPenonton`.

---

## Kesimpulan

1. Pencarian nilai minimum maupun maksimum pada array yang belum terurut dapat diselesaikan secara efektif menggunakan algoritma penelusuran sekuensial dari indeks awal hingga indeks terakhir.
2. Ketika pencarian nilai ekstrim disertai kondisi tertentu (seperti mencari nilai kedua terkecil/terbesar atau memfilter bilangan ganjil/genap), penggunaan nilai sentinel (seperti `-1`) atau penanda boolean sangat diperlukan karena elemen pada indeks ke-`0` tidak selalu memenuhi syarat awal.
3. Kombinasi tipe bentukan `struct` dengan fungsi pencarian indeks (`idxGanjilMin` dan `idxGenapMax`) memudahkan pengambilan keseluruhan atribut data yang berasosiasi dengan nilai ekstrim tersebut.

## Referensi

1. Modul 12 Praktikum Algoritma Pemrograman - *Pencarian Nilai Ekstrim*. Telkom University Purwokerto.
2. Donovan, A. A. A., & Kernighan, B. W. (2015). *The Go Programming Language*. New York: Addison-Wesley Professional.