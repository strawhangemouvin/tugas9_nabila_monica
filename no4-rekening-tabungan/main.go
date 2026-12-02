package main

import "fmt"

type rekening struct {
	pemilik string
	saldo   int
}

func (r *rekening) setor(jumlah int) {
	r.saldo += jumlah
}

func (r *rekening) tarik(jumlah int) bool {
	if jumlah > r.saldo {
		return false
	}
	r.saldo -= jumlah
	return true
}

func main() {
	rek := rekening{pemilik: "Rani", saldo: 100000}
	fmt.Println("Saldo awal :", rek.saldo)

	rek.setor(50000)
	fmt.Println("Setor 50000 : saldo", rek.saldo)

	if rek.tarik(30000) {
		fmt.Println("Tarik 30000: saldo", rek.saldo)
	} else {
		fmt.Println("Tarik 30000: saldo tidak cukup")
	}

	if rek.tarik(500000) {
		fmt.Println("Tarik 500000: saldo", rek.saldo)
	} else {
		fmt.Println("Tarik 500000: saldo tidak cukup")
	}

	fmt.Println("Saldo akhir:", rek.saldo)
}