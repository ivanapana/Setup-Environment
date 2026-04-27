package main

import (
	"databaseconnect/routes" // Import folder routes
	"fmt"
	"net/http"
)

func main() {
	// Panggil fungsi pengaturan rute
	routes.MapRoutes()

	fmt.Println("Server berjalan di http://localhost:9000")
	
	// Jalankan server
	err := http.ListenAndServe(":9000", nil)
	if err != nil {
		fmt.Println("Error:", err)
	}
}