package main

import "fmt"

const NMAX int = 1000

type tabInt [NMAX]int

func isPrime(x int) bool {
	var i int
	if x < 2 {
		return false
	}
	for i = 2; i*i <= x; i++ {
		if x%i == 0 {
			return false
		}
	}
	return true
}

func sort(arr *tabInt, n int) {
	var i, j, idx, temp int
	for i = 0; i < n-1; i++ {
		idx = i
		for j = i + 1; j < n; j++ {
			if arr[j] < arr[idx] {
				idx = j
			}
		}
		temp = arr[i]
		arr[i] = arr[idx]
		arr[idx] = temp
	}
}

func searchPrime(arr tabInt, n int, prima *tabInt, count *int) {
	var i int
	*count = 0
	for i = 0; i < n; i++ {
		if isPrime(arr[i]) {
			prima[*count] = arr[i]
			*count++
		}
	}
}

func main() {
	var arr, prima tabInt
	var n, i, count int

	fmt.Scan(&n)
	for i = 0; i < n; i++ {
		fmt.Scan(&arr[i])
	}

	sort(&arr, n)
	searchPrime(arr, n, &prima, &count)

	if count == 0 {
		fmt.Println("tidak ada bilangan prima di array tersebut")
	} else {
		for i = 0; i < count; i++ {
			if i > 0 {
				fmt.Print(" ")
			}
			fmt.Print(prima[i])
		}
		fmt.Println()
		fmt.Println("jumlah prima:", count)
	}
}
