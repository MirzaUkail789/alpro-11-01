# Perbedaan `if`, `if-else`, `else if`, dan `switch` pada Go

## 1. Perbedaan keempat struktur kontrol

### `if`

Menjalankan blok kode hanya jika kondisinya bernilai `true`. Jika `false`, blok dilewati begitu saja.

```go
if umur >= 17 {
    fmt.Println("Boleh membuat KTP")
}
```

### `if-else`

Menyediakan dua jalur: blok `if` dijalankan saat kondisi `true`, dan blok `else` dijalankan saat kondisi `false`. Salah satu dari keduanya pasti dieksekusi.

```go
if nilai >= 60 {
    fmt.Println("Lulus")
} else {
    fmt.Println("Tidak lulus")
}
```

### `else if`

Digunakan untuk merangkai beberapa kondisi secara berurutan. Kondisi diperiksa dari atas ke bawah, dan hanya blok pertama yang kondisinya `true` yang dijalankan. Blok `else` di akhir (opsional) menangani sisa kemungkinan.

```go
if nilai >= 85 {
    fmt.Println("A")
} else if nilai >= 70 {
    fmt.Println("B")
} else if nilai >= 60 {
    fmt.Println("C")
} else {
    fmt.Println("D")
}
```

### `switch`

Membandingkan satu nilai (ekspresi) terhadap sejumlah `case`. Struktur ini lebih rapi dibanding rangkaian `else if` yang panjang, terutama untuk membandingkan satu variabel dengan banyak nilai tertentu. Go juga mendukung `switch` tanpa ekspresi, yang berfungsi seperti `if-else if` dengan kondisi boolean di tiap `case`.

```go
switch hari {
case "Sabtu", "Minggu":
    fmt.Println("Libur")
default:
    fmt.Println("Hari kerja")
}
```

### Ringkasan

| Struktur | Jumlah jalur | Cocok untuk |
|----------|--------------|-------------|
| `if` | 1 | Keputusan sederhana (jalankan atau lewati) |
| `if-else` | 2 | Dua kemungkinan yang saling berlawanan |
| `else if` | Banyak | Kondisi bertingkat, termasuk rentang nilai |
| `switch` | Banyak | Membandingkan satu nilai dengan banyak pilihan |

### Catatan khusus Go

- Kondisi pada `if` tidak memerlukan tanda kurung, tetapi kurung kurawal `{}` **wajib** ada.
- `else` harus berada di baris yang sama dengan `}` penutup blok sebelumnya.
- Go mengizinkan *init statement*, misalnya `if x := hitung(); x > 10 { ... }`.

---

## 2. Dua perbedaan `switch` Go dengan `switch` Java

### a. Tidak ada *fall-through* otomatis (tidak perlu `break`)

Pada Go, setelah sebuah `case` yang cocok selesai dieksekusi, `switch` otomatis berhenti. Pada Java, tanpa `break` eksekusi akan terus "jatuh" ke `case` berikutnya. Di Go, perilaku itu baru terjadi jika ditulis eksplisit dengan kata kunci `fallthrough`.

**Go** (tidak perlu `break`):

```go
switch x {
case 1:
    fmt.Println("satu")   // berhenti di sini
case 2:
    fmt.Println("dua")
}
```

**Java** (wajib `break` agar tidak lanjut ke `case` berikutnya):

```java
switch (x) {
    case 1:
        System.out.println("satu");
        break;
    case 2:
        System.out.println("dua");
        break;
}
```

### b. Lebih fleksibel: bisa tanpa ekspresi, `case` berupa kondisi, dan banyak nilai dalam satu `case`

Pada Go, `switch` boleh ditulis tanpa ekspresi sehingga setiap `case` berisi kondisi boolean (mirip `if-else if`), dan satu `case` dapat memuat beberapa nilai yang dipisahkan koma. Pada Java (versi klasik), `switch` harus membandingkan satu ekspresi dengan nilai konstan, dan `case` tidak bisa berisi kondisi seperti `nilai >= 80`.

```go
switch {
case nilai >= 80:
    fmt.Println("A")
case nilai >= 70:
    fmt.Println("B")
default:
    fmt.Println("C")
}
```

### Perbedaan tambahan

`switch` Go dapat memakai tipe data apa pun yang dapat dibandingkan, termasuk *type switch* untuk memeriksa tipe dinamis sebuah interface. Java secara tradisional terbatas pada tipe seperti `int`, `char`, `String`, dan `enum`.

### Tabel perbandingan

| Aspek | Go | Java (klasik) |
|-------|----|---------------|
| Fall-through | Tidak otomatis (perlu `fallthrough`) | Otomatis tanpa `break` |
| `break` di tiap `case` | Tidak diperlukan | Diperlukan |
| `switch` tanpa ekspresi | Bisa | Tidak bisa |
| Beberapa nilai dalam satu `case` | `case 1, 2, 3:` | `case 1: case 2: case 3:` |
| Tipe yang didukung | Semua tipe yang dapat dibandingkan | Terbatas (`int`, `char`, `String`, `enum`, dll.) |