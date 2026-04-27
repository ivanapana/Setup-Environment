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

func Login_Attempt(w http.ResponseWriter, r *http.Request) {

	dsn := "root:@tcp(127.0.0.1:3306)/backend?parseTime=true"
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		fmt.Println(err)
		return
	}
	acc := struct {
		Username string `json:"user"`
		Password string `json:"pass"`
	}{}

	//Konversi request body (JSON) ke dalam instance
	err = json.NewDecoder(r.Body).Decode(&acc)
	if err != nil {
		fmt.Println(err)
		return
	}

	//Lakukan query dan simpan hasil query di variabel username dan password
	var username, password string
	row := db.QueryRow(`SELECT USERNAME,PASSWORD FROM login_account WHERE USERNAME = ?`, acc.Username)
	err = row.Scan(&username, &password)
	if err != nil {
		fmt.Println(err)
		return
	}

	//Cek jika password pada request body sama dengan pada hasil query
	if acc.Password == password {
		token, err := GenerateJWT(username)
		if err != nil {
			fmt.Println(err)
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
			Token:    token,
		}
		jsonData, err := json.Marshal(res)
		if err != nil {
			fmt.Println(err)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.Write(jsonData)
	} else {
		res := struct {
			Response string `json:"response"`
			Code     int    `json:"code"`
			Message  string `json:"message"`
		}{
			Response: "Unauthorized",
			Code:     401,
			Message:  "Wrong Username or Password",
		}
		jsonData, err := json.Marshal(res)
		if err != nil {
			fmt.Println(err)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.Write(jsonData)
	}

}

func GenerateJWT(userID string) (string, error) {

	var jwtKey = []byte(os.Getenv("JWT"))
	expirationTime := time.Now().Add(15 * time.Minute) // Token expires in 15 minutes

	//Specify the claim
	claims := struct {
		UserID string `json:"user_id"`
		jwt.RegisteredClaims
	}{
		UserID: userID,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(expirationTime),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			NotBefore: jwt.NewNumericDate(time.Now()),
			Issuer:    "UNKLAB-API",
			Subject:   userID,
		},
	}
	// Use HS256 signing method
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	// Sign the token with the secret key
	tokenString, err := token.SignedString(jwtKey)

	if err != nil {
		return "", err
	}
	return tokenString, nil
}
