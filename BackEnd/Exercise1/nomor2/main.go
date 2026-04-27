package main

import "fmt"
func main () {
	
	if harga, stok := 260000, 5; harga > 250000 && stok > 0 {
		fmt.Println("Mahal")
	} else if stok <= 0 {
		fmt.Println("Habis")
	} else if harga > 180000 && stok > 0 {
		fmt.Println("Standar")
	} else if harga <= 180000 && stok > 0 {
		fmt.Println("Murah")
	}
}