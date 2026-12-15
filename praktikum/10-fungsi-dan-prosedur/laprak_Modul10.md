# <h1 align="center">Laporan Praktikum Modul [Nomor Modul] - [Judul Modul/Topik]</h1>
<p align="center">Mirza Ukail Falah Triyarso - 109092600006</p>

## Dasar Teori

### Pemrograman Modular
Bayangin kamu bikin program yang gede banget. Kalau semuanya ditulis jadi satu, pasti pusing sendiri pas baca atau benerin bug-nya. Nah, pemrograman modular itu solusinya: program besar dipotong-potong jadi bagian kecil yang lebih gampang diurus. Potongan kecil ini namanya `subprogram`.

Subprogram ada dua jenis, yaitu `fungsi` dan `prosedur`. Di Golang, dua-duanya sama-sama ditulis pakai `func`, jadi bedanya bukan di kata kunci, tapi di perilakunya:
- Fungsi ngasih balik sebuah nilai
- Prosedur cuma kerja doang, nggak ngasih balik apa-apa

### 1. Fungsi
Anggap fungsi itu kayak mesin: kamu masukin sesuatu, mesinnya olah, terus keluar hasilnya. Jadi fungsi pasti ngembaliin nilai.

Cara ngenalin fungsi:
- Ada tipe data hasil yang ditulis setelah tanda `()`
- Ada `return` di dalam badannya

Contoh:
```go
func penjumlahan(a, b int) int {
    return a + b
}

func main() {
    var a, b int
    fmt.Scan(&a, &b)

    fmt.Println(penjumlahan(a, b)) // hasil fungsi langsung dicetak
}
```

### 2. Prosedur
Kalau prosedur, anggap aja itu "paket instruksi". Beberapa langkah dibungkus jadi satu nama biar kodenya nggak berantakan dan nggak ditulis berulang-ulang. Di prosedur ada dua istilah penting: parameter formal dan parameter aktual.

Parameter formal itu yang kamu tulis di dalam `()` waktu bikin func:
```go
func prosedur(..., ... int) {...}
```
Kalau parameter aktual, itu nilai (atau variabel, atau ekspresi) yang kamu kasih saat manggil fungsi/prosedurnya.

Sebuah subprogram bisa disebut prosedur kalau:
- Nggak ada tipe data hasil, karena memang nggak ada yang dikembaliin.
- Nggak ada `return`

Contoh:
```go
func penjumlahan(a, b int) {
    fmt.Println(a + b)
}

func main() {
    var a, b int
    fmt.Scan(&a, &b)

    penjumlahan(a, b) // tinggal panggil, nggak perlu ditampung
}
```

Bedanya sama fungsi, `penjumlahan` di atas nggak punya tipe hasil dan nggak ada `return`. Hasilnya langsung diurus di dalam prosedur itu sendiri (di sini langsung dicetak). Tapi prosedur punya trik lain: dia bisa ngubah nilai variabel di luar lewat parameter pointer (ditandai `*` di tipe datanya), jadi tetap bisa "ngasih efek" tanpa `return`.

#### Pass by Value
Di sini, nilai yang kamu kirim cuma difotokopi ke parameter formal. Karena yang dipegang prosedur hanya fotokopinya, kalau diubah-ubah di dalam, variabel aslinya tetap aman nggak berubah.

#### Pass by Reference (Pointer) *
Pointer itu variabel yang isinya bukan nilai biasa, tapi alamat dari variabel lain. Dengan pointer, prosedur bisa ngubah variabel asli yang dikirim dari `main` (atau dari mana pun), tanpa perlu `return`.

Biar jadi pointer, tipe parameternya dikasih `*`. Terus pas manggil prosedurnya, variabelnya diawali `&` supaya yang dikirim itu alamatnya.

Contoh:
```go
func tambahSatu(n *int) {
	*n = *n + 1
}

func main() {
	angka := 5
	tambahSatu(&angka)
	fmt.Println(angka) // keluarnya 6
}
```
Jadi `&angka` ngirim alamat `angka` ke prosedur, dan `n *int` yang nangkep alamat itu. Di dalam prosedur, `*n` dipakai buat ngakses sekaligus ngubah isi yang ada di alamat tadi. Makanya setelah `tambahSatu` dipanggil, `angka` di `main` ikut berubah dari 5 jadi 6.

## Guided

### 1. player.go(Fungsi)

