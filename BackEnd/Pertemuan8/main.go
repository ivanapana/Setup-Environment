package main

import "fmt"

// func (receiver ReceiverType) MethodName(parameters) returnType {
// 	// method body
// }

// func main() {
// 	var instance ReceiverType
// 	var arguments int
// 	instance.MethodName(arguments)
// }

type Rectangle struct {
	area, length, width float32
}

// Value receiver - read-only
func (r Rectangle) Area() {
	r.area = r.length * r.width
}

// pointer receiver - odifies the receiver
func (r *Rectangle) ScaleBy(factor float32){
	r.length *= factor
	r.width *= factor
}

func main() {
	rect := Rectangle {0, 5, 10}
	rect.Area() // Works: value receiver on value
	rect.ScaleBy(2) // Works: pointer receiver on value (Go takes &rect)
	fmt.Println(rect.area, rect.width, rect.length)
	p := &Rectangle {0, 5, 10}
	p.Area() // Works: value receiver on pointer (Go dereferences p)
	p.ScaleBy(2) // Works: pointer receiver on pointer
	fmt.Println(p.area, p.width, p.length)
}

