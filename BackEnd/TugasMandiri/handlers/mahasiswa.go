package handlers

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"

	_ "github.com/go-sql-driver/mysql"
)

type Mahasiswa struct {
	ID      int    `json:"id"`
	Nama    string `json:"nama"`
	NIM     string `json:"nim"`
	Jurusan string `json:"jurusan"`
}

func HandlerMahasiswa(w http.ResponseWriter, r *http.Request) {
	dsn := "root:@tcp(127.0.0.1:3306)/kampus_db?parseTime=true"
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		fmt.Println(err)
		return
	}
	defer db.Close()

	err = db.Ping()
	if err != nil {
		fmt.Println(err)
		return
	}

	res, err := db.Query(`SELECT id, nama, nim, jurusan FROM mahasiswa`)
	if err != nil {
		fmt.Println(err)
		return
	}
	defer res.Close()

	var listMahasiswa []Mahasiswa
	for res.Next() {
		var mahasiswa Mahasiswa
		err := res.Scan(&mahasiswa.ID, &mahasiswa.Nama, &mahasiswa.NIM, &mahasiswa.Jurusan)
		if err != nil {
			fmt.Println(err)
			return
		}
		listMahasiswa = append(listMahasiswa, mahasiswa)
	}

	jsonData, err := json.Marshal(listMahasiswa)
	if err != nil {
		fmt.Println(err)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.Write(jsonData)
}