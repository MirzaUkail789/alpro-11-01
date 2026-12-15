# <h1 align="center">Tugas Pendahuluan Modul [Nomor Modul] - [Judul Modul/Topik]</h1>
<p align="center">Mirza Ukail Falah Triyarso - 109092600006</p>

### 1. digitpuluhan.go

```go
package main

import "fmt"

type arrInt [100]int

func puluhan(x int) int {
	return (x / 10) % 10
}

func idxPuluhanMax(A arrInt, n int) int {
	idx := 0
	for i := 1; i < n; i++ {
		pi, pm := puluhan(A[i]), puluhan(A[idx])
		if pi > pm || (pi == pm && A[i] > A[idx]) {
			idx = i
		}
	}
	return idx
}

func idxPuluhanMin(A arrInt, n int) int {
	idx := 0
	for i := 1; i < n; i++ {
		pi, pm := puluhan(A[i]), puluhan(A[idx])
		if pi < pm || (pi == pm && A[i] < A[idx]) {
			idx = i
		}
	}
	return idx
}

func main() {
	var A arrInt
	var n int
	fmt.Scan(&n)
	for i := 0; i < n; i++ {
		fmt.Scan(&A[i])
	}

	fmt.Println("Digit puluhan terbesar:", A[idxPuluhanMax(A, n)])
	fmt.Println("Digit puluhan terkecil:", A[idxPuluhanMin(A, n)])
}
```

##### Output
<!-- Path relatif dari readme.md ke folder unguided/[nama_soal]/output.png, contoh: -->
![Screenshot Output Unguided](/praktikum/12-pencarian-nilai-ekstrim/tp/soal1/output.png)


#### Deskripsi
Program digitpuluhan.go ini berfungsi untuk mencari dan menampilkan bilangan dengan digit puluhan terbesar dan terkecil dari sekumpulan angka yang dimasukkan oleh pengguna. Pertama-tama, program mendefinisikan tipe array statis bernama arrInt yang mampu menampung hingga 100 bilangan bulat, serta menyediakan fungsi puluhan yang bekerja dengan cara membagi bilangan dengan 10 lalu mengambil sisa bagi 10 untuk mengekstrak digit pada posisi puluhan.

Selanjutnya, program menggunakan dua fungsi pencarian, yaitu idxPuluhanMax dan idxPuluhanMin, yang menelusuri seluruh elemen array mulai dari indeks pertama hingga ke-n untuk melacak posisi indeks dari angka dengan digit puluhan paling besar maupun paling kecil. Apabila ditemukan dua bilangan yang memiliki digit puluhan bernilai sama, kedua fungsi tersebut memiliki aturan penentu di mana idxPuluhanMax akan memilih bilangan dengan nilai keseluruhan yang lebih besar, sedangkan idxPuluhanMin akan memilih bilangan dengan nilai keseluruhan yang lebih kecil. Terakhir, di dalam fungsi main, program akan membaca jumlah data n beserta deretan angkanya dari input pengguna, memanggil kedua fungsi pencari indeks tersebut, dan mencetak angka yang sesuai ke layar sebagai hasil akhir.

### 2. lomba.go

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

func idxTerbaik(T TabPeserta, n int) int {
	idx := 0
	for i := 1; i < n; i++ {
		if T[i].nilai > T[idx].nilai ||
			(T[i].nilai == T[idx].nilai && T[i].durasi < T[idx].durasi) {
			idx = i
		}
	}
	return idx
}

func idxTerendah(T TabPeserta, n int) int {
	idx := 0
	for i := 1; i < n; i++ {
		if T[i].nilai < T[idx].nilai ||
			(T[i].nilai == T[idx].nilai && T[i].durasi > T[idx].durasi) {
			idx = i
		}
	}
	return idx
}

func diAtasRata(T TabPeserta, n int) int {
	total := 0
	for i := 0; i < n; i++ {
		total += T[i].nilai
	}
	count := 0
	for i := 0; i < n; i++ {
		if T[i].nilai*n > total {
			count++
		}
	}
	return count
}

