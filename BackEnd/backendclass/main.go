package main

import (
	"backendclass/routes"
	"fmt"

	"github.com/joho/godotenv"
)

func main() {

	err := godotenv.Load()
	if err != nil {
		fmt.Println("Error loading .env file:", err)
	}

	routes.RegisterRoutes()
}