package routes

import (
	"exercise_json/handlers"
	"net/http"
)

func InitRoutes() {
	http.HandleFunc("/prodi", handlers.ProdiHandler)
	http.HandleFunc("/dosen", handlers.DosenHandler)
	http.HandleFunc("/mahasiswa", handlers.MahasiswaHandler)
}