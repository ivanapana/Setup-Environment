package handlers

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"os"

	// Sesuaikan dengan nama folder project-mu
	// Sesuaikan dengan nama folder project-mu

	//Jangan lupa lakukan "go mod init nama_project_anda"
	//Jangan lupa lakukan "go get github.com/go-sql-driver/mysql"
	_ "github.com/go-sql-driver/mysql"
)

type Customer struct {
	ID    int
	Name  string
	Jurusan string
	
}

func HandlerData(w http.ResponseWriter, r *http.Request) {
	//Define Data Source Name
	//Username: root
	//Password: passcode (Jika tidak ada, bisa dikosongkan)
	//Database IP: 127.0.0.1
	//Database Port: 3306
	//Database Name: latihan

validKey := os.Getenv("API_KEY")
	apiKey := r.Header.Get("X-API-Key")
	if apiKey != validKey {
		fmt.Fprint(w, "Unauthorized Access")
		return
	}

	dsn := os.Getenv("DSN")
	// -----------------------

	// Connect to Database
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		fmt.Println(err)
		return
	}

	// Check Connection
	err = db.Ping()
	if err != nil {
		fmt.Println(err)
		return
	}

	res, err := db.Query(`SELECT id , name FROM mahasiswa`)
	if err != nil {
		fmt.Println(err)
		return
	}

	//Buatkan instance jamak untuk persiapan menyimpan semua record
	var customers []Customer

	//Buatkan looping untuk menyimpan satu per satu record ke instance jamak
	for res.Next() {
		//Buatkan instance tunggal untuk menyimpan record tunggal
		var customer Customer
		err := res.Scan(&customer.ID, &customer.Name)
		if err != nil {
			fmt.Println(err)
			return
		}

		//Kirimkan data dari instance tunggal ke instance jamak
		customers = append(customers, customer)
	}

	//Konversi instance jamak yang sudah terisi menjadi JSON
	jsonData, err := json.Marshal(customers)
	if err != nil {
		fmt.Println(err)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.Write(jsonData)
	// fmt.Fprintf(w, "Connection Alive")

}
