package main

import "fmt"

// func rectProps (length, width float64) (area, perimeter float64) {
// 	area = length * width
// 	perimeter = (length + width) * 2
// 	// Jika parameter tidak digunakan, akan mengembalikan nilai 0
// 	return // naked return - area dan perimeter otomatis dikembalikan
// }

// func main(){
// 	luas, keliling := rectProps(10.8, 5.6)
// 	fmt.Println("Area:", luas)
// 	fmt.Println("Perimeter:", keliling)
// }

// func add (a, b int) string {
// 	if a+b >90 {
// 		return "Excellent"
// 	}else{
// 		return "Average"
// 	}
// }

// func main() {
// 	var operation func (int, int) string = add
// 	result := operation(5, 4)
// 	fmt.Println(result) // Hasil: 9
// }

func apply(x int, f func(int) int) int {
	return f(x)
}

func apply2(x int) int {
	return x
}

func double (x int) int {
	return x * 2
}

func triple (x int) int {
	return x * 3
}

func main() {
	// result := apply(5, double) // Panggil fungsi apply dengan parameter function yang sesuai format
	// fmt.Println(result) // Hasil: 10
	result := apply(5, triple)
	result2 := apply2(triple(5))
	fmt.Println(result) // Hasil: 15
	fmt.Println(result2) // Hasil: 15
}