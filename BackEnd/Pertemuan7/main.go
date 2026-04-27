package main

import "fmt"

type Address struct {
	City string
	Country string
}

type Person struct {
	Name string
	Address Address
}
func main() {
	// student:= Student{
	// 	Name: "Ivana", Age: 20, 
	// }
	// fmt.Println("Name:", student.Name)
	// fmt.Println("Age:", student.Age)
	// student := Student{"Ivana", 20, "Test"}
	// student.Email = "email@unklab.ac.id"
	// fmt.Println(student.Name, student.Age, student.Email)

	person := Person{
		Name: "Ivana",
		Address: Address{
			City: "Manado", Country: "Indonesia",
		},
	}
	// editStruct(&person)
	fmt.Println(person.Name, "tinggal di", person.Address.City)

	people := []Person{
	{
		Name: "Ivana", 
		Address: Address {
			City: "Manado", Country: "Indonesia",
			},
	},
	{
		Name: "Bob",
		Address: Address{
			City: "Surabaya", Country: "Indonesia",
			},
	},
	
}
	for i, ppl := range people {
		fmt.Println(i, ppl)
	}
}	

// type Student struct {
// 	Name string
// 	Age  int
// 	Email string
// }

// func editStruct (p *Person) {
// 	p.Name = "Siska"
// 	p.Address.City = "Jakarta"
// }

// people := []Person{
// 	{
// 		Name: "Ivana", 
// 		Address: Address {
// 			City: "Manado", Country: "Indonesia"
// 			}
// 	},
// 	{
// 		Name: "Bob",
// 		Address: Address{
// 			City: "Surabaya", Country: "Indonesia"
// 			}
// 	},
	
// }
// for i, ppl := range people {
// 	fmt.Println(i, ppl)
// }