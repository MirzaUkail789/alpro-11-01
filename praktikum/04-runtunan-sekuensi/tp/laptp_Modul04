# <h1 align="center">Tugas Pendahuluan Modul [Nomor Modul] - [Judul Modul/Topik]</h1>
<p align="center">Mirza Ukail Falah Triyarso - 109092600006</p>

### 1. evaluasi_ekspresi.go

```go
package main

import "fmt"

func main() {
	intNum := 5
	intOther := 10
	var sngNum float64 = -3

	fmt.Println("No | Hasil | Kondisi")
	fmt.Println("---|-------|--------")

	fmt.Printf("1  | %v | intNum > 5\n", intNum > 5)
	fmt.Printf("2  | %v | intNum >= 5 && intOther < 11\n", intNum >= 5 && intOther < 11)
	fmt.Printf("3  | %v | sngNum != -1 || intOther < 0\n", sngNum != -1 || intOther < 0)
	fmt.Printf("4  | %v | !(intNum > 3) || intNum <= 5\n", !(intNum > 3) || intNum <= 5)
	fmt.Printf("5  | %v | !(intOther >= intNum)\n", !(intOther >= intNum))
	fmt.Printf("6  | %v | 0 - sngNum > 0\n", 0-sngNum > 0)
	fmt.Printf("7  | %v | 4 / 2 == intOther / intNum\n", 4/2 == intOther/intNum)
	fmt.Printf("8  | %v | intOther %% 2 == 0\n", intOther%2 == 0)
	fmt.Printf("9  | %v | intOther + 2 * intNum != 30 || !(sngNum > 0)\n", intOther+2*intNum != 30 || !(sngNum > 0))
	fmt.Printf("10 | %v | intOther > 0 && intNum > 0 || sngNum > 0\n", intOther > 0 && intNum > 0 || sngNum > 0)
	fmt.Printf("11 | %v | sngNum > 0 || (intNum >= 0 && -1 * intOther == -10)\n", sngNum > 0 || (intNum >= 0 && -1*intOther == -10))
	fmt.Printf("12 | %v | intNum == 5\n", intNum == 5)
	fmt.Printf("13 | %v | intNum > 0 || (sngNum <= 0 && intOther == 13)\n", intNum > 0 || (sngNum <= 0 && intOther == 13))
	fmt.Printf("14 | %v | !(!(!(!(intNum > 0))))\n", !(!(!(!(intNum > 0)))))
}

```

##### Output
<!-- Path relatif dari readme.md ke folder unguided/[nama_soal]/output.png, contoh: -->
![Screenshot Output Unguided](/praktikum/04-runtunan-sekuensi/tp/soal1/output.png)


#### Deskripsi
Diberikan segmen kode berikut, di mana setiap ekspresi kontrol yang terdaftar di bawah dapat digunakan sebagai kondisi pada pernyataan `if`:

```go
intNum := 5
intOther := 10
var sngNum float64 = -3

if ____________________ {
	fmt.Println("Beep")
}
```

Tuliskan hasilnya dengan kata "true" atau "false":

1. FALSE `intNum > 5`
2. TRUE `intNum >= 5 && intOther < 11`
3. TRUE `sngNum != -1 || intOther < 0`
4. TRUE `!(intNum > 3) || intNum <= 5`
5. FALSE `!(intOther >= intNum)`
6. TRUE `0 - sngNum > 0`
7. TRUE `4 / 2 == intOther / intNum`
8. TRUE `intOther % 2 == 0`
9. TRUE `intOther + 2 * intNum != 30 || !(sngNum > 0)`
10. TRUE `intOther > 0 && intNum > 0 || sngNum > 0`
11. TRUE `sngNum > 0 || (intNum >= 0 && -1 * intOther == -10)`
12. TRUE `intNum == 5`
13. TRUE `intNum > 0 || (sngNum <= 0 && intOther == 13)`
14. TRUE `!(!(!(!(intNum > 0))))`

### 2. evaluasi_pernyataan.go

