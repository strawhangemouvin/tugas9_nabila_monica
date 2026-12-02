package main

import "fmt"

type siswa struct {
	nama  string
	nilai int
}

func (s siswa) status() string {
	if s.nilai >= 70 {
		return "Lulus"
	}
	return "Remedial"
}

func main() {
	daftarSiswa := []siswa{
		{"Ani", 80},
		{"Budi", 65},
		{"Cici", 90},
		{"Doni", 70},
	}

	terbaik := daftarSiswa[0]

	for _, s := range daftarSiswa {
		fmt.Printf("%s: %d (%s)\n", s.nama, s.nilai, s.status())
		if s.nilai > terbaik.nilai {
			terbaik = s
		}
	}

	fmt.Printf("Terbaik: %s (%d)\n", terbaik.nama, terbaik.nilai)
}