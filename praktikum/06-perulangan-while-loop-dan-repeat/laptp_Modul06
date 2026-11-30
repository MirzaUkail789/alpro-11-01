# <h1 align="center">Tugas Pendahuluan Modul [Nomor Modul] - [Judul Modul/Topik]</h1>
<p align="center">Mirza Ukail Falah Triyarso - 109092600006</p>

### 1. Lulus.go

```go
package main

import "fmt"

func main() {
	var nilai int

	for {
		fmt.Print("Masukkan nilai Anda: ")
		fmt.Scan(&nilai)

		if nilai == -1 {
			fmt.Println("Program selesai.")
			break
		}

		if nilai >= 60 {
			fmt.Println("Anda lulus ujian.")
		} else {
			fmt.Println("Anda tidak lulus ujian.")
		}
	}
}
```

##### Output
<!-- Path relatif dari readme.md ke folder unguided/[nama_soal]/output.png, contoh: -->
![Screenshot Output Unguided](/praktikum/06-perulangan-while-loop-dan-repeat/tp/lulus/output.png)


#### Deskripsi
Program lulus.go adalah program Go sederhana yang menentukan kelulusan ujian berdasarkan nilai yang dimasukkan pengguna. Program berjalan dalam perulangan tak terbatas dan terus meminta nilai sampai pengguna memasukkan -1 sebagai tanda berhenti. Untuk setiap nilai, jika nilai 60 ke atas program menampilkan "Anda lulus ujian.", dan jika di bawah 60 menampilkan "Anda tidak lulus ujian." Program ini belum memiliki validasi masukan, sehingga nilai di luar rentang wajar tetap diproses dan masukan berupa huruf dapat menimbulkan perilaku yang tidak diharapkan.

### 2. deret.go

```go
package main

import "fmt"

func main() {
	var n, sum int

	fmt.Print("Masukkan nilai n: ")
	fmt.Scan(&n)

	i := 1
	sum = 0

	for i <= n {
		sum += i
		i++
	}

	fmt.Println(sum)
}
```

##### Output
<!-- Path relatif dari readme.md ke folder unguided/[nama_soal]/output.png, contoh: -->
![Screenshot Output Unguided](/praktikum/06-perulangan-while-loop-dan-repeat/tp/deret/output.png)


#### Deskripsi
Program deret.go adalah program Go sederhana yang menghitung jumlah deret bilangan bulat dari 1 sampai n, yaitu 1 + 2 + 3 + ... + n, dengan n dimasukkan oleh pengguna. Program menggunakan variabel sum sebagai penampung hasil dan variabel i sebagai penghitung dalam perulangan for i <= n, yang menambahkan nilai i ke sum pada setiap putaran. Setelah perulangan selesai, program menampilkan total penjumlahan; misalnya untuk n = 5 hasilnya 15. Jika n bernilai 0 atau negatif, hasilnya 0, dan program belum memiliki validasi masukan sehingga input berupa huruf dapat menghasilkan keluaran 0.

### 3. duaterendah.go

```go
package main

import "fmt"

func main() {
	var n int
	fmt.Scan(&n)

	var nama, min1Nama, min2Nama string
	var nilai, min1Nilai, min2Nilai int

	i := 1
	for i <= n {
		fmt.Scan(&nama, &nilai)

		if i == 1 {
			min1Nilai = nilai
			min1Nama = nama
			min2Nilai = nilai
			min2Nama = nama
		} else {
			if nilai < min1Nilai {
				min2Nilai = min1Nilai
				min2Nama = min1Nama
				min1Nilai = nilai
				min1Nama = nama
			} else if min1Nilai == min2Nilai || nilai < min2Nilai {
				if min1Nilai == min2Nilai && nilai > min1Nilai {
					min2Nilai = nilai
					min2Nama = nama
				} else if nilai != min1Nilai && (nilai < min2Nilai || min1Nilai == min2Nilai) {
					min2Nilai = nilai
					min2Nama = nama
				}
			}
		}
		i++
	}

	fmt.Println(min1Nama)
	fmt.Println(min2Nama)
}   
```

##### Output
<!-- Path relatif dari readme.md ke folder unguided/[nama_soal]/output.png, contoh: -->
![Screenshot Output Unguided](/praktikum/06-perulangan-while-loop-dan-repeat/tp/duaterendah/output.png)


