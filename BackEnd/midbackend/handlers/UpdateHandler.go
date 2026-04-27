package handlers

import (
	"database/sql"
	"encoding/json"
	"net/http"

	_ "github.com/go-sql-driver/mysql"
)


// Struct untuk menampung banyak data dari tabel users
type UserData struct {
	Username string `json:"username"`
	Fname    string `json:"fname"`
	Lname    string `json:"lname"`
	Email    string `json:"email_addr"`
	Dob      string `json:"dob"`
}

func UserListHandler(w http.ResponseWriter, r *http.Request) {
	// 1. Ambil JWT Token dari header authorization
	tokenString := r.Header.Get("Authorization")

	if len(tokenString) > 7 && tokenString[:7] == "Bearer " {
		tokenString = tokenString[7:]
	} else {
		http.Error(w, "Invalid token format", http.StatusUnauthorized)
		return
	}

	// 2. Validasi Token
	claim, err := ValidateToken(tokenString)
	if err != nil {
		http.Error(w, "Invalid or expired token", http.StatusUnauthorized)
		return
	}

	// 3. Syarat dari soal: Hanya Role Admin yang boleh lihat
	if claim.Role != "Admin" {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusUnauthorized)
		// Pesan error jika dia bukan Admin
		w.Write([]byte(`{"message": "Unauthorized Message: Anda bukan Admin!"}`))
		return
	}

	// 4. Koneksi Database
	dsn := "root:@tcp(127.0.0.1:3306)/mid?parseTime=true"
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		http.Error(w, "Database Error", http.StatusInternalServerError)
		return
	}
	defer db.Close()

	// 5. Tarik SEMUA data dari tabel users
	rows, err := db.Query(`SELECT USERNAME, FNAME, LNAME, EMAIL_ADDR, DOB FROM users`)
	if err != nil {
		http.Error(w, "Query Error", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var usersList []UserData
	for rows.Next() {
		var u UserData
		rows.Scan(&u.Username, &u.Fname, &u.Lname, &u.Email, &u.Dob)
		usersList = append(usersList, u)
	}

	// 6. Tampilkan JSON Response berupa List User
	jsonData, _ := json.Marshal(usersList)
	w.Header().Set("Content-Type", "application/json")
	w.Write(jsonData)
}


type ChangePasswordRequest struct {
	OldPassword string `json:"old_password"`
	NewPassword string `json:"new_password"`
}

func ChangePassword(w http.ResponseWriter, r *http.Request) {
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

	var req ChangePasswordRequest
	err = json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	dsn := "root:@tcp(127.0.0.1:3306)/mid?parseTime=true"
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}
	defer db.Close()

	var currentPassword string
	err = db.QueryRow(`SELECT PASS FROM login_account WHERE USER = ?`, claim.UserID).Scan(&currentPassword)
	if err != nil {
		if err == sql.ErrNoRows {
			http.Error(w, "User not found", http.StatusNotFound)
		} else {
			http.Error(w, "Database error", http.StatusInternalServerError)
		}
		return
	}

	if currentPassword != req.OldPassword {
		res := map[string]interface{}{
			"Code":    401,
			"Message": "Old password does not match",
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusUnauthorized)
		json.NewEncoder(w).Encode(res)
		return
	}

	// Update ke New Password
	_, err = db.Exec(`UPDATE login_account SET PASS = ? WHERE USER = ?`, req.NewPassword, claim.UserID)
	if err != nil {
		http.Error(w, "Failed to update password", http.StatusInternalServerError)
		return
	}

	// Return JSON Response Message
	res := map[string]interface{}{
		"Code":    200,
		"Message": "Password changed successfully",
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(res)
}