package main

import "fmt"

// Pass by value: mengubah salinan nilai, tidak mengubah variabel asli
func ubahNilai(x int) {
	x = 100
}

// Pass by pointer: mengubah nilai langsung di alamat memori aslinya
func ubahPointer(x *int) {
	*x = 100
}

func main() {
	// 1. Dasar pointer (& dan *)
	var angka int = 10
	var ptr *int = &angka

	fmt.Println("Nilai angka:", angka)
	fmt.Println("Alamat angka:", &angka)
	fmt.Println("Pointer ptr:", ptr)
	fmt.Println("Nilai melalui pointer:", *ptr)

	// 2. Mengirim nilai biasa (pass by value)
	a := 10
	ubahNilai(a)
	fmt.Println("Setelah ubahNilai:", a) // Tetap 10

	// 3. Mengirim alamat memori (pass by pointer)
	b := 10
	ubahPointer(&b)
	fmt.Println("Setelah ubahPointer:", b) // Jadi 100

	// 4. Membuat pointer dengan new()
	pAngka := new(int)
	*pAngka = 50
	fmt.Println("Nilai dari new(int):", *pAngka) // Output: 50
}