#### Deskripsi
Program duaterendah.go adalah program Go sederhana yang mencari dua orang dengan nilai terendah dari sejumlah n data berupa nama dan nilai. Program menyimpan data terendah pertama (min1Nama, min1Nilai) dan terendah kedua (min2Nama, min2Nilai), yang diperbarui pada setiap putaran perulangan for i <= n melalui percabangan if-else. Nilai yang sama persis dengan nilai terendah pertama tidak dianggap sebagai terendah kedua. Di akhir program, hanya nama yang ditampilkan: nama terendah pertama di baris pertama dan nama terendah kedua di baris kedua. Misalnya, dari data Andi 80, Budi 70, Cici 90, dan Dedi 60, hasilnya adalah Dedi lalu Budi. Jika n = 1 atau semua nilai sama, kedua keluaran berisi nama yang sama, dan program belum memiliki validasi masukan.

### 4. biaya.go

```go
package main

import "fmt"

func main() {
	var n int
	fmt.Print("Masukkan tahun ke-n: ")
	fmt.Scan(&n)

	// Biaya awal pada tahun ke-1
	var biaya float64 = 10000000

	i := 1
	for i < n {
		biaya = biaya + (biaya * 0.06)
		i++
	}

	fmt.Printf("%.0f\n", biaya)
}
```

##### Output
<!-- Path relatif dari readme.md ke folder unguided/[nama_soal]/output.png, contoh: -->
![Screenshot Output Unguided](/praktikum/06-perulangan-while-loop-dan-repeat/tp/biaya/output.png)


#### Deskripsi
Program ini adalah program Go sederhana yang menghitung biaya pada tahun ke-n, dimulai dari 10.000.000 pada tahun pertama dengan kenaikan 6% setiap tahun. Program menyimpan biaya dalam variabel biaya bertipe float64, lalu menggunakan perulangan for i < n untuk menambahkan 6% ke biaya sebanyak n - 1 kali. Hasil akhir ditampilkan tanpa angka desimal dengan %.0f. Misalnya, n = 1 menghasilkan 10000000, n = 2 menghasilkan 10600000, dan n = 3 menghasilkan 11236000. Jika n bernilai 0 atau negatif, hasilnya tetap 10000000, dan program belum memiliki validasi masukan sehingga input berupa huruf membuat n tetap 0.

## Kesimpulan
### Perulangan Gaya `while` pada Go

Go tidak memiliki kata kunci `while`. Sebagai gantinya, Go memakai `for` yang hanya berisi kondisi. Bentuk ini sebenarnya sama dengan perulangan `for` tiga komponen (inisialisasi, kondisi, dan post statement), hanya saja letak komponennya dipisah. Variabel awal dideklarasikan sebelum perulangan, kata kunci `for` hanya memegang kondisi, dan pembaruan nilai ditulis di dalam badan perulangan.

```go
i := 1
for i <= 5 {
	fmt.Println(i)
	i++
}
```

Blok perulangan akan terus dijalankan selama kondisinya bernilai `true`, dan berhenti begitu kondisinya menjadi `false`. Karena kondisi diperiksa sebelum badan perulangan dijalankan, badan perulangan bisa saja tidak berjalan sama sekali jika kondisinya sudah `false` sejak awal.

### Perulangan Gaya `repeat-until` pada Go

Go juga dapat meniru pola `repeat-until`. Bentuknya adalah `for` tanpa kondisi, dan syarat berhentinya ditaruh di dalam blok melalui `if` dan `break`.

```go
for {
	// proses yang diulang

	if kondisiBerhenti {
		break
	}
}
```

Badan perulangan selalu dijalankan minimal satu kali, karena pengecekan baru dilakukan setelah proses selesai. Jika `kondisiBerhenti` bernilai `true`, `break` dijalankan dan perulangan berakhir. Jika `false`, perulangan kembali ke awal dan terus berjalan sampai kondisi tersebut terpenuhi.

Dengan demikian, titik berhenti perulangan ini berada di dalam badan perulangan itu sendiri. Jika pernyataan `if` dan `break` tidak ada atau kondisinya tidak pernah terpenuhi, program akan masuk ke *infinite loop*, yaitu perulangan yang tidak pernah berhenti.

### Perbandingan Singkat

| Aspek | Gaya `while` | Gaya `repeat-until` |
|---|---|---|
| Bentuk | `for kondisi { ... }` | `for { ... if kondisi { break } }` |
| Pengecekan kondisi | Sebelum badan perulangan | Setelah badan perulangan |
| Minimal dijalankan | 0 kali | 1 kali |
| Perulangan berhenti saat | Kondisi bernilai `false` | Kondisi `break` bernilai `true` |

Contoh `repeat-until` ini sama dengan program `lulus.go`, yang menggunakan `for` tanpa kondisi dan berhenti lewat `if nilai == -1 { break }`. 