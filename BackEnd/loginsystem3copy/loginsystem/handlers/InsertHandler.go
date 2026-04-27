package handlers

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"os"

	_ "github.com/go-sql-driver/mysql"
)

func InsertData(w http.ResponseWriter, r *http.Request) {

	dsn := os.Getenv("DSN")
	db, err := sql.Open("mysql", dsn)

	if err != nil {
		fmt.Println(err)
		return
	}

	body := struct {
		User string `json:"user"`
		Pass string `json:"pass"`
		ConfirmPass string `json:"confirm_pass"`
		Role string `json:"role"`
		FirstName string `json:"first_name"`
		LastName string `json:"last_name"`
		Email string `json:"email"`
		DOB string `json:"dob"`
	}{}

	err = json.NewDecoder(r.Body).Decode(&body)
	if err != nil {
		fmt.Println(err)
		return
	}

	if body.Pass != body.ConfirmPass {
		response:=struct{
			Code int `json:"code"`
			Message string `json:"message"`
		}{
			Code: 401,
			Message: "Password do not match",
		}
		jsonData, err := json.Marshal(response)
		if err != nil {
			fmt.Println(err)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.Write(jsonData)
		return
		}
	


	stmt, err := db.Prepare(`INSERT INTO login_account (USER, PASS, ROLE) values (?,?, ?)`)
	if err != nil {
		fmt.Println(err)
		return
	}

	_, err = stmt.Exec(body.User, body.Pass, body.Role)
	if err != nil {
		fmt.Println(err)
		return
	}

	stmt, err = db.Prepare(`INSERT INTO users (USERNAME, FNAME, LNAME, EMAIL_ADDR, DOB) values (?,?,?,?,?)`)
	if err != nil {
		fmt.Println(err)
		return
	}

	_, err = stmt.Exec(body.User, body.FirstName, body.LastName, body.Email, body.DOB)
	if err != nil {
		fmt.Println(err)
		return
	}

	response := struct {
		Code    int    `json:"code"`
		Message string `json:"message"`
	}{
		Code:    200,
		Message: "The Data has been Inserted Successfully",
	}

	jsonData, err := json.Marshal(response)
	if err != nil {
		fmt.Println(err)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.Write(jsonData)
}

func GetData(w http.ResponseWriter, r *http.Request) {

	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

	if r.Method == "OPTIONS" {
		w.WriteHeader(http.StatusOK)
		return
	}

	dsn := os.Getenv("DSN")
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		fmt.Println("Error DB:", err)
		return
	}
	defer db.Close()

	rows, err := db.Query(`SELECT USERNAME, FNAME, LNAME, EMAIL_ADDR, DOB FROM users`)
	if err != nil {
		fmt.Println("Error Query:", err)
		return
	}
	defer rows.Close()

	type UserResponse struct {
		Username  string `json:"username"`
		FirstName string `json:"first_name"`
		LastName  string `json:"last_name"`
		Email     string `json:"email"`
		DOB       string `json:"dob"`
	}

	var users []UserResponse

	for rows.Next() {
		var u UserResponse
		err := rows.Scan(&u.Username, &u.FirstName, &u.LastName, &u.Email, &u.DOB)
		if err == nil {
			users = append(users, u)
		}
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(users)
}