```go
package main

import "fmt"

const NMAX int = 999

type player struct {
	nickname string
	score    int
}

type tabPlayer [NMAX]player

func rataRata(T tabPlayer, n int) float64 {
	total := 0
	for i := 0; i < n; i++ {
		total += T[i].score
	}
	return float64(total) / float64(n)
}

func idxTertinggi(T tabPlayer, n int) int {
	idx := 0
	for i := 1; i < n; i++ {
		if T[i].score > T[idx].score {
			idx = i
		}
	}
	return idx
}

func hitungDiAtas(T tabPlayer, n int, batas float64) int {
	count := 0
	for i := 0; i < n; i++ {
		if float64(T[i].score) > batas {
			count++
		}
	}
	return count
}

func main() {
	var T tabPlayer
	var n int
	fmt.Scan(&n)
	for i := 0; i < n; i++ {
		fmt.Scan(&T[i].nickname, &T[i].score)
	}

	avg := rataRata(T, n)
	best := idxTertinggi(T, n)
	di := hitungDiAtas(T, n, avg)

	fmt.Printf("Rata-rata skor: %.2f\n", avg)
	fmt.Printf("Player terbaik: %s (%d)\n", T[best].nickname, T[best].score)
	fmt.Printf("Jumlah player di atas rata-rata: %d\n", di)
}
```
#### Deskripsi
Program `player.go` membaca data sejumlah pemain (nickname dan skor), lalu menampilkan tiga hasil: rata-rata skor, pemain dengan skor tertinggi, dan jumlah pemain yang skornya di atas rata-rata.

Data disimpan dalam array bertipe struct `player` (maksimal 999 pemain). Tiga fungsi bekerja secara terpisah: `rataRata` menjumlahkan semua skor lalu membaginya dengan jumlah pemain, `idxTertinggi` mencari indeks pemain dengan skor terbesar, dan `hitungDiAtas` menghitung berapa pemain yang skornya melebihi rata-rata. Fungsi `main` membaca input, memanggil ketiga fungsi tersebut, lalu mencetak hasilnya.

### 2. sapi.go(Prosedur)

```go
package main

import "fmt"

const NMAX int = 10000

type Arr [NMAX]int

func bacaData(T *Arr, n int) {
	for i := 0; i < n; i++ {
		fmt.Scan(&T[i])
	}
}

func geserKanan(T *Arr, n int) {
	terakhir := T[n-1]
	for i := n - 1; i > 0; i-- {
		T[i] = T[i-1]
	}
	T[0] = terakhir
}

func cetak(T Arr, n int) {
	for i := 0; i < n; i++ {
		if i > 0 {
			fmt.Print(" ")
		}
		fmt.Print(T[i])
	}
	fmt.Println()
}

func main() {
	var T Arr
	var n, k int
	fmt.Scan(&n, &k)
	bacaData(&T, n)

	for i := 0; i < k%n; i++ {
		geserKanan(&T, n)
	}
	cetak(T, n)
}   
```
#### Deskripsi
Program ini membaca n bilangan ke dalam array, lalu menggesernya ke kanan secara melingkar sebanyak k kali dan mencetak hasilnya. Elemen yang keluar dari ujung kanan dipindahkan ke posisi paling kiri.

Fungsi bacaData mengisi array dari input, geserKanan menggeser semua elemen satu langkah ke kanan (elemen terakhir disimpan dulu lalu ditaruh di indeks 0), dan cetak menampilkan isi array dipisahkan spasi. Di main, pergeseran cukup dilakukan k % n kali karena menggeser sebanyak n kali akan mengembalikan array ke bentuk semula.

Contoh: data 1 2 3 4 5 dengan k = 2 menghasilkan 4 5 1 2 3. Kekurangannya, jika n bernilai 0 program akan error karena pembagian dengan nol.

<!-- Tambahkan blok file/kode lain sesuai jumlah file pada soal guided -->

## Unguided

### 1. gempa.go(Fungsi)