func main() {
	var T TabPeserta
	var n int
	fmt.Scan(&n)
	for i := 0; i < n; i++ {
		fmt.Scan(&T[i].id, &T[i].nama, &T[i].nilai, &T[i].durasi)
	}

	b := idxTerbaik(T, n)
	r := idxTerendah(T, n)

	fmt.Println("Peserta terbaik:")
	fmt.Println(T[b].id, T[b].nama, T[b].nilai, T[b].durasi)
	fmt.Println("Peserta dengan nilai terendah:")
	fmt.Println(T[r].id, T[r].nama, T[r].nilai, T[r].durasi)
	fmt.Println("Jumlah peserta di atas rata-rata:")
	fmt.Println(diAtasRata(T, n))
}
```

##### Output
![Screenshot Output Unguided](/praktikum/12-pencarian-nilai-ekstrim/tp/soal2/output.png)


#### Deskripsi
Program `lomba.go` ini berfungsi untuk mengolah data peserta lomba guna menentukan peserta terbaik, peserta dengan nilai terendah, serta jumlah peserta yang mendapatkan nilai di atas rata-rata. Pertama-tama, program mendefinisikan struktur data `Peserta` untuk menyimpan informasi ID, nama, nilai, dan durasi pengerjaan, yang kemudian dikumpulkan ke dalam sebuah array statis bernama `TabPeserta` dengan kapasitas maksimal 100 data.

Selanjutnya, program menggunakan fungsi `idxTerbaik` untuk mencari indeks peserta dengan nilai tertinggi—dan jika terdapat nilai yang sama, pemenangnya ditentukan berdasarkan durasi pengerjaan yang paling cepat—serta fungsi `idxTerendah` yang bekerja sebaliknya untuk mencari peserta dengan nilai terendah atau durasi terlama jika nilainya seri. Selain itu, terdapat fungsi `diAtasRata` yang menjumlahkan keseluruhan nilai peserta lalu menghitung berapa banyak peserta yang nilainya melampaui rata-rata menggunakan perbandingan perkalian bulat agar terhindar dari ketidakakuratan pembagian desimal. Terakhir, di dalam fungsi `main`, program membaca jumlah data `n` beserta rincian setiap peserta dari input pengguna, memanggil ketiga fungsi pengolahan tersebut, lalu menampilkan profil lengkap peserta terbaik, peserta terendah, dan total peserta yang berada di atas rata-rata ke layar.

## Kesimpulan
Pola dasar pencarian nilai ekstrem (minimum dan maksimum) pada array bekerja secara bertahap dengan menetapkan elemen paling awal sebagai patokan sementara, lalu menelusuri setiap elemen berikutnya secara berurutan. Setiap kali ditemukan elemen yang lebih sesuai dengan kriteria pencarian—baik lebih kecil, lebih besar, maupun memenuhi syarat tambahan saat terjadi nilai yang sama—posisi indeks patokan tersebut langsung diperbarui hingga seluruh data selesai diperiksa.

Dari penerapan pola tersebut pada kedua program, dapat disimpulkan bahwa menyimpan posisi indeks jauh lebih unggul dibandingkan sekadar menyimpan nilainya, terutama ketika data yang diolah berbentuk struktur majemuk (struct). Alih-alih menyalin ulang seluruh atribut data (seperti ID, nama, nilai, dan durasi) setiap kali terjadi pergantian kandidat pemenang, program cukup mengingat satu angka posisi indeksnya saja untuk kemudian mengakses keseluruhan informasi secara utuh di akhir proses. Selain hemat memori dan lebih cepat, kerangka logika ini juga sangat adaptif karena aturan perbandingannya bisa disesuaikan dengan mudah, mulai dari kriteria tunggal seperti digit puluhan hingga kriteria bertingkat pada penilaian lomba.