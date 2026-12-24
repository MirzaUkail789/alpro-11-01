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
