# <h1 align="center">Laporan Praktikum Modul 07 - Percabangan</h1>
<p align="center">Mirza Ukail Falah Triyarso - 109092600006</p>

## Dasar Teori

Struktur kontrol percabangan (selection control structure) merupakan konsep fundamental dalam pemrograman yang memungkinan alur eksekusi program bercabang berdasarkan evaluasi kondisi boolean (`true` atau `false`). Tanpa adanya instruksi percabangan, instruksi program akan berjalan secara linear dari atas ke bawah. Pada bahasa Go (Golang), fitur percabangan diimplementasikan secara efisien melalui perintah pengkondisian `if-else` dan sintaks pilihan `switch-case`.

### 1. Blok Kondisional `if-else`
Struktur `if-else` mengevaluasi ekspresi logika di dalam header `if`. Jika evaluasi menghasilkan nilai `true`, maka instruksi di dalam blok `if` akan dijalankan. Sebaliknya, apabila menghasilkan nilai `false`, kontrol program dialihkan ke blok `else`.

```go
if ekspresiLogika {
    // Blok kode yang dieksekusi jika kondisi bernilai true
} else {
    // Blok kode yang dieksekusi jika kondisi bernilai false
}
```

### 2. Evaluasi Bertingkat `else if`
Untuk pengujian variabel dengan rentang nilai atau kriteria yang bervariasi, percabangan `else if` digunakan untuk menyambung beberapa kondisi secara berurutan. Program akan menguji ekspresi satu per satu. Begitu menemukan kondisi pertama yang valid (`true`), blok kode terkait akan diproses dan alur program langsung melompat keluar dari seluruh rangkaian pengkondisian tersebut.

```go
if kondisiA {
    // Diproses jika kondisiA bernilai true
} else if kondisiB {
    // Diproses jika kondisiB bernilai true
} else {
    // Diproses jika tidak ada kondisi yang terpenuhi
}
```

### 3. Pemilihan Kasus `switch-case`
`switch-case` menyediakan mekanisme percabangan yang lebih terstruktur saat membandingkan sebuah nilai tunggal terhadap beberapa kemungkinan *case*. Berbeda dari bahasa pemrograman keluarga C lainnya, `switch` pada Go secara otomatis menghentikan pengecekan setelah menemukan *case* yang cocok tanpa membutuhkan perintah `break`.

```go
switch nilai {
case pilihan1:
    // Diproses jika nilai == pilihan1
case pilihan2:
    // Diproses jika nilai == pilihan2
default:
    // Diproses jika tidak ada pilihan yang cocok
}
```

### 4. Perbandingan Penggunaan `if-else` dan `switch-case`
* **`if-else`**: Sangat fleksibel untuk pengujian kondisi yang kompleks, seperti evaluasi gabungan logika menggunakan operator `&&` (AND), `||` (OR), maupun perbandingan relasional berbasis rentang angka (misalnya checking `x >= 10 && x <= 50`).
* **`switch-case`**: Lebih ideal digunakan ketika kita melakukan pemetaan (*mapping*) terhadap variabel tunggal bertipe pasti (seperti konstanta string, integer, atau karakter). Penggunaannya menjadikan struktur kode lebih bersih, rapi, serta mudah dibaca (*readable*).

---

## Guided

### 1. kabisat.go

```go
package main

import "fmt"

func main() {
    var tahun int
    fmt.Scan(&tahun)

    if (tahun%4 == 0 && tahun%100 != 0) || (tahun%400 == 0) {
        fmt.Println("Tahun kabisat")
    } else {
        fmt.Println("Bukan tahun kabisat")
    }
}
```

#### Deskripsi
Program `kabisat.go` berfungsi untuk mengidentifikasi apakah variabel `tahun` yang dimasukkan merupakan tahun kabisat atau bukan. Penentuan dilakukan melalui logika matematika: sebuah tahun dianggap kabisat jika habis dibagi `4` dan tidak habis dibagi `100`, atau habis dibagi `400`. Hasil penentuan dicetak ke layar berupa string `"Tahun kabisat"` atau `"Bukan tahun kabisat"`.

