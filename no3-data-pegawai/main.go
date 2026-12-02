package main

import "fmt"

type orang struct {
	nama string
	umur int
}

type pegawai struct {
	orang
	jabatan string
}

func main() {
	p := pegawai{
		orang:   orang{nama: "Sinta", umur: 28},
		jabatan: "Analis",
	}

	fmt.Println("Nama:", p.nama)
	fmt.Println("Umur :", p.umur)
	fmt.Println("Jabatan", p.jabatan)

	p.umur++
	fmt.Println("Umur setelah ulang tahun :", p.umur)
}