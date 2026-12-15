# <h1 align="center">Laporan Praktikum Modul 11 - Tipe Bentukan & Array</h1>
<p align="center">Mirza Ukail Falah Triyarso - 109092600006</p>

## Dasar Teori

### A. Tipe Bentukan (Type Alias)
Tipe bentukan atau alias memungkinkan kita mendefinisikan nama tipe data baru berdasarkan tipe data bawaan yang sudah tersedia di Go menggunakan kata kunci `type`. Penggunaan alias bertujuan membuat penamaan tipe data lebih singkat, bermakna, serta mudah dibaca dalam kode program.

```go
type bilangan int
```

Pada contoh di atas, `bilangan` didefinisikan sebagai alias untuk `int`. Variabel selanjutnya dapat langsung dideklarasikan memakai tipe baru tersebut:

```go
var a, b bilangan
```

---

### B. Struct
`Struct` adalah tipe data komposit yang membungkus sekumpulan variabel dengan tipe data yang bisa berbeda—disebut `field`—ke dalam satu kesatuan entitas. Deklarasinya menggunakan kata kunci `type`, nama struct, diikuti kata kunci `struct`.

```go
type Mahasiswa struct {
    nama, jurusan string
    nim           int
}
```

#### Mengakses Field pada Struct
Setiap `field` di dalam variabel bertipe `struct` diakses maupun diubah nilainya menggunakan operator titik (`.`):

```go
type Mahasiswa struct {
    nama, jurusan string
    nim           int
}

func main() {
    var mhs1 Mahasiswa

    fmt.Scan(&mhs1.nama, &mhs1.jurusan, &mhs1.nim)
    fmt.Print(mhs1.nama, mhs1.jurusan, mhs1.nim)
}
```

---

### C. Array
Array merupakan struktur data yang menampung sekumpulan elemen bertipe sama secara berurutan di dalam memori. Akses ke setiap elemen dilakukan melalui nomor indeks yang dimulai dari `0` hingga `n - 1`.

```go
var arr = [5]int{1, 2, 3, 4, 5}

fmt.Println(arr[0]) // Output: 1
fmt.Println(arr[1]) // Output: 2
```

#### 1. Array Statis (1 Dimensi)
Di Go, ukuran array bersifat tetap (*fixed*) sejak pertama kali dideklarasikan dengan menuliskan kapasitas di dalam tanda kurung siku `[n]TipeData`. Kapasitas ini tidak dapat diubah selama program berjalan.

```go
var arr [5]int // Array statis berkapasitas 5 elemen bertipe int
```

#### 2. Array 2 Dimensi (2D)
Array 2D merepresentasikan struktur data berbentuk matriks yang terdiri atas sejumlah baris dan kolom.

```go
var matriks [5][10]int // Array 2D dengan 5 baris dan 10 kolom
```

---

### D. Slice dan Map (Struktur Data Dinamis)

#### 1. Slice
Berbeda dengan array statis, `slice` memiliki ukuran yang fleksibel karena kapasitasnya tidak dikunci saat deklarasi (kurung siku dibiarkan kosong `[]TipeData`). Jumlah elemen di dalamnya dapat bertambah secara dinamis memakai fungsi bawaan `append()`.

```go
var arr []int
arr = append(arr, 10, 20, 30) // Menambahkan elemen ke dalam slice
```

##### Fungsi `make()`
Fungsi `make([]TipeData, len, cap)` dipakai untuk mengalokasikan slice dengan panjang awal (`len`) dan kapasitas maksimum (`cap`) tertentu. Selama jumlah elemen tidak melampaui `cap`, Go tidak perlu melakukan realokasi memori baru. Jika `cap` tidak ditulis, nilainya otomatis mengikuti `len`.

```go
arr := make([]int, 3, 5)
fmt.Println(len(arr)) // Output: 3
fmt.Println(cap(arr)) // Output: 5
```

##### Operasi Slicing
Slicing berguna untuk mengambil potongan elemen dari array atau slice menggunakan sintaks `data[low : high]`. Batas awal (`low`) bersifat inklusif (ikut diambil), sedangkan batas akhir (`high`) bersifat eksklusif (berhenti pada indeks `high - 1`).

```go
arr[:4]  // Mengambil indeks 0, 1, 2, dan 3
arr[5:]  // Mengambil indeks 5 hingga elemen terakhir
arr[:]   // Mengambil seluruh elemen dari awal sampai akhir
arr[3:5] // Mengambil indeks 3 dan 4
```