```go
package main

import "fmt"

const NMAX int = 999

type gempa struct {
	nama     string
	tahun    int
	magnitudo float64
}

type tabGempa [NMAX]gempa

// Menentukan kategori berdasarkan magnitudo
func kategori(m float64) string {
	if m < 4.0 {
		return "Minor"
	} else if m < 6.0 {
		return "Sedang"
	} else if m < 7.0 {
		return "Kuat"
	}
	return "Besar"
}

// Menghitung rata-rata magnitudo dari n data
func rataMagnitudo(T tabGempa, n int) float64 {
	var total float64
	for i := 0; i < n; i++ {
		total += T[i].magnitudo
	}
	return total / float64(n)
}

// Mengembalikan indeks gempa terkuat (yang pertama muncul jika ada kembar)
func idxTerkuat(T tabGempa, n int) int {
	idx := 0
	for i := 1; i < n; i++ {
		if T[i].magnitudo > T[idx].magnitudo {
			idx = i
		}
	}
	return idx
}

// Menghitung jumlah gempa dengan kategori k
func hitungKategori(T tabGempa, n int, k string) int {
	count := 0
	for i := 0; i < n; i++ {
		if kategori(T[i].magnitudo) == k {
			count++
		}
	}
	return count
}

func main() {
	var T tabGempa
	var n int

	fmt.Scan(&n)
	for i := 0; i < n; i++ {
		fmt.Scan(&T[i].nama, &T[i].tahun, &T[i].magnitudo)
	}

	for i := 0; i < n; i++ {
		fmt.Printf("%s %d %.1f %s\n", T[i].nama, T[i].tahun, T[i].magnitudo, kategori(T[i].magnitudo))
	}

	fmt.Printf("Rata-rata magnitudo: %.2f\n", rataMagnitudo(T, n))

	t := idxTerkuat(T, n)
	fmt.Printf("Gempa terkuat: %s %d %.1f\n", T[t].nama, T[t].tahun, T[t].magnitudo)

	fmt.Printf("Jumlah gempa kategori Besar: %d\n", hitungKategori(T, n, "Besar"))
}
```

##### Output
<!-- Path relatif dari readme.md ke folder unguided/[nama_soal]/output.png, contoh: -->
![Screenshot Output Unguided](/praktikum/10-fungsi-dan-prosedur/unguided/fungsi/output.png)


#### Deskripsi
Program Go tersebut digunakan untuk mencatat, mengkategorikan, dan menganalisis data kejadian gempa bumi menggunakan tipe data bentukan (`struct`) dan array statis berkapasitas maksimal 999 data. Pertama, program mendefinisikan struktur data `gempa` yang berisi nama lokasi, tahun kejadian, dan nilai magnitudo, lalu menyimpannya ke dalam tipe array `tabGempa`.

Di dalamnya terdapat empat fungsi pendukung untuk mengolah data. Fungsi `kategori` mengelompokkan kekuatan gempa menjadi "Minor" jika di bawah 4.0, "Sedang" untuk 4.0 hingga di bawah 6.0, "Kuat" untuk 6.0 hingga di bawah 7.0, dan "Besar" untuk 7.0 ke atas. Fungsi `rataMagnitudo` menjumlahkan seluruh nilai magnitudo lalu membaginya dengan jumlah data untuk mendapatkan nilai rata-rata. Fungsi `idxTerkuat` mencari posisi indeks gempa dengan magnitudo paling besar (mengambil data yang pertama kali muncul jika ada nilai kembar), sedangkan fungsi `hitungKategori` menghitung total kejadian gempa yang masuk ke dalam kategori tertentu.

Saat dijalankan di fungsi `main`, program pertama-tama meminta input jumlah data `n` beserta rincian nama, tahun, dan magnitudo untuk setiap gempa. Setelah semua data tersimpan, program menampilkan kembali daftar gempa tersebut lengkap dengan kategorinya dalam format satu angka di belakang koma. Terakhir, program mencetak hasil analisis berupa nilai rata-rata magnitudo (dua angka di belakang koma), detail gempa terkuat, serta jumlah total gempa yang masuk dalam kategori "Besar".
### 2. nim.go(Prosedur)
```go
package main

import "fmt"

const NMAX = 2002

type tabNIM [NMAX]int

func cariNIM(T tabNIM, n, x int, idx *int) {
	*idx = -1
	for i := 0; i < n; i++ {
		if T[i] == x {
			*idx = i
			return
		}
	}
}

func ubahNIM(T *tabNIM, idx, baru int) {
	T[idx] = baru
}

func cetak(T tabNIM, n int) {
	for _, v := range T[:n] {
		fmt.Println(v)
	}
}

func main() {
	var T tabNIM
	var n, x, baru, idx int

	fmt.Scan(&n)
	for i := 0; i < n; i++ {
		fmt.Scan(&T[i])
	}
	fmt.Scan(&x)

	cariNIM(T, n, x, &idx)
	if idx == -1 {
		fmt.Println("NIM tidak ditemukan dalam sistem")
		return
	}

	fmt.Scan(&baru)
	fmt.Printf("Mahasiswa dengan NIM %d terdaftar pada posisi ke-%d\n", x, idx+1)
	ubahNIM(&T, idx, baru)
	fmt.Println("Daftar NIM setelah terjadi perubahan data:")
	cetak(T, n)
}
```

##### Output
![Screenshot Output Unguided](/praktikum/10-fungsi-dan-prosedur/unguided/prosedur/output.png)

