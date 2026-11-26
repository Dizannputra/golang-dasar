package main

import "fmt"

func main() {
	var usia int = 25
	var tinggi float32 = 175.5
	var nama string = "Golang"
	pesan := `Halo,
Ini adalah teks
dengan banyak baris.`
	var aktif bool = true

	// Mengubah nilai variabel yang sudah ada pakai '=', bukan ':='
	nama = "Belajar Golang"
	umur := 20
	lulus := true

	var angka int
	fmt.Println(angka) // Output: 0

	var x int = 10
	var y float64 = float64(x)

	// Semua variabel dicetak agar tidak error 'declared and not used'
	fmt.Println(usia, tinggi, nama, pesan, aktif, umur, lulus, y)
}