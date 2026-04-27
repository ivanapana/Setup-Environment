package main

import "fmt"

type Processor struct {
	Name       string
	ClockSpeed string
}

type ComputerSpec struct {
	DeviceName string
	Storage    string
	RAM        string
	Graphics   string
	CPU        Processor 
}

func main() {
	computers := []ComputerSpec{
		{
			DeviceName:"DESKTOP-0TBPH4M",
			Storage:"238 GB",
			RAM:"8.00 GB (Speed: 3200 MHz)",
			Graphics:"Intel(R) UHD Graphics",
			CPU: Processor{
				Name:"12th Gen Intel(R) Core(TM) i3-1215U",
				ClockSpeed: "1.20 GHz",
			},
		},
		
	}
	fmt.Println("Spesifikasi Komputer: ")
	for _, pc := range computers {
		fmt.Println("Device Name:", pc.DeviceName)
		fmt.Println("Processor:", pc.CPU.Name) 
		fmt.Println("Clock Speed:", pc.CPU.ClockSpeed)
		fmt.Println("RAM:", pc.RAM)
		fmt.Println("Storage:", pc.Storage)
		fmt.Println("Graphics:", pc.Graphics)
		
	}
}