#### 2. Map
`Map` adalah struktur data dinamis yang menyimpan koleksi pasangan `key-value`. Jika indeks array harus berupa bilangan bulat (`0...n-1`), `key` pada map dapat memakai tipe data lain yang sebanding (*comparable*), seperti `string` atau `float64`.

```go
var data = map[string]string{"john": "hi", "anne": "darling"}

fmt.Println(data["john"]) // Output: hi
data["anne"] = "lovely"   // Memperbarui value milik key "anne"
delete(data, "john")      // Menghapus pasangan key-value dengan key "john"
```

## Guided

### 1. curah.go

```go
package main

import "fmt"

const NMAX int = 9999

type arrReal [NMAX]float64

// Procedure bacaData(in/out A : arrReal, in n : integer)
func bacaData(A *arrReal, n int) {
	for i := 0; i < n; i++ {
		fmt.Scan(&A[i])
	}
}

// Procedure cetakData(in A : arrReal, in n : integer)
func cetakData(A arrReal, n int) {
	for i := 0; i < n; i++ {
		if i == n-1 {
			fmt.Printf("%.1f.\n", A[i])
		} else {
			fmt.Printf("%.1f, ", A[i])
		}
	}
}

// Procedure cariMaksMin(in A : arrReal, in n : integer, out iMaks, iMin : integer)
func cariMaksMin(A arrReal, n int, iMaks, iMin *int) {
	*iMaks = 0
	*iMin = 0
	for i := 1; i < n; i++ {
		// Menggunakan > dan < (bukan >= atau <=) agar jika ada nilai sama, indeks pertama yang diambil
		if A[i] > A[*iMaks] {
			*iMaks = i
		}
		if A[i] < A[*iMin] {
			*iMin = i
		}
	}
}

// Function rataRata(A : arrReal, n : integer) -> real
func rataRata(A arrReal, n int) float64 {
	var total float64 = 0
	for i := 0; i < n; i++ {
		total += A[i]
	}
	return total / float64(n)
}

// Procedure balikData(in/out A : arrReal, in n : integer)
func balikData(A *arrReal, n int) {
	var temp float64
	for i := 0; i < n/2; i++ {
		temp = A[i]
		A[i] = A[n-1-i]
		A[n-1-i] = temp
	}
}

func main() {
	var data arrReal
	var n, iMaks, iMin int

	// Baca banyaknya data N
	fmt.Scan(&n)

	// Validasi batas N sesuai soal (1 <= N <= 9999)
	if n >= 1 && n <= NMAX {
		// 1. Baca N data curah hujan
		bacaData(&data, n)

		// 2. Cetak data awal
		fmt.Print("Data awal: ")
		cetakData(data, n)

		// 3. Cari dan cetak nilai tertinggi & terendah beserta posisinya (indeks + 1)
		cariMaksMin(data, n, &iMaks, &iMin)
		fmt.Printf("Tertinggi: %.1f (data ke-%d)\n", data[iMaks], iMaks+1)
		fmt.Printf("Terendah: %.1f (data ke-%d)\n", data[iMin], iMin+1)

		// 4. Hitung dan cetak rata-rata (2 angka di belakang koma)
		fmt.Printf("Rata-rata: %.2f\n", rataRata(data, n))

		// 5. Balik urutan elemen tanpa array bantuan dan cetak hasilnya
		balikData(&data, n)
		fmt.Print("Data setelah dibalik: ")
		cetakData(data, n)
	}
}
```

#### Deskripsi
Program `curah.go` berfungsi untuk mengelola sekumpulan data pengukuran curah hujan bertipe bilangan riil (`float64`) menggunakan tipe bentukan array statis `arrReal` berkapasitas `NMAX = 9999`. Proses dimulai dengan membaca banyaknya data `n` dan memastikan nilainya berada dalam rentang valid `1 <= n <= NMAX`.