```go
package main

import "fmt"

func main() {
	x := 10
	y := 5
	z := 15
	result := 0

	if x > 5 {
		if y < 10 {
			result = x + y
		} else {
			result = x - y
		}
	}

	if z > 10 && x == 10 {
		result += z
	} else {
		result = z - x
	}

	if x == 10 || y > 10 {
		result += 5
	} else if y == 5 && z > 10 {
		result -= 5
	} else {
		result *= 2
	}

	if !(x < 15 && y < 10) {
		result += 10
	} else {
		result -= 10
	}

	fmt.Println("Nilai akhir result:", result)
}
```

##### Output
<!-- Path relatif dari readme.md ke folder unguided/[nama_soal]/output.png, contoh: -->
![Screenshot Output Unguided](/praktikum/04-runtunan-sekuensi/tp/soal2/output.png)


#### Deskripsi
1. Berapa nilai akhir dari variabel result setelah semua pernyataan kondisi dieksekusi?
 
   **Jawaban:** 25
 
2. Apa output yang dihasilkan oleh program?
 
   **Jawaban:** `Nilai akhir result: 25`
 
3. Tuliskan langkah-langkah alur eksekusi program berdasarkan kondisi yang diberikan:
 
   - **Kondisi 1:** Apakah kondisi `x > 5` benar? Jika ya, apa yang terjadi selanjutnya?
 
     **Jawaban:** Ya, kondisinya terpenuhi karena nilai x adalah 10 dan 10 lebih besar dari 5. Eksekusi masuk ke dalam blok, lalu bertemu `if y < 10` yang juga terpenuhi karena y bernilai 5. Akibatnya, baris `result = x + y` dijalankan dan result menjadi 10 + 5 = 15.
 
   - **Kondisi 2:** Apakah kondisi `z > 10 && x == 10` benar? Bagaimana hal ini memengaruhi nilai result?
 
     **Jawaban:** Ya, kedua syaratnya terpenuhi: z = 15 lebih besar dari 10, dan x memang sama dengan 10. Operator `&&` mensyaratkan keduanya true, sehingga blok `if` dieksekusi. Perintah `result += z` menambahkan 15 ke result, jadi nilainya naik dari 15 menjadi 30. Bagian `else` tidak disentuh.
 
   - **Kondisi 3:** Apakah salah satu dari kondisi `x == 10 || y > 10` benar? Apa yang terjadi?
 
     **Jawaban:** Ya. Untuk operator `||`, cukup satu sisi yang true. Sisi kiri (`x == 10`) terpenuhi, sedangkan sisi kanan (`y > 10`) tidak karena y hanya 5. Meski begitu, keseluruhan kondisi tetap true, sehingga `result += 5` dijalankan dan result menjadi 35. Cabang `else if` dan `else` dilewati.
 
   - **Kondisi 4:** Bagaimana kondisi `!(x < 15 && y < 10)` dievaluasi? Apa dampaknya pada result?
 
     **Jawaban:** Evaluasi dimulai dari ekspresi dalam kurung. `x < 15` bernilai true (10 < 15) dan `y < 10` bernilai true (5 < 10), jadi hasil `&&` adalah true. Operator `!` lalu membalik nilai itu menjadi false. Karena kondisi `if` tidak terpenuhi, program pindah ke blok `else` dan menjalankan `result -= 10`. Result berkurang dari 35 menjadi 25, dan inilah nilai akhir yang dicetak.

### 3. soal3.go

```go
package main

import "fmt"

func main() {
	var tahun int
	var bulan string

	fmt.Scan(&tahun)
	fmt.Scan(&bulan)

	// Cek tahun kabisat
	kabisat := (tahun%4 == 0 && tahun%100 != 0) || tahun%400 == 0

	hari := 0

	switch bulan {
	case "Jan", "Mar", "Mei", "Jul", "Agu", "Okt", "Des":
		hari = 31
	case "Apr", "Jun", "Sep", "Nov":
		hari = 30
	case "Feb":
		if kabisat {
			hari = 29
		} else {
			hari = 28
		}
	}

	if hari == 0 {
		fmt.Println("-")
	} else {
		fmt.Println(hari)
	}
}
```

##### Output
<!-- Path relatif dari readme.md ke folder unguided/[nama_soal]/output.png, contoh: -->
![Screenshot Output Unguided](/praktikum/04-runtunan-sekuensi/tp/soal3/output.png)


