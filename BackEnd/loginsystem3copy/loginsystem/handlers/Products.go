package handlers

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"os"

	_ "github.com/go-sql-driver/mysql"
	"github.com/golang-jwt/jwt/v5"
)

// 1. STRUCT DISESUAIKAN DENGAN KEBUTUHAN REACT
// Pastikan tag `json` huruf kecil semua sesuai format JSON Server lama
type ProductResponse struct {
	ID          int      `json:"id"`
	Name        string   `json:"name"`
	Price       int      `json:"price"`
	Image       string   `json:"image"`
	Images      []string `json:"images"`   // React butuh array of string
	Category    string   `json:"category"`
	Description string   `json:"description"`
	Wa          string   `json:"wa"`
	Ig          string   `json:"ig"`
	Owner       string   `json:"owner"`
}

func HandlerProduct(w http.ResponseWriter, r *http.Request) {
	// ==========================================
	// 1. BAGIAN DARI DOSEN (CORS & PREFLIGHT)
	// ==========================================
	
	// Cek method (Kita pakai GET untuk produk)
	if r.Method != "GET" && r.Method != "OPTIONS" {
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}

	// Daftar website/port yang diizinkan mengakses Golang ini
	allowedOrigins := map[string]bool{
		"http://localhost:5173": true, // Ini port React Vite kamu
		"http://localhost:3000": true,
	}

	origin := r.Header.Get("Origin")
	if allowedOrigins[origin] {
		w.Header().Set("Access-Control-Allow-Origin", origin)
	}

	w.Header().Set("Access-Control-Allow-Methods", "POST, GET, OPTIONS, PUT, DELETE")
	w.Header().Set("Access-Control-Allow-Credentials", "true")
	w.Header().Set("Access-Control-Allow-Headers", "Accept, Content-Type, Content-Length, Authorization")

	// Tangani Preflight Request
	if r.Method == "OPTIONS" {
		w.WriteHeader(http.StatusNoContent)
		return // Jangan teruskan pencarian ke database
	}
	// ==========================================
	// AKHIR BAGIAN DARI DOSEN
	// ==========================================

	// 2. KONEKSI DATABASE
	dsn := os.Getenv("DSN")
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		fmt.Println("DB Connect Error:", err)
		http.Error(w, "Gagal koneksi ke database", http.StatusInternalServerError)
		return
	}
	defer db.Close()

	// 3. QUERY DATABASE (Pastikan nama kolom sesuai di phpMyAdmin kamu)
	// Saat ini kita pakai 3 kolom yang pasti ada dulu, supaya tidak error
	query := `SELECT PRODUCT_ID, PRODUCT, OWNER FROM products`

	res, err := db.Query(query)
	if err != nil {
		fmt.Println("Query Error:", err)
		http.Error(w, "Gagal mengambil data produk", http.StatusInternalServerError)
		return
	}
	defer res.Close()

	var products []ProductResponse

	for res.Next() {
		var p ProductResponse
		
		err := res.Scan(&p.ID, &p.Name, &p.Owner)

		if err == nil {
			// Data Dummy sementara untuk menutupi kolom yang belum ada di Database
			p.Price = 10000 
			p.Image = "https://via.placeholder.com/300?text=Produk+Test"
			p.Images = []string{p.Image}
			p.Category = "Test Kategori"
			p.Description = "Deskripsi dari Golang."
			
			products = append(products, p)
		} else {
			fmt.Println("Scan Error:", err)
		}
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(products)
}

type Claims struct {
	UserID string `json:"user_id"`
	Role   string `json:"role"`
	jwt.RegisteredClaims
}

func ValidateToken(tokenString string) (*Claims, error) {
	claims := &Claims{}
	token, err := jwt.ParseWithClaims(tokenString, claims, func(token *jwt.Token) (any, error) {
		// Validate the expected signing method is HMAC (for HS256)
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		// return handlers.JwtKey, nil
		var JwtKey = []byte("ini-juga-coba")
		return JwtKey, nil
	})

	if err != nil {
		return nil, err
	}

	if !token.Valid {
		return nil, fmt.Errorf("invalid token")
	}

	return claims, nil
}
