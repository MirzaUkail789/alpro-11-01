# <h1 align="center">Tugas Pendahuluan Modul 07 - Percabangan</h1>
<p align="center">Mirza Ukail Falah Triyarso - 109092600006</p>

### 1. Jelaskan perbedaan antara if, if-else, else if, dan switch pada bahasa pemrograman Go! Sebutkan juga dua perbedaan switch pada Go dibandingkan dengan switch pada Java.

#### Perbedaan if, if-else, else if, dan switch pada bahasa pemrograman Go
- **`if`**: Struktur kontrol keputusan paling mendasar yang hanya mengeksekusi blok kode di dalamnya apabila syarat kondisi terpenuhi atau bernilai `true`. Apabila kondisi bernilai `false`, program langsung mengabaikan blok tersebut.

- **`if-else`**: Menyediakan dua jalur eksekusi yang saling berlawanan. Jika evaluasi kondisi menghasilkan nilai `true`, maka instruksi di blok `if` yang dijalankan. Namun jika menghasilkan nilai `false`, kontrol program secara otomatis berpindah ke blok `else`.

- **`else if`**: Digunakan untuk menguji percabangan bersyarat bertingkat atau banyak kondisi secara berurutan. Program mengevaluasi ekspresi satu per satu dari atas ke bawah. Saat ditemukan kondisi pertama yang bernilai `true`, blok kodenya dieksekusi dan seluruh sisa pengecekan berikutnya akan dilewati.

- **`switch`**: Alternatif struktur kontrol yang dirancang untuk memilih salah satu dari banyak cabang eksekusi berdasarkan pencocokan nilai atau evaluasi kondisi. Penulisan `switch` cenderung lebih rapi, terstruktur, dan mudah dibaca dibandingkan barisan `else if` yang panjang.

#### Perbedaan switch pada bahasa Go dengan switch pada Java

1. **Mekanisme Break (Fallthrough Default)**:
   - Pada **Java**, secara *default* eksekusi `case` akan terus berlanjut ke `case` di bawahnya (*fallthrough*) kecuali jika dihentikan secara eksplisit menggunakan perintah `break`.
   - Pada **Go**, fitur *break* bersifat implisit/otomatis. Setelah sebuah `case` selesai dieksekusi, program langsung keluar dari blok `switch`. Jika ingin meneruskan eksekusi ke `case` berikutnya, programmer Go harus mencantumkan kata kunci `fallthrough` secara eksplisit.

2. **Fleksibilitas Tanpa Ekspresi (Tagless Switch)**:
   - Pada **Go**, `switch` dapat ditulis tanpa menyertakan variabel/ekspresi di samping kata kunci `switch`. Hal ini memungkinkan setiap `case` memuat ekspresi logika yang kompleks (mirip seperti rantai `if-else`).
   - Pada **Java**, `switch` bertindak sebagai pembanding nilai tunggal terhadap konstanta/ekspresi tertentu (meskipun versi Java modern mendukung *pattern matching*, sintaks dasarnya tetap membutuhkan variabel penentu di awal).


---

### 2. bilangan.go

```go
package main

import "fmt"

func main() {
	var n int
	fmt.Scan(&n)

	if n == 0 {
		fmt.Println("Nol")
		return
	}

	var paritas, tanda string

	// n%2 bernilai -1 untuk ganjil negatif di Go, jadi cukup dicek dengan == 0
	if n%2 == 0 {
		paritas = "Genap"
	} else {
		paritas = "Ganjil"
	}

	if n > 0 {
		tanda = "Positif"
	} else {
		tanda = "Negatif"
	}

	fmt.Printf("%s, %s\n", paritas, tanda)
}
```


#### Deskripsi
`bilangan.go` merupakan program yang dirancang untuk mengklasifikasikan sifat dari sebuah bilangan bulat berdasarkan dua kriteria utama: paritas (genap/ganjil) dan tanda nilai (positif/negatif). 

Program pertama-tama memeriksa apakah input bernilai `0`, yang jika terpenuhi akan langsung mencetak `"Nol"` dan menghentikan eksekusi menggunakan instruksi `return`. Jika bukan nol, program menentukan jenis paritas menggunakan operasi modulasi `n % 2` serta menentukan tanda bilangan melalui pengkondisian `n > 0`. Hasil klasifikasi disimpan ke dalam variabel bertipe string (`paritas` dan `tanda`), kemudian ditampilkan secara bersamaan menggunakan `fmt.Printf`.


---

### 3. hari.go

```go
package main

import "fmt"

func main() {
	var n int
	fmt.Scan(&n)

	switch n {
	case 1:
		fmt.Println("Senin")
	case 2:
		fmt.Println("Selasa")
	case 3:
		fmt.Println("Rabu")
	case 4:
		fmt.Println("Kamis")
	case 5:
		fmt.Println("Jumat")
	case 6:
		fmt.Println("Sabtu")
	case 7:
		fmt.Println("Minggu")
	default:
		fmt.Println("Nomor hari tidak valid")
	}
}
```


#### Deskripsi
`hari.go` merupakan program pemetaan angka menjadi nama hari dalam sepekan memanfaatkan struktur kontrol `switch-case`. 

Input variabel `n` berupa bilangan bulat dipetakan secara langsung:
- `1` : Senin
- `2` : Selasa
- `3` : Rabu
- `4` : Kamis
- `5` : Jumat
- `6` : Sabtu
- `7` : Minggu

Jika nilai `n` berada di luar rentang `1` hingga `7`, maka kontrol akan berpindah ke blok `default` untuk menampilkan pesan kesalahan `"Nomor hari tidak valid"`.


---

### 4. terbesar.go

```go
package main

import "fmt"

func main() {
	var a, b, c int
	fmt.Scan(&a, &b, &c)

	var terbesar int

	if a >= b && a >= c {
		terbesar = a
	} else if b >= a && b >= c {
		terbesar = b
	} else {
		terbesar = c
	}

	fmt.Println(terbesar)
}
```



#### Deskripsi
`terbesar.go` merupakan program yang berfungsi untuk menentukan nilai maksimum di antara tiga buah bilangan bulat (`a`, `b`, dan `c`) yang dimasukkan pengguna. 

Program membandingkan kombinasi pasangan nilai menggunakan operator logika konjungsi (`&&`) dan operator relasional (`>=`). Nilai tertinggi yang berhasil diidentifikasi ditampung sementara ke dalam variabel `terbesar`, sebelum akhirnya dicetak ke layar konsol melalui fungsi `fmt.Println`.


---

## Kesimpulan
Struktur percabangan (`if`, `if-else`, `else if`, dan `switch`) merupakan mekanisme penting dalam pemrograman untuk mengontrol alur eksekusi keputusan berdasarkan kondisi data. Pemilihan antara `if-else` dan `switch` bergantung pada kebutuhan: `if-else` sangat fleksibel untuk evaluasi logika berbasis rentang/kondisi kompleks, sementara `switch` memberikan kejelasan sintaks yang lebih optimal saat menangani pemetaan nilai tunggal atau kasus yang banyak.