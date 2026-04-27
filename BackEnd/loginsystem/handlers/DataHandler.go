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
	"github.com/golang-jwt/jwt/v5"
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

	tokenString := r.Header.Get("Authorization")
	//Bearer 
	if len(tokenString) < 7 || tokenString[:7] == "Bearer " {
		tokenString = tokenString[7:]
	} else {
		http.Error(w, "Invalid token format", http.StatusUnauthorized)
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

type Claims struct {
	UserID string `json:"user_id"`
	jwt.RegisteredClaims
}

func ValidateToken (tokenString string) (*Claims, error) {
	claims := &Claims{}
	token, err := jwt.ParseWithClaims(tokenString, claims, func(token *jwt.Token) (any, error) {
		// Validate the expected signing method is HMAC (for HS256)
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v",token.Header["alg"]) 
		}
		// return handlers.JWTKey, nil
		var JwtKey = []byte(os.Getenv("JWT"))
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