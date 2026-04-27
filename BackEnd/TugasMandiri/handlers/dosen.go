package handlers

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"

	_ "github.com/go-sql-driver/mysql"
)

type Dosen struct {
	ID   int    `json:"id"`
	Nama string `json:"nama"`
	NIP  string `json:"nip"`
}

func HandlerDosen(w http.ResponseWriter, r *http.Request) {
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

	res, err := db.Query(`SELECT id, nama, nip FROM dosen`)
	if err != nil {
		fmt.Println(err)
		return
	}
	defer res.Close()

	var listDosen []Dosen
	for res.Next() {
		var dosen Dosen
		err := res.Scan(&dosen.ID, &dosen.Nama, &dosen.NIP)
		if err != nil {
			fmt.Println(err)
			return
		}
		listDosen = append(listDosen, dosen)
	}

	jsonData, err := json.Marshal(listDosen)
	if err != nil {
		fmt.Println(err)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.Write(jsonData)
}