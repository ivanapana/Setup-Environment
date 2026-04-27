package main

import (
	"fmt"
	"log"
	"net/http"

	"databaseconnect/routes" // <-- 1. Panggil folder routes di sini

	"github.com/joho/godotenv"
)

func main() {
	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
	}

	// 2. Panggil fungsi rute beserta satpamnya di sini
	routes.RegisterRoutes()

	fmt.Println("Server is running on port 9000...")
	http.ListenAndServe(":9000", nil) // 3. Server menyala di sini
}