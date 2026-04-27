package handlers

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"time"

	_ "github.com/go-sql-driver/mysql"
	"github.com/golang-jwt/jwt/v5"
)

type MyClaims struct {
	UserID string `json:"user_id"`
	jwt.RegisteredClaims
}

func Login_Attempt(w http.ResponseWriter, r *http.Request) {
	dsn := "root:@tcp(127.0.0.1:3306)/kampus_db?parseTime=true"

	db, err := sql.Open("mysql", dsn)
	if err != nil {
		fmt.Println("Error koneksi DB:", err)
		return
	}
	defer db.Close()

	acc := struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}{}

	err = json.NewDecoder(r.Body).Decode(&acc)
	if err != nil {
		fmt.Println("Error decode JSON:", err)
		return
	}

	var username, password string
	err = db.QueryRow(`SELECT username, password FROM users WHERE username = ?`, acc.Username).Scan(&username, &password)
	
	if err != nil {
		fmt.Println("User tidak ditemukan:", err)
		w.WriteHeader(http.StatusUnauthorized)
		return
	}

	if acc.Password == password {
		
		tokenString, err := GenerateJWT(username)
		if err != nil {
			fmt.Println("Error generating token:", err)
			return
		}

		res := struct {
			Response string `json:"response"`
			Code     int    `json:"code"`
			Message  string `json:"message"`
			Token    string `json:"token"`
		}{
			Response: "OK",
			Code:     200,
			Message:  "Login Success",
			Token:    tokenString, 
		}
		
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(res)

	} else {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusUnauthorized)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"response": "Unauthorized",
			"code":     401,
			"message":  "Wrong Username or Password!",
		})
	}
}

func GenerateJWT(userID string) (string, error) {
	var jwtKey = []byte(os.Getenv("JWT"))
	expirationTime := time.Now().Add(15 * time.Minute)

	// PERBAIKAN: Pakai struct MyClaims (RegisteredClaims tanpa huruf 'e')
	claims := MyClaims{
		UserID: userID,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(expirationTime),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			Issuer:    "UNKLAB-API",
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, err := token.SignedString(jwtKey)

	if err != nil {
		return "", err
	}

	return tokenString, nil
}