#### Deskripsi
1. Program membaca dua input: `tahun` (int) dan `bulan` (string tiga huruf).
2. Tahun kabisat jika habis dibagi 4 tetapi tidak habis dibagi 100, atau habis dibagi 400.
3. `switch` mencocokkan nama bulan persis sesuai format (huruf pertama kapital), sehingga `jan` atau `JAN` dianggap tidak valid.
4. Bulan dengan 31 hari: Jan, Mar, Mei, Jul, Agu, Okt, Des. Bulan dengan 30 hari: Apr, Jun, Sep, Nov. Februari: 29 hari saat kabisat, selain itu 28 hari.
5. Jika bulan tidak cocok, `hari` tetap 0 sehingga program mencetak `-`.


### 4. soal4.go

```go
package main

import "fmt"

func main() {
	var nilai int

	fmt.Print("Masukkan nilai (0-100): ")
	fmt.Scan(&nilai)

	switch {
	case nilai < 0 || nilai > 100:
		fmt.Println("Nilai tidak valid")
	case nilai >= 85:
		fmt.Println("Grade: A")
	case nilai >= 70:
		fmt.Println("Grade: B")
	case nilai >= 55:
		fmt.Println("Grade: C")
	case nilai >= 40:
		fmt.Println("Grade: D")
	default:
		fmt.Println("Grade: E")
	}
}
```

##### Output
<!-- Path relatif dari readme.md ke folder unguided/[nama_soal]/output.png, contoh: -->
![Screenshot Output Unguided](/praktikum/04-runtunan-sekuensi/tp/soal4/output.png)


#### Deskripsi
1. Program membaca satu input berupa `nilai` bertipe integer.
2. `switch` tanpa ekspresi di sampingnya berarti setiap `case` berisi kondisi boolean, dan dievaluasi dari atas ke bawah.
3. Case pertama yang kondisinya bernilai true akan dijalankan, lalu `switch` berhenti. Di Go tidak perlu menulis `break` karena setiap case otomatis berhenti.
4. Urutan case penting: nilai di luar rentang 0-100 dicek lebih dulu, lalu dari batas tertinggi (`>= 85`) ke yang terendah.
5. `default` dijalankan jika tidak ada case yang cocok, yaitu untuk nilai 0 sampai 39.

## Kesimpulan
1. **Ekspresi kontrol (Soal 1).** Ekspresi kondisi dibentuk dari operator perbandingan (`>`, `>=`, `==`, `!=`), operator logika (`&&`, `||`, `!`), dan operator aritmatika. Hasilnya selalu bernilai `true` atau `false`. Urutan evaluasi perlu diperhatikan: `&&` dihitung lebih dulu daripada `||`, dan tanda kurung dapat mengubah urutan tersebut. Operator `||` cukup membutuhkan satu sisi yang benar, sedangkan `&&` mensyaratkan kedua sisi benar.
 
2. **Tracing (Soal 2).** Menelusuri program baris demi baris membantu kita memahami perubahan nilai variabel pada tiap kondisi. Dalam kasus ini nilai `result` berubah dari 0 menjadi 15, 30, 35, dan berakhir di 25. Pada rangkaian `if - else if - else`, hanya satu blok yang dijalankan, dan blok `if` bersarang baru dievaluasi jika kondisi di luarnya terpenuhi.
 
3. **Penerapan kondisi pada kasus nyata (Soal 3).** Penentuan jumlah hari dalam sebulan menunjukkan bahwa `switch` dan `if` dapat dipadukan: `switch` untuk mencocokkan nama bulan, dan `if` untuk menentukan tahun kabisat pada bulan Februari. Pencocokan string bersifat sensitif huruf besar-kecil, sehingga input yang tidak sesuai format harus ditangani agar program tidak menghasilkan keluaran yang salah.
 
4. **Switch case (Soal 4).** `switch case` membuat percabangan dengan banyak pilihan menjadi lebih ringkas dan mudah dibaca dibandingkan rangkaian `if else` yang panjang. Di Go, setiap case otomatis berhenti tanpa `break`, `switch` tanpa ekspresi dapat berisi kondisi boolean, dan `default` menangani kasus yang tidak cocok dengan case mana pun.