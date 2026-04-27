package handlers

import (
	"encoding/json" 
	"fmt"
	"loginsystem/database"
	"net/http"
	"os"   // Tambah: untuk ambil secret dari .env
	"time" // Tambah: untuk set masa aktif token

	_ "github.com/go-sql-driver/mysql"
	"github.com/golang-jwt/jwt/v5" // Buka: dipakai untuk buat token
)

func Login(w http.ResponseWriter, r *http.Request) {
	// 1. Tangkap input dari Postman (Username & Password)
	body := struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}{}
	err := json.NewDecoder(r.Body).Decode(&body)
	if err != nil {
		fmt.Println(err)
		return
	}

	// 2. Gunakan koneksi database bawaan sir (tidak diubah)
	db, err := database.ConnectDatabase()
	if err != nil {
		fmt.Println(err)
		return
	}
	defer db.Close()

	// 3. Cek apakah Username & Password cocok di tabel login_account
	var dbUser string
	err = db.QueryRow("SELECT USER FROM login_account WHERE USER = ? AND PASS = ?", body.Username, body.Password).Scan(&dbUser)
	if err != nil {
		// Jika gagal login, kirim pesan error
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusUnauthorized)
		w.Write([]byte(`{"message": "Login Gagal"}`))
		return
	}

	// 4. Buat JWT Token (Sesuai Soal MID)
	claims := jwt.MapClaims{
		"username": dbUser,
		"exp":      time.Now().Add(time.Hour * 2).Unix(), // Aktif 2 jam
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, _ := token.SignedString([]byte(os.Getenv("JWT_SECRET")))

	// 5. Response JSON (Sesuai gaya kodemu di UpdateHandler)
	res := struct {
		Token string `json:"token"`
	}{
		Token: tokenString,
	}

	jsonData, _ := json.Marshal(res)
	w.Header().Set("Content-Type", "application/json")
	w.Write(jsonData)
}