package main

import "fmt"

func main() {
	// var nama s
	// var rank int
	// fmt.scan(&rank)
	// if rank := 7; rank >= 5 {
	// 	fmt.Println("High rank: ", rank)
	// } else if rank >= 3 {
	// 	fmt.Println("Medium rank: ", rank)
	// } else {
	// 	fmt.Println("Low rank: ", rank)
	// }

	// day := "Sunday"
	// switch day {
	// case "Saturday", "Sunday":
	// 	fmt.Println("Weekend!")
	// case "Monday":
	// 	fmt.Println("Start of work week!")
	// default:
	// 	fmt.Println("Mid-week")
	// }

	// score := 100
	// switch {
	// case score >= 90:
	// 	fmt.Println("Grade: A")
	// case score >= 80:
	// 	fmt.Println("Grade: B")
	// case score >= 70:
	// 	fmt.Println("Grade: C")
	// default:
	// 	fmt.Println("Grade: F")
	// }

	// Short Statement in Switch
	// fall through
	// 	switch country := "Japan"; country {
	// 	case "USA":
	// 		fmt.Println("Hello from USA")
	// 	case "Canada":
	// 		fmt.Println("North America")
	// 	case "Japan":
	// 		fmt.Println("Asia")
	// 		fallthrough
	// 	default:
	// 		fmt.Println("Other region")
	// }

	// LOOPING
	// fruits := []string{"apple", "orange", "banana", "grape", "tomato", "dragonfruit", "watermelon", "melon", "kiwi", "strawberry", "blueberry", "raspberry"}
	// for _, fruit := range fruits {
	// 	fmt.Println( fruit)  // Menampilkan index dan value
	// }

	profiles := map[string]int{"Ivana": 20, "Glory": 22, "Mawar": 19}
	for name, age := range profiles {
		fmt.Println("nama:", name, "age:", age)
	}
}

// Hasil "High rank: