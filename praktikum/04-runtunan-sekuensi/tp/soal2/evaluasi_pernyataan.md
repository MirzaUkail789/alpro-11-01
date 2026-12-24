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