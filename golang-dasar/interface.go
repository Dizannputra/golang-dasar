package main

import "fmt"

type BisaBerjalan interface {
	Berjalan()
}

type Manusia struct {
	Nama string
}

type Robot struct {
	Kode string
}

func (m Manusia) Berjalan() {
	fmt.Println(m.Nama, "sedang berjalan")
}

func (r Robot) Berjalan() {
	fmt.Println("Robot", r.Kode, "berjalan otomatis")
}

func Gerakkan(b BisaBerjalan) {
	b.Berjalan()
}

func CetakData(data interface{}) {
	fmt.Println(data)
}

func main() {
	m := Manusia{Nama: "Andi"}
	r := Robot{Kode: "RX-01"}

	Gerakkan(m)
	Gerakkan(r)

	CetakData("Halo dari interface kosong")
	CetakData(123)
}