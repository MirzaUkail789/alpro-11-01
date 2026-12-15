# <h1 align="center">Tugas Pendahuluan Modul [Nomor Modul] - [Judul Modul/Topik]</h1>
<p align="center">Mirza Ukail Falah Triyarso - 109092600006</p>

### 1. sekolah.go

```go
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
```

##### Output
<!-- Path relatif dari readme.md ke folder unguided/[nama_soal]/output.png, contoh: -->
![Screenshot Output Unguided](/praktikum/10-fungsi-dan-prosedur/tp/prosedur/sekolah/output.png)


#### Deskripsi
Program ini mencari seorang murid di daftar absen, lalu menghitung berapa murid yang namanya diawali huruf yang sama dengan nama yang dicari.
## 1. Deklarasi Awal
 
```go
const NMAX int = 1001
type tabMurid [NMAX]string
```
 
- `NMAX` adalah kapasitas maksimum array (1001 elemen).
- `tabMurid` adalah tipe baru berupa array berisi 1001 string, dipakai untuk menyimpan nama-nama murid.
## 2. Fungsi `cariMurid`
 
```go
func cariMurid(T tabMurid, n int, nama string, posisi *int, ketemu *bool)
```
 
Fungsi ini melakukan **sequential search** (pencarian berurutan).
 
- `T` adalah array nama murid, `n` jumlah murid yang sebenarnya, dan `nama` nama yang dicari.
- `posisi` dan `ketemu` adalah **pointer**, sehingga nilainya bisa diubah dari dalam fungsi dan hasilnya terbawa keluar (seperti parameter output).
Cara kerjanya:
 
1. Awalnya `ketemu = false` dan `posisi = 0`.
2. Loop berjalan dari indeks 0 sampai `n-1`, dan berhenti lebih awal jika `ketemu` sudah `true`.
3. Jika `T[i] == nama`, maka `ketemu = true` dan `posisi = i + 1`. Ditambah 1 karena indeks array mulai dari 0, sedangkan nomor absen mulai dari 1.
## 3. Fungsi `hitungHuruf`
 
```go
func hitungHuruf(T tabMurid, n int, h byte, jumlah *int)
```
 
Fungsi ini menghitung berapa nama yang **huruf pertamanya** sama dengan `h`.
 
- `jumlah` direset ke 0, lalu setiap nama diperiksa.
- `len(T[i]) > 0` memastikan string tidak kosong sebelum mengakses `T[i][0]`, supaya tidak terjadi error *index out of range*.
- `T[i][0] == h` membandingkan karakter pertama (bertipe `byte`) dengan `h`.
## 4. Fungsi `main`
 
1. Membaca `n` (jumlah murid).
2. Membaca `n` nama murid ke dalam array `T`.
3. Membaca `nama` yang ingin dicari.
4. Memanggil `cariMurid`, lalu mencetak hasil:
   - Jika ketemu: `Murid terdaftar dan berada di urutan absen ke-X`
   - Jika tidak: `Murid tidak terdaftar`
5. Mengambil huruf pertama nama yang dicari (`h := nama[0]`), memanggil `hitungHuruf`, lalu mencetak jumlahnya dengan `%c` (format karakter).

### 2. penduduk.go

```go
package main

import "fmt"

const NMAX int = 1000

type penduduk struct {
	nama  string
	tahun int
	kota  string
}

type tabPenduduk [NMAX]penduduk

func cariTahun(T tabPenduduk, n, th int, idx *int) {
	*idx = -1
	for i := 0; i < n && *idx == -1; i++ {
		if T[i].tahun == th {
			*idx = i
		}
	}
}

func tertuaTermuda(T tabPenduduk, n int, tua, muda *penduduk) {
	*tua = T[0]
	*muda = T[0]
	for i := 1; i < n; i++ {
		if T[i].tahun < tua.tahun {
			*tua = T[i]
		}
		if T[i].tahun > muda.tahun {
			*muda = T[i]
		}
	}
}

func main() {
	var T tabPenduduk
	var n, th, idx int
	var tua, muda penduduk

	fmt.Scan(&n)
	for i := 0; i < n; i++ {
		fmt.Scan(&T[i].nama, &T[i].tahun, &T[i].kota)
	}
	fmt.Scan(&th)

	cariTahun(T, n, th, &idx)
	if idx != -1 {
		fmt.Printf("%s %d %s ditemukan di index ke-%d\n",
			T[idx].nama, T[idx].tahun, T[idx].kota, idx)
	} else {
		fmt.Println("Data tidak ditemukan")
	}

	tertuaTermuda(T, n, &tua, &muda)
	fmt.Printf("Penduduk tertua: %s (%d)\n", tua.nama, tua.tahun)
	fmt.Printf("Penduduk termuda: %s (%d)\n", muda.nama, muda.tahun)
}
```