#### Deskripsi
Program Go tersebut digunakan untuk mencari dan memperbarui data Nomor Induk Mahasiswa (NIM) di dalam sebuah array statis berkapasitas maksimal 2002 elemen bertipe integer (`tabNIM`). Pertama, program mendeklarasikan prosedur `cariNIM` yang menggunakan metode pencarian beruntun (*sequential search*) untuk menemukan posisi NIM yang dicari (`x`) dan menyimpan indeksnya ke dalam variabel pointer `idx` (bernilai `-1` jika tidak ditemukan). Selanjutnya, terdapat prosedur `ubahNIM` yang menerima pointer array agar perubahan nilai pada indeks tertentu dapat tersimpan langsung ke data asli, serta prosedur `cetak` untuk menampilkan seluruh daftar NIM sebanyak `n` data menggunakan perulangan `range`.

Saat dijalankan di fungsi `main`, program meminta input jumlah mahasiswa `n`, daftar NIM sebanyak `n` kali, dan NIM target `x` yang ingin dicari. Setelah memanggil `cariNIM`, program mengecek apakah nilai `idx` sama dengan `-1`; jika benar, program mencetak pesan bahwa NIM tidak ditemukan dan langsung berhenti. Namun jika ditemukan, program akan meminta input NIM pengganti (`baru`), menampilkan informasi posisi urutan mahasiswa tersebut (`idx + 1`), memperbarui datanya melalui `ubahNIM`, dan akhirnya mencetak kembali seluruh daftar NIM yang telah diperbarui.

<!-- Duplikasi blok "### [nama_soal]" sesuai jumlah folder soal di dalam unguided -->


## Kesimpulan
Dalam pemrograman bahasa Go, **fungsi** dan **prosedur** sama-sama dideklarasikan menggunakan kata kunci `func` untuk memecah program menjadi bagian-bagian kecil (*modular*), namun keduanya memiliki perbedaan mendasar dalam cara mengolah dan mengembalikan data.

### 1. Kesimpulan Konsep Dasar (Fungsi vs Prosedur di Go)
* **Fungsi (*Function*):** Subprogram yang **memiliki nilai kembalian** (*return value*). Tipe data kembaliannya wajib ditulis setelah daftar parameter, dan di dalamnya harus terdapat kata kunci `return` untuk mengirimkan hasil perhitungan. Fungsi umumnya menerima parameter secara *pass-by-value* (salinan data) karena tujuannya hanya menghitung dan menghasilkan nilai baru tanpa mengubah data asli.
* **Prosedur (*Procedure*):** Subprogram yang **tidak memiliki nilai kembalian** (tidak ada tipe kembalian setelah tanda kurung parameter). Prosedur berfokus pada menjalankan suatu aksi (seperti mencetak ke layar) atau memodifikasi data secara langsung. Jika prosedur bertugas mengubah nilai variabel atau array dari pemanggilnya, ia wajib menggunakan **pointer (`*` dan `&`)** agar perubahan terjadi pada alamat memori aslinya (*pass-by-reference*).

---

### 2. Kesimpulan Penerapan pada Kedua Program Contoh

* **Program Pertama (Data Gempa Bumi — Menerapkan Fungsi):**
  * Menggunakan fungsi seperti `kategori()`, `rataMagnitudo()`, `idxTerkuat()`, dan `hitungKategori()` karena setiap subprogram bertugas **menghitung atau mengolah data untuk menghasilkan satu nilai baru** (berupa `string`, `float64`, atau `int`).
  * Array `tabGempa` dikirim tanpa pointer karena program hanya perlu membaca datanya untuk dihitung, tanpa mengubah isi array tersebut.

* **Program Kedua (Data NIM Mahasiswa — Menerapkan Prosedur):**
  * Menggunakan prosedur seperti `cariNIM()`, `ubahNIM()`, dan `cetak()` karena tidak ada nilai yang dikembalikan langsung melalui `return` fungsi.
  * Pada `cariNIM` (`idx *int`) dan `ubahNIM` (`T *tabNIM`), digunakan **pointer** agar prosedur dapat memperbarui nilai indeks pencarian dan mengganti data NIM lama dengan yang baru secara permanen di dalam memori variabel milik `main`. Sedangkan pada `cetak`, pointer tidak diperlukan karena prosedur hanya menjalankan aksi menampilkan isi array ke layar.

## Referensi
### 1. Modul pembelajaran Fungsi & Prosedur (Modul 9 & 10)
<!-- Tambahkan nomor referensi berikutnya sesuai kebutuhan -->
