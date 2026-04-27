package routes

import (
	"fmt"
	"log"
	"net/http"

	"backendclass/handlers"
)

func RegisterRoutes() {
	

	http.HandleFunc("/insert", handlers.InsertData)

	fmt.Println("server berjalan di http://localhost:9000")
	log.Fatal(http.ListenAndServe(":9000", nil))
}