package handlers

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"os"

	_ "github.com/go-sql-driver/mysql"
)

// Menangkap input dari React
type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

// Menyesuaikan dengan kolom di tabel users kamu
type UserResponse struct {
	Username string `json:"username"`
	Fname    string `json:"fname"`
	Lname    string `json:"lname"`
	Email    string `json:"email_addr"`
	Dob      string `json:"dob"`
}

func HandlerLogin(w http.ResponseWriter, r *http.Request) {
	// 1. Aturan CORS
	allowedOrigins := map[string]bool{
		"http://localhost:5173": true,
	}
	origin := r.Header.Get("Origin")
	if allowedOrigins[origin] {
		w.Header().Set("Access-Control-Allow-Origin", origin)
	}
	w.Header().Set("Access-Control-Allow-Methods", "POST, GET, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")

	if r.Method == "OPTIONS" {
		w.WriteHeader(http.StatusOK)
		return
	}

	if r.Method != "POST" {
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}

	// 2. Tangkap data dari React
	var req LoginRequest
	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		http.Error(w, "Format data salah", http.StatusBadRequest)
		return
	}

	// 3. Konek Database
	dsn := os.Getenv("DSN")
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		http.Error(w, "Gagal koneksi database", http.StatusInternalServerError)
		return
	}
	defer db.Close()

	// 4. Query ke Database (Disesuaikan dengan kolom kamu!)
	var user UserResponse
	
	// PERHATIAN: Saya asumsikan ada kolom 'password' di tabel kamu untuk mengecek kecocokan.
	query := `SELECT username, fname, lname, email_addr, dob 
	          FROM users 
	          WHERE email_addr = ? AND password = ?`
	
	err = db.QueryRow(query, req.Email, req.Password).Scan(
		&user.Username, 
		&user.Fname, 
		&user.Lname, 
		&user.Email, 
		&user.Dob,
	)
	
	if err != nil {
		if err == sql.ErrNoRows {
			// Jika email/password tidak cocok di database
			http.Error(w, "Email atau password salah!", http.StatusUnauthorized)
			return
		}
		fmt.Println("Query Error:", err)
		http.Error(w, "Terjadi kesalahan pada server backend", http.StatusInternalServerError)
		return
	}

	// 5. Kirim data kembali ke React
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(user)
}