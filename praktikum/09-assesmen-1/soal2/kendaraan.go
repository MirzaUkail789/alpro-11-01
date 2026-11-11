package main

import "fmt"

func main() {
	var motor, mobil, trukBus int
	var kendaraan string

	for {
		if _, err := fmt.Scan(&kendaraan); err != nil {
			break
		}

		switch kendaraan {
		case "M":
			motor++
		case "K":
			mobil++
		case "T":
			trukBus++
		default:
			fmt.Println(motor)
			fmt.Println(mobil)
			fmt.Println(trukBus)
			return
		}
	}

	fmt.Println(motor)
	fmt.Println(mobil)
	fmt.Println(trukBus)
}