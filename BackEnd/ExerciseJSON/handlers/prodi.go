package handlers

import (
	"encoding/json"
	"net/http"
)

type Prodi struct {
	ID       int    `json:"id"`
	Nama     string `json:"nama_prodi"`
	Fakultas string `json:"fakultas"`
}

func ProdiHandler(w http.ResponseWriter, r *http.Request) {
	data := []Prodi{
		{ID: 1, Nama: "Informatika", Fakultas: "Ilmu Komputer"},
		{ID: 2, Nama: "Sistem Informasi", Fakultas: "Ilmu Komputer"},
		{ID: 3, Nama: "Teknologi Informasi", Fakultas: "Ilmu Komputer"},
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(data)
}