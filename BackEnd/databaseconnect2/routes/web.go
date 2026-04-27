package routes

import (
	"databaseconnect/handlers" // Import folder handlers yang kita buat tadi
	"net/http"
)

func MapRoutes() {
	// Menghubungkan URL /testdb ke fungsi HandlerData milik dosen
	http.HandleFunc("/testdb", handlers.HandlerData)
}