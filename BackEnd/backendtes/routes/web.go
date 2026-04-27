package routes

import (
	"loginsystem/handlers"
	"net/http"
)

func RegisterRoutes() {
	http.HandleFunc("POST /login", handlers.Login)
	http.HandleFunc("POST /update", handlers.UpdateData)

	http.ListenAndServe(":9000", nil)
}
