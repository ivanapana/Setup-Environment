package handlers

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"os"

	//Jangan lupa lakukan "go mod init nama_project_anda"
	//Jangan lupa lakukan "go get github.com/go-sql-driver/mysql"
	_ "github.com/go-sql-driver/mysql"
	"github.com/golang-jwt/jwt/v5"
)

type Products struct {
	Product_ID int
	Product    string
	Owner      string
}

// @Summary Get customers list
// @Description Get customers list
// @Tags customers
// @Accept  json
// @Produce  json
// @Success 200 {object} map[string]string
// @Security BearerAuth
// @Router / [get]
func HandlerProduct(w http.ResponseWriter, r *http.Request) {

	//Define Data Source Name
	//Username: root
	//Password: passcode (Jika tidak ada, bisa dikosongkan)
	//Database IP: 127.0.0.1
	//Database Port: 3306
	//Database Name: latihan

	tokenString := r.Header.Get("Authorization")

	if len(tokenString) > 7 && tokenString[:7] == "Bearer " {
		tokenString = tokenString[7:]
	} else {
		http.Error(w, "Invalid token format", http.StatusUnauthorized)
		return
	}

	claim, err := ValidateToken(tokenString)
	if err != nil {
		http.Error(w, "Invalid or expired token", http.StatusUnauthorized)
		return
	}

	fmt.Println(claim.Role)

	// Role Authorization
	if claim.Role != "Admin" {
		http.Error(w, "Unauthorized: Admin access only", http.StatusUnauthorized)
		return
	}

	dsn := os.Getenv("DSN")

	db, err := sql.Open("mysql", dsn)
	if err != nil {
		fmt.Println(err)
		return
	}

	err = db.Ping()
	if err != nil {
		fmt.Println(err)
		return
	}

	res, err := db.Query(`SELECT PRODUCT_ID, PRODUCT, OWNER FROM products`)
	if err != nil {
		fmt.Println(err)
		return
	}

	var products []Products

	for res.Next() {
		var product Products
		res.Scan(&product.Product_ID, &product.Product, &product.Owner)
		products = append(products, product)
	}

	jsonData, err := json.Marshal(products)
	if err != nil {
		fmt.Println(err)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.Write(jsonData)
}

// fmt.Fprintf(w, "Connection Success")

// err := godotenv.Load()
// if err != nil {
// 	fmt.Println(err)
// 	return
// }
// apiKey := r.Header.Get("X-API-Key")

// if apiKey != os.Getenv("API_KEY") {
// 	http.Error(w, "Unauthorized: Invalid API key", http.StatusUnauthorized)
// 	return
// }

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
