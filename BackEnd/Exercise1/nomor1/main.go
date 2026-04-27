package main

import "fmt"

func main() {
	profiles := []map[string]string{{"Kampus": "Universitas Klabat", "Latitude": "1.4175", "Longtitude": "124.9840"}}

	for _, i := range profiles {

		fmt.Println("Kampus: ", i["Kampus"], "\nLatitude:", i["Latitude"], "\nLongtitude:", i["Longtitude"])
	}
}