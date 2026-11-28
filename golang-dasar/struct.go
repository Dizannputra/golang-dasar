package main

import "fmt"

type Mahasiswa struct {
	Nama  string
	Usia  int
	Aktif bool
}

type Alamat struct {
	Jalan string
	Kota  string
}

type MahasiswaAlamat struct {
	Nama   string
	Usia   int
	Alamat Alamat
}

func ubahUsia(m *Mahasiswa) {
	m.Usia = 25
}

func main() {
	// 1. Instance struct Mahasiswa
	mhs1 := Mahasiswa{
		Nama:  "Budi",
		Usia:  20,
		Aktif: true,
	}
	fmt.Println(mhs1)

	mhs2 := Mahasiswa{
		Nama:  "Ani",
		Usia:  22,
		Aktif: false,
	}
	fmt.Println("Nama:", mhs2.Nama)
	fmt.Println("Usia:", mhs2.Usia)

	// 2. Nested struct (struct di dalam struct)
	mhsAlamat := MahasiswaAlamat{
		Nama: "Citra",
		Usia: 21,
		Alamat: Alamat{
			Jalan: "Jl. Merdeka",
			Kota:  "Jakarta",
		},
	}
	fmt.Println("Kota:", mhsAlamat.Alamat.Kota)

	// 3. Mengubah nilai field struct lewat pointer
	m := Mahasiswa{Nama: "Dina", Usia: 20}
	ubahUsia(&m)
	fmt.Println("Usia setelah diubah:", m.Usia) // Output: 25
}