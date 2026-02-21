package main

import "fmt"


func main() {
	var harga int
	var uang int

	fmt.Print("Harga Barang: ")
	fmt.Scan(&harga)

	fmt.Print("Uang Pembeli: ")
	fmt.Scan(&uang)

	if uang < harga {
		kurang := harga - uang
		fmt.Printf("[SISTEM]: Transaksi Ditolak! Uang kurang %d.\n", kurang)
	} else {
		kembalian := uang - harga
		fmt.Printf("[SISTEM]: Transaksi Berhasil. Kembalian Anda: %d.\n", kembalian)
	}
}