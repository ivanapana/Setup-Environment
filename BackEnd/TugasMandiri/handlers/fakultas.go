package handlers

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"

	_ "github.com/go-sql-driver/mysql"
)

type Fakultas struct {
	ID           int    `json:"id"`
	NamaFakultas string `json:"nama_fakultas"`
	Dekan        string `json:"dekan"`
}

func HandlerFakultas(w http.ResponseWriter, r *http.Request) {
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

	res, err := db.Query(`SELECT id, nama_fakultas, dekan FROM fakultas`)
	if err != nil {
		fmt.Println(err)
		return
	}
	defer res.Close()

	var listFakultas []Fakultas
	for res.Next() {
		var fakultas Fakultas
		err := res.Scan(&fakultas.ID, &fakultas.NamaFakultas, &fakultas.Dekan)
		if err != nil {
			fmt.Println(err)
			return
		}
		listFakultas = append(listFakultas, fakultas)
	}

	jsonData, err := json.Marshal(listFakultas)
	if err != nil {
		fmt.Println(err)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.Write(jsonData)
}