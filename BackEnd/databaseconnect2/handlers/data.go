package handlers

import (
	"database/sql"
	"encoding/json" // <-- Tambahan baru untuk JSON
	"fmt"
	"net/http"

	_ "github.com/go-sql-driver/mysql"
)

// Struct untuk menampung data dari database (Sesuai gambar dosen)
type Customers struct {
	ID   int    `json:"id"`
	Name string `json:"name"` // Di database kolomnya 'name', di JSON jadi 'name'
}

func HandlerData(w http.ResponseWriter, r *http.Request) {
	dsn := "root:@tcp(127.0.0.1:3306)/latihan?parseTime=true"
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		fmt.Fprintf(w, "Gagal driver: %v", err)
		return
	}
	defer db.Close()

	// --- BAGIAN BARU (QUERY) ---
	
	// Kita pakai SELECT id, name (Bukan Bintang *) agar aman saat Scan
	rows, err := db.Query("SELECT id, name FROM cust")
	if err != nil {
		fmt.Fprintf(w, "Error query database: %v", err)
		return
	}
	defer rows.Close()

	// Siapkan penampung (Slice of Struct)
	var customers []Customers

	// Looping setiap baris data yang diambil
	for rows.Next() {
		var each Customers
		// Scan wajib urutannya sama dengan SELECT (id dulu, baru name)
		err := rows.Scan(&each.ID, &each.Name)
		if err != nil {
			fmt.Fprintf(w, "Error scan data: %v", err)
			return
		}
		// Masukkan ke penampung
		customers = append(customers, each)
	}

	// Ubah jadi JSON dan tampilkan
	w.Header().Set("Content-Type", "application/json")
	jsonData, err := json.Marshal(customers)
	if err != nil {
		fmt.Fprintf(w, "Error encode json: %v", err)
		return
	}

	w.Write(jsonData)
}