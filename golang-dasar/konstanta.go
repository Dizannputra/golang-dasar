package main

import "fmt"

const phi = 3.14
const aplikasi = "Belajar Golang"

const angka = 10 // Tipe akan disesuaikan saat digunakan

const umur int = 25

const (
	satu = 1
	dua  = 2
	tiga = 3
)

const (
	A = iota // 0
	B        // 1
	C        // 2
)

func main() {
	fmt.Println("Phi:", phi)
	fmt.Println("Aplikasi:", aplikasi)
	fmt.Println("Angka:", angka, "Umur:", umur)
	fmt.Println("Urutan:", satu, dua, tiga)
	fmt.Println("Iota:", A, B, C)
}