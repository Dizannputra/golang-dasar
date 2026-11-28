package main

import "fmt"

// Sintaks umum method:
// func (r ReceiverType) namaMethod() { ... }

type Mahasiswa struct {
	Nama string
	Umur int
}

// Value receiver: membaca data (tidak mengubah struct asli)
func (m Mahasiswa) Perkenalan() {
	fmt.Printf("Halo, nama saya %s dan umur saya %d\n", m.Nama, m.Umur)
}

func (m Mahasiswa) TahunLahir(tahunSekarang int) int {
	return tahunSekarang - m.Umur
}

// Value receiver: hanya mengubah salinan lokal, tidak mengubah struct asli
func (m Mahasiswa) UbahNamaBaru(nama string) {
	m.Nama = nama
}

// Pointer receiver: mengubah field langsung pada struct asli
func (m *Mahasiswa) UbahNama(nama string) {
	m.Nama = nama
}

func main() {
	mhs1 := Mahasiswa{Nama: "Adit", Umur: 21}
	mhs1.Perkenalan()
	fmt.Println("Tahun lahir:", mhs1.TahunLahir(2026))

	// Uji value receiver (nama tidak berubah)
	mhs1.UbahNamaBaru("Budi")
	fmt.Println("Setelah UbahNamaBaru:", mhs1.Nama)

	// Uji pointer receiver (nama berubah menjadi Santi)
	mhs2 := Mahasiswa{Nama: "Rudi", Umur: 22}
	mhs2.UbahNama("Santi")
	fmt.Println("Setelah UbahNama:", mhs2.Nama) // Output: Santi
}