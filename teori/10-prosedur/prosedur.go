package main

import "fmt"

func add(a, b int32) int32 {
	return a + b
}

func eating() {
	fmt.Println("Saya lapar")
	fmt.Println("Saya mengambil piring")
	fmt.Println("Saya mengambil nasi dan beberapa lauk")
	fmt.Println("Saya makan nasi dan lauk")
}

func hitungF(x,y, z int) int {
	var hasil int
	hasil = 2*x + y - 5
	fmt.Println(hasil)
} // prosedur hitungF menghitung nilai dari 2*x + y - 5 dan mencetak hasilnya ke layar.

func hitungFF(x,y, z int) int {
	var hasil int
	hasil = 2*x + y - 5
	fmt.Println(hasil)
}// fungsi hitungFF menghitung nilai dari 2*x + y - 5 dan mengembalikan hasilnya sebagai nilai kembalian.

func main() {
	fmt.Println(hitungFF(2, 3))
	x := 2
	y := 3
	hitungF(2, 3) // Cara penggil prosedur semua argumen adalah nilai
	hitungF(x, y) // Cara penggil prosedur semua argumen adalah variabel
	hitungF(3, y) // cara penggil prosedur semua argumen campuran  
	fmt.Println(add(2, 3)) // cara penggil fungsi
	eating() // cara penggil prosedur
} // fmt,Println(eating()) // cara panggil prosedur dengan retrun