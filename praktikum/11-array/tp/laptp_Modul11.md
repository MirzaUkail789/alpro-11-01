# <h1 align="center">Tugas Pendahuluan Modul [Nomor Modul] - [Judul Modul/Topik]</h1>
<p align="center">Mirza Ukail Falah Triyarso - 109092600006</p>

### 1. pelamar.go

```go
package main

import (
	"fmt"
)

const NMAX = 100

type applicant struct {
	id, name     string
	testGrade    float64
	testDuration int
}

type applicants [NMAX]applicant

func salinLolos(A applicants, n int, batas float64, B *applicants, m *int) {
	*m = 0
	for i := 0; i < n; i++ {
		if A[i].testGrade >= batas {
			B[*m] = A[i]
			*m++
		}
	}
}

func rataDurasi(B applicants, m int) float64 {
	total := 0
	for i := 0; i < m; i++ {
		total += B[i].testDuration
	}
	return float64(total) / float64(m)
}

func main() {
	var A, B applicants
	var n, m int
	var batas float64

	for n < NMAX {
		var id string
		fmt.Scan(&id)
		if id == "END" {
			break
		}
		fmt.Scan(&A[n].name, &A[n].testGrade, &A[n].testDuration)
		A[n].id = id
		n++
	}
	fmt.Scan(&batas)

	salinLolos(A, n, batas, &B, &m)

	fmt.Println("Data awal:")
	for i := 0; i < n; i++ {
		fmt.Printf("%s %s %.1f %d\n", A[i].id, A[i].name, A[i].testGrade, A[i].testDuration)
	}

	fmt.Printf("Pelamar lolos (nilai >= %.1f):\n", batas)
	if m == 0 {
		fmt.Println("Tidak ada pelamar yang lolos")
		return
	}
	for i := 0; i < m; i++ {
		fmt.Printf("%s %s %.1f %d\n", B[i].id, B[i].name, B[i].testGrade, B[i].testDuration)
	}
	fmt.Printf("Jumlah pelamar lolos: %d\n", m)
	fmt.Printf("Rata-rata durasi: %.2f menit\n", rataDurasi(B, m))
}
```

##### Output
<!-- Path relatif dari readme.md ke folder unguided/[nama_soal]/output.png, contoh: -->
![Screenshot Output Unguided](/praktikum/11-array/tp/pelamar/output.png)


#### Deskripsi
Program pelamar.go menyaring pelamar berdasarkan nilai tes, lalu menghitung rata-rata durasi tes dari yang lolos.

Data tiap pelamar (id, nama, nilai tes, durasi tes) dibaca dari input sampai ditemukan kata "END" atau sampai mencapai batas 100 data, lalu dibaca nilai batas kelulusan. Fungsi salinLolos menyalin pelamar dengan nilai lebih besar atau sama dengan batas ke array baru. Program mencetak seluruh data awal, lalu daftar pelamar yang lolos beserta jumlahnya. Jika tidak ada yang lolos, program menampilkan pesan khusus dan berhenti, sehingga tidak terjadi pembagian dengan nol. Jika ada, fungsi rataDurasi menghitung rata-rata durasi tes mereka dan hasilnya dicetak dengan dua angka di belakang koma.

### 2. nama.go

```go
package main

import "fmt"

const NMAX = 9999

type arrString [NMAX]string

func cetakData(A arrString, n int) {
	for i := 0; i < n; i++ {
		if i > 0 {
			fmt.Print(", ")
		}
		fmt.Print(A[i])
	}
	fmt.Println(".")
}

func sisipData(A *arrString, n *int, p int, x string) {
	copy(A[p:*n+1], A[p-1:*n])
	A[p-1] = x
	*n++
}

func hapusData(A *arrString, n *int, q int) {
	copy(A[q-1:], A[q:*n])
	*n--
}

func main() {
	var A arrString
	var n, p, q int
	var x string

	fmt.Scan(&n)
	for i := 0; i < n; i++ {
		fmt.Scan(&A[i])
	}
	fmt.Scan(&p, &x, &q)

	fmt.Print("Data awal: ")
	cetakData(A, n)
	sisipData(&A, &n, p, x)
	fmt.Print("Setelah penyisipan: ")
	cetakData(A, n)
	hapusData(&A, &n, q)
	fmt.Print("Setelah penghapusan: ")
	cetakData(A, n)
}
```

##### Output
<!-- Path relatif dari readme.md ke folder unguided/[nama_soal]/output.png, contoh: -->
![Screenshot Output Unguided](/praktikum/11-array/tp/nama/output.png)


#### Deskripsi
Program ini membaca daftar string, lalu menyisipkan satu data dan menghapus satu data pada posisi tertentu, sambil mencetak isi daftar di setiap tahap.

Pertama, program membaca jumlah data n, isi n string, lalu posisi penyisipan p, string x yang disisipkan, dan posisi penghapusan q. Posisi dihitung mulai dari 1. Fungsi sisipData menggeser elemen ke kanan dengan copy, menaruh x di indeks p-1, lalu menambah n. Fungsi hapusData menggeser elemen ke kiri untuk menimpa data pada posisi q, lalu mengurangi n. Fungsi cetakData menampilkan data dipisah koma dan diakhiri titik. Program mencetak tiga tahap: data awal, setelah penyisipan, dan setelah penghapusan, di mana posisi q mengacu pada array setelah penyisipan. Program tidak memeriksa validitas p dan q, sehingga nilai di luar rentang bisa menyebabkan panic.

## Kesimpulan
Array adalah struktur data yang menyimpan sekumpulan data bertipe sama dalam satu variabel, dengan ukuran tetap dan diakses melalui indeks yang dimulai dari 0. Pada Go, ukuran array ditentukan saat deklarasi, sehingga umumnya dipakai konstanta seperti NMAX sebagai kapasitas maksimum, sedangkan jumlah data yang benar-benar terpakai dicatat dalam variabel terpisah (n). Array juga bisa dikombinasikan dengan tipe bentukan (struct), seperti pada data pelamar yang menyimpan id, nama, nilai, dan durasi.

Dua program yang dibahas menunjukkan operasi dasar pada array. Program pelamar.go memperlihatkan penelusuran seluruh data (traversal), penyaringan data berdasarkan syarat, penyalinan ke array lain, dan penghitungan rata-rata. Program kedua memperlihatkan penyisipan data, yaitu menggeser elemen ke kanan agar tersedia ruang, dan penghapusan data, yaitu menggeser elemen ke kiri untuk menimpa data yang dihapus. Keduanya juga menunjukkan bahwa array dikirim ke fungsi sebagai salinan (pass by value), sehingga untuk mengubah isinya harus memakai pointer.

Hal yang perlu diperhatikan adalah ukuran array tidak bisa bertambah, indeks di luar rentang menyebabkan panic, dan penyisipan atau penghapusan membutuhkan pergeseran elemen sehingga lebih lambat untuk data yang banyak. Karena itu, validasi input seperti posisi p dan q serta pengecekan kondisi data kosong (m = 0) perlu dilakukan agar program berjalan aman.