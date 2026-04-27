package handlers

import (
	"encoding/json"
	"net/http"
)

type Mahasiswa struct {
	NIM     string `json:"nim"`
	Nama    string `json:"nama"`
	Jurusan string `json:"jurusan"`
}

func MahasiswaHandler(w http.ResponseWriter, r *http.Request) {
	data := []Mahasiswa{
		{NIM: "105022310032", Nama: "Ivana Sondakh", Jurusan: "TI"},
		{NIM: "105022310034", Nama: "Glory Mawar", Jurusan: "IF"},
		{NIM: "105022310033", Nama: "Sharon Sondakh", Jurusan: "SI"},
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(data)
}