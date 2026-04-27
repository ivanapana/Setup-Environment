package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"
)

type Result struct {
	Status string `json:"status"`
	Code int `json:"code"`
	Message string `json:"message"`
	Profile Profile `json:"profile"`
}

type Profile struct {
	Name string `json:"name"`
	Age int `json:"age"`
	Faculty string `json:"faculty"`
}
func Handlerutama(w http.ResponseWriter, r *http.Request) {
	prof := []Profile{
		{
			Name: "Ivana I",
			Age: 20,
			Faculty: "Faculty of Computer Science",
		},
		{
			Name: "Ivana II",
			Age: 21,
			Faculty: "Faculty of Computer Science",
		},
		{
		Name: "Ivana III",
		Age: 22,
		Faculty: "Faculty of Computer Science",
		},
		{
		Name: "Ivana IV",
		Age: 23,
		Faculty: "Faculty of Computer Science",
		},
		{
		Name: "Ivana V",
		Age: 24,
		Faculty: "Faculty of Computer Science",
		},
	
	res := Result{
		Status: "OK",
		Code: 200,
		Message: "Connected Successfully",
		Profile: prof,
	}

	jsonData, err := json.Marshal(res)
	if err != nil {
		fmt.Println(err)
	}
	w.Header().Set("Content-Type", "application/json")
	w.Write(jsonData)
}
	// fmt.Fprinft(w, "Utama")
}
