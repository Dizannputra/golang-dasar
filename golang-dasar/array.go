package main

import "fmt"

func main() {
	var angka [3]int

	angka[0] = 10
	angka[1] = 20
	angka[2] = 30
	fmt.Println(angka[1]) // Output: 20

	// Konversi array ke slice (angka[:]) sebelum di-append
	angkaSlice := append(angka[:], 40)
	fmt.Println(angkaSlice) // [10 20 30 40]

	arr := [5]int{1, 2, 3, 4, 5}
	slice := arr[1:4]  // Ambil elemen ke-1 sampai sebelum ke-4
	fmt.Println(slice) // [2 3 4]

	nilai := map[string]int{
		"Andi": 90,
		"Budi": 85,
	}

	fmt.Println(nilai["Andi"]) // Output: 90
	nilai["Citra"] = 88
	delete(nilai, "Budi")

	fmt.Println(nilai) // Output: map[Andi:90 Citra:88]

	val, ok := nilai["Dina"]

	if ok {
		fmt.Println("Ada:", val)
	} else {
		fmt.Println("Tidak ditemukan")
	}
}