---

### 2. kalkulator.go

```go
package main

import "fmt"

func main() {
    var a, b int
    var op string

    fmt.Scan(&a, &op, &b)

    switch op {
    case "+":
        fmt.Println(a + b)
    case "-":
        fmt.Println(a - b)
    case "*":
        fmt.Println(a * b)
    case "/":
        if b == 0 {
            fmt.Println("Error: pembagian dengan nol")
        } else {
            fmt.Printf("%.2f\n", float64(a)/float64(b))
        }
    case "%":
        if b == 0 {
            fmt.Println("Error: pembagian dengan nol")
        } else {
            fmt.Println(a % b)
        }
    default:
        fmt.Println("Error: operator tidak valid")
    }
}
```

#### Deskripsi
Program `kalkulator.go` mensimulasikan perhitungan aritmatika sederhana antara dua operand integer (`a` dan `b`) berdasarkan operator string (`op`). Pemilihan jenis perhitungan memanfaatkan `switch-case`. Selain itu, terdapat penanganan validasi kesalahan (*error handling*) berbasis `if-else` pada pembagian `/` dan sisa bagi `%` untuk mencegah pembagian dengan nilai nol.

---

### 3. ongkir.go

```go
package main

import (
    "fmt"
    "math"
)

func main() {
    var berat float64
    var zona int
    var layanan string
    
    fmt.Scan(&berat, &zona, &layanan)

    if berat > 30 {
        fmt.Println("Berat melebihi batas maksimal (30 kg)")
        return
    }

    var tarifPerkg int

    switch zona {
    case 1:
        tarifPerkg = 10000
    case 2:
        tarifPerkg = 15000
    case 3:
        tarifPerkg = 25000
    default:
        fmt.Println("Zona tidak valid")
        return
    }

    beratBulat := int(math.Ceil(berat))
    total := beratBulat * tarifPerkg

    if layanan == "Express" {
        total += total / 2
    }

    fmt.Println(beratBulat)
    fmt.Println(total)
}
```

#### Deskripsi
Program `ongkir.go` digunakan untuk mengkalkulasi biaya pengiriman barang berbasis kriteria berat, wilayah (zona), dan jenis paket. Berat awal divalidasi agar tidak melebihi `30 kg`. Tarif dasar per kilogram dipetakan menggunakan `switch` berdasarkan zona pengiriman. Nilai berat pecahan selanjutnya dibulatkan ke atas menggunakan fungsi `math.Ceil()`. Jika opsi paket yang dipilih adalah `"Express"`, total biaya akan dikenakan tambahan biaya layanan sebesar 50%.

---

### 4. segitiga.go

```go
package main

import "fmt"

func main() {
    var a, b, c int
    fmt.Scan(&a, &b, &c)

    if a <= 0 || b <= 0 || c <= 0 || a+b <= c || a+c <= b || b+c <= a {
        fmt.Println("Bukan segitiga")
    } else if a == b && b == c {
        fmt.Println("Segitiga sama sisi")
    } else if a == b || b == c || a == c {
        fmt.Println("Segitiga sama kaki")
    }
}
```

#### Deskripsi
Program `segitiga.go` bertugas mengklasifikasikan bentuk segitiga berdasarkan panjang ketiga sisinya (`a`, `b`, dan `c`). Pertama, program memverifikasi keabsahan syarat pembentuk segitiga (setiap sisi wajib positif dan memenuhi pertidaksamaan segitiga). Jika syarat tidak terpenuhi, program mencetak `"Bukan segitiga"`. Jika valid, program mengevaluasi kesamaan antar sisi untuk menentukan apakah bangun tersebut merupakan `"Segitiga sama sisi"` atau `"Segitiga sama kaki"`.

## Unguided

### 1. besok.go

