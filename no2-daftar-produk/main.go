package main

import "fmt"

type produk struct {
	nama  string
	harga int
	stok  int
}

func main() {
	daftarProduk := []produk{
		{"Pensil", 3000, 40},
		{"Buku", 8000, 15},
		{"Penghapus", 2000, 0},
	}

	totalNilaiStok := 0

	for _, p := range daftarProduk {
		if p.stok == 0 {
			fmt.Printf("%s: Rp%d, stok habis\n", p.nama, p.harga)
		} else {
			fmt.Printf("%s: Rp%d, stok %d\n", p.nama, p.harga, p.stok)
		}
		totalNilaiStok += p.harga * p.stok
	}

	fmt.Println("Total nilai stok:", totalNilaiStok)
}