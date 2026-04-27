package handlers

import (
	"encoding/json"
	"net/http"
)

type Dosen struct {
	NIDN     string `json:"nidn"`
	Nama     string `json:"nama_lengkap"`
	Keahlian string `json:"bidang_keahlian"`
}

func DosenHandler(w http.ResponseWriter, r *http.Request) {
	data := []Dosen{
		{NIDN: "10501234", Nama: "Mr. Enrico Djimesha", Keahlian: "Back-End"},
		{NIDN: "105012345", Nama: "Mr. Semmy Taju", Keahlian: "Artificial Intelligence"},
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(data)
}