##### Output
<!-- Path relatif dari readme.md ke folder unguided/[nama_soal]/output.png, contoh: -->
![Screenshot Output Unguided](/praktikum/10-fungsi-dan-prosedur/tp/prosedur/penduduk/output.png)


#### Deskripsi
Program ini menyimpan data penduduk (nama, tahun lahir, kota), mencari penduduk berdasarkan tahun lahir, lalu menentukan penduduk tertua dan termuda.

## 1. Deklarasi Awal
 
```go
const NMAX int = 1000
 
type penduduk struct {
	nama  string
	tahun int
	kota  string
}
 
type tabPenduduk [NMAX]penduduk
```
 
- `NMAX` adalah kapasitas maksimum array (1000 data).
- `penduduk` adalah **struct** yang menggabungkan tiga data: `nama`, `tahun` (tahun lahir), dan `kota`.
- `tabPenduduk` adalah array berisi 1000 struct `penduduk`.
## 2. Fungsi `cariTahun`
 
```go
func cariTahun(T tabPenduduk, n, th int, idx *int)
```
 
Fungsi ini melakukan **sequential search** berdasarkan tahun lahir.
 
1. `*idx` diisi `-1` sebagai tanda "belum ketemu".
2. Loop berjalan dari 0 sampai `n-1`, dan berhenti lebih awal jika `*idx` sudah bukan `-1`.
3. Jika `T[i].tahun == th`, maka `*idx = i`.
Karena loop berhenti di kecocokan pertama, yang dikembalikan hanya **data pertama** dengan tahun tersebut. Perlu diingat juga bahwa `idx` adalah **indeks array (mulai dari 0)**, bukan nomor urut seperti di program sebelumnya (`i + 1`).
 
## 3. Fungsi `tertuaTermuda`
 
```go
func tertuaTermuda(T tabPenduduk, n int, tua, muda *penduduk)
```
 
Fungsi ini mencari nilai minimum dan maksimum dari tahun lahir.
 
1. `*tua` dan `*muda` sama-sama diisi `T[0]` sebagai nilai awal.
2. Loop dimulai dari `i = 1`, lalu membandingkan:
   - Jika `T[i].tahun < tua.tahun`, maka `*tua = T[i]`. Tahun lahir lebih kecil berarti **lebih tua**.
   - Jika `T[i].tahun > muda.tahun`, maka `*muda = T[i]`. Tahun lahir lebih besar berarti **lebih muda**.
`tua` dan `muda` adalah pointer ke struct, sehingga seluruh data (nama, tahun, kota) ikut tersalin ke variabel di `main`. Go otomatis melakukan dereferensi, jadi `tua.tahun` boleh ditulis tanpa `(*tua).tahun`.
 
## 4. Fungsi `main`
 
1. Membaca `n` (jumlah penduduk).
2. Membaca `n` data, masing-masing berisi nama, tahun, dan kota.
3. Membaca `th` (tahun yang dicari).
4. Memanggil `cariTahun`, lalu mencetak data yang ditemukan beserta indeksnya, atau `Data tidak ditemukan`.
5. Memanggil `tertuaTermuda`, lalu mencetak penduduk tertua dan termuda.

## Kesimpulan
Prosedur adalah subprogram yang tidak mengembalikan nilai melalui return, namun tetap dapat mengubah nilai variabel di luar subprogram melalui parameter pointer yang ditandai dengan * pada tipe data parameternya. Prosedur berguna untuk memecah logika program menjadi bagian-bagian kecil dan dapat menghasilkan lebih dari satu keluaran sekaligus, seperti pada prosedur cariMurid yang menghasilkan posisi dan ketemu.