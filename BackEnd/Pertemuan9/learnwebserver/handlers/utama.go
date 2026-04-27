package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"
)

type Result struct {
	Status  string    `json:"status"`
	Code    int       `json:"code"`
	Message string    `json:"message"`
	Profil  []Profile `json:"profile"`
}

type Profile struct {
	Name    string `json:"name"`
	Age     int    `json:"age"`
	Faculty string `json:"fakultas"`
}

func Handlerutama(w http.ResponseWriter, r *http.Request) {
	prof := []Profile{
		{
			Name:    "Enrico I",
			Age:     20,
			Faculty: "Faculty of Computer Science",
		},
		{
			Name:    "Enrico II",
			Age:     21,
			Faculty: "Faculty of Economics and Business",
		},
		{
			Name:    "Enrico III",
			Age:     21,
			Faculty: "Faculty of Education",
		},
		{
			Name:    "Enrico IV",
			Age:     21,
			Faculty: "Faculty of Nursing",
		},
		{
			Name:    "Enrico V",
			Age:     21,
			Faculty: "Faculty of Philosophy",
		},
	}
	res := Result{
		Status:  "OK",
		Code:    200,
		Message: "Connected Successfully!",
		Profil:  prof,
	}

	jsonData, err := json.Marshal(res)
	if err != nil {
		fmt.Println(err)
	}
	w.Header().Set("Content-Type", "application/json")
	w.Write(jsonData)

	// fmt.Fprintf(w, "Utama")
}
