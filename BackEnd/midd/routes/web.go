package routes

import (
	"mid/handlers"
	"net/http"
)

func RegisterRoutes() {
	http.HandleFunc("/login", handlers.Login_Attempt)
	http.HandleFunc("/profile", handlers.HandlerUser)
	http.HandleFunc("/products", handlers.HandlerProduct)
	http.HandleFunc("/change_password", handlers.ChangePassword)

	http.ListenAndServe(":9000", nil)
}
