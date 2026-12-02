package main

import "fmt"

func tambahSalinan(p, n int) {
	p += n
}

func tambahPointer(p *int, n int) {
	*p += n
}

func main() {
	poin := 10
	tambahan := 15

	fmt.Println("Awal:", poin)

	tambahSalinan(poin, tambahan)
	// tambahSalinan tidak mengubah poin karena parameter p hanya menerima salinan nilai, bukan alamat memori variabel aslinya.
	fmt.Println("Setelah tambahSalinan:", poin)

	tambahPointer(&poin, tambahan)
	fmt.Println("Setelah tambahPointer :", poin)
}