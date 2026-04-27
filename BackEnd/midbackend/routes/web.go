package routes

import (
	"midbackend/handlers"
	"net/http"
)

func RegisterRoutes() {
	http.HandleFunc("/login", handlers.Login_Attempt)
	http.HandleFunc("/users_list", handlers.UserListHandler)
	http.HandleFunc("/change_password", handlers.ChangePassword)

	http.ListenAndServe(":9000", nil)
}
