package main

import "fmt"

func main() {
	var sensor, prev int
	var max, min, sum, count int

	// Membaca data pertama
	if _, err := fmt.Scan(&sensor); err != nil {
		return
	}

	max = sensor
	min = sensor
	sum = sensor
	count = 1
	prev = sensor

	for {
		if _, err := fmt.Scan(&sensor); err != nil {
			break
		}

		if sensor == prev {
			break
		}

		if sensor > max {
			max = sensor
		}
		if sensor < min {
			min = sensor
		}

		sum += sensor
		count++
		prev = sensor
	}

	rataRata := float64(sum) / float64(count)
	fmt.Printf("%d %d %.2f\n", max, min, rataRata)
}