```go
package main

import "fmt"

func kabisat(tahun int) bool {
    return (tahun%4 == 0 && tahun%100 != 0) || tahun%400 == 0
}

func hariDalamBulan(bulan, tahun int) int {
    switch bulan {
    case 1, 3, 5, 7, 8, 10, 12:
        return 31
    case 4, 6, 9, 11:
        return 30
    case 2:
        if kabisat(tahun) {
            return 29
        }
        return 28
    }
    return 0
}

func main() {
    var tanggal, bulan, tahun int
    fmt.Scan(&tanggal, &bulan, &tahun)

    // Validasi
    if bulan < 1 || bulan > 12 || tanggal < 1 || tanggal > hariDalamBulan(bulan, tahun) {
        fmt.Println("Tanggal tidak valid")
        return
    }

    // Hitung tanggal besok
    tanggal++
    if tanggal > hariDalamBulan(bulan, tahun) {
        tanggal = 1
        bulan++
        if bulan > 12 {
            bulan = 1
            tahun++
        }
    }

    fmt.Println("Tanggal valid")
    fmt.Printf("%d/%d/%d\n", tanggal, bulan, tahun)
}
```

#### Deskripsi

Program `besok.go` merupaakan program untuk menghitung tanggal hari esok berdasarkan input `tanggal`, `bulan`, dan `tahun`. Program menggunakan fungsi `kabisat()` untuk menentukan jumlah hari pada bulan Februari (28 atau 29 hari) dan fungsi `hariDalamBulan()` dengan struktur `switch-case` untuk mengecek batas maksimum hari dalam bulan bersangkutan.

Apabila input tidak sesuai, program mencetak `"Tanggal tidak valid"`. Jika valid, tanggal dinaikkan satu hari (`tanggal++`). Apabila melebihi batas hari bulan tersebut, tanggal diatur kembali menjadi 1 dan bulan bertambah. Jika bulan melebihi 12, bulan diatur menjadi 1 dan tahun bertambah.

---

### 2. parkir.go

```go
package main

import (
    "fmt"
    "strings"
)

func main() {
    var jenis string
    var jam int
    fmt.Scan(&jenis, &jam)

    jenis = strings.ToLower(jenis)

    var pertama, berikutnya, denda int
    if jenis == "mobil" {
        pertama, berikutnya, denda = 5000, 3000, 50000
    } else {
        pertama, berikutnya, denda = 3000, 2000, 30000
    }

    total := pertama + (jam-1)*berikutnya
    if jam > 24 {
        total += denda
    }

    fmt.Println(total)
}
```

#### Deskripsi

Program `parkir.go` digunakan untuk menghitung total biaya parkir kendaraan berdasarkan `jenis` kendaraan (Mobil/Motor) dan `jam` durasi parkir. Program mengubah string masukan jenis kendaraan menjadi huruf kecil (`strings.ToLower`) agar bersifat *case-insensitive*.

Tarif awal jam pertama, jam berikutnya, dan biaya denda ditentukan menggunakan `if-else`. Total bayar dihitung dari kombinasi tarif jam pertama ditambah perkalian sisa jam dengan tarif berikutnya. Apabila durasi parkir lebih dari 24 jam (`jam > 24`), program akan menerapkan biaya denda tambahan pada kalkulasi akhir.

---

## Kesimpulan

Dari praktikum modul ini, pemahaman terhadap penggunaan struktur kontrol percabangan pada bahasa Go (`if-else`, `else-if`, dan `switch-case`) dapat disimpulkan sebagai berikut:

1. `if-else` dan `else-if` sangat efektif digunakan untuk pengujian kondisi yang kompleks, berbasis batasan/rentang angka, maupun evaluasi ekspresi logika majemuk.
2. `switch-case` memberikan keterbacaan kode yang jauh lebih baik ketika kita ingin mencocokkan nilai variabel tunggal dengan daftar pilihan yang pasti.
3. Penerapan kombinasi percabangan serta penggunaan fungsi bantu modular mempermudah proses validasi data masukan dan penanganan *edge cases* dalam pembuatan program yang andal.

---

## Referensi

1. Modul Praktikum Algoritma dan Pemrograman - Telkom University.
2. Dokumentasi Resmi Bahasa Pemrograman Go (Golang) - *https://go.dev/doc/*