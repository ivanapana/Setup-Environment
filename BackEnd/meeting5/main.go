package main

import (
	"fmt"
	"meeting5/calculator"
)

func main() {
    a := 13
    b := 2
    hasil := calculator.Kali(a, b)

    fmt.Println("Program Operasi Matematika")
    fmt.Printf("Hasil perkalian %d x %d adalah: %d\n", a, b, hasil)
}