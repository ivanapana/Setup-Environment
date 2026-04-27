package main

import (
	"exercise_json/routes"
	"fmt"
	"net/http"
)

func main() {
	routes.InitRoutes()

	fmt.Println("Server exercise_json berjalan di http://localhost:9000")
	
	err := http.ListenAndServe(":9000", nil)
	if err != nil {
		fmt.Println("Gagal:", err)
	}
}