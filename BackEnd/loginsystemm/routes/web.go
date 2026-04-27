package routes

import (
	"loginsystem/handlers"
	"net/http"
)

func RegisterRoutes() {
	http.HandleFunc("/login", handlers.Login_Attempt)
	http.HandleFunc("/", handlers.HandlerData)
	http.ListenAndServe(":9000", nil)
}
