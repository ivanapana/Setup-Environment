package main

import (
	"log"
	"loginsystem/routes"

	"github.com/joho/godotenv" // Tambahkan ini
)

func main() {

    err := godotenv.Load()
    if err != nil {
        log.Fatal("Error loading .env file")
    }

    routes.RegisterRoutes()
}