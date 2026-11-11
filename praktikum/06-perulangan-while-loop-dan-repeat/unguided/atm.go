package main

import "fmt"

func main() {
	var password string
	var kesempatan int = 0
	var saldo, pilihan, nominal int = 10000000, 0, 0

	// Menyimpan riwayat transaksi (mutasi)
	var mutasi []string

	// Langkah 1: Login ATM (PIN 1234)
	for password != "1234" && kesempatan < 3 {
		fmt.Print("Masukkan password ATM: ")
		fmt.Scan(&password)

		if password != "1234" {
			kesempatan++
			fmt.Println("Password salah. Silakan coba lagi.")
		}
	}

	if password != "1234" {
		fmt.Println("ATM terblokir. Program selesai.")
		return
	}

	fmt.Println("Login berhasil!")

	for pilihan != 4 {
		fmt.Println("\nMenu ATM:")
		fmt.Println("1. Cek Saldo")
		fmt.Println("2. Setor Uang")
		fmt.Println("3. Tarik Uang")
		fmt.Println("4. Keluar & Muncul Mutasi")
		fmt.Print("Pilih: ")
		fmt.Scan(&pilihan)

		if pilihan == 1 {
			// Langkah 2: Menu 1 (Cek Saldo)
			fmt.Printf("Cek saldo. Saldo Anda: Rp %d\n", saldo)

		} else if pilihan == 2 {
			// Langkah 3: Menu 2 (Setor Uang)
			fmt.Print("Masukkan jumlah uang yang ingin disetor: Rp ")
			fmt.Scan(&nominal)

			if nominal > 0 {
				saldo += nominal
				fmt.Printf("Setor berhasil. Saldo saat ini: Rp %d\n", saldo)

				// Simpan riwayat mutasi setor
				transaksi := fmt.Sprintf("Setor: Rp %d | Saldo: Rp %d", nominal, saldo)
				mutasi = append(mutasi, transaksi)
			} else {
				fmt.Println("Nominal tidak valid.")
			}

		} else if pilihan == 3 {
			// Langkah 4: Menu 3 (Tarik Uang)
			fmt.Print("Masukkan jumlah uang yang ingin ditarik: Rp ")
			fmt.Scan(&nominal)

			if nominal > 0 && nominal <= saldo {
				saldo -= nominal
				fmt.Printf("Tarik berhasil. Saldo tersisa: Rp %d\n", saldo)

				// Simpan riwayat mutasi tarik
				transaksi := fmt.Sprintf("Tarik: Rp %d | Saldo: Rp %d", nominal, saldo)
				mutasi = append(mutasi, transaksi)
			} else {
				fmt.Println("Saldo tidak mencukupi atau nominal tidak valid.")
			}

		} else if pilihan == 4 {
			// Langkah 5: Menu 4 (Keluar & Muncul Mutasi)
			fmt.Println("\n====== MUTASI REKENING =====")
			if len(mutasi) == 0 {
				fmt.Println("Belum ada transaksi.")
			} else {
				for i := 0; i < len(mutasi); i++ {
					fmt.Printf("%d. %s\n", i+1, mutasi[i])
				}
			}
			fmt.Println("================================")
			fmt.Println("Keluar dari sistem. Terima kasih!")

		} else {
			fmt.Println("Pilihan tidak valid.")
		}
	}
}