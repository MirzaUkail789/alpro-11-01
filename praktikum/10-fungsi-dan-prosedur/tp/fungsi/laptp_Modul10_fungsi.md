# <h1 align="center">Tugas Pendahuluan Modul [Nomor Modul] - [Judul Modul/Topik]</h1>
<p align="center">Mirza Ukail Falah Triyarso - 109092600006</p>

### 1. raport.go

```go
package main

import "fmt"

type Raport struct {
	nama string
	nilai int
}

type tabraport [100]Raport

func kategori(x int) string {
	if x > 80 {
		return "A"
	} else if 70 <= x && x <= 80 {
		return "AB"
	} else if 65 <= x && x < 70 {
		return "B"
	} else if 60 <= x && x < 65 {
		return "BC"
	} else if 50 <= x && x < 60 {
		return "C"
	} else if 40 <= x && x < 50 {
		return "D"
	}	 else {
		return "E"
	}
}
func rataRata(tab tabraport, n int) float64 {
	var total int
	for i := 0; i < n; i++ {
		total += tab[i].nilai
	}
	return float64(total) / float64(n)
}


func main() {
	var tab tabraport
	var n int
	fmt.Scan(&n)
	for i := 0; i < n; i++ {
		fmt.Scan(&tab[i].nama, &tab[i].nilai)
	}
	for i := 0; i < n; i++ {
		fmt.Printf("%s %d %s\n", tab[i].nama, tab[i].nilai, kategori(tab[i].nilai))
	}
	fmt.Printf("Rata-rata: %.2f\n", rataRata(tab, n))	
}
```

##### Output
<!-- Path relatif dari readme.md ke folder unguided/[nama_soal]/output.png, contoh: -->
![Screenshot Output Unguided](/praktikum/10-fungsi-dan-prosedur/tp/fungsi/raport/output.png)


#### Deskripsi
Program raport.go membaca nama dan nilai sejumlah siswa (maksimal 100) ke dalam array of struct, lalu mencetak nama, nilai, dan kategori huruf tiap siswa (A untuk nilai di atas 80 hingga E untuk di bawah 40). Terakhir, program menghitung dan mencetak rata-rata nilai seluruh siswa dengan dua angka desimal. Hal yang perlu diperhatikan: nama tidak boleh mengandung spasi, n tidak boleh lebih dari 100, dan n sebaiknya tidak 0 agar tidak terjadi pembagian dengan nol.

### 2. inputnilai.go

```go
package main

import "fmt"

const NMAX int = 100

type student struct {
	nim, name string
	grade     float64
}

type students [NMAX]student

func cariNIM(T students, n int, nim string) int {
	for i := 0; i < n; i++ {
		if T[i].nim == nim {
			return i
		}
	}
	return -1
}

func rataRata(T students, n int) float64 {
	var total float64
	for i := 0; i < n; i++ {
		total += T[i].grade
	}
	return total / float64(n)
}

func main() {
	var T students
	var n int
	var nim, name string
	var grade float64

	for n < NMAX {
		fmt.Scan(&nim)
		if nim == "STOP" {
			break
		}
		fmt.Scan(&name, &grade)

		if cariNIM(T, n, nim) == -1 {
			T[n] = student{nim, name, grade}
			n++
		}
	}

	for i := 0; i < n; i++ {
		fmt.Println(T[i].nim, T[i].name, T[i].grade)
	}

	if n > 0 {
		fmt.Printf("Rata-rata nilai: %.2f\n", rataRata(T, n))
	}
}
```

##### Output
<!-- Path relatif dari readme.md ke folder unguided/[nama_soal]/output.png, contoh: -->
![Screenshot Output Unguided](/praktikum/10-fungsi-dan-prosedur/tp/fungsi/inputnilai/output.png)


#### Deskripsi
Program inputnilai.go membaca data mahasiswa (NIM, nama, nilai) secara terus-menerus sampai pengguna mengetik STOP, menyimpannya tanpa duplikat NIM, lalu mencetak semua data beserta rata-rata nilainya.

Struktur data. Konstanta NMAX bernilai 100 sebagai batas maksimal data. Struct student menyimpan nim, name (keduanya string), dan grade (float64). Tipe students adalah array berukuran 100 elemen bertipe student.

Fungsi cariNIM. Fungsi ini menelusuri n data pertama (sequential search) untuk mencari NIM tertentu. Jika ketemu, fungsi mengembalikan indeksnya. Jika tidak ketemu, fungsi mengembalikan -1.

Fungsi rataRata. Fungsi ini menjumlahkan nilai n mahasiswa pertama ke variabel total, lalu membaginya dengan float64(n) untuk mendapatkan rata-rata.

Fungsi main. Program membuat array T dan variabel n (jumlah data yang tersimpan, awalnya 0). Perulangan for n < NMAX berjalan selama data belum penuh. Di dalamnya, program membaca NIM terlebih dahulu. Jika NIM berisi "STOP", perulangan dihentikan dengan break. Jika bukan, program membaca nama dan nilai. Sebelum disimpan, program memanggil cariNIM untuk memastikan NIM belum ada. Hanya jika hasilnya -1 (belum ada), data disimpan ke T[n] dan n ditambah satu. Artinya, data dengan NIM duplikat akan diabaikan, tetapi nama dan nilainya tetap dibaca dari input.

Setelah input selesai, program mencetak NIM, nama, dan nilai tiap mahasiswa. Rata-rata dicetak dengan dua angka desimal hanya jika n > 0, sehingga pembagian dengan nol sudah dicegah.

## Kesimpulan
Melalui tugas pendahuluan ini, saya memahami bahwa array berfungsi untuk menyimpan banyak data bertipe sama dalam satu variabel, sehingga data siswa atau mahasiswa dapat diakses dan diproses melalui indeks menggunakan perulangan. Array yang dikombinasikan dengan struct memungkinkan beberapa atribut, seperti NIM, nama, dan nilai, tersimpan dalam satu kesatuan data. Selain itu, saya memahami bahwa program dapat dipecah menjadi subprogram yang lebih kecil, baik berupa fungsi maupun prosedur. Fungsi mengembalikan sebuah nilai, seperti rataRata dan cariNIM, sedangkan prosedur menjalankan serangkaian instruksi tanpa mengembalikan nilai, misalnya untuk membaca atau mencetak data. Dengan pendekatan modular ini, program menjadi lebih rapi, mudah dipahami, dan dapat dipakai ulang cukup dengan memanggilnya di main.