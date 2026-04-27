package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"

	_ "github.com/go-sql-driver/mysql"
	//"github.com/golang-jwt/jwt/v5"
)

func InsertData(w http.ResponseWriter, r *http.Request) {

	

	body := struct {
		Product string `json:"product"` 
		Owner   string `json:"owner"`   
	}{}
    
	
	err := json.NewDecoder(r.Body).Decode(&body)
	if err != nil {
		fmt.Println(err)
		return
	}

	stmt, err := db.Prepare(`INSERT INTO products (PRODUCT, OWNER) VALUES (?, ?)`)
	if err != nil {
		fmt.Println(err)
		return
	}
	defer stmt.Close()

	_, err = stmt.Exec(body.Product, body.Owner)
	if err != nil {
		fmt.Println(err)
		return
	}
    
	
	_, err = stmt.Exec(body.Product, body.Owner)
	if err != nil {
		fmt.Println(err)
		return
	}

	response := struct {
		Code    int    `json:"code"`    
		Message string `json:"message"` 
	}{
		Code:    200,
		Message: "Data inserted successfully",
	}
	jsonData, err := json.Marshal(response)
	if err != nil {
		fmt.Println(err)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.Write(jsonData)
}