package routes

import (
	"loginsystem/handlers"
	"net/http"
)

func RegisterRoutes() {
	http.HandleFunc("/login", handlers.HandlerLogin)
	http.HandleFunc("/profile", handlers.HandlerUser)
	http.HandleFunc("/users_list", handlers.HandlerProduct)
	http.HandleFunc("/insert", handlers.InsertData)
	http.HandleFunc("/change_password", handlers.ChangePassword)
	http.HandleFunc("/delete", handlers.DeleteData)
	http.HandleFunc("/getdata", handlers.GetData)
	http.HandleFunc("/products", handlers.HandlerProduct)
	http.ListenAndServe(":9000", nil)
}