Pengolahan data dipecah ke dalam lima subprogram modular:
1. **Input & Output Awal (`bacaData` & `cetakData`)**: Prosedur `bacaData` mengisi elemen array `data` secara langsung melalui parameter pointer `*arrReal`, kemudian `cetakData` menampilkannya ke konsol dengan format satu angka di belakang koma (`%.1f`).
2. **Pencarian Nilai Ekstrem (`cariMaksMin`)**: Menelusuri elemen dari indeks `1` hingga `n - 1` untuk menemukan indeks nilai maksimum (`*iMaks`) dan minimum (`*iMin`). Operator perbandingan ketat (`>` dan `<`) digunakan agar kemunculan pertama tetap dipertahankan jika terdapat nilai yang sama, lalu posisinya ditampilkan dalam format berbasis 1 (`indeks + 1`).
3. **Kalkulasi Rata-rata (`rataRata`)**: Menjumlahkan seluruh elemen curah hujan, melakukan konversi tipe pada pembagi `float64(n)`, dan mengembalikan nilai rata-rata dengan ketelitian dua desimal (`%.2f`).
4. **Pembalikan Urutan (*In-Place Reversal* via `balikData`)**: Membalik posisi elemen array tanpa memerlukan array tambahan dengan menukar elemen pasangan simetris (`A[i]` dengan `A[n-1-i]`) menggunakan variabel sementara `temp` hingga pertengahan panjang data (`n / 2`).

## Unguided

### 1. perpustakaan.go

```go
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
```

##### Output
![Screenshot Output Unguided](/praktikum/11-array/unguided/perpustakaan/output.png)

#### Deskripsi
Program `perpustakaan.go` dirancang untuk mengelola koleksi data buku perpustakaan dengan memadukan tipe bentukan `struct` dan array statis. Setiap entitas buku direpresentasikan melalui `type book struct` yang memuat empat atribut: `code`, `title`, `borrowed` (jumlah peminjaman), serta `pages` (jumlah halaman). Kumpulan buku tersebut ditampung ke dalam array `T` bertipe `books` dengan kapasitas maksimal `NMAX = 100`.

Alur kerja program terbagi ke dalam beberapa subprogram utama:
1. **Input Data (`bacaData`)**: Membaca data buku secara berulang menggunakan pointer `*books` dan `*n` hingga kapasitas maksimum tercapai atau pengguna memasukkan kata kunci `"SELESAI"` sebagai penanda akhir input.
2. **Menampilkan Data (`cetakData`)**: Memanfaatkan teknik *slicing* `T[:n]` dengan perulangan `for range` untuk mencetak seluruh atribut buku yang aktif di dalam array.
3. **Filter & Penghapusan Data (`hapusBuku`)**: Setelah membaca ambang batas minimal peminjaman `x`, prosedur ini menyaring buku yang memenuhi syarat (`T[i].borrowed >= x`) menggunakan pendekatan dua indeks (`i` dan `j`) secara *in-place*. Elemen yang lolos syarat disalin ke posisi `j`, lalu jumlah elemen aktif `*n` diperbarui menjadi `j`. Apabila seluruh buku terhapus (`n == 0`), program mencetak `"Tidak ada buku tersisa"` dan langsung berhenti.
4. **Perhitungan Total & Pencarian Buku Terfavorit (`totalPinjam` & `idxFavorit`)**: Menggunakan *named return value*, fungsi `totalPinjam` menjumlahkan seluruh nilai `borrowed` dari buku yang tersisa. Sementara itu, `idxFavorit` menelusuri array untuk mencari indeks buku dengan frekuensi peminjaman tertinggi; jika terdapat jumlah peminjaman yang sama, buku dengan jumlah halaman (`pages`) lebih sedikit akan diprioritaskan.

## Kesimpulan
1. Penggunaan tipe bentukan (`type` alias dan `struct`) memudahkan pengelompokan atribut data yang saling berkaitan—seperti kode, judul, jumlah peminjaman, dan halaman buku—ke dalam satu kesatuan tipe data yang terstruktur dan rapi.
2. Penggabungan `struct` dengan array statis memungkinkan pengolahan sekumpulan objek secara terorganisasi melalui indeks maupun operasi *slicing* (`T[:n]`).
3. Penerapan parameter pointer (`*arrReal`, `*books`, `*n`) pada prosedur sangat efektif untuk memodifikasi isi array secara langsung, seperti saat mengisi data baru, membalik urutan elemen, maupun menyaring data yang tidak memenuhi kriteria tanpa memerlukan array tambahan.
4. Pemahaman mengenai perbedaan karakteristik antara array statis dan struktur dinamis seperti `slice` serta `map` membantu menentukan struktur penyimpanan data yang paling efisien sesuai kebutuhan program.

## Referensi
1. Modul 11 Praktikum Algoritma Pemrograman - *Tipe Bentukan & Array*. Telkom University Purwokerto.