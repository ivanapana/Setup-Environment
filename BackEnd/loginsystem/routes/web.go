package routes

import (
	"fmt"
	"loginsystem/handlers"
	"net/http"
)

func RegisterRoutes() {

	http.HandleFunc("/login", handlers.Login_Attempt)
	fmt.Println("Server berjalan di http://localhost:9000 ...")
	http.ListenAndServe(":9000", nil)
}