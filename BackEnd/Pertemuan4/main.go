package main

import "fmt"

// func add (a int, b int) int {
// 	return a + b
// }

// func add (mid int, final int) string {
// 	if mid + final >= 96 {
// 		return "A+"
// 	} else if mid + final >= 92 && mid + final < 96 {
// 		return "A"
// 	} else if mid + final >= 88 && mid + final < 92{
// 		return "A-"
// 	} else if mid + final >= 83 && mid + final < 88 {
// 		return "B+"
// 	} else if mid + final >= 80 && mid + final < 83 {
// 		return "B"
// 	} else if mid + final >= 76 && mid + final < 80 {
// 		return "B-"
// 	} else {
// 		return "E"
// 	}
// }

func increment (x *int) {
	*x++
	fmt.Println(x)
}

func main() {
	num := 5
	increment(&num)
	fmt.Println(&num)
	fmt.Println(num)  // Hasil 6
}